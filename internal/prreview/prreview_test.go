package prreview

import (
	"context"
	"testing"

	"github.com/lanternfold/prd-pr/internal/packet"
)

func TestReviewApprovedAndChangesRequired(t *testing.T) {
	ok := Review(context.Background(), Input{Packet: packet.Packet{TaskID: "t1"}}, nil)
	if ok.Decision != Approved {
		t.Fatalf("%+v", ok)
	}
	bad := Review(context.Background(), Input{Packet: packet.Packet{TaskID: "t1"}, SecretsHint: true}, nil)
	if bad.Decision != ChangesRequired {
		t.Fatalf("%+v", bad)
	}
	hum := Review(context.Background(), Input{Packet: packet.Packet{TaskID: "t1"}, DiffSummary: "unresolved product decision about billing"}, nil)
	if hum.Decision != HumanEscalation {
		t.Fatalf("%+v", hum)
	}
}
