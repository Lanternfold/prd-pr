package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lanternfold/prd-pr/internal/config"
	"github.com/lanternfold/prd-pr/internal/release"
)

type cliFakeDeps struct{ release.Deps }

func (cliFakeDeps) Merged(context.Context) (bool, string)          { return true, "" }
func (cliFakeDeps) PostMergeVerify(context.Context) (bool, string) { return true, "" }
func (cliFakeDeps) Tags(context.Context) ([]string, error)         { return []string{"v0.2.0"}, nil }

func orchestratorDir(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/lanternfold/prd-pr\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(root, ".prdpr"), 0o755)
	_ = os.WriteFile(filepath.Join(root, release.PolicyRel), []byte(`{"version_source":"git-tag","bump":"minor","publish":"tag-push"}`), 0o644)
	return root
}

// TEST-028-style gate for releases: explicit self-development + orchestrator identity required.
func TestReleaseCLIRequiresSelfDevelopmentAndOrchestrator(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Main([]string{"prdpr", "release", orchestratorDir(t)}, &out, &errb, testRuntime()); code != exitError || !strings.Contains(errb.String(), "--self-development") {
		t.Fatalf("code=%d err=%s", code, errb.String())
	}
	errb.Reset()
	if code := Main([]string{"prdpr", "release", "--self-development", t.TempDir()}, &out, &errb, testRuntime()); code != exitError || !strings.Contains(errb.String(), "orchestrator") {
		t.Fatalf("code=%d err=%s", code, errb.String())
	}
}

func TestReleaseCLIDryRun(t *testing.T) {
	old := releaseDeps
	releaseDeps = func(string, config.Config) release.Deps { return cliFakeDeps{} }
	defer func() { releaseDeps = old }()
	var out, errb bytes.Buffer
	code := Main([]string{"prdpr", "release", "--self-development", "--dry-run", orchestratorDir(t)}, &out, &errb, testRuntime())
	if code != exitOK || !strings.Contains(out.String(), "version: 0.3.0") || !strings.Contains(out.String(), "RELEASE_READY") {
		t.Fatalf("code=%d out=%s err=%s", code, out.String(), errb.String())
	}
}
