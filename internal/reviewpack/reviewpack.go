// Package reviewpack generates concise, proportional review documents
// (REQ-017) and selective ADRs (REQ-018). A document is generated only when the
// PRD provides material for it; ADRs are written only for consequential
// decisions a human actually made.
package reviewpack

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/lanternfold/prd-pr/internal/gaps"
	"github.com/lanternfold/prd-pr/internal/prd"
	"github.com/lanternfold/prd-pr/internal/redact"
	"github.com/lanternfold/prd-pr/internal/stack"
)

const Dir = ".project/review"

// Input for generation.
type Input struct {
	Doc       *prd.Document
	Declared  stack.Declared
	Detection stack.Detection
	Report    gaps.Report
	Decisions map[string]string
}

// Generate writes the review pack and returns the relative paths written.
func Generate(root string, in Input) ([]string, error) {
	dir := filepath.Join(root, Dir)
	if err := os.RemoveAll(dir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var written []string
	put := func(name, body string) error {
		rel := filepath.ToSlash(filepath.Join(Dir, name))
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(root, rel), []byte(redact.String(body)), 0o644); err != nil {
			return err
		}
		written = append(written, rel)
		return nil
	}

	if err := put("TECH.md", tech(in)); err != nil {
		return written, err
	}
	if body := sectionDoc(in.Doc, "Architecture", "architecture"); body != "" {
		if err := put("ARCHITECTURE.md", body); err != nil {
			return written, err
		}
	}
	if body := sectionDoc(in.Doc, "User journeys", "users"); body != "" {
		if err := put("JOURNEYS.md", body); err != nil {
			return written, err
		}
	}
	if body := dataFlow(in.Doc); body != "" {
		if err := put("DATA_FLOW.md", body); err != nil {
			return written, err
		}
	}

	ids := make([]string, 0, len(in.Decisions))
	for id := range in.Decisions {
		if consequential(id) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for i, id := range ids {
		name := "adr/ADR-" + pad3(i+1) + "-" + safe(id) + ".md"
		body := "# ADR-" + pad3(i+1) + ": " + id + "\n\nStatus: Accepted (human decision recorded by prdpr)\n\n## Decision\n\n" + in.Decisions[id] + "\n"
		if err := put(name, body); err != nil {
			return written, err
		}
	}
	return written, nil
}

// consequential limits ADRs to technology, privacy and architecture decisions.
// Supplying a missing file is not an architectural decision.
func consequential(id string) bool {
	return strings.HasPrefix(id, "technology:") || strings.HasPrefix(id, "privacy:") || strings.HasPrefix(id, "architecture:")
}

func tech(in Input) string {
	var b strings.Builder
	b.WriteString("# Technology\n\n")
	d := in.Declared
	row := func(k, v string) {
		if v != "" {
			b.WriteString("- " + k + ": " + v + "\n")
		}
	}
	if d.Empty() {
		b.WriteString("The PRD does not declare a structured stack.\n")
	} else {
		row("Language", d.Language)
		row("Runtime", d.Runtime)
		row("Framework", d.Framework)
		row("Build tool", d.BuildTool)
		row("Package manager", d.PackageManager)
		row("Testing", d.Testing)
		row("Deployment", d.Deployment)
	}
	b.WriteString("\nDetected project kind: " + in.Detection.Kind + "\n")
	if len(in.Detection.Conflicts) > 0 {
		b.WriteString("\n## Conflicts\n\n")
		for _, c := range in.Detection.Conflicts {
			b.WriteString("- " + c + "\n")
		}
	}
	var deferred []gaps.Finding
	for _, f := range in.Report.Findings {
		if f.Severity == gaps.Deferred {
			deferred = append(deferred, f)
		}
	}
	if len(deferred) > 0 {
		b.WriteString("\n## Deferred inputs\n\n")
		for _, f := range deferred {
			b.WriteString("- " + f.Message + "\n")
		}
	}
	return b.String()
}

func sectionDoc(doc *prd.Document, title, key string) string {
	if doc == nil {
		return ""
	}
	for _, s := range doc.Sections {
		if s.Key == key && strings.TrimSpace(s.Body) != "" {
			return "# " + title + "\n\nSource: PRD section \"" + s.Title + "\".\n\n" + strings.TrimSpace(s.Body) + "\n"
		}
	}
	return ""
}

func dataFlow(doc *prd.Document) string {
	if doc == nil {
		return ""
	}
	var lines []string
	for _, s := range doc.Sections {
		if s.Key == "integrations" && strings.TrimSpace(s.Body) != "" {
			lines = append(lines, strings.TrimSpace(s.Body))
		}
	}
	if len(doc.Dependencies) >= 2 {
		for _, d := range doc.Dependencies {
			lines = append(lines, "- "+d.Name)
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "# Data flow\n\nExternal systems the product exchanges data with:\n\n" + strings.Join(lines, "\n") + "\n"
}

func pad3(n int) string {
	s := "00" + itoa(n)
	return s[len(s)-3:]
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

func safe(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		} else if b.Len() > 0 && !strings.HasSuffix(b.String(), "-") {
			b.WriteByte('-')
		}
		if b.Len() >= 48 {
			break
		}
	}
	return strings.Trim(b.String(), "-")
}
