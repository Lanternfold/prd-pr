package testeng_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/lanternfold/prd-pr/internal/contractx"
	"github.com/lanternfold/prd-pr/internal/packet"
	"github.com/lanternfold/prd-pr/internal/proc"
	"github.com/lanternfold/prd-pr/internal/stack"
	"github.com/lanternfold/prd-pr/internal/testeng"
)

func recordingRunner(got *[]string) *proc.Runner {
	return &proc.Runner{
		Start: func(cmd *exec.Cmd) error {
			*got = append(*got, filepath.Base(cmd.Path))
			cmd.Process = &os.Process{Pid: 1}
			return nil
		},
		Wait: func(*exec.Cmd) error { return nil },
	}
}

func webPacket(root string) packet.Packet {
	return packet.Packet{SchemaVersion: packet.SchemaVersion, TaskID: "task_web", ProjectID: "p", PhaseID: "P1", Objective: "web", ProductRoot: root, DefinitionOfDone: []string{"tests pass"}}
}

// TEST-003 / AC-013: React/Vite reaches VERIFIED without go.mod using its declared package manager.
func TestReactViteVerifiedWithoutGoMod(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "package.json"), []byte(`{"scripts":{"test":"vitest run"},"devDependencies":{"vite":"^6"},"dependencies":{"react":"^19"}}`), 0o644)
	_ = os.WriteFile(filepath.Join(root, "pnpm-lock.yaml"), nil, 0o644)
	var ran []string
	res := testeng.New(testeng.Options{Runner: recordingRunner(&ran), LookPath: func(f string) (string, error) { return "/usr/local/bin/" + f, nil }}).
		Run(context.Background(), testeng.Request{ProductRoot: root, Packet: webPacket(root), TaskID: "task_web", PhaseID: "P1"})
	if res.Status != testeng.StatusVerified {
		t.Fatalf("status=%s reason=%s", res.Status, res.Reason)
	}
	if len(ran) != 1 || ran[0] != "pnpm" {
		t.Fatalf("expected pnpm test, ran %v", ran)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
		t.Fatal("verifier must not create go.mod")
	}
}

// TEST-004 / AC-014: Node/TS uses its declared packageManager.
func TestNodeUsesDeclaredPackageManager(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "package.json"), []byte(`{"packageManager":"yarn@4.1.0","scripts":{"test":"node --test"},"devDependencies":{"typescript":"^5"}}`), 0o644)
	var ran []string
	res := testeng.New(testeng.Options{Runner: recordingRunner(&ran), LookPath: func(f string) (string, error) { return "/usr/local/bin/" + f, nil }}).
		Run(context.Background(), testeng.Request{ProductRoot: root, Packet: webPacket(root), TaskID: "task_web", PhaseID: "P1"})
	if res.Status != testeng.StatusVerified || len(ran) != 1 || ran[0] != "yarn" {
		t.Fatalf("status=%s ran=%v", res.Status, ran)
	}
}

// TEST-011: verification consumes the persisted Execution Contract's declared stack.
func TestVerificationConsumesExecutionContractStack(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "package.json"), []byte(`{"scripts":{"test":"x"}}`), 0o644)
	plan := testeng.BuildPlan(root, webPacket(root))
	if len(plan.Conflicts) == 0 {
		t.Fatalf("expected ambiguity without a contract: %+v", plan)
	}
	if err := contractx.Persist(root, contractx.Contract{SchemaVersion: 1, StackDecl: stack.Declared{Language: "TypeScript", Runtime: "Node"}}); err != nil {
		t.Fatal(err)
	}
	plan = testeng.BuildPlan(root, webPacket(root))
	if plan.Kind != stack.KindNode || len(plan.Conflicts) != 0 {
		t.Fatalf("contract stack not consumed: kind=%s conflicts=%v", plan.Kind, plan.Conflicts)
	}
}

// REQ-005: a new stack is added through the registry without core changes.
func TestRegistryAcceptsNewStack(t *testing.T) {
	testeng.RegisterVerifier("go", func(stack.Detection) []testeng.Check {
		return []testeng.Check{{ID: "custom", Kind: testeng.KindGoTest, Name: "custom", Required: true, Command: testeng.Command{Program: "go", Args: []string{"test", "./..."}}}}
	})
	defer testeng.RegisterVerifier("go", func(stack.Detection) []testeng.Check {
		return []testeng.Check{{ID: "go.test", Kind: testeng.KindGoTest, Name: "go test ./...", Required: true, Command: testeng.Command{Program: "go", Args: []string{"test", "./..."}}}}
	})
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n"), 0o644)
	plan := testeng.BuildPlan(root, webPacket(root))
	if plan.Checks[0].ID != "custom" {
		t.Fatalf("registry not used: %+v", plan.Checks[0])
	}
}
