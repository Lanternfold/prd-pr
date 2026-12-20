package release

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func sh(t *testing.T, dir string, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=T", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=T", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return string(out)
}

func releaseFixture(t *testing.T, testBody string) (root, bare string) {
	t.Helper()
	bare = t.TempDir()
	sh(t, bare, "git", "init", "--bare", "-b", "main", "--template=")
	root = t.TempDir()
	sh(t, root, "git", "init", "-b", "main", "--template=")
	files := map[string]string{
		"go.mod":              "module example.com/rel\n\ngo 1.21\n",
		"add.go":              "package rel\n\nfunc Add(a, b int) int { return a + b }\n",
		"add_test.go":         "package rel\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {" + testBody + "}\n",
		"README.md":           "go install github.com/lanternfold/prd-pr/cmd/prdpr@v0.1.0\n",
		".prdpr/release.json": `{"version_source":"git-tag","tag_prefix":"v","bump":"patch","publish":"tag-push","docs":["README.md"]}`,
	}
	for name, body := range files {
		p := filepath.Join(root, name)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sh(t, root, "git", "add", ".")
	sh(t, root, "git", "-c", "user.name=T", "-c", "user.email=t@example.com", "commit", "-qm", "init")
	sh(t, root, "git", "tag", "v0.1.0")
	sh(t, root, "git", "remote", "add", "origin", bare)
	sh(t, root, "git", "push", "-q", "origin", "main", "--tags")
	return root, bare
}

func testDeps(root string, installed *string) *GitDeps {
	fakeBin := filepath.Join(root, "..", "prdpr-fake")
	return &GitDeps{
		Root: root, Remote: "origin", Base: "main",
		MergedFn: func() (bool, string) { return true, "merged" },
		Checks:   func(string) []Check { return []Check{{Program: "go", Args: []string{"test", "./..."}}} },
		Probe: Probe{
			LookPath:  func(string) (string, error) { return fakeBin, nil },
			BuildInfo: func(string) (string, error) { return "\tpath\tgithub.com/lanternfold/prd-pr/cmd/prdpr\n", nil },
		},
		Run: func(ctx context.Context, dir, name string, args ...string) (string, error) {
			if name == "go" && len(args) > 0 && args[0] == "install" {
				*installed = strings.TrimPrefix(args[1][strings.LastIndex(args[1], "@"):], "@v")
				return "", nil
			}
			if name == fakeBin {
				return *installed + "\n", nil
			}
			cmd := exec.CommandContext(ctx, name, args...)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=T", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=T", "GIT_COMMITTER_EMAIL=t@example.com")
			out, err := cmd.CombinedOutput()
			return string(out), err
		},
	}
}

// TEST-055 / TEST-056 / TEST-058 with real git: verified main → release commit → tag pushed → install verified.
func TestGitDepsReleaseEndToEnd(t *testing.T) {
	root, bare := releaseFixture(t, "if Add(2, 2) != 4 { t.Fatal() }")
	installed := "0.1.0"
	d := testDeps(root, &installed)
	defer d.Cleanup(context.Background())
	out := Run(context.Background(), d, Options{Root: root, SelfDevelopment: true})
	if out.State != StateInstallVerified || out.Version != "0.1.1" {
		t.Fatalf("%+v", out)
	}
	tags := sh(t, bare, "git", "tag", "--list")
	if !strings.Contains(tags, "v0.1.1") {
		t.Fatalf("tag not published: %s", tags)
	}
	readme := sh(t, bare, "git", "show", "v0.1.1:README.md")
	if !strings.Contains(readme, "@v0.1.1") {
		t.Fatalf("release commit lacks updated docs: %s", readme)
	}
	msg := sh(t, bare, "git", "log", "-1", "--format=%s", "main")
	if strings.TrimSpace(msg) != "Release v0.1.1" {
		t.Fatalf("main head %q", msg)
	}
}

// TEST-051: failing tests on the merged default branch block the release.
func TestGitDepsPostMergeFailureBlocksRelease(t *testing.T) {
	root, bare := releaseFixture(t, "t.Fatal(\"broken on main\")")
	installed := "0.1.0"
	d := testDeps(root, &installed)
	defer d.Cleanup(context.Background())
	out := Run(context.Background(), d, Options{Root: root, SelfDevelopment: true})
	if out.State != StateReleaseFailed || !strings.Contains(out.Reason, "post-merge") {
		t.Fatalf("%+v", out)
	}
	if tags := sh(t, bare, "git", "tag", "--list"); strings.Contains(tags, "v0.1.1") {
		t.Fatal("release tag pushed despite failing post-merge verification")
	}
}
