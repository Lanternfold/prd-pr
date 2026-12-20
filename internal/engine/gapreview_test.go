package engine_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lanternfold/prd-pr/internal/contractx"
	"github.com/lanternfold/prd-pr/internal/engine"
	"github.com/lanternfold/prd-pr/internal/gaps"
	"github.com/lanternfold/prd-pr/internal/human"
	"github.com/lanternfold/prd-pr/internal/state"
)

func artifactRepo(t *testing.T) string {
	t.Helper()
	root := fixtureRepo(t)
	raw, _ := os.ReadFile(filepath.Join(root, "PRD.md"))
	body := strings.Replace(string(raw), "Objective: Implement Add\n", "Objective: Implement Add\nInputs: fixtures/cases.csv\n", 1)
	if err := os.WriteFile(filepath.Join(root, "PRD.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, root, "git", "commit", "-qam", "inputs")
	return root
}

// TEST-006 / AC-005 / AC-011: missing artifact pauses persistently; supply + resume continues with prior decisions intact.
func TestMissingArtifactPausesThenResumes(t *testing.T) {
	root := artifactRepo(t)
	eng := engine.New(engine.Options{Worker: panicWorker{}, NewID: seqID(), SkipWait: true})
	res, err := eng.Prepare(context.Background(), engine.Request{ProductRoot: root, PhaseID: "P1"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.WaitingForHuman || res.Human == nil || res.Human.Reason != "artifact:fixtures/cases.csv" {
		t.Fatalf("expected artifact wait, got %+v", res)
	}
	if st := loadState(t, root); st.CurrentState != state.StateWaitingForHuman {
		t.Fatalf("state=%s", st.CurrentState)
	}
	rep, err := gaps.LoadReport(root)
	if err != nil || !rep.Pauses() {
		t.Fatalf("preflight report not persisted: %v %+v", err, rep)
	}
	// A prior decision must survive the resume.
	if err := gaps.RecordDecision(root, "technology:1:earlier", "Use Go"); err != nil {
		t.Fatal(err)
	}

	_ = os.MkdirAll(filepath.Join(root, "fixtures"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "fixtures", "cases.csv"), []byte("a,b,sum\n"), 0o644)
	run(t, root, "git", "add", "fixtures")
	run(t, root, "git", "commit", "-qm", "supply fixtures")
	if err := eng.Feedback(root, res.Human.ID, "", human.StatusConfirmed, ""); err != nil {
		t.Fatal(err)
	}
	if err := eng.Resume(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	st := loadState(t, root)
	if st.CurrentState != state.StatePrepared {
		t.Fatalf("expected PREPARED after resume, got %s", st.CurrentState)
	}
	c, err := contractx.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Decisions) != 1 || !strings.Contains(c.Decisions[0], "Use Go") {
		t.Fatalf("contract lost decisions: %+v", c.Decisions)
	}
	if _, err := os.Stat(filepath.Join(root, ".project", "review", "TECH.md")); err != nil {
		t.Fatalf("review pack not generated: %v", err)
	}
}

// TEST-011 / AC-010: the Execution Contract records the decision a human made and is used downstream.
func TestDecisionAnswerPersistsIntoExecutionContract(t *testing.T) {
	root := fixtureRepo(t)
	_ = os.WriteFile(filepath.Join(root, "package.json"), []byte(`{"scripts":{"test":"x"}}`), 0o644)
	_ = os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/fixture\n"), 0o644)
	run(t, root, "git", "add", ".")
	run(t, root, "git", "commit", "-qm", "two stacks")
	eng := engine.New(engine.Options{Worker: panicWorker{}, NewID: seqID(), SkipWait: true})
	res, err := eng.Prepare(context.Background(), engine.Request{ProductRoot: root, PhaseID: "P1"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.WaitingForHuman || !strings.HasPrefix(res.Human.Reason, "technology:") || res.Human.Kind != human.KindArchitecture {
		t.Fatalf("expected technology decision, got %+v", res.Human)
	}
	if err := eng.Feedback(root, res.Human.ID, "Use Go; package.json is tooling only", "", ""); err != nil {
		t.Fatal(err)
	}
	if err := eng.Resume(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	c, err := contractx.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Decisions) == 0 || !strings.Contains(strings.Join(c.Decisions, "\n"), "Use Go") {
		t.Fatalf("decision not in contract: %+v", c)
	}
	matches, _ := filepath.Glob(filepath.Join(root, ".project", "review", "adr", "ADR-001-*.md"))
	if len(matches) != 1 {
		t.Fatalf("expected one ADR for the technology decision, got %v", matches)
	}
}


// TEST-032 / AC-039: existing-product execution still runs contract validation
// and preflight before implementation.
func TestExistingProductRunsContractValidationAndPreflight(t *testing.T) {
	root := fixtureRepo(t)
	eng := engine.New(engine.Options{Worker: panicWorker{}, NewID: seqID(), SkipWait: true})
	if res, err := eng.Prepare(context.Background(), engine.Request{ProductRoot: root, PhaseID: "P1"}); err != nil || res.Execution.RefusalReason != "" {
		t.Fatalf("%v %+v", err, res.Execution)
	}
	if _, err := gaps.LoadReport(root); err != nil {
		t.Fatalf("preflight review not persisted for existing product: %v", err)
	}
	copyNamedPRD(t, root, "reject_missing_objective.md")
	run(t, root, "git", "commit", "-qam", "break PRD")
	res, err := eng.Prepare(context.Background(), engine.Request{ProductRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	if res.Execution.RefusalReason == "" || res.Execution.TaskID != "" {
		t.Fatalf("rejected PRD must not reach implementation on an existing product: %+v", res.Execution)
	}
	if res.Contract == nil || !res.Contract.Rejected() {
		t.Fatalf("expected the contract gate to reject: %+v", res.Contract)
	}
}
