package target

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/lanternfold/prd-pr/internal/prd"
	"github.com/lanternfold/prd-pr/internal/vcs"
)

const (
	CaseNone             = "none"
	CaseExistingIntended = "existing_intended"
	CaseMismatch         = "mismatch"
	CaseOrchestrator     = "orchestrator"
	CaseAmbiguous        = "ambiguous"

	PathBootstrap   = "bootstrap"
	PathContinue    = "continue"
	PathSelfDev     = "self_development"
	PathRefused     = "refused"

	OrchestratorModule = "github.com/lanternfold/prd-pr"
)

// Input is the evidence available to resolve a target without inventing names.
type Input struct {
	Doc         *prd.Document
	PRDPath     string
	Workspace   string
	StudioDest  string
	ProductRoot string
}

// Decision is one identity-resolution outcome. It does not authorize self-development.
type Decision struct {
	Case      string
	Path      string
	Root      string
	Existing  bool
	Inspected bool
	Reason    string
	Question  string
}

// Resolve classifies the intended product/repository. Conflicting evidence asks a human.
func Resolve(in Input) Decision {
	ws := clean(in.Workspace)
	dest := clean(in.StudioDest)
	root := clean(in.ProductRoot)
	prdRepo := declaredRepo(in.Doc)

	candidates := uniqueExisting(root, dest, ws)
	orch := firstOrchestrator(candidates)
	if orch != "" {
		if prdRepo != "" && !isOrchestratorName(prdRepo) {
			return Decision{
				Case:     CaseMismatch,
				Path:     PathRefused,
				Root:     orch,
				Existing: true,
				Reason:   "PRD identifies a different repository than the prd-pr orchestrator",
				Question: "The workspace is the prd-pr orchestrator, but the PRD names " + prdRepo + ". Which repository is the intended target?",
			}
		}
		return Decision{
			Case:      CaseOrchestrator,
			Path:      PathRefused,
			Root:      orch,
			Existing:  true,
			Inspected: true,
			Reason:    "target is the prd-pr orchestrator repository",
		}
	}

	if prdRepo != "" && dest != "" && dirExists(dest) && productEvidence(dest) && !identityMatch(prdRepo, dest, in.Doc) {
		return Decision{
			Case:     CaseMismatch,
			Path:     PathRefused,
			Root:     dest,
			Existing: true,
			Reason:   "existing repository does not match the PRD-identified target",
			Question: "An existing directory is at " + dest + " but it does not match repository " + prdRepo + ". Confirm the intended product path.",
		}
	}
	if prdRepo != "" && ws != "" && dest != "" && dirExists(ws) && dirExists(dest) && canonical(ws) != canonical(dest) && productEvidence(ws) && productEvidence(dest) {
		if identityMatch(prdRepo, ws, in.Doc) && identityMatch(prdRepo, dest, in.Doc) {
			return Decision{
				Case:     CaseAmbiguous,
				Path:     PathRefused,
				Reason:   "workspace and Studio destination both look like the intended product",
				Question: "Both " + ws + " and " + dest + " could be the target. Which repository should prdpr use?",
			}
		}
		if identityMatch(prdRepo, ws, in.Doc) && !identityMatch(prdRepo, dest, in.Doc) {
			return existing(ws, "PRD repository matches the current workspace")
		}
		if identityMatch(prdRepo, dest, in.Doc) && !identityMatch(prdRepo, ws, in.Doc) {
			return existing(dest, "PRD repository matches the Studio destination")
		}
		return Decision{
			Case:     CaseAmbiguous,
			Path:     PathRefused,
			Reason:   "PRD, workspace, and Studio destination disagree",
			Question: "The PRD, current workspace, and Studio destination point at different products. Which is the intended target?",
		}
	}

	if dest != "" && dirExists(dest) && productEvidence(dest) && (prdRepo == "" || identityMatch(prdRepo, dest, in.Doc)) {
		return existing(dest, "existing Studio destination is the intended product")
	}
	if root != "" && dirExists(root) && productEvidence(root) && (prdRepo == "" || identityMatch(prdRepo, root, in.Doc)) {
		return existing(root, "existing product_root is the intended product")
	}
	if ws != "" && dirExists(ws) && productEvidence(ws) && prdRepo != "" && identityMatch(prdRepo, ws, in.Doc) {
		return existing(ws, "current workspace matches the PRD-identified repository")
	}

	if dest != "" && !dirExists(dest) {
		return Decision{Case: CaseNone, Path: PathBootstrap, Root: dest, Reason: "intended Studio destination does not exist"}
	}
	if dest != "" && dirExists(dest) && !productEvidence(dest) {
		return Decision{Case: CaseNone, Path: PathBootstrap, Root: dest, Reason: "destination exists but is not an initialized product"}
	}
	return Decision{Case: CaseNone, Path: PathBootstrap, Root: dest, Reason: "no existing intended product repository"}
}

func existing(root, reason string) Decision {
	return Decision{
		Case:      CaseExistingIntended,
		Path:      PathContinue,
		Root:      root,
		Existing:  true,
		Inspected: true,
		Reason:    reason,
	}
}

func declaredRepo(doc *prd.Document) string {
	if doc == nil {
		return ""
	}
	return strings.TrimSpace(doc.Metadata.Repository)
}

func identityMatch(prdRepo, root string, doc *prd.Document) bool {
	want := normalizeIdentity(prdRepo)
	if want == "" {
		return false
	}
	got := identitiesAt(root)
	for _, g := range got {
		if g == want || strings.HasSuffix(g, "/"+want) || strings.HasSuffix(want, "/"+g) {
			return true
		}
		if filepath.Base(g) != "" && filepath.Base(g) == filepath.Base(want) && strings.Contains(g, "/") && strings.Contains(want, "/") {
			// owner/name vs github.com/owner/name
			if lastTwo(g) == lastTwo(want) {
				return true
			}
		}
	}
	if doc != nil {
		slug := strings.ToLower(strings.TrimSpace(doc.Metadata.Product))
		if slug != "" && strings.EqualFold(filepath.Base(root), strings.ReplaceAll(slug, " ", "-")) {
			return lastTwo(want) == lastTwo(strings.ToLower(filepath.Base(root))) || strings.Contains(want, strings.ToLower(filepath.Base(root)))
		}
	}
	return false
}

func identitiesAt(root string) []string {
	var out []string
	out = append(out, normalizeIdentity(filepath.Base(root)))
	if mod := modulePath(root); mod != "" {
		out = append(out, normalizeIdentity(mod))
	}
	if name := packageJSONName(root); name != "" {
		out = append(out, normalizeIdentity(name))
	}
	return out
}

func modulePath(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	return ""
}

func packageJSONName(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return ""
	}
	s := string(data)
	i := strings.Index(s, `"name"`)
	if i < 0 {
		return ""
	}
	rest := s[i:]
	q1 := strings.Index(rest, `"`)
	q2 := strings.Index(rest[q1+1:], `"`)
	if q1 < 0 || q2 < 0 {
		return ""
	}
	// crude: find value after "name"
	colon := strings.Index(rest, ":")
	if colon < 0 {
		return ""
	}
	rest = strings.TrimSpace(rest[colon+1:])
	if !strings.HasPrefix(rest, `"`) {
		return ""
	}
	rest = rest[1:]
	end := strings.Index(rest, `"`)
	if end < 0 {
		return ""
	}
	return rest[:end]
}

func productEvidence(root string) bool {
	if fileExists(filepath.Join(root, ".project", "state.json")) {
		return true
	}
	if fileExists(filepath.Join(root, "go.mod")) {
		return true
	}
	if fileExists(filepath.Join(root, "package.json")) {
		return true
	}
	if fileExists(filepath.Join(root, "PRD.md")) && dirExists(filepath.Join(root, ".git")) {
		return true
	}
	return false
}

func IsOrchestrator(root string) bool {
	mod := modulePath(root)
	return mod == OrchestratorModule || strings.Contains(mod, OrchestratorModule)
}

func isOrchestratorName(repo string) bool {
	n := normalizeIdentity(repo)
	return n == OrchestratorModule || n == "lanternfold/prd-pr" || strings.HasSuffix(n, "/prd-pr")
}

func firstOrchestrator(paths []string) string {
	for _, p := range paths {
		if IsOrchestrator(p) {
			return p
		}
	}
	return ""
}

func uniqueExisting(paths ...string) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range paths {
		p = clean(p)
		if p == "" || !dirExists(p) {
			continue
		}
		c := canonical(p)
		if seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, p)
	}
	return out
}

func normalizeIdentity(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.TrimSuffix(s, ".git")
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimPrefix(s, "git@")
	s = strings.ReplaceAll(s, ":", "/")
	owner, name := vcs.ParseRepoRef(s)
	if owner != "" && name != "" {
		return strings.ToLower(owner + "/" + name)
	}
	return strings.Trim(s, "/")
}

func lastTwo(s string) string {
	s = strings.Trim(s, "/")
	parts := strings.Split(s, "/")
	if len(parts) >= 2 {
		return parts[len(parts)-2] + "/" + parts[len(parts)-1]
	}
	return s
}

func clean(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return filepath.Clean(p)
	}
	return abs
}

func canonical(p string) string {
	p = clean(p)
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

func dirExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func fileExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}
