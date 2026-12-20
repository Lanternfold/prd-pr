// Package features extracts a short, product-level feature inventory from a PRD
// (REQ-029), links each feature to REQ/AC/TEST evidence (REQ-030, REQ-031),
// marks a feature VERIFIED only when all of its linked acceptance criteria have
// passed verification, and renders the completion report (REQ-032, REQ-033).
package features

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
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

	maxFeatures = 12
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
	// VerifiedACs accumulates acceptance criteria proven by successful verification.
	VerifiedACs []string `json:"verified_acceptance_ids,omitempty"`
	// FailedACs records acceptance criteria whose latest verification failed.
	FailedACs []string `json:"failed_acceptance_ids,omitempty"`
}

var (
	reReqRef   = regexp.MustCompile(`REQ-(\d+)`)
	reReqRange = regexp.MustCompile(`REQ-(\d+)\s+(?:through|to|–|-)\s+REQ-(\d+)`)
	reWord     = regexp.MustCompile(`[a-z][a-z0-9]+`)
)

var stop = map[string]bool{"the": true, "and": true, "for": true, "with": true, "must": true, "should": true, "that": true, "this": true, "from": true, "into": true, "when": true, "are": true, "not": true, "all": true, "each": true, "its": true, "can": true, "use": true, "using": true, "via": true, "has": true, "have": true, "will": true, "only": true, "any": true}

// Extract builds the inventory. Features come from Goals (or phases when no
// goals exist); requirements are grouped under them rather than becoming one
// feature each, and nothing is invented beyond the PRD's own text.
func Extract(doc *prd.Document) Inventory {
	inv := Inventory{SchemaVersion: 1}
	if doc == nil {
		return inv
	}
	seen := map[string]bool{}
	add := func(title string) {
		title = clip(title, 120)
		if title == "" || seen[strings.ToLower(title)] || len(inv.Features) >= maxFeatures {
			return
		}
		seen[strings.ToLower(title)] = true
		inv.Features = append(inv.Features, Feature{ID: "F-" + pad(len(inv.Features)+1), Title: title, Status: StatusPlanned})
	}
	fromPhases := false
	for _, g := range doc.Goals {
		add(g)
	}
	if len(inv.Features) == 0 && len(doc.Phases) > 0 {
		fromPhases = true
		for _, p := range doc.Phases {
			add(firstNonEmpty(p.Name, p.Objective, string(p.ID)))
		}
	}
	if len(inv.Features) == 0 && strings.TrimSpace(doc.Metadata.Product) != "" {
		add(doc.Metadata.Product)
	}
	if len(inv.Features) == 0 {
		return inv
	}

	// Requirements -> features.
	owner := map[string][]int{}
	for ri, r := range doc.Requirements {
		id := string(r.ID)
		var idx []int
		if fromPhases {
			for pi, p := range doc.Phases {
				if pi < len(inv.Features) && hasReq(p.Requirements, id) {
					idx = append(idx, pi)
				}
			}
		}
		if len(idx) == 0 {
			idx = []int{bestMatch(inv.Features, r.Title+" "+r.Text, ri, len(doc.Requirements))}
		}
		owner[id] = idx
		for _, i := range idx {
			inv.Features[i].RequirementIDs = appendUnique(inv.Features[i].RequirementIDs, id)
		}
	}
	// Every feature needs at least one requirement as evidence.
	for i := range inv.Features {
		if len(inv.Features[i].RequirementIDs) > 0 || len(doc.Requirements) == 0 {
			continue
		}
		best, score := "", 0
		for _, r := range doc.Requirements {
			if s := overlap(inv.Features[i].Title, r.Title+" "+r.Text); s > score {
				best, score = string(r.ID), s
			}
		}
		if best == "" {
			best = string(doc.Requirements[i%len(doc.Requirements)].ID)
		}
		inv.Features[i].RequirementIDs = []string{best}
		owner[best] = append(owner[best], i)
	}

	// Acceptance criteria follow the requirements they verify.
	for _, a := range doc.Acceptance {
		refs := referencedReqs(a.Title + " " + a.Text)
		if len(refs) == 0 {
			if r := bestReq(doc, a.Title+" "+a.Text); r != "" {
				refs = []string{r}
			} else {
				refs = phaseReqsForAC(doc, string(a.ID))
			}
		}
		for _, rid := range refs {
			for _, i := range owner[rid] {
				inv.Features[i].AcceptanceIDs = appendUnique(inv.Features[i].AcceptanceIDs, string(a.ID))
			}
		}
	}
	// Tests follow the phases that carry the feature's requirements.
	for i := range inv.Features {
		for _, p := range doc.Phases {
			for _, rid := range inv.Features[i].RequirementIDs {
				if hasReq(p.Requirements, rid) {
					for _, t := range p.Tests {
						inv.Features[i].TestIDs = appendUnique(inv.Features[i].TestIDs, string(t))
					}
					break
				}
			}
		}
	}
	return inv
}

func hasReq(ids []prd.RequirementID, id string) bool {
	for _, r := range ids {
		if string(r) == id {
			return true
		}
	}
	return false
}

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range reWord.FindAllString(strings.ToLower(s), -1) {
		if len(w) > 2 && !stop[w] {
			m[strings.TrimSuffix(w, "s")] = true
		}
	}
	return m
}

func overlap(a, b string) int {
	wa, wb := words(a), words(b)
	n := 0
	for w := range wa {
		if wb[w] {
			n++
		}
	}
	return n
}

// bestMatch picks the feature sharing the most words; with no overlap,
// requirements are spread in document order (not one feature per requirement).
func bestMatch(fs []Feature, text string, idx, total int) int {
	best, score := -1, 0
	for i, f := range fs {
		if s := overlap(f.Title, text); s > score {
			best, score = i, s
		}
	}
	if best >= 0 {
		return best
	}
	if total <= 0 {
		return 0
	}
	return idx * len(fs) / total
}

func referencedReqs(text string) []string {
	var out []string
	for _, m := range reReqRange.FindAllStringSubmatch(text, -1) {
		lo, hi := atoi(m[1]), atoi(m[2])
		width := len(m[1])
		for n := lo; n <= hi && n-lo < 500; n++ {
			out = appendUnique(out, "REQ-"+zpad(n, width))
		}
	}
	for _, m := range reReqRef.FindAllStringSubmatch(text, -1) {
		out = appendUnique(out, "REQ-"+m[1])
	}
	return out
}

func bestReq(doc *prd.Document, text string) string {
	best, score := "", 1 // require at least two shared words to avoid noise
	for _, r := range doc.Requirements {
		if s := overlap(r.Title+" "+r.Text, text); s > score {
			best, score = string(r.ID), s
		}
	}
	return best
}

func phaseReqsForAC(doc *prd.Document, ac string) []string {
	var out []string
	for _, p := range doc.Phases {
		for _, a := range p.AcceptanceCriteria {
			if string(a) == ac {
				for _, r := range p.Requirements {
					out = appendUnique(out, string(r))
				}
			}
		}
	}
	return out
}

// Evidence is the outcome of one verification run.
type Evidence struct {
	Verified bool
	// ACs are the acceptance criteria the run covered.
	ACs    []string
	Reason string
}

// ApplyVerification updates feature status from verification evidence. A
// feature becomes VERIFIED only when every linked AC has passed (AC-022).
func ApplyVerification(inv Inventory, ev Evidence) Inventory {
	if ev.Verified {
		inv.VerifiedACs = appendUnique(inv.VerifiedACs, ev.ACs...)
		inv.FailedACs = remove(inv.FailedACs, ev.ACs)
	} else {
		inv.FailedACs = appendUnique(inv.FailedACs, ev.ACs...)
		inv.VerifiedACs = remove(inv.VerifiedACs, ev.ACs)
	}
	passed := set(inv.VerifiedACs)
	failed := set(inv.FailedACs)
	touched := set(ev.ACs)
	for i := range inv.Features {
		f := &inv.Features[i]
		if f.Status == StatusBlocked {
			continue
		}
		if len(f.AcceptanceIDs) == 0 {
			if f.Status == StatusPlanned {
				f.Evidence = "no linked acceptance criteria; cannot be verified"
			}
			continue
		}
		nPass, nFail, hit := 0, 0, false
		for _, a := range f.AcceptanceIDs {
			if passed[a] {
				nPass++
			}
			if failed[a] {
				nFail++
			}
			if touched[a] {
				hit = true
			}
		}
		switch {
		case nFail > 0:
			f.Status = StatusVerificationFailed
			f.Evidence = redact.String(firstNonEmpty(ev.Reason, "linked acceptance criteria failed verification"))
		case nPass == len(f.AcceptanceIDs):
			f.Status = StatusVerified
			f.Evidence = "all linked acceptance criteria passed: " + strings.Join(f.AcceptanceIDs, ", ")
		case nPass > 0 || hit:
			f.Status = StatusImplemented
			f.Evidence = itoa(nPass) + "/" + itoa(len(f.AcceptanceIDs)) + " linked acceptance criteria verified"
		}
	}
	return inv
}

// MarkVerified is kept for callers without per-AC evidence: it applies the
// run's outcome to every linked AC of every feature.
func MarkVerified(inv Inventory, verified bool, evidence string) Inventory {
	var acs []string
	for _, f := range inv.Features {
		acs = appendUnique(acs, f.AcceptanceIDs...)
	}
	return ApplyVerification(inv, Evidence{Verified: verified, ACs: acs, Reason: evidence})
}

// Persist writes features.json and the FEATURES.md completion report.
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
	return os.WriteFile(filepath.Join(root, RelMD), []byte(redact.String(Report(inv))), 0o644)
}

// Load reads a persisted inventory.
func Load(root string) (Inventory, error) {
	var inv Inventory
	raw, err := os.ReadFile(filepath.Join(root, RelJSON))
	if err != nil {
		return inv, err
	}
	err = json.Unmarshal(raw, &inv)
	return inv, err
}

// Merge keeps status and verification history from a previous inventory when
// the PRD is re-extracted, so continuation does not reset progress.
func Merge(fresh, prev Inventory) Inventory {
	fresh.VerifiedACs = prev.VerifiedACs
	fresh.FailedACs = prev.FailedACs
	byTitle := map[string]Feature{}
	for _, f := range prev.Features {
		byTitle[strings.ToLower(f.Title)] = f
	}
	for i := range fresh.Features {
		if old, ok := byTitle[strings.ToLower(fresh.Features[i].Title)]; ok {
			fresh.Features[i].Status = old.Status
			fresh.Features[i].Evidence = old.Evidence
		}
	}
	return ApplyVerification(fresh, Evidence{Verified: true})
}

// Report renders the final feature completion report (REQ-032).
func Report(inv Inventory) string {
	var b strings.Builder
	b.WriteString("# Feature completion report\n\n")
	if len(inv.Features) == 0 {
		b.WriteString("No features were extracted from the PRD.\n")
		return b.String()
	}
	counts := map[string]int{}
	for _, f := range inv.Features {
		counts[f.Status]++
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		parts = append(parts, itoa(counts[k])+" "+k)
	}
	b.WriteString(itoa(len(inv.Features)) + " features: " + strings.Join(parts, ", ") + "\n\n")
	b.WriteString("| ID | Feature | Implemented | Verified | Status | Requirements | Acceptance | Evidence |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|\n")
	for _, f := range inv.Features {
		impl := "no"
		if f.Status == StatusImplemented || f.Status == StatusVerified || f.Status == StatusVerificationFailed {
			impl = "yes"
		}
		ver := "no"
		if f.Status == StatusVerified {
			ver = "yes"
		}
		b.WriteString("| " + f.ID + " | " + cell(f.Title) + " | " + impl + " | " + ver + " | " + f.Status + " | " +
			strings.Join(f.RequirementIDs, ", ") + " | " + strings.Join(f.AcceptanceIDs, ", ") + " | " + cell(f.Evidence) + " |\n")
	}
	return b.String()
}

func cell(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "|", "\\|"), "\n", " ")
}

func set(xs []string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

func remove(xs, drop []string) []string {
	d := set(drop)
	out := xs[:0:0]
	for _, x := range xs {
		if !d[x] {
			out = append(out, x)
		}
	}
	return out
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
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		dst = append(dst, s)
	}
	return dst
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

func zpad(n, width int) string {
	s := itoa(n)
	for len(s) < width {
		s = "0" + s
	}
	return s
}

func pad(n int) string { return zpad(n, 3) }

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
