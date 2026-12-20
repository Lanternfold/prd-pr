package prreview

import (
	"context"
	"strings"
	"testing"

	"github.com/lanternfold/prd-pr/internal/llm"
	"github.com/lanternfold/prd-pr/internal/packet"
)

var pkt = packet.Packet{TaskID: "task_1", Objective: "Implement Add", AcceptanceCriteria: []packet.Item{{ID: "AC-001", Text: "Add(2,2)=4"}}}

// TEST-045 / TEST-046 / AC-050: explicit APPROVED or CHANGES_REQUIRED.
func TestReviewApprovedAndChangesRequired(t *testing.T) {
	if r := Review(context.Background(), Input{Packet: pkt}, nil); r.Decision != Approved {
		t.Fatalf("%+v", r)
	}
	if r := Review(context.Background(), Input{Packet: packet.Packet{}}, nil); r.Decision != ChangesRequired {
		t.Fatalf("missing context must require changes: %+v", r)
	}
	if r := Review(context.Background(), Input{Packet: pkt}, llm.Static{Text: "CHANGES_REQUIRED: handle overflow"}); r.Decision != ChangesRequired || !strings.Contains(r.Reason, "handle overflow") {
		t.Fatalf("%+v", r)
	}
	if r := Review(context.Background(), Input{Packet: pkt}, llm.Static{Text: "APPROVED"}); r.Decision != Approved {
		t.Fatalf("%+v", r)
	}
}

// TEST-048: unresolved decisions escalate.
func TestReviewEscalatesToHuman(t *testing.T) {
	if r := Review(context.Background(), Input{Packet: pkt}, llm.Static{Text: "HUMAN_REVIEW: pricing is undecided"}); r.Decision != HumanEscalation {
		t.Fatalf("%+v", r)
	}
}

// TEST-017: missing documentation blocks approval.
func TestMissingDocsRequireChanges(t *testing.T) {
	r := Review(context.Background(), BuildInput(pkt, []string{"internal/cli/x.go"}, []string{"docs/CLI.md"}), llm.Static{Text: "APPROVED"})
	if r.Decision != ChangesRequired || !strings.Contains(r.Reason, "docs/CLI.md") {
		t.Fatalf("%+v", r)
	}
}

// TEST-024 / REQ-051: review input excludes secret-bearing and private files; secrets block merge.
func TestReviewDataBoundary(t *testing.T) {
	in := BuildInput(pkt, []string{"add.go", ".env", "certs/server.pem", ".project/human/response.json", "config/credentials.json"}, nil)
	for _, bad := range []string{".env", "server.pem", "human/response", "credentials"} {
		if strings.Contains(in.DiffSummary, bad) {
			t.Fatalf("review input leaked %s: %s", bad, in.DiffSummary)
		}
	}
	if !strings.Contains(in.DiffSummary, "add.go") || !strings.Contains(in.PRDExcerpt, "AC-001") {
		t.Fatalf("missing needed context: %+v", in)
	}
	if r := Review(context.Background(), Input{Packet: pkt, DiffSummary: "token ghp_abcdefghijklmnopqrstuvwxyz0123456789"}, nil); r.Decision != ChangesRequired {
		t.Fatalf("secret-like diff must block: %+v", r)
	}
}
