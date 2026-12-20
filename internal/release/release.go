package release

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/lanternfold/prd-pr/internal/redact"
)

const (
	StateImplemented           = "IMPLEMENTED"
	StateVerified              = "VERIFIED"
	StateReleaseReady          = "RELEASE_READY"
	StateReleased              = "RELEASED"
	StateReleaseFailed         = "RELEASE_FAILED"
	StateUpdateCommandAvailable = "UPDATE_COMMAND_AVAILABLE"
	StateUpdateFailed          = "UPDATE_FAILED"
)

type Policy struct {
	File     string
	Scheme   string
	Current  string
	Present  bool
	Reason   string
}

type Plan struct {
	Allowed          bool
	State            string
	Reason           string
	NextVersion      string
	InstallCommand   string
	InstallMethod    string
}

func DetectPolicy(root string) Policy {
	p := filepath.Join(root, "VERSION")
	data, err := os.ReadFile(p)
	if err != nil {
		return Policy{Reason: "no repository versioning policy found; refusing to invent one"}
	}
	cur := strings.TrimSpace(string(data))
	cur = strings.TrimPrefix(cur, "v")
	if cur == "" {
		return Policy{File: "VERSION", Reason: "VERSION file is empty"}
	}
	return Policy{File: "VERSION", Scheme: "semver-patch", Current: cur, Present: true}
}

func CanPublish(postMergeVerified bool, policy Policy) Plan {
	if !postMergeVerified {
		return Plan{Allowed: false, State: StateReleaseFailed, Reason: "release cannot start before post-merge verification succeeds"}
	}
	if !policy.Present {
		return Plan{Allowed: false, State: StateReleaseFailed, Reason: policy.Reason}
	}
	next, err := bumpPatch(policy.Current)
	if err != nil {
		return Plan{Allowed: false, State: StateReleaseFailed, Reason: err.Error()}
	}
	return Plan{Allowed: true, State: StateReleaseReady, NextVersion: next}
}

func InstallCommand(method, version string) (cmd, detected string) {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	switch method {
	case "go":
		return fmt.Sprintf("go install github.com/lanternfold/prd-pr/cmd/prdpr@v%s", version), "go"
	case "path-binary":
		return "install the GitHub Release binary for this OS/arch as prdpr on PATH", "path-binary"
	default:
		return "", method
	}
}

func DetectInstallMethod(lookPath func(string) (string, error)) string {
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	bin, err := lookPath("prdpr")
	if err != nil || bin == "" {
		if _, err := lookPath("go"); err == nil {
			return "go"
		}
		return ""
	}
	if strings.Contains(bin, string(filepath.Separator)+"go"+string(filepath.Separator)+"bin"+string(filepath.Separator)) || strings.Contains(bin, "/go/bin/") {
		return "go"
	}
	return "path-binary"
}

func VersionsMatch(installed, released string) bool {
	a := strings.TrimPrefix(strings.TrimSpace(installed), "v")
	b := strings.TrimPrefix(strings.TrimSpace(released), "v")
	return a != "" && a == b
}

func ApplyVersion(root, next string) error {
	next = strings.TrimPrefix(strings.TrimSpace(next), "v")
	if next == "" {
		return fmt.Errorf("empty version")
	}
	return os.WriteFile(filepath.Join(root, "VERSION"), []byte(next+"\n"), 0o644)
}

func SyncVersionDocs(root, version string) error {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	if version == "" {
		return fmt.Errorf("empty version")
	}
	replacer := strings.NewReplacer(
		"@<version>", "@v"+version,
		"@<released-version>", "@v"+version,
		"`<version>`", "`"+version+"`",
	)
	for _, rel := range []string{"README.md", "docs/USER_GUIDE.md"} {
		p := filepath.Join(root, rel)
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		out := replacer.Replace(string(data))
		if out != string(data) {
			if err := os.WriteFile(p, []byte(redact.String(out)), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

func bumpPatch(cur string) (string, error) {
	cur = strings.TrimPrefix(strings.TrimSpace(cur), "v")
	parts := strings.Split(cur, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("VERSION %q is not major.minor.patch; refusing to invent a scheme", cur)
	}
	n := 0
	for _, c := range parts[2] {
		if c < '0' || c > '9' {
			return "", fmt.Errorf("VERSION patch is not numeric")
		}
		n = n*10 + int(c-'0')
	}
	return parts[0] + "." + parts[1] + "." + itoa(n+1), nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d [12]byte
	i := len(d)
	for n > 0 {
		i--
		d[i] = byte('0' + n%10)
		n /= 10
	}
	return string(d[i:])
}
