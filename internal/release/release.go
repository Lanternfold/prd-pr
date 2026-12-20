// Package release implements policy-controlled release (REQ-040..045,
// REQ-052, REQ-071..077). It never invents a versioning scheme, bump,
// release target or installation method: each comes from repository policy or
// observed installation evidence, and anything missing fails closed.
package release

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/lanternfold/prd-pr/internal/redact"
)

// Lifecycle states (REQ-045).
const (
	StateImplemented            = "IMPLEMENTED"
	StateVerified               = "VERIFIED"
	StateMerged                 = "MERGED"
	StatePostMergeVerified      = "POST_MERGE_VERIFIED"
	StateReleaseReady           = "RELEASE_READY"
	StateReleased               = "RELEASED"
	StateReleaseFailed          = "RELEASE_FAILED"
	StateUpdateCommandAvailable = "UPDATE_COMMAND_AVAILABLE"
	StateInstalled              = "INSTALLED"
	StateInstallVerified        = "INSTALL_VERIFIED"
	StateUpdateFailed           = "UPDATE_FAILED"
	StateNotReleased            = "NOT_RELEASED"
)

// PolicyRel is the repository-owned release policy.
//
//	{"version_source":"git-tag","tag_prefix":"v","bump":"minor","publish":"tag-push",
//	 "docs":["README.md","docs/USER_GUIDE.md"]}
const PolicyRel = ".prdpr/release.json"

const ModulePath = "github.com/lanternfold/prd-pr"

// Policy is the repository's configured release policy.
type Policy struct {
	File          string   `json:"-"`
	VersionSource string   `json:"version_source"` // "git-tag" or "VERSION"
	TagPrefix     string   `json:"tag_prefix"`
	Bump          string   `json:"bump"`    // "major", "minor" or "patch"
	Publish       string   `json:"publish"` // "tag-push"
	Docs          []string `json:"docs"`
	Scheme        string   `json:"-"`
	Current       string   `json:"-"`
	Present       bool     `json:"-"`
	Reason        string   `json:"-"`
}

// Plan is the outcome of the release gate.
type Plan struct {
	Allowed        bool
	State          string
	Reason         string
	NextVersion    string
	InstallCommand string
	InstallMethod  string
}

// LoadPolicy reads .prdpr/release.json; tags are supplied for git-tag policies.
func LoadPolicy(root string, tags []string) Policy {
	raw, err := os.ReadFile(filepath.Join(root, PolicyRel))
	if err != nil {
		return DetectPolicy(root)
	}
	var p Policy
	if err := json.Unmarshal(raw, &p); err != nil {
		return Policy{File: PolicyRel, Reason: "release policy is not valid JSON: " + err.Error()}
	}
	p.File = PolicyRel
	p.Scheme = "semver"
	if p.TagPrefix == "" {
		p.TagPrefix = "v"
	}
	switch p.Bump {
	case "major", "minor", "patch":
	default:
		return Policy{File: PolicyRel, Reason: "release policy must set bump to major, minor or patch; refusing to invent one"}
	}
	switch p.VersionSource {
	case "git-tag":
		p.Current = LatestTag(tags, p.TagPrefix)
		if p.Current == "" {
			p.Current = "0.0.0"
		}
	case "VERSION":
		data, err := os.ReadFile(filepath.Join(root, "VERSION"))
		if err != nil {
			return Policy{File: PolicyRel, Reason: "policy names VERSION but the file is missing"}
		}
		p.Current = strings.TrimPrefix(strings.TrimSpace(string(data)), "v")
	default:
		return Policy{File: PolicyRel, Reason: "release policy version_source must be git-tag or VERSION"}
	}
	if p.Publish == "" {
		return Policy{File: PolicyRel, Reason: "release policy must set publish; refusing to invent a release target"}
	}
	p.Present = true
	return p
}

// DetectPolicy is the legacy VERSION-file policy (patch bumps).
func DetectPolicy(root string) Policy {
	data, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil {
		return Policy{Reason: "no repository versioning policy found; refusing to invent one"}
	}
	cur := strings.TrimPrefix(strings.TrimSpace(string(data)), "v")
	if cur == "" {
		return Policy{File: "VERSION", Reason: "VERSION file is empty"}
	}
	return Policy{File: "VERSION", VersionSource: "VERSION", Bump: "patch", Scheme: "semver-patch", Current: cur, Present: true}
}

// CanPublish is the release gate (REQ-075): nothing is released before
// post-merge verification succeeds or without a policy.
func CanPublish(postMergeVerified bool, policy Policy) Plan {
	if !postMergeVerified {
		return Plan{Allowed: false, State: StateReleaseFailed, Reason: "release cannot start before post-merge verification succeeds"}
	}
	if !policy.Present {
		return Plan{Allowed: false, State: StateReleaseFailed, Reason: policy.Reason}
	}
	next, err := Bump(policy.Current, policy.Bump)
	if err != nil {
		return Plan{Allowed: false, State: StateReleaseFailed, Reason: err.Error()}
	}
	return Plan{Allowed: true, State: StateReleaseReady, NextVersion: next}
}

var reSemver = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)$`)

// Bump applies a semantic-version bump (REQ-071).
func Bump(cur, kind string) (string, error) {
	cur = strings.TrimPrefix(strings.TrimSpace(cur), "v")
	m := reSemver.FindStringSubmatch(cur)
	if m == nil {
		return "", fmt.Errorf("version %q is not major.minor.patch; refusing to invent a scheme", cur)
	}
	maj, _ := strconv.Atoi(m[1])
	min, _ := strconv.Atoi(m[2])
	pat, _ := strconv.Atoi(m[3])
	switch kind {
	case "major":
		return fmt.Sprintf("%d.0.0", maj+1), nil
	case "minor":
		return fmt.Sprintf("%d.%d.0", maj, min+1), nil
	case "patch":
		return fmt.Sprintf("%d.%d.%d", maj, min, pat+1), nil
	}
	return "", fmt.Errorf("unknown bump %q; refusing to invent one", kind)
}

// LatestTag returns the highest semver tag with the prefix (without prefix).
func LatestTag(tags []string, prefix string) string {
	type v struct{ a, b, c int }
	var vs []v
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if !strings.HasPrefix(t, prefix) {
			continue
		}
		m := reSemver.FindStringSubmatch(strings.TrimPrefix(t, prefix))
		if m == nil {
			continue
		}
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		c, _ := strconv.Atoi(m[3])
		vs = append(vs, v{a, b, c})
	}
	if len(vs) == 0 {
		return ""
	}
	sort.Slice(vs, func(i, j int) bool {
		if vs[i].a != vs[j].a {
			return vs[i].a > vs[j].a
		}
		if vs[i].b != vs[j].b {
			return vs[i].b > vs[j].b
		}
		return vs[i].c > vs[j].c
	})
	return fmt.Sprintf("%d.%d.%d", vs[0].a, vs[0].b, vs[0].c)
}

// Install methods.
const (
	MethodGo         = "go"
	MethodPathBinary = "path-binary"
)

// InstallCommand returns the exact update command for the method (REQ-043).
func InstallCommand(method, version string) (cmd, detected string) {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	switch method {
	case MethodGo:
		return fmt.Sprintf("go install %s/cmd/prdpr@v%s", ModulePath, version), MethodGo
	case MethodPathBinary:
		return fmt.Sprintf("gh release download v%s --repo lanternfold/prd-pr --pattern 'prdpr_%s_<os>_<arch>' and replace the prdpr binary on PATH", version, version), MethodPathBinary
	default:
		return "", method
	}
}

// Probe gathers installation evidence; fields are injectable for tests.
type Probe struct {
	LookPath  func(string) (string, error)
	BuildInfo func(bin string) (string, error) // output of `go version -m <bin>`
}

// DetectInstallMethod inspects the installed binary (REQ-076). A binary whose
// build info names the module was installed with go install; any other binary
// on PATH is a release binary. No binary and no evidence yields "".
func DetectInstallMethod(lookPath func(string) (string, error)) string {
	return Probe{LookPath: lookPath}.Detect()
}

func (p Probe) Detect() string {
	look := p.LookPath
	if look == nil {
		look = exec.LookPath
	}
	bin, err := look("prdpr")
	if err != nil || bin == "" {
		return ""
	}
	info := p.BuildInfo
	if info == nil {
		info = func(b string) (string, error) {
			out, err := exec.Command("go", "version", "-m", b).Output()
			return string(out), err
		}
	}
	if out, err := info(bin); err == nil {
		for _, line := range strings.Split(out, "\n") {
			f := strings.Fields(line)
			if len(f) >= 2 && (f[0] == "path" || f[0] == "mod") && strings.HasPrefix(f[1], ModulePath) {
				return MethodGo
			}
		}
	}
	slash := filepath.ToSlash(bin)
	if strings.Contains(slash, "/go/bin/") {
		return MethodGo
	}
	return MethodPathBinary
}

// VersionsMatch compares versions exactly, ignoring a leading v.
func VersionsMatch(installed, released string) bool {
	a := strings.TrimPrefix(strings.TrimSpace(installed), "v")
	b := strings.TrimPrefix(strings.TrimSpace(released), "v")
	return a != "" && a == b
}

// ApplyVersion updates the authoritative version source (REQ-072).
func ApplyVersion(root, next string) error {
	next = strings.TrimPrefix(strings.TrimSpace(next), "v")
	if next == "" {
		return fmt.Errorf("empty version")
	}
	return os.WriteFile(filepath.Join(root, "VERSION"), []byte(next+"\n"), 0o644)
}

var reInstallRef = regexp.MustCompile(`(github\.com/lanternfold/prd-pr/cmd/prdpr@)v\d+\.\d+\.\d+`)
var reReportsVersion = regexp.MustCompile("(report `?)\\d+\\.\\d+\\.\\d+(`?)")

// SyncVersionDocs replaces version placeholders and explicit references to the
// previous release with the new version in release documentation (REQ-025,
// REQ-053). previous may be empty. It returns the files changed.
func SyncVersionDocs(root, version, previous string, docs ...string) ([]string, error) {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	previous = strings.TrimPrefix(strings.TrimSpace(previous), "v")
	if version == "" {
		return nil, fmt.Errorf("empty version")
	}
	if len(docs) == 0 {
		docs = DefaultDocs
	}
	pairs := []string{
		"@<version>", "@v" + version,
		"@<released-version>", "@v" + version,
		"`<version>`", "`" + version + "`",
	}
	if previous != "" && previous != version {
		for _, f := range versionForms {
			pairs = append(pairs, fmt.Sprintf(f, previous), fmt.Sprintf(f, version))
		}
	}
	replacer := strings.NewReplacer(pairs...)
	var changed []string
	for _, rel := range docs {
		p := filepath.Join(root, filepath.FromSlash(rel))
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		out := replacer.Replace(string(data))
		out = reInstallRef.ReplaceAllString(out, "${1}v"+version)
		out = reReportsVersion.ReplaceAllString(out, "${1}"+version+"${2}")
		if out != string(data) {
			if err := os.WriteFile(p, []byte(redact.String(out)), 0o644); err != nil {
				return changed, err
			}
			changed = append(changed, rel)
		}
	}
	return changed, nil
}

// DefaultDocs are the release documents when the policy names none.
var DefaultDocs = []string{"README.md", "docs/USER_GUIDE.md"}

// versionForms are the explicit ways a release version appears in docs.
var versionForms = []string{"v%s", "_%s_", "`%s`", "# %s", "Version=%s", "build-release.sh %s"}

// StaleVersionRefs reports placeholders, other install versions, or mentions
// of the previous release left in docs (AC-034, AC-059). previous may be empty.
func StaleVersionRefs(root, version, previous string, docs ...string) []string {
	version = strings.TrimPrefix(version, "v")
	previous = strings.TrimPrefix(previous, "v")
	if len(docs) == 0 {
		docs = DefaultDocs
	}
	var bad []string
	for _, rel := range docs {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		s := string(data)
		if strings.Contains(s, "@<version>") || strings.Contains(s, "@<released-version>") {
			bad = append(bad, rel+": version placeholder")
		}
		for _, m := range reInstallRef.FindAllString(s, -1) {
			if !strings.HasSuffix(m, "@v"+version) {
				bad = append(bad, rel+": "+m)
			}
		}
		if previous != "" && previous != version {
			for _, f := range versionForms {
				if strings.Contains(s, fmt.Sprintf(f, previous)) {
					bad = append(bad, rel+": still mentions "+fmt.Sprintf(f, previous))
					break
				}
			}
		}
	}
	return bad
}
