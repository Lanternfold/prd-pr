package target

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lanternfold/prd-pr/internal/prd"
)

func TestResolveNoneWhenDestinationMissing(t *testing.T) {
	d := Resolve(Input{StudioDest: filepath.Join(t.TempDir(), "missing-app")})
	if d.Case != CaseNone || d.Path != PathBootstrap {
		t.Fatalf("%+v", d)
	}
}

func TestResolveExistingIntended(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".project"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".project", "state.json"), []byte(`{"schema_version":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/acme/notes\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc := &prd.Document{Metadata: prd.Metadata{Repository: "acme/notes", Product: "notes"}}
	d := Resolve(Input{Doc: doc, StudioDest: root})
	if d.Case != CaseExistingIntended || !d.Existing || !d.Inspected {
		t.Fatalf("%+v", d)
	}
}

func TestResolveMismatch(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/acme/other\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc := &prd.Document{Metadata: prd.Metadata{Repository: "acme/notes"}}
	d := Resolve(Input{Doc: doc, StudioDest: root})
	if d.Case != CaseMismatch || d.Question == "" {
		t.Fatalf("%+v", d)
	}
}

func TestResolveOrchestrator(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/lanternfold/prd-pr\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d := Resolve(Input{Workspace: root, ProductRoot: root})
	if d.Case != CaseOrchestrator {
		t.Fatalf("%+v", d)
	}
}

func TestResolveOrchestratorMismatchWithOtherPRD(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/lanternfold/prd-pr\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc := &prd.Document{Metadata: prd.Metadata{Repository: "acme/notes"}}
	d := Resolve(Input{Doc: doc, Workspace: root, ProductRoot: root})
	if d.Case != CaseMismatch {
		t.Fatalf("%+v", d)
	}
}

func TestResolveAmbiguousTwoProducts(t *testing.T) {
	ws := t.TempDir()
	dest := t.TempDir()
	for _, p := range []string{ws, dest} {
		if err := os.WriteFile(filepath.Join(p, "go.mod"), []byte("module github.com/acme/notes\n\ngo 1.22\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	doc := &prd.Document{Metadata: prd.Metadata{Repository: "acme/notes"}}
	d := Resolve(Input{Doc: doc, Workspace: ws, StudioDest: dest})
	if d.Case != CaseAmbiguous || d.Question == "" {
		t.Fatalf("%+v", d)
	}
}
