package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/lanternfold/prd-pr/internal/features"
)

const featuresUsage = "usage: prdpr features [--json] [directory]"

// runFeatures prints the persisted feature completion report (REQ-032).
func runFeatures(args []string, stdout, stderr io.Writer) int {
	root, jsonOut, err := parseDirJSON(args, featuresUsage)
	if err != nil {
		fmt.Fprintln(stderr, err.Error())
		return exitUsage
	}
	inv, err := features.Load(root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(stderr, "No feature inventory in %s. Run \"prdpr prepare\" first.\n", root)
			return exitError
		}
		fmt.Fprintln(stderr, err.Error())
		return exitError
	}
	if jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(inv)
		return exitOK
	}
	fmt.Fprint(stdout, features.Report(inv))
	return exitOK
}
