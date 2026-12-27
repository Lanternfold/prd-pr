// Package gaps is the conservative, material-gap-only preflight review
// (REQ-006..REQ-016). It reports only findings that affect correctness,
// required inputs, dependencies, technology compatibility, design execution,
// security/privacy or consequential decisions. It never produces a list of
// optional improvements: a complete PRD yields no findings.
package gaps

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/lanternfold/prd-pr/internal/prd"
	"github.com/lanternfold/prd-pr/internal/redact"
	"github.com/lanternfold/prd-pr/internal/stack"
)

// Severities (REQ-008). Only Blocking and DecisionRequired pause execution.
const (
	Blocking         = "BLOCKING"
	DecisionRequired = "DECISION_REQUIRED"
	Deferred         = "DEFERRED"
	Informational    = "INFORMATIONAL"
)

// Categories limit findings to material topics (REQ-007).
const (
	CatArtifact      = "required_input"
	CatDesign        = "design_execution"
	CatDependency    = "dependency"
	CatConfiguration = "configuration"
	CatTechnology    = "technology_compatibility"
	CatPrivacy       = "security_privacy"
)

const (
	ReportRel    = ".project/preflight_review.json"
	DecisionsRel = ".project/decisions.json"
)

// Finding is one material gap.
type Finding struct {
	ID            string `json:"id"`
	Severity      string `json:"severity"`
	Category      string `json:"category"`
	Message       string `json:"message"`
	Question      string `json:"question,omitempty"`
	Phase         string `json:"phase,omitempty"`
	FirstRequired string `json:"first_required,omitempty"`
}

// Report is persisted so preflight results survive restarts (AC-003).
type Report struct {
	SchemaVersion int       `json:"schema_version"`
	Phase         string    `json:"phase,omitempty"`
	Findings      []Finding `json:"findings"`
}

// Pauses reports whether any finding pauses execution.
func (r Report) Pauses() bool { return r.FirstPause() != nil }

// FirstPause returns the first pausing finding (one question at a time, REQ-016).
func (r Report) FirstPause() *Finding {
	for i := range r.Findings {
		if r.Findings[i].Severity == Blocking || r.Findings[i].Severity == DecisionRequired {
			return &r.Findings[i]
		}
	}
	return nil
}

// Input to the review.
type Input struct {
	Doc       *prd.Document
	Root      string // product workspace
	PRDDir    string // directory containing the PRD, for relative artifact paths
	Phase     prd.PhaseID
	Detection stack.Detection
	Decisions map[string]string // finding ID -> human answer
}

var reArtifact = regexp.MustCompile("(?i)[`\"']?([A-Za-z0-9_./-]+\\.(pdf|png|svg|jpe?g|fig|sketch|xd|json|csv|ya?ml|env|sql|xlsx|parquet|proto|graphql))[`\"']?")

var designExt = map[string]bool{"png": true, "svg": true, "jpg": true, "jpeg": true, "fig": true, "sketch": true, "xd": true, "pdf": true}

// Review runs the deterministic material-gap review.
func Review(in Input) Report {
	rep := Report{SchemaVersion: 1, Phase: string(in.Phase)}
	if in.Doc == nil {
		return rep
	}
	order := phaseOrder(in.Doc)
	cur := order[string(in.Phase)]
	add := func(f Finding) {
		if ans, ok := in.Decisions[f.ID]; ok && strings.TrimSpace(ans) != "" {
			return // resolved by a persisted human decision (AC-008, AC-011)
		}
		f.Message = redact.String(f.Message)
		f.Question = redact.String(f.Question)
		rep.Findings = append(rep.Findings, f)
	}

	// Artifacts and design inputs (REQ-009, REQ-010, REQ-014).
	seen := map[string]bool{}
	for _, ph := range in.Doc.Phases {
		texts := append(append([]string{}, ph.Inputs...), ph.DesignWork...)
		for _, t := range texts {
			for _, m := range reArtifact.FindAllStringSubmatch(t, -1) {
				path, ext := m[1], strings.ToLower(m[2])
				key := string(ph.ID) + "|" + path
				if seen[key] || strings.HasPrefix(path, "http") || isOutputOfEarlierPhase(in.Doc, ph.ID, path) {
					continue
				}
				seen[key] = true
				if exists(in.Root, path) || (in.PRDDir != "" && exists(in.PRDDir, path)) {
					continue
				}
				cat := CatArtifact
				if designExt[ext] && containsAny(t, "design", "figma", "mock", "wireframe", "screen") {
					cat = CatDesign
				}
				f := Finding{
					ID:            "artifact:" + path,
					Category:      cat,
					Phase:         string(ph.ID),
					FirstRequired: string(ph.ID),
				}
				if order[string(ph.ID)] <= cur || len(order) == 0 {
					f.Severity = Blocking
					f.Message = "required input " + path + " for phase " + string(ph.ID) + " is not present in the workspace"
					f.Question = "Add " + path + " to the product workspace (or answer how to proceed without it), then resume."
				} else {
					f.Severity = Deferred
					f.Message = "input " + path + " is first required in phase " + string(ph.ID) + "; it does not block earlier phases"
				}
				add(f)
			}
		}
	}

	// Dependency and configuration timing (REQ-011, REQ-012).
	for _, d := range in.Doc.Dependencies {
		first := firstPhaseMentioning(in.Doc, d.Name)
		if first == "" || order[first] <= cur {
			continue // needed now or unscoped: handled by credential/preflight machinery
		}
		add(Finding{
			ID:            "dependency:" + strings.ToLower(d.Name),
			Severity:      Deferred,
			Category:      CatDependency,
			Message:       "dependency " + d.Name + " is first required in phase " + first + "; deferred",
			FirstRequired: first,
		})
	}
	for _, c := range in.Doc.Credentials {
		first := firstPhaseMentioning(in.Doc, c.Name)
		if first == "" || order[first] <= cur {
			continue
		}
		add(Finding{
			ID:            "configuration:" + strings.ToLower(c.Name),
			Severity:      Deferred,
			Category:      CatConfiguration,
			Message:       "configuration " + c.Name + " is first required in phase " + first + "; deferred",
			FirstRequired: first,
		})
	}

	// Technology review (REQ-013): only real conflicts become decisions.
	for i, c := range in.Detection.Conflicts {
		add(Finding{
			ID:       "technology:" + itoa(i+1) + ":" + slug(c),
			Severity: DecisionRequired,
			Category: CatTechnology,
			Message:  c,
			Question: "Which stack should this product use? " + c + ".",
		})
	}

	// Privacy (Security constraint 13): PII introduced without a security section.
	if mentionsPII(in.Doc) && !hasSection(in.Doc, "security") {
		add(Finding{
			ID:       "privacy:pii",
			Severity: DecisionRequired,
			Category: CatPrivacy,
			Message:  "the PRD introduces personal data handling but has no Security section",
			Question: "How must personal data be stored, retained and protected? Add a Security section or answer here.",
		})
	}

	sort.SliceStable(rep.Findings, func(i, j int) bool { return rank(rep.Findings[i].Severity) < rank(rep.Findings[j].Severity) })
	return rep
}

func rank(s string) int {
	switch s {
	case Blocking:
		return 0
	case DecisionRequired:
		return 1
	case Deferred:
		return 2
	}
	return 3
}

func phaseOrder(doc *prd.Document) map[string]int {
	m := map[string]int{}
	for i, p := range doc.Phases {
		m[string(p.ID)] = i
	}
	return m
}

func isOutputOfEarlierPhase(doc *prd.Document, phase prd.PhaseID, path string) bool {
	for _, p := range doc.Phases {
		if p.ID == phase {
			return false
		}
		for _, o := range p.Outputs {
			if strings.Contains(o, path) {
				return true
			}
		}
	}
	return false
}

func firstPhaseMentioning(doc *prd.Document, name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return ""
	}
	for _, p := range doc.Phases {
		parts := []string{p.Objective, p.HumanValidation}
		parts = append(parts, p.Inputs...)
		parts = append(parts, p.Tasks...)
		parts = append(parts, p.DesignWork...)
		if strings.Contains(strings.ToLower(strings.Join(parts, "\n")), n) {
			return string(p.ID)
		}
	}
	return ""
}

var rePII = regexp.MustCompile(`(?i)\b(personal data|personally identifiable|PII|date of birth|home address|passport number|medical record)\b`)

func mentionsPII(doc *prd.Document) bool {
	for _, r := range doc.Requirements {
		if rePII.MatchString(r.Title + " " + r.Text) {
			return true
		}
	}
	return false
}

func hasSection(doc *prd.Document, key string) bool {
	for _, s := range doc.Sections {
		if s.Key == key || strings.EqualFold(s.Title, key) {
			return true
		}
	}
	return false
}

func containsAny(s string, words ...string) bool {
	low := strings.ToLower(s)
	for _, w := range words {
		if strings.Contains(low, w) {
			return true
		}
	}
	return false
}

func exists(root, rel string) bool {
	if root == "" {
		return false
	}
	p := rel
	if !filepath.IsAbs(rel) {
		p = filepath.Join(root, filepath.FromSlash(rel))
	}
	_, err := os.Stat(p)
	return err == nil
}

func slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		} else if b.Len() > 0 && !strings.HasSuffix(b.String(), "-") {
			b.WriteByte('-')
		}
		if b.Len() >= 40 {
			break
		}
	}
	return strings.Trim(b.String(), "-")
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

// Persist writes the report.
func Persist(root string, r Report) error {
	return writeJSON(filepath.Join(root, ReportRel), r)
}

// LoadReport reads a persisted report.
func LoadReport(root string) (Report, error) {
	var r Report
	err := readJSON(filepath.Join(root, ReportRel), &r)
	return r, err
}

// LoadDecisions returns persisted human decisions (finding ID -> answer).
func LoadDecisions(root string) map[string]string {
	m := map[string]string{}
	_ = readJSON(filepath.Join(root, DecisionsRel), &m)
	return m
}

// RecordDecision persists a human answer for a finding (redacted).
func RecordDecision(root, id, answer string) error {
	m := LoadDecisions(root)
	m[id] = redact.String(strings.TrimSpace(answer))
	return writeJSON(filepath.Join(root, DecisionsRel), m)
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
