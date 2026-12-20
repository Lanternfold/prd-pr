package gaps

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lanternfold/prd-pr/internal/prd"
	"github.com/lanternfold/prd-pr/internal/stack"
)

func twoPhaseDoc() *prd.Document {
	return &prd.Document{
		Requirements: []prd.Requirement{{ID: "REQ-001", Text: "Render the dashboard"}},
		Phases: []prd.Phase{
			{ID: "P1", Objective: "Build the core", Inputs: []string{"data/seed.csv"}, Tasks: []string{"load seed data"}},
			{ID: "P2", Objective: "Ship the UI and send email via Postmark", DesignWork: []string{"match design/home.png mockup"}, Tasks: []string{"configure SMTP_TOKEN"}},
		},
		Dependencies: []prd.Dependency{{Name: "Postmark"}},
		Credentials:  []prd.CredentialInfo{{Name: "SMTP_TOKEN"}},
	}
}

// TEST-009 / AC-004: a complete PRD yields no speculative critique.
func TestCompletePRDHasNoFindings(t *testing.T) {
	root := t.TempDir()
	_ = os.MkdirAll(filepath.Join(root, "data"), 0o755)
	_ = os.MkdirAll(filepath.Join(root, "design"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "data", "seed.csv"), []byte("a\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "design", "home.png"), []byte("x"), 0o644)
	doc := twoPhaseDoc()
	doc.Dependencies = nil
	doc.Credentials = nil
	r := Review(Input{Doc: doc, Root: root, Phase: "P1"})
	if len(r.Findings) != 0 {
		t.Fatalf("expected no findings, got %+v", r.Findings)
	}
}

// TEST-006 / AC-005: a missing current-phase artifact blocks; supplying it allows resume.
func TestMissingCurrentArtifactBlocksAndSupplyResumes(t *testing.T) {
	root := t.TempDir()
	r := Review(Input{Doc: twoPhaseDoc(), Root: root, Phase: "P1"})
	f := r.FirstPause()
	if f == nil || f.Severity != Blocking || f.ID != "artifact:data/seed.csv" {
		t.Fatalf("expected blocking seed.csv, got %+v", r.Findings)
	}
	_ = os.MkdirAll(filepath.Join(root, "data"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "data", "seed.csv"), []byte("a\n"), 0o644)
	if r := Review(Input{Doc: twoPhaseDoc(), Root: root, Phase: "P1"}); r.Pauses() {
		t.Fatalf("supplied artifact still blocks: %+v", r.Findings)
	}
}

// TEST-007 / AC-006: later-only artifacts, dependencies and configuration are deferred.
func TestLaterOnlyInputsAreDeferred(t *testing.T) {
	root := t.TempDir()
	_ = os.MkdirAll(filepath.Join(root, "data"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "data", "seed.csv"), []byte("a\n"), 0o644)
	r := Review(Input{Doc: twoPhaseDoc(), Root: root, Phase: "P1"})
	if r.Pauses() {
		t.Fatalf("later-only inputs must not block P1: %+v", r.Findings)
	}
	want := map[string]string{"artifact:design/home.png": CatDesign, "dependency:postmark": CatDependency, "configuration:smtp_token": CatConfiguration}
	for _, f := range r.Findings {
		if f.Severity != Deferred || f.FirstRequired != "P2" {
			t.Fatalf("expected deferred to P2: %+v", f)
		}
		delete(want, f.ID)
	}
	if len(want) != 0 {
		t.Fatalf("missing deferred findings: %v (got %+v)", want, r.Findings)
	}
	// In P2 the design input now blocks.
	if f := Review(Input{Doc: twoPhaseDoc(), Root: root, Phase: "P2"}).FirstPause(); f == nil || f.Category != CatDesign {
		t.Fatalf("design input should block in P2: %+v", f)
	}
}

// TEST-008 / AC-007: a technology conflict requires a human decision; persisted answers resolve it.
func TestTechnologyConflictRequiresDecision(t *testing.T) {
	det := stack.Detection{Kind: "go", Conflicts: []string{"PRD stack declares browser but workspace evidence indicates go"}}
	r := Review(Input{Doc: &prd.Document{}, Root: t.TempDir(), Detection: det})
	f := r.FirstPause()
	if f == nil || f.Severity != DecisionRequired || f.Category != CatTechnology {
		t.Fatalf("expected decision: %+v", r.Findings)
	}
	r = Review(Input{Doc: &prd.Document{}, Root: t.TempDir(), Detection: det, Decisions: map[string]string{f.ID: "Use React/Vite; remove go.mod"}})
	if r.Pauses() {
		t.Fatalf("decision should resolve: %+v", r.Findings)
	}
}

// AC-007: non-material choices do not create blockers.
func TestNoConflictNoBlocker(t *testing.T) {
	r := Review(Input{Doc: &prd.Document{}, Root: t.TempDir(), Detection: stack.Detection{Kind: "node"}})
	if len(r.Findings) != 0 {
		t.Fatalf("%+v", r.Findings)
	}
}

// TEST-010 / AC-008: human decisions persist across reloads.
func TestDecisionsPersist(t *testing.T) {
	root := t.TempDir()
	if err := RecordDecision(root, "technology:1:x", "Use pnpm"); err != nil {
		t.Fatal(err)
	}
	if got := LoadDecisions(root)["technology:1:x"]; got != "Use pnpm" {
		t.Fatalf("got %q", got)
	}
	if err := Persist(root, Report{SchemaVersion: 1, Findings: []Finding{{ID: "a", Severity: Deferred}}}); err != nil {
		t.Fatal(err)
	}
	if r, err := LoadReport(root); err != nil || len(r.Findings) != 1 {
		t.Fatalf("%v %+v", err, r)
	}
}

func TestDecisionsAreRedacted(t *testing.T) {
	root := t.TempDir()
	_ = RecordDecision(root, "privacy:pii", "use key ghp_abcdefghijklmnopqrstuvwxyz0123456789")
	if got := LoadDecisions(root)["privacy:pii"]; got == "" || contains(got, "ghp_abcdefghijklmnop") {
		t.Fatalf("secret not redacted: %q", got)
	}
}

func TestPIIWithoutSecuritySectionNeedsDecision(t *testing.T) {
	doc := &prd.Document{Requirements: []prd.Requirement{{ID: "REQ-001", Text: "Store each member's home address"}}}
	if f := Review(Input{Doc: doc, Root: t.TempDir()}).FirstPause(); f == nil || f.Category != CatPrivacy {
		t.Fatalf("expected privacy decision: %+v", f)
	}
	doc.Sections = []prd.Section{{Key: "security", Title: "Security"}}
	if Review(Input{Doc: doc, Root: t.TempDir()}).Pauses() {
		t.Fatal("security section should satisfy the privacy check")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) > 0 && indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
