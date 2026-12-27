package docsync

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func repo(t *testing.T, files ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, f := range files {
		p := filepath.Join(root, filepath.FromSlash(f))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// TEST-017 / TEST-053 / AC-015 / AC-058: docs affected by a change must be updated in it.
func TestAffectedDocsMustBeUpdated(t *testing.T) {
	root := repo(t, "docs/CLI.md", "README.md", "docs/USER_GUIDE.md")
	r := Check(root, []string{"internal/cli/features.go", "internal/engine/loop.go"})
	if !reflect.DeepEqual(r.Affected, []string{"docs/CLI.md"}) || !reflect.DeepEqual(r.Missing, []string{"docs/CLI.md"}) {
		t.Fatalf("%+v", r)
	}
	r = Check(root, []string{"internal/cli/features.go", "docs/CLI.md"})
	if len(r.Missing) != 0 {
		t.Fatalf("updated doc still missing: %+v", r)
	}
}

func TestTestsAndInternalsDoNotTriggerDocs(t *testing.T) {
	root := repo(t, "docs/CLI.md")
	if r := Check(root, []string{"internal/cli/features_test.go", "internal/engine/loop.go", ".project/state.json"}); len(r.Affected) != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestMissingDocFilesAreNotRequired(t *testing.T) {
	root := repo(t)
	if r := Check(root, []string{"cmd/prdpr/main.go"}); len(r.Affected) != 0 {
		t.Fatalf("docs that do not exist cannot be required: %+v", r)
	}
}

func TestRepositoryMapAddsRules(t *testing.T) {
	root := repo(t, "docs/API.md")
	_ = os.MkdirAll(filepath.Join(root, ".prdpr"), 0o755)
	_ = os.WriteFile(filepath.Join(root, MapRel), []byte(`{"rules":[{"code":"src/api/*","docs":["docs/API.md"]}]}`), 0o644)
	if r := Check(root, []string{"src/api/routes.ts"}); !reflect.DeepEqual(r.Missing, []string{"docs/API.md"}) {
		t.Fatalf("%+v", r)
	}
}
