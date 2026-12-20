package doccheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func read(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var reInstall = regexp.MustCompile(`go install github\.com/lanternfold/prd-pr/cmd/prdpr@v(\d+\.\d+\.\d+)`)

// TEST-019 / AC-017 / AC-060: versioned go install is the first install method;
// clone/source builds sit under contributor/developer guidance.
func TestInstallPathIsPrimary(t *testing.T) {
	for _, doc := range []string{"README.md", "docs/USER_GUIDE.md"} {
		s := read(t, doc)
		install := reInstall.FindStringIndex(s)
		clone := strings.Index(s, "git clone")
		if install == nil || clone < 0 || install[0] > clone {
			t.Fatalf("%s: versioned go install must come before clone instructions", doc)
		}
		label := ""
		for _, line := range strings.Split(s[:clone], "\n") {
			if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "**") {
				label = strings.ToLower(line)
			}
		}
		if !strings.Contains(label, "contributor") && !strings.Contains(label, "developer") && !strings.Contains(label, "from source") {
			t.Fatalf("%s: clone instructions are under %q, not contributor/developer guidance", doc, label)
		}
	}
}

// TEST-027 / AC-034 / AC-059: explicit versions agree across release docs; no placeholders.
func TestDocumentationVersionConsistency(t *testing.T) {
	version := ""
	for _, doc := range []string{"README.md", "docs/USER_GUIDE.md", "docs/CLI.md", "docs/CURSOR.md", "docs/DEVELOPER_GUIDE.md"} {
		s := read(t, doc)
		if strings.Contains(s, "@<version>") || strings.Contains(s, "@<released-version>") {
			t.Fatalf("%s keeps a version placeholder", doc)
		}
		for _, m := range reInstall.FindAllStringSubmatch(s, -1) {
			if version == "" {
				version = m[1]
			}
			if m[1] != version {
				t.Fatalf("%s references v%s, other docs v%s", doc, m[1], version)
			}
		}
	}
	if version == "" {
		t.Fatal("no versioned install reference found")
	}
}

// TEST-060 / AC-066: docs distinguish the four lifecycle paths.
func TestLifecycleDocumentationDistinguishesFourPaths(t *testing.T) {
	paths := []string{"new-product bootstrap", "existing-product continuation", "protected orchestrator repository", "self-development"}
	for _, doc := range []string{"docs/USER_GUIDE.md", "docs/CLI.md", "docs/CURRENT_ORCHESTRATOR_FLOW.md"} {
		s := strings.ToLower(read(t, doc))
		for _, p := range paths {
			if !strings.Contains(s, p) {
				t.Fatalf("%s does not describe %q", doc, p)
			}
		}
	}
}

// AC-015: every CLI command in the usage text is documented in docs/CLI.md.
func TestEveryCommandDocumented(t *testing.T) {
	cli := read(t, "docs/CLI.md")
	for _, cmd := range []string{"features", "release", "prepare", "resume", "verify", "merge"} {
		if !strings.Contains(cli, "## `prdpr "+cmd) {
			t.Fatalf("docs/CLI.md lacks prdpr %s", cmd)
		}
	}
}
