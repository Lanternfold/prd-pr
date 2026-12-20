package engine_test

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/lanternfold/prd-pr/internal/ci"
	"github.com/lanternfold/prd-pr/internal/config"
	"github.com/lanternfold/prd-pr/internal/cursor"
	"github.com/lanternfold/prd-pr/internal/engine"
	"github.com/lanternfold/prd-pr/internal/human"
	"github.com/lanternfold/prd-pr/internal/llm"
	"github.com/lanternfold/prd-pr/internal/state"
	"github.com/lanternfold/prd-pr/internal/vcs"
)

var lastPRBody string

// reviewScript answers PR reviews in order and refuses every other role.
type reviewScript struct {
	answers []string
	calls   int
	prompts []string
}

func (r *reviewScript) Name() string { return "script" }

func (r *reviewScript) Complete(_ context.Context, req llm.Request) (llm.Response, error) {
	if req.Role != llm.RoleReview || !strings.Contains(req.Prompt, "Review this PR") {
		return llm.Response{}, errors.New("not scripted")
	}
	r.prompts = append(r.prompts, req.Prompt)
	ans := r.answers[len(r.answers)-1]
	if r.calls < len(r.answers) {
		ans = r.answers[r.calls]
	}
	r.calls++
	return llm.Response{Text: ans}, nil
}

func deliveryEngine(t *testing.T, root string, worker cursor.Worker, adapter llm.Adapter, prCreates *int) *engine.Engine {
	t.Helper()
	run(t, root, "git", "remote", "add", "origin", initBare(t))
	cfg := config.Defaults()
	cfg.GitHubEnabled = true
	cfg.AutoCommit = true
	cfg.PRBoundary = config.PRBoundaryPhase
	cfg.AutoMergeEnabled = false
	real := vcs.Default()
	return engine.New(engine.Options{
		Worker:    worker,
		NewID:     seqID(),
		AllowSelf: true,
		SkipWait:  true,
		Config:    cfg,
		LLM:       adapter,
		Git: &vcs.Client{
			LookPath: exec.LookPath,
			Git: func(ctx context.Context, dir string, args ...string) (string, error) {
				if len(args) > 0 && args[0] == "fetch" {
					return "", nil
				}
				return real.Git(ctx, dir, args...)
			},
		},
		GH: &vcs.GHClient{
			LookPath: func(string) (string, error) { return "/bin/gh", nil },
			GH: func(_ context.Context, _ string, args ...string) (string, error) {
				if len(args) > 0 && args[0] == "auth" {
					return "ok", nil
				}
				if len(args) >= 2 && args[1] == "list" {
					if *prCreates == 0 {
						return `[]`, nil
					}
					return `[{"number":7,"url":"https://example.com/pull/7","headRefName":"prdpr/x","baseRefName":"main","headRefOid":"abc","state":"OPEN"}]`, nil
				}
				if len(args) >= 2 && args[1] == "create" {
					*prCreates++
					for i, a := range args {
						if a == "--body" && i+1 < len(args) {
							lastPRBody = args[i+1]
						}
					}
				}
				if len(args) >= 2 && args[1] == "view" {
					return `{"number":7,"url":"https://example.com/pull/7","headRefName":"prdpr/x","baseRefName":"main","headRefOid":"abc","state":"OPEN","mergeable":"MERGEABLE"}`, nil
				}
				return "https://example.com/pull/7", nil
			},
		},
		CI: &ci.Watcher{
			LookPath: func(string) (string, error) { return "/bin/gh", nil },
			GH: func(context.Context, string, ...string) (string, error) {
				return `[{"name":"test","state":"SUCCESS","bucket":"pass"}]`, nil
			},
		},
	})
}

// TEST-021 / TEST-047 / AC-052: CHANGES_REQUIRED returns to implementation, the
// fix is verified and pushed to the same PR, and the PR is reviewed again.
func TestReviewFixIterationUpdatesPRAndReReviews(t *testing.T) {
	root := goGitFixture(t, true)
	good := "package fixture\n\nfunc Add(a, b int) int { return a + b }\n"
	seq := &cursor.Sequence{Steps: []cursor.Fake{
		{ClaimSuccess: true, WriteRel: "add.go", WriteBody: good},
		{ClaimSuccess: true, WriteRel: "add.go", WriteBody: "package fixture\n\n// Add returns a+b.\nfunc Add(a, b int) int { return a + b }\n"},
	}}
	script := &reviewScript{answers: []string{"CHANGES_REQUIRED: document Add", "APPROVED"}}
	creates := 0
	eng := deliveryEngine(t, root, seq, script, &creates)
	res, err := eng.RunPhase(context.Background(), engine.Request{ProductRoot: root, PhaseID: "P1"})
	if err != nil {
		t.Fatal(err)
	}
	st := loadState(t, root)
	if script.calls != 2 {
		t.Fatalf("expected two PR reviews, got %d (state=%s completed=%v inc=%+v)", script.calls, st.CurrentState, res.Completed, res.Incident)
	}
	if st.Repository.AgentReview != state.AgentReviewApproved || st.Repository.ReviewIterations != 2 {
		t.Fatalf("review=%s iterations=%d", st.Repository.AgentReview, st.Repository.ReviewIterations)
	}
	if creates != 1 {
		t.Fatalf("PR must be reused across iterations, created %d", creates)
	}
	if len(res.Incident.Attempts) != 1 || !strings.Contains(res.Incident.Diagnoses[0].Summary, "document Add") {
		t.Fatalf("review feedback not routed to implementation: %+v", res.Incident)
	}
	// TEST-043 / AC-049: PR metadata names the PRD, run, phase and implemented requirements.
	for _, want := range []string{"Originating PRD:", "Execution/run: run_", "Phase: P1", "Requirements: REQ-", "Acceptance criteria: AC-"} {
		if !strings.Contains(lastPRBody, want) {
			t.Fatalf("PR body missing %q:\n%s", want, lastPRBody)
		}
	}
	if !strings.Contains(script.prompts[0], "AC-") || strings.Contains(script.prompts[0], ".project/human") {
		t.Fatalf("review input should carry PRD criteria and exclude private files:\n%s", script.prompts[0])
	}
}

// TEST-048 / AC-069: an unresolved product decision escalates to a human instead of guessing.
func TestReviewEscalatesUnresolvedDecision(t *testing.T) {
	root := goGitFixture(t, true)
	script := &reviewScript{answers: []string{"HUMAN_REVIEW: PRD does not say whether Add saturates"}}
	creates := 0
	eng := deliveryEngine(t, root, cursor.Fake{ClaimSuccess: true, WriteRel: "add.go", WriteBody: "package fixture\n\nfunc Add(a, b int) int { return a + b }\n"}, script, &creates)
	if _, err := eng.RunPhase(context.Background(), engine.Request{ProductRoot: root, PhaseID: "P1"}); err != nil {
		t.Fatal(err)
	}
	st := loadState(t, root)
	if st.CurrentState != state.StateWaitingForHuman || st.Repository.AgentReview == state.AgentReviewApproved {
		t.Fatalf("state=%s review=%s", st.CurrentState, st.Repository.AgentReview)
	}
	if req, err := human.LoadRequest(root); err != nil || req.Kind != human.KindProductQuestion {
		t.Fatalf("expected product question, got %+v %v", req, err)
	}
}
