package features

import (
	"testing"

	"github.com/lanternfold/prd-pr/internal/prd"
)

func TestExtractDoesNotInventOneFeaturePerRequirement(t *testing.T) {
	doc := &prd.Document{
		Goals: []string{"Ship notes", "Cover with tests"},
		Requirements: []prd.Requirement{
			{ID: "REQ-001", Text: "Put"},
			{ID: "REQ-002", Text: "Get"},
			{ID: "REQ-003", Text: "Replace"},
		},
		Acceptance: []prd.Criterion{{ID: "AC-001", Text: "ok"}},
	}
	inv := Extract(doc)
	if len(inv.Features) != 2 {
		t.Fatalf("features=%d %+v", len(inv.Features), inv.Features)
	}
	inv = MarkVerified(inv, true, "go test")
	if inv.Features[0].Status != StatusVerified {
		t.Fatalf("%s", inv.Features[0].Status)
	}
}
