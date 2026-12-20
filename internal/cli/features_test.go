package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lanternfold/prd-pr/internal/features"
)

func TestFeaturesReportCLI(t *testing.T) {
	root := t.TempDir()
	inv := features.Inventory{SchemaVersion: 1, Features: []features.Feature{{ID: "F-001", Title: "Add numbers", Status: features.StatusPlanned, RequirementIDs: []string{"REQ-001"}, AcceptanceIDs: []string{"AC-001"}}}}
	inv = features.ApplyVerification(inv, features.Evidence{Verified: true, ACs: []string{"AC-001"}})
	if err := features.Persist(root, inv); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := Main([]string{"prdpr", "features", root}, &out, &errb, testRuntime()); code != exitOK {
		t.Fatalf("code=%d stderr=%s", code, errb.String())
	}
	if !strings.Contains(out.String(), "| F-001 | Add numbers | yes | yes | VERIFIED") {
		t.Fatalf("report:\n%s", out.String())
	}
	out.Reset()
	if code := Main([]string{"prdpr", "features", "--json", root}, &out, &errb, testRuntime()); code != exitOK || !strings.Contains(out.String(), `"verified_acceptance_ids"`) {
		t.Fatalf("json code=%d out=%s", code, out.String())
	}
	if code := Main([]string{"prdpr", "features", t.TempDir()}, &out, &errb, testRuntime()); code != exitError {
		t.Fatalf("missing inventory should error, code=%d", code)
	}
}
