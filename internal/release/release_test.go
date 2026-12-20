package release

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVersionPolicyAndOrdering(t *testing.T) {
	root := t.TempDir()
	p := DetectPolicy(root)
	if p.Present {
		t.Fatal("invented policy")
	}
	plan := CanPublish(true, p)
	if plan.Allowed {
		t.Fatal("release without policy")
	}
	if err := os.WriteFile(filepath.Join(root, "VERSION"), []byte("1.2.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p = DetectPolicy(root)
	if CanPublish(false, p).Allowed {
		t.Fatal("released before post-merge verify")
	}
	ready := CanPublish(true, p)
	if !ready.Allowed || ready.NextVersion != "1.2.4" {
		t.Fatalf("%+v", ready)
	}
	if err := ApplyVersion(root, ready.NextVersion); err != nil {
		t.Fatal(err)
	}
	if !VersionsMatch("1.2.4", "v1.2.4") {
		t.Fatal("match")
	}
	if VersionsMatch("1.2.3", "1.2.4") {
		t.Fatal("mismatch should fail")
	}
	cmd, method := InstallCommand("go", "1.2.4")
	if method != "go" || cmd != "go install github.com/lanternfold/prd-pr/cmd/prdpr@v1.2.4" {
		t.Fatalf("%s %s", method, cmd)
	}
}
