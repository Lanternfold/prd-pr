// Package docsync determines which documentation an implementation change
// affects (REQ-024, REQ-073) so the PR review can require those documents to be
// updated in the same PR.
package docsync

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// MapRel is an optional repository-owned mapping from code globs to docs:
//
//	{"rules":[{"code":"internal/cli/*","docs":["docs/CLI.md"]}]}
const MapRel = ".prdpr/docs.json"

type Rule struct {
	Code string   `json:"code"`
	Docs []string `json:"docs"`
}

type Map struct {
	Rules []Rule `json:"rules"`
}

// builtin rules apply only when the named document exists in the repository.
var builtin = []Rule{
	{Code: "cmd/*", Docs: []string{"docs/CLI.md", "README.md"}},
	{Code: "internal/cli/*", Docs: []string{"docs/CLI.md"}},
	{Code: "internal/config/*", Docs: []string{"docs/USER_GUIDE.md"}},
	{Code: "bin/*", Docs: []string{"README.md"}},
	{Code: "src/cli/*", Docs: []string{"README.md"}},
}

// Result describes affected and missing documentation for a change.
type Result struct {
	Affected []string `json:"affected,omitempty"`
	Missing  []string `json:"missing,omitempty"`
}

// Check returns the docs affected by changed files and which of them were not
// updated in the same change. Test files and docs themselves never trigger.
func Check(root string, changed []string) Result {
	rules := append(loadMap(root).Rules, builtin...)
	changedSet := map[string]bool{}
	for _, c := range changed {
		changedSet[filepath.ToSlash(c)] = true
	}
	affected := map[string]bool{}
	for _, c := range changed {
		c = filepath.ToSlash(c)
		if isDoc(c) || isTest(c) || strings.HasPrefix(c, ".project/") {
			continue
		}
		for _, r := range rules {
			if !match(r.Code, c) {
				continue
			}
			for _, d := range r.Docs {
				if exists(root, d) {
					affected[d] = true
				}
			}
		}
	}
	var res Result
	for d := range affected {
		res.Affected = append(res.Affected, d)
		if !changedSet[d] {
			res.Missing = append(res.Missing, d)
		}
	}
	sort.Strings(res.Affected)
	sort.Strings(res.Missing)
	return res
}

func match(pattern, file string) bool {
	if strings.HasSuffix(pattern, "/*") {
		return strings.HasPrefix(file, strings.TrimSuffix(pattern, "*"))
	}
	ok, _ := path.Match(pattern, file)
	return ok
}

func isDoc(p string) bool {
	low := strings.ToLower(p)
	return strings.HasSuffix(low, ".md") || strings.HasPrefix(low, "docs/")
}

func isTest(p string) bool {
	base := path.Base(p)
	return strings.HasSuffix(base, "_test.go") || strings.Contains(base, ".test.") || strings.Contains(base, ".spec.") || strings.HasPrefix(p, "testdata/") || strings.Contains(p, "/testdata/")
}

func loadMap(root string) Map {
	var m Map
	raw, err := os.ReadFile(filepath.Join(root, MapRel))
	if err == nil {
		_ = json.Unmarshal(raw, &m)
	}
	return m
}

func exists(root, rel string) bool {
	_, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
	return err == nil
}
