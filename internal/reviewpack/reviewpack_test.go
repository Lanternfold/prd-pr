package reviewpack

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lanternfold/prd-pr/internal/gaps"
	"github.com/lanternfold/prd-pr/internal/prd"
	"github.com/lanternfold/prd-pr/internal/stack"
)

// TEST-012 / AC-009: proportional review pack and selective ADRs.
func TestSmallPRDProducesOnlyTech(t *testing.T) {
	root := t.TempDir()
	got, err := Generate(root, Input{Doc: &prd.Document{}, Declared: stack.Declared{Language: "Go"}, Detection: stack.Detection{Kind: "go"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != ".project/review/TECH.md" {
		t.Fatalf("expected only TECH.md, got %v", got)
	}
}

func TestRichPRDProducesArchitectureJourneysDataFlowAndSelectiveADRs(t *testing.T) {
	root := t.TempDir()
	doc := &prd.Document{
		Sections: []prd.Section{
			{Key: "architecture", Title: "Architecture", Body: "SPA talks to a REST API."},
			{Key: "users", Title: "Users and Use Cases", Body: "A coach plans a session."},
			{Key: "integrations", Title: "Integrations", Body: "Stripe webhooks."},
		},
	}
	decisions := map[string]string{
		"technology:1:prd-declares-browser": "Use React/Vite",
		"artifact:design/home.png":          "proceed without mockup",
	}
	got, err := Generate(root, Input{Doc: doc, Detection: stack.Detection{Kind: "browser"}, Report: gaps.Report{Findings: []gaps.Finding{{Severity: gaps.Deferred, Message: "x deferred"}}}, Decisions: decisions})
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(got, ",")
	for _, want := range []string{"TECH.md", "ARCHITECTURE.md", "JOURNEYS.md", "DATA_FLOW.md", "adr/ADR-001-technology"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %s in %v", want, got)
		}
	}
	if strings.Contains(joined, "artifact") {
		t.Fatalf("supplying a file must not create an ADR: %v", got)
	}
	tech, _ := os.ReadFile(filepath.Join(root, Dir, "TECH.md"))
	if !strings.Contains(string(tech), "x deferred") {
		t.Fatalf("TECH.md should list deferred inputs:\n%s", tech)
	}
}
