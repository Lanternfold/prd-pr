package contractx

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/lanternfold/prd-pr/internal/prd"
	"github.com/lanternfold/prd-pr/internal/redact"
	"github.com/lanternfold/prd-pr/internal/stack"
	"github.com/lanternfold/prd-pr/internal/target"
)

const Rel = ".project/execution_contract.json"

type Contract struct {
	SchemaVersion     int               `json:"schema_version"`
	RecordedAt        string            `json:"recorded_at"`
	LifecyclePath     string            `json:"lifecycle_path"`
	TargetCase        string            `json:"target_case"`
	ProductRoot       string            `json:"product_root"`
	Stack             map[string]string `json:"stack,omitempty"`
	StackDecl         stack.Declared    `json:"stack_declared"`
	Detection         stack.Detection   `json:"stack_detection"`
	Delivery          map[string]string `json:"delivery,omitempty"`
	Deferred          []string          `json:"deferred,omitempty"`
	Decisions         []string          `json:"decisions,omitempty"`
	InspectedExisting bool              `json:"inspected_existing"`
}

func FromPRD(doc *prd.Document, dec target.Decision, now time.Time) Contract {
	c := Contract{
		SchemaVersion:     1,
		RecordedAt:        now.UTC().Format(time.RFC3339Nano),
		LifecyclePath:     dec.Path,
		TargetCase:        dec.Case,
		ProductRoot:       dec.Root,
		InspectedExisting: dec.Inspected,
		Stack:             map[string]string{},
		StackDecl:         stack.FromPRD(doc),
		Delivery:          map[string]string{},
	}
	if dec.Root != "" {
		c.Detection = stack.Detect(dec.Root, c.StackDecl)
	}
	if doc != nil {
		for _, s := range doc.Sections {
			switch s.Key {
			case "technical_stack":
				c.Stack["summary"] = clip(s.Body, 400)
			case "delivery", "github_integration":
				c.Delivery["summary"] = clip(s.Body, 400)
			}
		}
	}
	return c
}

func Persist(root string, c Contract) error {
	if err := os.MkdirAll(filepath.Join(root, ".project"), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, Rel), []byte(redact.String(string(data))+"\n"), 0o644)
}

func Load(root string) (Contract, error) {
	data, err := os.ReadFile(filepath.Join(root, Rel))
	if err != nil {
		return Contract{}, err
	}
	var c Contract
	err = json.Unmarshal(data, &c)
	return c, err
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
