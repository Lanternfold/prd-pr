package engine_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lanternfold/prd-pr/internal/ci"
	"github.com/lanternfold/prd-pr/internal/config"
	"github.com/lanternfold/prd-pr/internal/cursor"
	"github.com/lanternfold/prd-pr/internal/engine"
	"github.com/lanternfold/prd-pr/internal/human"
	"github.com/lanternfold/prd-pr/internal/state"
	"github.com/lanternfold/prd-pr/internal/vcs"
)

func TestPrepareExistingProductContinues(t *testing.T) {
	root := fixtureRepo(t)
	eng := engine.New(engine.Options{Worker: panicWorker{}, NewID: seqID()})
	first, err := eng.Prepare(context.Background(), engine.Request{ProductRoot: root, PhaseID: "P1"})
	if err != nil || first.Execution.RefusalReason != "" {
		t.Fatalf("%v %+v", err, first.Execution)
	}
	second, err := eng.Prepare(context.Background(), engine.Request{ProductRoot: root, PhaseID: "P1"})
	if err != nil || second.Execution.RefusalReason != "" {
		t.Fatalf("second prepare refused: %v %s", err, second.Execution.RefusalReason)
	}
	st := loadState(t, root)
	if st.LifecyclePath != state.LifecycleContinue || !st.InspectedExisting {
		t.Fatalf("lifecycle=%s inspected=%t", st.LifecyclePath, st.InspectedExisting)
	}
	if _, err := os.Stat(filepath.Join(root, ".project", "execution_contract.json")); err != nil {
		t.Fatal(err)
	}
}

func TestPrepareInitializedNonOrchestratorDoesNotRefuseExistence(t *testing.T) {
	root := fixtureRepo(t)
	eng := engine.New(engine.Options{Worker: panicWorker{}, NewID: seqID()})
	res, err := eng.Prepare(context.Background(), engine.Request{ProductRoot: root})
	if err != nil || res.Execution.RefusalReason != "" {
		t.Fatalf("%v %s", err, res.Execution.RefusalReason)
	}
}

func TestOrdinaryPrepareOrchestratorWithProjectStillRefused(t *testing.T) {
	root := orchestratorFixture(t, true, true)
	eng := engine.New(engine.Options{Worker: panicWorker{}, NewID: seqID()})
	_, _ = eng.Prepare(context.Background(), engine.Request{ProductRoot: root, PhaseID: "P1", ExecutionMode: state.ExecutionModeSelfDevelopment})
	res, err := eng.Prepare(context.Background(), engine.Request{ProductRoot: root, PhaseID: "P1"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Execution.RefusalReason == "" || !strings.Contains(res.Execution.RefusalReason, "orchestrator") {
		t.Fatalf("reason=%q", res.Execution.RefusalReason)
	}
}

func TestSelfDevelopmentStillWorksWhenProjectExists(t *testing.T) {
	root := orchestratorFixture(t, true, true)
	eng := engine.New(engine.Options{Worker: cursor.Fake{ClaimSuccess: true, WriteRel: "x.txt", WriteBody: "ok\n"}, NewID: seqID()})
	prep, err := eng.Prepare(context.Background(), engine.Request{ProductRoot: root, PhaseID: "P1", ExecutionMode: state.ExecutionModeSelfDevelopment})
	if err != nil || prep.Execution.RefusalReason != "" {
		t.Fatalf("%v %s", err, prep.Execution.RefusalReason)
	}
	prep2, err := eng.Prepare(context.Background(), engine.Request{ProductRoot: root, PhaseID: "P1", ExecutionMode: state.ExecutionModeSelfDevelopment})
	if err != nil || prep2.Execution.RefusalReason != "" {
		t.Fatalf("second self-dev prepare: %v %s", err, prep2.Execution.RefusalReason)
	}
}

func TestOpenFromPRDContinuesExistingDestination(t *testing.T) {
	gitAuthor(t)
	studio := fakeStudio(t)
	prdPath := copyNamedPRD(t, t.TempDir(), "pass_complete.md")
	cfg := config.Defaults()
	cfg.StudioRoot = studio
	cfg.GitHubEnabled = false
	eng := engine.New(engine.Options{Worker: panicWorker{}, NewID: seqID(), AllowSelf: true, Config: cfg, Home: t.TempDir(), Cwd: t.TempDir()})
	first, err := eng.OpenFromPRD(context.Background(), prdPath)
	if err != nil || first.Execution.RefusalReason != "" {
		t.Fatalf("%v %+v", err, first.Execution)
	}
	dest := first.ProjectLocation
	second, err := eng.OpenFromPRD(context.Background(), prdPath)
	if err != nil || second.Execution.RefusalReason != "" {
		t.Fatalf("continue: %v %s", err, second.Execution.RefusalReason)
	}
	if second.ProjectLocation != dest {
		t.Fatalf("recreated %s vs %s", second.ProjectLocation, dest)
	}
	st := loadState(t, dest)
	if st.LifecyclePath != state.LifecycleContinue {
		t.Fatalf("path=%s", st.LifecyclePath)
	}
}

func TestOpenFromPRDMismatchAsksHuman(t *testing.T) {
	gitAuthor(t)
	studio := fakeStudio(t)
	dest := filepath.Join(studio, "Tools", "notes-library")
	if err := os.MkdirAll(dest, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "go.mod"), []byte("module github.com/acme/other\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	prdDir := t.TempDir()
	body := []byte("# PRD: Notes Library\n\n**Product:** Notes Library\n**Repository:** acme/notes\n\n# 1. Product Overview\n\nGo library.\n\n# 2. Goals\n\n- Ship\n\n# 3. Non-Goals\n\n- GUI\n\n# 4. Requirements\n\n- REQ-001: Put works\n\n# 5. Acceptance Criteria\n\n- AC-001: Put returns\n\n# 6. Testing\n\n- TEST-001: unit\nLocal run: `go test ./...`\n\n# 7. Phases\n\n## P1: Core\n\nObjective: core\nDependencies:\nRequirements: REQ-001\nAcceptance Criteria: AC-001\nImplementation Tasks:\n- write\nTests: TEST-001\nDefinition of Done:\n- go test ./... passes\n")
	prdPath := filepath.Join(prdDir, "PRD.md")
	if err := os.WriteFile(prdPath, body, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.StudioRoot = studio
	eng := engine.New(engine.Options{Worker: panicWorker{}, NewID: seqID(), Config: cfg, Home: t.TempDir(), Cwd: t.TempDir()})
	res, err := eng.OpenFromPRD(context.Background(), prdPath)
	if err != nil {
		t.Fatal(err)
	}
	if !res.WaitingForHuman || res.Human == nil || res.Human.Kind != human.KindTargetIdentity {
		t.Fatalf("%+v human=%+v", res.Execution, res.Human)
	}
}

func TestEvaluateMergeChangesRequiredBlocks(t *testing.T) {
	cfg := config.Defaults()
	cfg.GitHubEnabled = true
	cfg.AutoMergeEnabled = true
	st := state.State{CurrentState: state.StateCompleted, Repository: state.Repository{
		FeatureBranch: "prdpr/p", BaseBranch: "main", PRNumber: "1", AgentReview: state.AgentReviewChanges,
	}}
	ex := engine.Execution{VerifiedSuccess: true}
	pr := vcs.PR{Number: "1", State: "open", Head: "prdpr/p", Base: "main", Mergeable: "MERGEABLE", ReviewDecision: "APPROVED"}
	dec := engine.EvaluateMerge(cfg, st, ex, pr, ci.Report{Status: ci.StatusPassing}, nil)
	if dec.Allow || !strings.Contains(dec.Reason, "CHANGES_REQUIRED") {
		t.Fatalf("%+v", dec)
	}
}
