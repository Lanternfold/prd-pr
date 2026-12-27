package release

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type fakeDeps struct {
	root      string
	calls     []string
	merged    bool
	postOK    bool
	tags      []string
	method    string
	installed string
	published string
}

func (f *fakeDeps) Merged(context.Context) (bool, string) {
	f.calls = append(f.calls, "merged")
	return f.merged, "PR not merged"
}
func (f *fakeDeps) PostMergeVerify(context.Context) (bool, string) {
	f.calls = append(f.calls, "post_merge_verify")
	return f.postOK, "go test failed on main"
}
func (f *fakeDeps) Tags(context.Context) ([]string, error) {
	f.calls = append(f.calls, "tags")
	return f.tags, nil
}
func (f *fakeDeps) ApplyRelease(_ context.Context, v string, p Policy) ([]string, error) {
	f.calls = append(f.calls, "apply:"+v)
	return SyncVersionDocs(f.root, v, p.Current, p.Docs...)
}
func (f *fakeDeps) ReleaseStateClean(_ context.Context, v string, p Policy) error {
	f.calls = append(f.calls, "clean")
	if bad := StaleVersionRefs(f.root, v, p.Current, p.Docs...); len(bad) > 0 {
		return errors.New(strings.Join(bad, "; "))
	}
	return nil
}
func (f *fakeDeps) Publish(_ context.Context, v string, _ Policy) error {
	f.calls = append(f.calls, "publish:"+v)
	f.published = v
	return nil
}
func (f *fakeDeps) InstallMethod(context.Context) string {
	f.calls = append(f.calls, "method")
	return f.method
}
func (f *fakeDeps) Install(_ context.Context, cmd string) error {
	f.calls = append(f.calls, "install:"+cmd)
	return nil
}
func (f *fakeDeps) InstalledVersion(context.Context) (string, error) {
	f.calls = append(f.calls, "version")
	return f.installed, nil
}

func policyRepo(t *testing.T, policy string) string {
	t.Helper()
	root := t.TempDir()
	_ = os.MkdirAll(filepath.Join(root, ".prdpr"), 0o755)
	_ = os.MkdirAll(filepath.Join(root, "docs"), 0o755)
	if policy != "" {
		_ = os.WriteFile(filepath.Join(root, PolicyRel), []byte(policy), 0o644)
	}
	_ = os.WriteFile(filepath.Join(root, "README.md"), []byte("go install github.com/lanternfold/prd-pr/cmd/prdpr@v0.2.0\nRelease binaries report `0.2.0`.\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "docs", "USER_GUIDE.md"), []byte("go install github.com/lanternfold/prd-pr/cmd/prdpr@<version>\n"), 0o644)
	return root
}

const tagPolicy = `{"version_source":"git-tag","tag_prefix":"v","bump":"minor","publish":"tag-push","docs":["README.md","docs/USER_GUIDE.md"]}`

// TEST-022 / TEST-026 / TEST-056 / AC-062: full ordering, then exact version verification.
func TestSelfReleaseFollowsRequiredOrdering(t *testing.T) {
	root := policyRepo(t, tagPolicy)
	d := &fakeDeps{root: root, merged: true, postOK: true, tags: []string{"v0.1.0", "v0.2.0", "v0.1.1"}, method: MethodGo, installed: "0.3.0\n"}
	out := Run(context.Background(), d, Options{Root: root, SelfDevelopment: true})
	if out.State != StateInstallVerified || out.Version != "0.3.0" {
		t.Fatalf("%+v", out)
	}
	want := []string{"merged", "post_merge_verify", "tags", "apply:0.3.0", "clean", "publish:0.3.0", "method", "install:go install github.com/lanternfold/prd-pr/cmd/prdpr@v0.3.0", "version"}
	if !reflect.DeepEqual(d.calls, want) {
		t.Fatalf("order:\n got %v\nwant %v", d.calls, want)
	}
	wantSteps := []string{StepCheckMerged, StepPostMergeVerify, StepDetermineVersion, StepUpdateVersion, StepUpdateDocs, StepVerifyReleaseState, StepPublish, StepInstall, StepVerifyInstall}
	if !reflect.DeepEqual(out.Steps, wantSteps) {
		t.Fatalf("steps %v", out.Steps)
	}
	if out.UpdateCommand != "go install github.com/lanternfold/prd-pr/cmd/prdpr@v0.3.0" {
		t.Fatalf("TEST-057: update command %q", out.UpdateCommand)
	}
}

// TEST-051 / TEST-055 / AC-061: no release before merge or verified post-merge state.
func TestReleaseBlockedBeforeVerifiedMerge(t *testing.T) {
	root := policyRepo(t, tagPolicy)
	d := &fakeDeps{root: root, merged: false, postOK: true}
	if out := Run(context.Background(), d, Options{Root: root, SelfDevelopment: true}); out.State != StateReleaseFailed || d.published != "" {
		t.Fatalf("released before merge: %+v", out)
	}
	d = &fakeDeps{root: root, merged: true, postOK: false}
	out := Run(context.Background(), d, Options{Root: root, SelfDevelopment: true})
	if out.State != StateReleaseFailed || d.published != "" || !strings.Contains(out.Reason, "post-merge") {
		t.Fatalf("released after failed post-merge verify: %+v", out)
	}
	for _, c := range d.calls {
		if strings.HasPrefix(c, "apply") || strings.HasPrefix(c, "publish") {
			t.Fatalf("release step ran: %v", d.calls)
		}
	}
}

// TEST-023 / TEST-059 / AC-065: installed version mismatch fails the workflow.
func TestInstalledVersionMismatchFails(t *testing.T) {
	root := policyRepo(t, tagPolicy)
	d := &fakeDeps{root: root, merged: true, postOK: true, tags: []string{"v0.2.0"}, method: MethodGo, installed: "0.2.0"}
	out := Run(context.Background(), d, Options{Root: root, SelfDevelopment: true})
	if out.State != StateUpdateFailed || !strings.Contains(out.Reason, `expected "0.3.0"`) {
		t.Fatalf("%+v", out)
	}
}

// AC-028 / REQ-044: arbitrary target projects never update local prdpr.
func TestTargetProjectsDoNotUpdateLocalPrdpr(t *testing.T) {
	root := policyRepo(t, tagPolicy)
	d := &fakeDeps{root: root, merged: true, postOK: true, method: MethodGo}
	if out := Run(context.Background(), d, Options{Root: root}); out.State != StateNotReleased || len(d.calls) != 0 {
		t.Fatalf("%+v calls=%v", out, d.calls)
	}
}

// TEST-052 / AC-056: version bump follows policy; nothing invented.
func TestVersionBumpFollowsPolicy(t *testing.T) {
	for bump, want := range map[string]string{"major": "1.0.0", "minor": "0.3.0", "patch": "0.2.1"} {
		root := policyRepo(t, strings.Replace(tagPolicy, `"minor"`, `"`+bump+`"`, 1))
		p := LoadPolicy(root, []string{"v0.2.0", "v0.1.9"})
		if plan := CanPublish(true, p); !plan.Allowed || plan.NextVersion != want {
			t.Fatalf("%s: %+v %+v", bump, plan, p)
		}
	}
	if p := LoadPolicy(policyRepo(t, `{"version_source":"git-tag","publish":"tag-push"}`), nil); p.Present {
		t.Fatal("missing bump must not be invented")
	}
	if p := LoadPolicy(policyRepo(t, `{"version_source":"git-tag","bump":"minor"}`), nil); p.Present {
		t.Fatal("missing publish target must not be invented")
	}
	if p := LoadPolicy(policyRepo(t, ""), nil); p.Present {
		t.Fatal("no policy must not be invented")
	}
	d := &fakeDeps{root: policyRepo(t, ""), merged: true, postOK: true}
	if out := Run(context.Background(), d, Options{Root: d.root, SelfDevelopment: true}); out.State != StateReleaseFailed {
		t.Fatalf("released without policy: %+v", out)
	}
}

// Legacy VERSION policy still works and ApplyVersion updates the authoritative source (TEST-057 / AC-057).
func TestLegacyVersionFilePolicy(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "VERSION"), []byte("1.2.3\n"), 0o644)
	ready := CanPublish(true, DetectPolicy(root))
	if !ready.Allowed || ready.NextVersion != "1.2.4" {
		t.Fatalf("%+v", ready)
	}
	if CanPublish(false, DetectPolicy(root)).Allowed {
		t.Fatal("released before post-merge verify")
	}
	if err := ApplyVersion(root, ready.NextVersion); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "VERSION")); strings.TrimSpace(string(b)) != "1.2.4" {
		t.Fatalf("VERSION=%q", b)
	}
}

// TEST-018 / TEST-027 / TEST-054 / AC-034 / AC-059: docs carry the real version, no placeholders.
func TestReleaseDocsCarryActualVersion(t *testing.T) {
	root := policyRepo(t, tagPolicy)
	if bad := StaleVersionRefs(root, "0.3.0", "0.2.0"); len(bad) == 0 {
		t.Fatal("expected stale refs before sync")
	}
	changed, err := SyncVersionDocs(root, "0.3.0", "0.2.0")
	if err != nil || len(changed) != 2 {
		t.Fatalf("%v %v", changed, err)
	}
	if bad := StaleVersionRefs(root, "0.3.0", "0.2.0"); len(bad) != 0 {
		t.Fatalf("stale refs remain: %v", bad)
	}
	readme, _ := os.ReadFile(filepath.Join(root, "README.md"))
	if !strings.Contains(string(readme), "@v0.3.0") || !strings.Contains(string(readme), "report `0.3.0`") {
		t.Fatalf("README:\n%s", readme)
	}
}

// TEST-057 / AC-063: install method comes from the installed binary, not a guess.
func TestDetectInstallMethodFromEvidence(t *testing.T) {
	look := func(string) (string, error) { return "/usr/local/bin/prdpr", nil }
	goBuild := func(string) (string, error) {
		return "/usr/local/bin/prdpr: go1.26.4\n\tpath\tgithub.com/lanternfold/prd-pr/cmd/prdpr\n\tmod\tgithub.com/lanternfold/prd-pr\tv0.2.0\n", nil
	}
	if m := (Probe{LookPath: look, BuildInfo: goBuild}).Detect(); m != MethodGo {
		t.Fatalf("go install not detected: %s", m)
	}
	ldBuild := func(string) (string, error) { return "", errors.New("not a go binary with module info") }
	if m := (Probe{LookPath: look, BuildInfo: ldBuild}).Detect(); m != MethodPathBinary {
		t.Fatalf("release binary not detected: %s", m)
	}
	none := func(string) (string, error) { return "", errors.New("not found") }
	if m := (Probe{LookPath: none}).Detect(); m != "" {
		t.Fatalf("invented a method: %s", m)
	}
	cmd, _ := InstallCommand(MethodPathBinary, "0.3.0")
	if !strings.Contains(cmd, "v0.3.0") {
		t.Fatalf("%s", cmd)
	}
	if cmd, _ := InstallCommand("", "0.3.0"); cmd != "" {
		t.Fatal("unknown method must not produce a command")
	}
	d := &fakeDeps{root: policyRepo(t, tagPolicy), merged: true, postOK: true, tags: []string{"v0.2.0"}, method: ""}
	if out := Run(context.Background(), d, Options{Root: d.root, SelfDevelopment: true}); out.State != StateUpdateFailed {
		t.Fatalf("unknown install method must fail: %+v", out)
	}
}

func TestDryRunStopsBeforeChanges(t *testing.T) {
	root := policyRepo(t, tagPolicy)
	d := &fakeDeps{root: root, merged: true, postOK: true, tags: []string{"v0.2.0"}}
	out := Run(context.Background(), d, Options{Root: root, SelfDevelopment: true, DryRun: true})
	if out.State != StateReleaseReady || out.Version != "0.3.0" || len(d.calls) != 3 {
		t.Fatalf("%+v %v", out, d.calls)
	}
}
