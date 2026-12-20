package release

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Runner executes a command in dir and returns combined output.
type Runner func(ctx context.Context, dir, name string, args ...string) (string, error)

// ExecRunner runs real commands.
func ExecRunner(ctx context.Context, dir, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Check is one post-merge verification command.
type Check struct {
	Program string
	Args    []string
}

// GitDeps implements Deps with git, gh and the local toolchain.
type GitDeps struct {
	Root     string // the orchestrator repository checkout
	Remote   string // e.g. origin
	Base     string // default branch, e.g. main
	Run      Runner
	MergedFn func() (bool, string)
	// Checks returns verification commands for a checkout (from the verifier registry).
	Checks func(dir string) []Check
	Probe  Probe

	worktree string
}

func (g *GitDeps) run(ctx context.Context, dir, name string, args ...string) (string, error) {
	r := g.Run
	if r == nil {
		r = ExecRunner
	}
	out, err := r(ctx, dir, name, args...)
	if err != nil {
		return out, fmt.Errorf("%s %s: %v: %s", name, strings.Join(args, " "), err, strings.TrimSpace(out))
	}
	return out, nil
}

func (g *GitDeps) Merged(context.Context) (bool, string) {
	if g.MergedFn == nil {
		return false, "merge state unknown"
	}
	return g.MergedFn()
}

// PostMergeVerify checks out the remote default branch in a clean worktree and
// runs the registered verification there (REQ-039).
func (g *GitDeps) PostMergeVerify(ctx context.Context) (bool, string) {
	if _, err := g.run(ctx, g.Root, "git", "fetch", g.Remote, g.Base, "--tags"); err != nil {
		return false, err.Error()
	}
	dir, err := os.MkdirTemp("", "prdpr-release-")
	if err != nil {
		return false, err.Error()
	}
	_ = os.Remove(dir)
	if _, err := g.run(ctx, g.Root, "git", "worktree", "add", "--detach", dir, g.Remote+"/"+g.Base); err != nil {
		return false, err.Error()
	}
	g.worktree = dir
	checks := []Check{}
	if g.Checks != nil {
		checks = g.Checks(dir)
	}
	if len(checks) == 0 {
		return false, "no verifier is registered for the default branch; refusing to release unverified"
	}
	for _, c := range checks {
		if _, err := g.run(ctx, dir, c.Program, c.Args...); err != nil {
			return false, err.Error()
		}
	}
	return true, "verified " + g.Remote + "/" + g.Base
}

func (g *GitDeps) Tags(ctx context.Context) ([]string, error) {
	out, err := g.run(ctx, g.Root, "git", "tag", "--list")
	if err != nil {
		return nil, err
	}
	return strings.Fields(out), nil
}

// ApplyRelease writes the version source and docs in the verified worktree and
// commits them as the release-preparation change.
func (g *GitDeps) ApplyRelease(ctx context.Context, version string, p Policy) ([]string, error) {
	if g.worktree == "" {
		return nil, errors.New("post-merge worktree is missing")
	}
	var changed []string
	if p.VersionSource == "VERSION" {
		if err := ApplyVersion(g.worktree, version); err != nil {
			return nil, err
		}
		changed = append(changed, "VERSION")
	}
	docs, err := SyncVersionDocs(g.worktree, version, p.Current, p.Docs...)
	if err != nil {
		return nil, err
	}
	changed = append(changed, docs...)
	if len(changed) == 0 {
		return nil, nil
	}
	args := append([]string{"add", "--"}, changed...)
	if _, err := g.run(ctx, g.worktree, "git", args...); err != nil {
		return nil, err
	}
	if _, err := g.run(ctx, g.worktree, "git", "commit", "-m", "Release "+p.TagPrefix+version); err != nil {
		return nil, err
	}
	return changed, nil
}

func (g *GitDeps) ReleaseStateClean(ctx context.Context, version string, p Policy) error {
	if bad := StaleVersionRefs(g.worktree, version, p.Current, p.Docs...); len(bad) > 0 {
		return errors.New(strings.Join(bad, "; "))
	}
	out, err := g.run(ctx, g.worktree, "git", "status", "--porcelain")
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) != "" {
		return errors.New("release worktree has uncommitted changes")
	}
	return nil
}

// Publish pushes the release-preparation commit and the annotated tag; the
// repository's tag workflow publishes the release (policy "tag-push").
func (g *GitDeps) Publish(ctx context.Context, version string, p Policy) error {
	if p.Publish != "tag-push" {
		return fmt.Errorf("publish target %q is not supported; refusing to invent one", p.Publish)
	}
	tag := p.TagPrefix + version
	if _, err := g.run(ctx, g.worktree, "git", "tag", "-a", tag, "-m", "Release "+tag); err != nil {
		return err
	}
	if _, err := g.run(ctx, g.worktree, "git", "push", g.Remote, "HEAD:refs/heads/"+g.Base); err != nil {
		return err
	}
	_, err := g.run(ctx, g.worktree, "git", "push", g.Remote, "refs/tags/"+tag)
	return err
}

func (g *GitDeps) InstallMethod(context.Context) string { return g.Probe.Detect() }

// Install runs the update for the detected method.
func (g *GitDeps) Install(ctx context.Context, command string) error {
	switch {
	case strings.HasPrefix(command, "go install "):
		_, err := g.run(ctx, g.Root, "go", strings.Fields(command)[1:]...)
		return err
	case strings.HasPrefix(command, "gh release download "):
		return g.installReleaseBinary(ctx, command)
	}
	return fmt.Errorf("unsupported update command %q", command)
}

func (g *GitDeps) installReleaseBinary(ctx context.Context, command string) error {
	f := strings.Fields(command)
	if len(f) < 4 {
		return errors.New("malformed release command")
	}
	tag := f[3]
	version := strings.TrimPrefix(tag, "v")
	look := g.Probe.LookPath
	if look == nil {
		look = exec.LookPath
	}
	bin, err := look("prdpr")
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "prdpr-dl-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	asset := fmt.Sprintf("prdpr_%s_%s_%s", version, runtime.GOOS, runtime.GOARCH)
	if _, err := g.run(ctx, dir, "gh", "release", "download", tag, "--repo", "lanternfold/prd-pr", "--pattern", asset, "--dir", dir); err != nil {
		return err
	}
	tmp := bin + ".new"
	data, err := os.ReadFile(filepath.Join(dir, asset))
	if err != nil {
		return err
	}
	if err := os.WriteFile(tmp, data, 0o755); err != nil {
		return err
	}
	return os.Rename(tmp, bin)
}

func (g *GitDeps) InstalledVersion(ctx context.Context) (string, error) {
	look := g.Probe.LookPath
	if look == nil {
		look = exec.LookPath
	}
	bin, err := look("prdpr")
	if err != nil {
		return "", err
	}
	out, err := g.run(ctx, g.Root, bin, "--version")
	return strings.TrimSpace(out), err
}

// Cleanup removes the temporary worktree.
func (g *GitDeps) Cleanup(ctx context.Context) {
	if g.worktree != "" {
		_, _ = g.run(ctx, g.Root, "git", "worktree", "remove", "--force", g.worktree)
		g.worktree = ""
	}
}
