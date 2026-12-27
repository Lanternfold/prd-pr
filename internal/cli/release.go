package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/lanternfold/prd-pr/internal/config"
	"github.com/lanternfold/prd-pr/internal/release"
	"github.com/lanternfold/prd-pr/internal/state"
	"github.com/lanternfold/prd-pr/internal/target"
	"github.com/lanternfold/prd-pr/internal/testeng"
)

const releaseUsage = "usage: prdpr release --self-development [--dry-run] [--json] [directory]"

// releaseDeps is replaced in tests.
var releaseDeps = func(root string, cfg config.Config) release.Deps {
	return &release.GitDeps{
		Root:   root,
		Remote: cfg.Remote(),
		Base:   cfg.Branch(),
		MergedFn: func() (bool, string) {
			store, err := state.Open(root)
			if err != nil {
				return false, err.Error()
			}
			st, err := store.Load()
			if err != nil {
				return false, err.Error()
			}
			if st.Repository.MergeStatus != state.PRMerged {
				return false, "merge status is " + firstNonEmptyStr(st.Repository.MergeStatus, "unknown")
			}
			return true, "PR " + st.Repository.PRNumber + " merged"
		},
		Checks: func(dir string) []release.Check {
			_, checks := testeng.ProjectChecks(dir)
			var out []release.Check
			for _, c := range checks {
				if c.Command.Program != "" {
					out = append(out, release.Check{Program: c.Command.Program, Args: c.Command.Args})
				}
			}
			return out
		},
	}
}

// runRelease performs the self-development release lifecycle (REQ-041..043, REQ-052).
func runRelease(args []string, stdout, stderr io.Writer) int {
	var selfDev, dryRun, jsonOut bool
	var positional []string
	for _, a := range args {
		switch a {
		case "-h", "--help":
			fmt.Fprintln(stdout, releaseUsage)
			fmt.Fprintln(stdout, docsHint("release"))
			return exitOK
		case "--self-development":
			selfDev = true
		case "--dry-run":
			dryRun = true
		case "--json":
			jsonOut = true
		default:
			if strings.HasPrefix(a, "-") {
				fmt.Fprintf(stderr, "unknown flag %q\n%s\n", a, releaseUsage)
				return exitUsage
			}
			positional = append(positional, a)
		}
	}
	root, err := resolveProductRoot(positional)
	if err != nil {
		fmt.Fprintln(stderr, err.Error())
		return exitUsage
	}
	if !selfDev {
		fmt.Fprintln(stderr, "refused: release updates the local prdpr and requires explicit --self-development")
		return exitError
	}
	if !target.IsOrchestrator(root) {
		fmt.Fprintln(stderr, "refused: release is only for the prd-pr orchestrator repository; target products follow their own release policy")
		return exitError
	}
	cfg := config.Defaults()
	deps := releaseDeps(root, cfg)
	if c, ok := deps.(interface{ Cleanup(context.Context) }); ok {
		defer c.Cleanup(context.Background())
	}
	out := release.Run(context.Background(), deps, release.Options{Root: root, SelfDevelopment: true, DryRun: dryRun})
	if jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
	} else {
		fmt.Fprintf(stdout, "release_state: %s\n", out.State)
		fmt.Fprintf(stdout, "version: %s\n", emptyDash(out.Version))
		fmt.Fprintf(stdout, "steps: %s\n", strings.Join(out.Steps, " → "))
		if out.UpdateCommand != "" {
			fmt.Fprintf(stdout, "install_method: %s\n", out.InstallMethod)
			fmt.Fprintf(stdout, "update_command: %s\n", out.UpdateCommand)
		}
		if out.InstalledVersion != "" {
			fmt.Fprintf(stdout, "installed_version: %s\n", out.InstalledVersion)
		}
		if out.Reason != "" {
			fmt.Fprintf(stdout, "reason: %s\n", out.Reason)
		}
	}
	switch out.State {
	case release.StateInstallVerified:
		return exitOK
	case release.StateReleaseReady:
		if dryRun {
			return exitOK
		}
	}
	return exitError
}

func firstNonEmptyStr(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}
