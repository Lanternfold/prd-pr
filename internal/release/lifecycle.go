package release

import (
	"context"
	"fmt"
	"strings"

	"github.com/lanternfold/prd-pr/internal/redact"
)

// Steps of the required self-development release ordering (REQ-052, REQ-074).
const (
	StepCheckMerged        = "check_merged"
	StepPostMergeVerify    = "post_merge_verify"
	StepDetermineVersion   = "determine_version"
	StepUpdateVersion      = "update_version"
	StepUpdateDocs         = "update_release_docs"
	StepVerifyReleaseState = "verify_release_state"
	StepPublish            = "publish_release"
	StepInstall            = "install_local"
	StepVerifyInstall      = "verify_installed_version"
)

// Deps are the side effects of a release. Every method must fail closed.
type Deps interface {
	// Merged reports whether the implementation PR is merged with all gates recorded.
	Merged(ctx context.Context) (bool, string)
	// PostMergeVerify verifies the merged default branch.
	PostMergeVerify(ctx context.Context) (bool, string)
	// Tags lists existing release tags.
	Tags(ctx context.Context) ([]string, error)
	// ApplyRelease writes the version source and release docs and records them
	// as the release-preparation change. Returns the files changed.
	ApplyRelease(ctx context.Context, version string, policy Policy) ([]string, error)
	// ReleaseStateClean re-checks that docs/version agree before publishing.
	ReleaseStateClean(ctx context.Context, version string, policy Policy) error
	// Publish publishes the release per policy (for example, pushes the tag).
	Publish(ctx context.Context, version string, policy Policy) error
	// InstallMethod detects the local installation method.
	InstallMethod(ctx context.Context) string
	// Install runs the update command for the method.
	Install(ctx context.Context, command string) error
	// InstalledVersion runs `prdpr --version` from the installed CLI.
	InstalledVersion(ctx context.Context) (string, error)
}

// Options for a release run.
type Options struct {
	Root string
	// SelfDevelopment must be true: arbitrary target projects never update local prdpr (REQ-044).
	SelfDevelopment bool
	// DryRun stops after determining the version.
	DryRun bool
}

// Outcome records what happened, in order.
type Outcome struct {
	State            string   `json:"state"`
	Version          string   `json:"version,omitempty"`
	Steps            []string `json:"steps"`
	Reason           string   `json:"reason,omitempty"`
	ChangedFiles     []string `json:"changed_files,omitempty"`
	InstallMethod    string   `json:"install_method,omitempty"`
	UpdateCommand    string   `json:"update_command,omitempty"`
	InstalledVersion string   `json:"installed_version,omitempty"`
}

// Run executes the self-release lifecycle in the required order and stops at
// the first failure (Delivery Policy).
func Run(ctx context.Context, d Deps, opt Options) Outcome {
	out := Outcome{State: StateNotReleased}
	fail := func(state, reason string) Outcome {
		out.State = state
		out.Reason = redact.String(reason)
		return out
	}
	step := func(s string) { out.Steps = append(out.Steps, s) }

	if !opt.SelfDevelopment {
		return fail(StateNotReleased, "release and local update are only performed for authorized SELF_DEVELOPMENT of prd-pr; target projects follow their own policy")
	}
	step(StepCheckMerged)
	if ok, why := d.Merged(ctx); !ok {
		return fail(StateReleaseFailed, "implementation is not merged: "+why)
	}
	out.State = StateMerged

	step(StepPostMergeVerify)
	ok, why := d.PostMergeVerify(ctx)
	if !ok {
		return fail(StateReleaseFailed, "post-merge verification failed: "+why)
	}
	out.State = StatePostMergeVerified

	step(StepDetermineVersion)
	tags, err := d.Tags(ctx)
	if err != nil {
		return fail(StateReleaseFailed, "cannot list release tags: "+err.Error())
	}
	policy := LoadPolicy(opt.Root, tags)
	plan := CanPublish(true, policy)
	if !plan.Allowed {
		return fail(StateReleaseFailed, plan.Reason)
	}
	out.Version = plan.NextVersion
	for _, t := range tags {
		if strings.TrimPrefix(strings.TrimSpace(t), policy.TagPrefix) == plan.NextVersion {
			return fail(StateReleaseFailed, "version "+plan.NextVersion+" is already tagged")
		}
	}
	if opt.DryRun {
		out.State = StateReleaseReady
		out.Reason = "dry run: would release " + policy.TagPrefix + plan.NextVersion
		return out
	}

	step(StepUpdateVersion)
	step(StepUpdateDocs)
	changed, err := d.ApplyRelease(ctx, plan.NextVersion, policy)
	if err != nil {
		return fail(StateReleaseFailed, "release preparation failed: "+err.Error())
	}
	out.ChangedFiles = changed

	step(StepVerifyReleaseState)
	if err := d.ReleaseStateClean(ctx, plan.NextVersion, policy); err != nil {
		return fail(StateReleaseFailed, "release state is not consistent: "+err.Error())
	}
	out.State = StateReleaseReady

	step(StepPublish)
	if err := d.Publish(ctx, plan.NextVersion, policy); err != nil {
		return fail(StateReleaseFailed, "publish failed: "+err.Error())
	}
	out.State = StateReleased

	step(StepInstall)
	method := d.InstallMethod(ctx)
	cmd, _ := InstallCommand(method, plan.NextVersion)
	out.InstallMethod = method
	out.UpdateCommand = cmd
	if cmd == "" {
		return fail(StateUpdateFailed, "local installation method could not be detected; refusing to invent one")
	}
	out.State = StateUpdateCommandAvailable
	if err := d.Install(ctx, cmd); err != nil {
		return fail(StateUpdateFailed, "local install failed: "+err.Error())
	}
	out.State = StateInstalled

	step(StepVerifyInstall)
	got, err := d.InstalledVersion(ctx)
	out.InstalledVersion = strings.TrimSpace(got)
	if err != nil {
		return fail(StateUpdateFailed, "cannot run installed prdpr --version: "+err.Error())
	}
	if !VersionsMatch(got, plan.NextVersion) {
		return fail(StateUpdateFailed, fmt.Sprintf("installed prdpr --version is %q, expected %q", strings.TrimSpace(got), plan.NextVersion))
	}
	out.State = StateInstallVerified
	return out
}
