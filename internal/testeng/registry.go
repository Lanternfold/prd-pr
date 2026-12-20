package testeng

import (
	"sync"

	"github.com/lanternfold/prd-pr/internal/contractx"
	"github.com/lanternfold/prd-pr/internal/stack"
)

// VerifierFunc returns the project-level checks for a detected stack. New
// stacks register a VerifierFunc; the core state machine is unchanged (REQ-005).
type VerifierFunc func(det stack.Detection) []Check

var (
	regMu     sync.RWMutex
	verifiers = map[string]VerifierFunc{}
)

// RegisterVerifier adds or replaces the verifier for a project kind.
func RegisterVerifier(kind string, v VerifierFunc) {
	regMu.Lock()
	defer regMu.Unlock()
	verifiers[kind] = v
}

func lookupVerifier(kind string) (VerifierFunc, bool) {
	regMu.RLock()
	defer regMu.RUnlock()
	v, ok := verifiers[kind]
	return v, ok
}

// RegisteredKinds lists kinds with a verifier, for diagnostics.
func RegisteredKinds() []string {
	regMu.RLock()
	defer regMu.RUnlock()
	out := make([]string, 0, len(verifiers))
	for k := range verifiers {
		out = append(out, k)
	}
	return out
}

func init() {
	RegisterVerifier(stack.KindGo, goVerifier)
	RegisterVerifier(stack.KindNode, packageManagerVerifier)
	RegisterVerifier(stack.KindBrowser, packageManagerVerifier)
}

func goVerifier(stack.Detection) []Check {
	return []Check{{
		ID:       "go.test",
		Kind:     KindGoTest,
		Name:     "go test ./...",
		Required: true,
		Command:  Command{Program: "go", Args: []string{"test", "./..."}},
	}}
}

// packageManagerVerifier runs the project's declared test script with its own
// package manager. It never requires go.mod (REQ-002, REQ-022, REQ-023).
func packageManagerVerifier(det stack.Detection) []Check {
	if det.TestScript == "" {
		return []Check{{
			ID:       "node.test",
			Kind:     KindNpmTest,
			Name:     "declared verification command",
			Required: true,
			Detail:   "no test script declared",
		}}
	}
	mgr := det.PackageManager
	if mgr == "" {
		mgr = "npm"
	}
	return []Check{{
		ID:       "node.test",
		Kind:     KindNpmTest,
		Name:     mgr + " test",
		Required: true,
		Command:  Command{Program: mgr, Args: []string{"test"}},
	}}
}

// declaredFor reads the declared stack from the persisted Execution Contract,
// so verification consumes the contract (REQ-019).
func declaredFor(root string) stack.Declared {
	c, err := contractx.Load(root)
	if err != nil {
		return stack.Declared{}
	}
	return c.StackDecl
}

// ProjectChecks returns the registered project-level checks for root, used by
// post-merge verification of the default branch.
func ProjectChecks(root string) (string, []Check) {
	det := stack.Detect(root, declaredFor(root))
	v, ok := lookupVerifier(det.Kind)
	if !ok {
		return det.Kind, nil
	}
	return det.Kind, v(det)
}
