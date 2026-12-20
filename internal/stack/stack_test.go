package stack

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lanternfold/prd-pr/internal/prd"
)

func write(t *testing.T, root, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// REQ-003: structured Stack section.
func TestParseStructuredStackSection(t *testing.T) {
	d := Parse("Language: TypeScript\nRuntime: Node 22\n- Framework: React\nBuild tool: Vite\nPackage manager: pnpm\nTesting tools: Vitest\nDeployment target: static hosting\n")
	want := Declared{Language: "TypeScript", Runtime: "Node 22", Framework: "React", BuildTool: "Vite", PackageManager: "pnpm", Testing: "Vitest", Deployment: "static hosting"}
	if d != want {
		t.Fatalf("got %+v", d)
	}
	if d.Kind() != KindBrowser {
		t.Fatalf("kind=%s", d.Kind())
	}
}

func TestFromPRDReadsTechnicalStack(t *testing.T) {
	doc := &prd.Document{Sections: []prd.Section{{Key: "technical_stack", Body: "Language: Go\nToolchain: Go 1.24+\n"}}}
	d := FromPRD(doc)
	if d.Language != "Go" || d.Kind() != KindGo {
		t.Fatalf("got %+v kind=%s", d, d.Kind())
	}
}

// TEST-002 (Go regression) / TEST-003 (React/Vite) / TEST-004 (Node/TS) / TEST-005 (unsupported).
func TestDetectMultiStack(t *testing.T) {
	goRoot := t.TempDir()
	write(t, goRoot, "go.mod", "module example.com/x\n")
	if d := Detect(goRoot, Declared{}); d.Kind != KindGo || len(d.Conflicts) != 0 {
		t.Fatalf("go: %+v", d)
	}

	vite := t.TempDir()
	write(t, vite, "package.json", `{"scripts":{"test":"vitest run"},"devDependencies":{"vite":"^6","@vitejs/plugin-react":"^4"},"dependencies":{"react":"^19"}}`)
	write(t, vite, "pnpm-lock.yaml", "")
	d := Detect(vite, Declared{})
	if d.Kind != KindBrowser || d.PackageManager != "pnpm" || d.TestScript != "test" {
		t.Fatalf("vite: %+v", d)
	}

	node := t.TempDir()
	write(t, node, "package.json", `{"packageManager":"yarn@4.1.0","scripts":{"test":"node --test"},"devDependencies":{"typescript":"^5"}}`)
	if d := Detect(node, Declared{}); d.Kind != KindNode || d.PackageManager != "yarn" {
		t.Fatalf("node: %+v", d)
	}

	empty := t.TempDir()
	write(t, empty, "README.md", "hello")
	if d := Detect(empty, Declared{}); d.Kind != KindUnsupported {
		t.Fatalf("unsupported: %+v", d)
	}
}

func TestDetectUsesPRDWhenWorkspaceEmpty(t *testing.T) {
	d := Detect(t.TempDir(), Declared{Framework: "React", BuildTool: "Vite"})
	if d.Kind != KindBrowser || d.PackageManager != "npm" {
		t.Fatalf("%+v", d)
	}
}

// REQ-004: conflicting evidence creates a review finding.
func TestDetectConflictsAreReported(t *testing.T) {
	root := t.TempDir()
	write(t, root, "go.mod", "module example.com/x\n")
	d := Detect(root, Declared{Language: "TypeScript", Framework: "React"})
	if len(d.Conflicts) == 0 || !strings.Contains(d.Conflicts[0], "browser") {
		t.Fatalf("expected conflict: %+v", d)
	}

	both := t.TempDir()
	write(t, both, "go.mod", "module example.com/x\n")
	write(t, both, "package.json", `{"scripts":{"test":"x"}}`)
	if d := Detect(both, Declared{}); len(d.Conflicts) == 0 {
		t.Fatalf("expected multi-kind conflict: %+v", d)
	}
	if d := Detect(both, Declared{Language: "Go"}); d.Kind != KindGo || len(d.Conflicts) != 0 {
		t.Fatalf("PRD should select go: %+v", d)
	}

	mgr := t.TempDir()
	write(t, mgr, "package.json", `{"scripts":{"test":"x"}}`)
	write(t, mgr, "yarn.lock", "")
	if d := Detect(mgr, Declared{PackageManager: "pnpm"}); len(d.Conflicts) == 0 {
		t.Fatalf("expected package manager conflict: %+v", d)
	}
}

func TestKindDoesNotMatchSubstrings(t *testing.T) {
	if k := (Declared{Language: "Python", Framework: "Django"}).Kind(); k != "" {
		t.Fatalf("django matched %q", k)
	}
}
