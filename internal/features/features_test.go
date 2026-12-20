package features

import (
	"strings"
	"testing"

	"github.com/lanternfold/prd-pr/internal/prd"
)

func notesDoc() *prd.Document {
	return &prd.Document{
		Goals: []string{"Store and retrieve notes", "Export notes to Markdown"},
		Requirements: []prd.Requirement{
			{ID: "REQ-001", Text: "Store a note with a title"},
			{ID: "REQ-002", Text: "Retrieve a stored note by title"},
			{ID: "REQ-003", Text: "Export all notes as a Markdown file"},
		},
		Acceptance: []prd.Criterion{
			{ID: "AC-001", Text: "Verifies REQ-001 through REQ-002. A stored note can be retrieved."},
			{ID: "AC-002", Text: "Verifies REQ-003. Export writes notes.md."},
		},
		Phases: []prd.Phase{{ID: "P1", Requirements: []prd.RequirementID{"REQ-001", "REQ-002", "REQ-003"}, AcceptanceCriteria: []prd.AcceptanceID{"AC-001", "AC-002"}, Tests: []prd.TestID{"TEST-001"}}},
	}
}

// TEST-013 / AC-020: a short product-level inventory, not one feature per requirement, nothing invented.
func TestExtractDoesNotInventOneFeaturePerRequirement(t *testing.T) {
	inv := Extract(notesDoc())
	if len(inv.Features) != 2 {
		t.Fatalf("features=%d %+v", len(inv.Features), inv.Features)
	}
	for _, f := range inv.Features {
		if f.Title != "Store and retrieve notes" && f.Title != "Export notes to Markdown" {
			t.Fatalf("invented feature %q", f.Title)
		}
	}
	many := &prd.Document{Goals: []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}}
	if n := len(Extract(many).Features); n > maxFeatures {
		t.Fatalf("inventory not short: %d", n)
	}
}

// TEST-014 / AC-021: every feature links to REQ/AC evidence.
func TestEveryFeatureLinksToEvidence(t *testing.T) {
	inv := Extract(notesDoc())
	byTitle := map[string]Feature{}
	for _, f := range inv.Features {
		if len(f.RequirementIDs) == 0 || len(f.AcceptanceIDs) == 0 || f.Status != StatusPlanned {
			t.Fatalf("feature without evidence/status: %+v", f)
		}
		byTitle[f.Title] = f
	}
	store := byTitle["Store and retrieve notes"]
	if strings.Join(store.RequirementIDs, ",") != "REQ-001,REQ-002" || strings.Join(store.AcceptanceIDs, ",") != "AC-001" {
		t.Fatalf("store mapping: %+v", store)
	}
	export := byTitle["Export notes to Markdown"]
	if strings.Join(export.RequirementIDs, ",") != "REQ-003" || strings.Join(export.AcceptanceIDs, ",") != "AC-002" || len(export.TestIDs) != 1 {
		t.Fatalf("export mapping: %+v", export)
	}
}

// TEST-015 / AC-022: VERIFIED only after all linked ACs pass.
func TestVerifiedRequiresAllLinkedEvidence(t *testing.T) {
	inv := Extract(notesDoc())
	inv = ApplyVerification(inv, Evidence{Verified: true, ACs: []string{"AC-001"}})
	st := statuses(inv)
	if st["Store and retrieve notes"] != StatusVerified || st["Export notes to Markdown"] == StatusVerified {
		t.Fatalf("partial evidence: %v", st)
	}
	inv = ApplyVerification(inv, Evidence{Verified: false, ACs: []string{"AC-002"}, Reason: "export test failed"})
	if s := statuses(inv)["Export notes to Markdown"]; s != StatusVerificationFailed {
		t.Fatalf("failed run should not verify: %s", s)
	}
	inv = ApplyVerification(inv, Evidence{Verified: true, ACs: []string{"AC-002"}})
	for title, s := range statuses(inv) {
		if s != StatusVerified {
			t.Fatalf("%s=%s after all evidence", title, s)
		}
	}
	noAC := Inventory{Features: []Feature{{ID: "F-001", Title: "x", Status: StatusPlanned, RequirementIDs: []string{"REQ-1"}}}}
	if s := ApplyVerification(noAC, Evidence{Verified: true, ACs: []string{"AC-009"}}).Features[0].Status; s == StatusVerified {
		t.Fatal("feature without linked ACs must not become VERIFIED")
	}
}

// TEST-016 / AC-023: the report shows each feature with implemented/verified state.
func TestCompletionReport(t *testing.T) {
	inv := ApplyVerification(Extract(notesDoc()), Evidence{Verified: true, ACs: []string{"AC-001"}})
	r := Report(inv)
	for _, want := range []string{"2 features", "| F-001 | Store and retrieve notes | yes | yes | VERIFIED", "| F-002 | Export notes to Markdown | no | no | PLANNED"} {
		if !strings.Contains(r, want) {
			t.Fatalf("report missing %q:\n%s", want, r)
		}
	}
	root := t.TempDir()
	if err := Persist(root, inv); err != nil {
		t.Fatal(err)
	}
	back, err := Load(root)
	if err != nil || len(back.VerifiedACs) != 1 {
		t.Fatalf("not persisted: %v %+v", err, back)
	}
}

func TestMergeKeepsProgressOnContinuation(t *testing.T) {
	prev := ApplyVerification(Extract(notesDoc()), Evidence{Verified: true, ACs: []string{"AC-001"}})
	merged := Merge(Extract(notesDoc()), prev)
	if statuses(merged)["Store and retrieve notes"] != StatusVerified {
		t.Fatalf("continuation lost progress: %+v", merged)
	}
}

func TestFeaturesFromPhasesWhenNoGoals(t *testing.T) {
	doc := notesDoc()
	doc.Goals = nil
	doc.Phases[0].Name = "Notes core"
	inv := Extract(doc)
	if len(inv.Features) != 1 || inv.Features[0].Title != "Notes core" || len(inv.Features[0].RequirementIDs) != 3 {
		t.Fatalf("%+v", inv.Features)
	}
}

func statuses(inv Inventory) map[string]string {
	m := map[string]string{}
	for _, f := range inv.Features {
		m[f.Title] = f.Status
	}
	return m
}
