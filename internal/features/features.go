package features

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/lanternfold/prd-pr/internal/prd"
	"github.com/lanternfold/prd-pr/internal/redact"
)

const (
	StatusPlanned            = "PLANNED"
	StatusInProgress         = "IN_PROGRESS"
	StatusImplemented        = "IMPLEMENTED"
	StatusVerified           = "VERIFIED"
	StatusVerificationFailed = "VERIFICATION_FAILED"
	StatusNotImplemented     = "NOT_IMPLEMENTED"
	StatusBlocked            = "BLOCKED"

	RelJSON = ".project/features.json"
	RelMD   = ".project/FEATURES.md"
)

type Feature struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Status         string   `json:"status"`
	RequirementIDs []string `json:"requirement_ids,omitempty"`
	AcceptanceIDs  []string `json:"acceptance_ids,omitempty"`
	TestIDs        []string `json:"test_ids,omitempty"`
	Evidence       string   `json:"evidence,omitempty"`
}

type Inventory struct {
	SchemaVersion int       `json:"schema_version"`
	Features      []Feature `json:"features"`
}

func Extract(doc *prd.Document) Inventory {
	inv := Inventory{SchemaVersion: 1}
	if doc == nil {
		return inv
	}
	seen := map[string]bool{}
	add := func(title string, reqs, acs []string) {
		title = strings.TrimSpace(title)
		if title == "" || seen[strings.ToLower(title)] {
			return
		}
		seen[strings.ToLower(title)] = true
		inv.Features = append(inv.Features, Feature{
			ID:             "F-" + pad(len(inv.Features)+1),
			Title:          title,
			Status:         StatusPlanned,
			RequirementIDs: reqs,
			AcceptanceIDs:  acs,
		})
	}
	for _, g := range doc.Goals {
		add(clip(g, 120), nil, nil)
	}
	if len(inv.Features) == 0 {
		for i, r := range doc.Requirements {
			if i >= 8 {
				break
			}
			add(clip(firstNonEmpty(r.Title, r.Text), 120), []string{string(r.ID)}, nil)
		}
	}
	if len(doc.Requirements) > 0 && len(inv.Features) > 0 {
		var reqs []string
		var acs []string
		for _, r := range doc.Requirements {
			reqs = append(reqs, string(r.ID))
		}
		for _, a := range doc.Acceptance {
			acs = append(acs, string(a.ID))
		}
		// map remaining requirements across features rather than one feature per REQ
		chunk := (len(reqs) + len(inv.Features) - 1) / len(inv.Features)
		if chunk < 1 {
			chunk = 1
		}
		for i := range inv.Features {
			start := i * chunk
			if start >= len(reqs) {
				break
			}
			end := start + chunk
			if end > len(reqs) {
				end = len(reqs)
			}
			inv.Features[i].RequirementIDs = appendUnique(inv.Features[i].RequirementIDs, reqs[start:end]...)
			if i == 0 {
				inv.Features[i].AcceptanceIDs = acs
			}
		}
	}
	if len(inv.Features) == 0 && strings.TrimSpace(doc.Metadata.Product) != "" {
		add(doc.Metadata.Product, nil, nil)
	}
	return inv
}

func MarkVerified(inv Inventory, verified bool, evidence string) Inventory {
	for i := range inv.Features {
		if verified {
			inv.Features[i].Status = StatusVerified
			inv.Features[i].Evidence = evidence
		} else if inv.Features[i].Status != StatusBlocked {
			inv.Features[i].Status = StatusVerificationFailed
			inv.Features[i].Evidence = evidence
		}
	}
	return inv
}

func Persist(root string, inv Inventory) error {
	if err := os.MkdirAll(filepath.Join(root, ".project"), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(inv, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, RelJSON), append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, RelMD), []byte(redact.String(markdown(inv))), 0o644)
}

func markdown(inv Inventory) string {
	var b strings.Builder
	b.WriteString("# Features\n\n")
	for _, f := range inv.Features {
		b.WriteString("- ")
		b.WriteString(f.Title)
		b.WriteString(" (")
		b.WriteString(f.Status)
		b.WriteString(")\n")
	}
	return b.String()
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	s = strings.TrimLeft(s, "-* ")
	if len(s) <= n {
		return s
	}
	return strings.TrimSpace(s[:n]) + "…"
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func appendUnique(dst []string, in ...string) []string {
	seen := map[string]bool{}
	for _, s := range dst {
		seen[s] = true
	}
	for _, s := range in {
		if seen[s] {
			continue
		}
		seen[s] = true
		dst = append(dst, s)
	}
	return dst
}

func pad(n int) string {
	if n < 10 {
		return "00" + itoa(n)
	}
	if n < 100 {
		return "0" + itoa(n)
	}
	return itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d [12]byte
	i := len(d)
	for n > 0 {
		i--
		d[i] = byte('0' + n%10)
		n /= 10
	}
	return string(d[i:])
}
