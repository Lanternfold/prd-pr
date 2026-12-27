// Package stack parses the PRD Stack section (REQ-003) and detects the
// project type from PRD and workspace evidence (REQ-004). It never requires
// go.mod (or any other stack-specific artifact) for non-Go projects (REQ-002).
package stack

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/lanternfold/prd-pr/internal/prd"
)

// Project kinds understood by the verifier registry.
const (
	KindGo          = "go"
	KindNode        = "node"
	KindBrowser     = "browser"
	KindUnsupported = "unsupported"
)

// Declared is the structured Stack section of a PRD.
type Declared struct {
	Language       string `json:"language,omitempty"`
	Runtime        string `json:"runtime,omitempty"`
	Framework      string `json:"framework,omitempty"`
	BuildTool      string `json:"build_tool,omitempty"`
	PackageManager string `json:"package_manager,omitempty"`
	Testing        string `json:"testing,omitempty"`
	Deployment     string `json:"deployment,omitempty"`
}

// Empty reports whether nothing was declared.
func (d Declared) Empty() bool { return d == Declared{} }

var fieldAliases = map[string]string{
	"language":          "language",
	"languages":         "language",
	"runtime":           "runtime",
	"toolchain":         "runtime",
	"framework":         "framework",
	"frameworks":        "framework",
	"ui framework":      "framework",
	"build tool":        "build_tool",
	"build":             "build_tool",
	"bundler":           "build_tool",
	"package manager":   "package_manager",
	"testing":           "testing",
	"testing tools":     "testing",
	"test framework":    "testing",
	"tests":             "testing",
	"deployment":        "deployment",
	"deployment target": "deployment",
	"deploy":            "deployment",
	"hosting":           "deployment",
}

// FromPRD reads "Key: value" lines from the PRD's technical stack section.
func FromPRD(doc *prd.Document) Declared {
	var d Declared
	if doc == nil {
		return d
	}
	for _, s := range doc.Sections {
		if s.Key != "technical_stack" {
			continue
		}
		d = merge(d, Parse(s.Body))
	}
	return d
}

// Parse parses a Stack section body.
func Parse(body string) Declared {
	var d Declared
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), "-*"))
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key := strings.ToLower(strings.Trim(strings.TrimSpace(k), "*_`"))
		val := strings.Trim(strings.TrimSpace(v), "`*")
		if val == "" {
			continue
		}
		switch fieldAliases[key] {
		case "language":
			d.Language = val
		case "runtime":
			d.Runtime = val
		case "framework":
			d.Framework = val
		case "build_tool":
			d.BuildTool = val
		case "package_manager":
			d.PackageManager = val
		case "testing":
			d.Testing = val
		case "deployment":
			d.Deployment = val
		}
	}
	return d
}

func merge(a, b Declared) Declared {
	pick := func(x, y string) string {
		if x != "" {
			return x
		}
		return y
	}
	return Declared{
		Language:       pick(a.Language, b.Language),
		Runtime:        pick(a.Runtime, b.Runtime),
		Framework:      pick(a.Framework, b.Framework),
		BuildTool:      pick(a.BuildTool, b.BuildTool),
		PackageManager: pick(a.PackageManager, b.PackageManager),
		Testing:        pick(a.Testing, b.Testing),
		Deployment:     pick(a.Deployment, b.Deployment),
	}
}

// DeclaredKind maps declared stack fields to a project kind ("" if none).
func (d Declared) Kind() string {
	all := strings.ToLower(strings.Join([]string{d.Language, d.Runtime, d.Framework, d.BuildTool, d.PackageManager}, " "))
	switch {
	case containsWord(all, "react") || containsWord(all, "vue") || containsWord(all, "vite") || containsWord(all, "svelte") || containsWord(all, "browser"):
		return KindBrowser
	case containsWord(all, "node") || containsWord(all, "node.js") || containsWord(all, "typescript") || containsWord(all, "javascript") || containsWord(all, "npm") || containsWord(all, "pnpm") || containsWord(all, "yarn"):
		return KindNode
	case containsWord(all, "go") || containsWord(all, "golang"):
		return KindGo
	}
	return ""
}

func containsWord(hay, w string) bool {
	for _, f := range strings.FieldsFunc(hay, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.')
	}) {
		if strings.TrimRight(f, ".0123456789") == w || f == w {
			return true
		}
	}
	return false
}

// Detection is the outcome of combining PRD and workspace evidence.
type Detection struct {
	Kind           string   `json:"kind"`
	PackageManager string   `json:"package_manager,omitempty"`
	TestScript     string   `json:"test_script,omitempty"`
	Evidence       []string `json:"evidence,omitempty"`
	Conflicts      []string `json:"conflicts,omitempty"`
}

type packageJSON struct {
	PackageManager  string            `json:"packageManager"`
	Scripts         map[string]string `json:"scripts"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

// Detect determines the project kind. Workspace evidence wins over the PRD when
// both agree; disagreement is reported as a conflict rather than guessed away.
func Detect(root string, decl Declared) Detection {
	det := Detection{Kind: KindUnsupported}
	ws := workspaceKinds(root, &det)
	dk := decl.Kind()

	switch {
	case len(ws) == 0 && dk != "":
		det.Kind = dk
		det.Evidence = append(det.Evidence, "PRD stack declares "+dk+" (no workspace evidence yet)")
	case len(ws) == 1:
		det.Kind = ws[0]
		if dk != "" && dk != ws[0] && !(dk == KindNode && ws[0] == KindBrowser) {
			det.Conflicts = append(det.Conflicts, "PRD stack declares "+dk+" but workspace evidence indicates "+ws[0])
		}
	case len(ws) > 1:
		if dk != "" && contains(ws, dk) {
			det.Kind = dk
			det.Evidence = append(det.Evidence, "PRD stack selects "+dk+" among workspace kinds "+strings.Join(ws, ", "))
		} else {
			det.Kind = ws[0]
			det.Conflicts = append(det.Conflicts, "workspace contains multiple project kinds ("+strings.Join(ws, ", ")+") and the PRD stack does not select one")
		}
	}

	if det.Kind == KindNode || det.Kind == KindBrowser {
		if det.PackageManager == "" {
			det.PackageManager = managerFromDecl(decl)
		}
		if det.PackageManager == "" {
			det.PackageManager = "npm"
		}
		if dm := managerFromDecl(decl); dm != "" && dm != det.PackageManager {
			det.Conflicts = append(det.Conflicts, "PRD declares package manager "+dm+" but workspace uses "+det.PackageManager)
		}
	}
	if det.Kind == KindGo {
		det.PackageManager = "go"
		det.TestScript = "test"
	}
	return det
}

func workspaceKinds(root string, det *Detection) []string {
	var kinds []string
	if fileExists(filepath.Join(root, "go.mod")) {
		kinds = append(kinds, KindGo)
		det.Evidence = append(det.Evidence, "go.mod")
	}
	data, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err == nil {
		det.Evidence = append(det.Evidence, "package.json")
		var pj packageJSON
		_ = json.Unmarshal(data, &pj)
		k := KindNode
		deps := map[string]bool{}
		for n := range pj.Dependencies {
			deps[n] = true
		}
		for n := range pj.DevDependencies {
			deps[n] = true
		}
		for _, n := range []string{"vite", "react", "react-dom", "vue", "svelte", "@vitejs/plugin-react"} {
			if deps[n] {
				k = KindBrowser
				det.Evidence = append(det.Evidence, "dependency "+n)
				break
			}
		}
		kinds = append(kinds, k)
		if pj.Scripts["test"] != "" {
			det.TestScript = "test"
		}
		switch {
		case pj.PackageManager != "":
			det.PackageManager = strings.SplitN(pj.PackageManager, "@", 2)[0]
			det.Evidence = append(det.Evidence, "packageManager "+pj.PackageManager)
		case fileExists(filepath.Join(root, "pnpm-lock.yaml")):
			det.PackageManager = "pnpm"
		case fileExists(filepath.Join(root, "yarn.lock")):
			det.PackageManager = "yarn"
		case fileExists(filepath.Join(root, "bun.lockb")) || fileExists(filepath.Join(root, "bun.lock")):
			det.PackageManager = "bun"
		case fileExists(filepath.Join(root, "package-lock.json")):
			det.PackageManager = "npm"
		}
	}
	sort.SliceStable(kinds, func(i, j int) bool { return kinds[i] < kinds[j] })
	return kinds
}

func managerFromDecl(d Declared) string {
	all := strings.ToLower(d.PackageManager + " " + d.BuildTool + " " + d.Runtime)
	for _, m := range []string{"pnpm", "yarn", "bun", "npm"} {
		if containsWord(all, m) {
			return m
		}
	}
	return ""
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
