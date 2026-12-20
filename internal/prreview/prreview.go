package prreview

import (
	"context"
	"strings"

	"github.com/lanternfold/prd-pr/internal/llm"
	"github.com/lanternfold/prd-pr/internal/packet"
	"github.com/lanternfold/prd-pr/internal/redact"
)

const (
	Approved        = "APPROVED"
	ChangesRequired = "CHANGES_REQUIRED"
	HumanEscalation = "HUMAN_REVIEW"
)

type Result struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason,omitempty"`
	LLMText  string `json:"llm_text,omitempty"`
}

type Input struct {
	Packet      packet.Packet
	DiffSummary string
	PRDExcerpt  string
	SecretsHint bool
	// DocsMissing lists documentation affected by the change but not updated in it.
	DocsMissing []string
}

// BuildInput assembles the minimum review context (REQ-051): the phase packet's
// objective and acceptance criteria and the changed file list, excluding
// secret-bearing and unrelated private files.
func BuildInput(pkt packet.Packet, changed []string, docsMissing []string) Input {
	var files []string
	for _, f := range changed {
		if sensitivePath(f) {
			continue
		}
		files = append(files, f)
	}
	var prd strings.Builder
	prd.WriteString("Objective: " + pkt.Objective + "\n")
	for _, ac := range pkt.AcceptanceCriteria {
		prd.WriteString(ac.ID + ": " + ac.Text + "\n")
	}
	return Input{
		Packet:      pkt,
		DiffSummary: "Changed files:\n" + strings.Join(files, "\n"),
		PRDExcerpt:  prd.String(),
		DocsMissing: docsMissing,
	}
}

func sensitivePath(p string) bool {
	low := strings.ToLower(p)
	base := low
	if i := strings.LastIndexAny(low, "/\\"); i >= 0 {
		base = low[i+1:]
	}
	switch {
	case base == ".env" || strings.HasPrefix(base, ".env."),
		strings.HasSuffix(base, ".pem"), strings.HasSuffix(base, ".key"), strings.HasSuffix(base, ".p12"),
		strings.Contains(base, "credential"), strings.Contains(base, "secret"),
		strings.HasPrefix(low, ".project/human/"):
		return true
	}
	return false
}

// Review returns APPROVED or CHANGES_REQUIRED. Unresolved product decisions escalate.
func Review(ctx context.Context, in Input, adapter llm.Adapter) Result {
	if ctx == nil {
		ctx = context.Background()
	}
	diff := redact.String(in.DiffSummary)
	prd := redact.String(in.PRDExcerpt)
	if in.SecretsHint || looksSecret(diff) {
		return Result{Decision: ChangesRequired, Reason: "review input contained secret-like material; merge is blocked"}
	}
	if len(in.DocsMissing) > 0 {
		return Result{Decision: ChangesRequired, Reason: "documentation affected by this change was not updated: " + strings.Join(in.DocsMissing, ", ")}
	}
	if strings.Contains(strings.ToLower(diff+" "+prd), "unresolved product decision") {
		return Result{Decision: HumanEscalation, Reason: "review identified a material product decision that cannot be resolved from the PRD or Execution Contract"}
	}
	if adapter != nil {
		res, err := adapter.Complete(ctx, llm.Request{
			Role:   llm.RoleReview,
			Prompt: "Review this PR against the PRD. Reply APPROVED or CHANGES_REQUIRED, or HUMAN_REVIEW if a material product decision cannot be resolved from the PRD or Execution Contract.\nPRD:\n" + clip(prd, 2000) + "\nChange:\n" + clip(diff, 2000),
		})
		if err == nil {
			text := strings.ToUpper(res.Text)
			if strings.Contains(text, HumanEscalation) {
				return Result{Decision: HumanEscalation, Reason: "review identified a material product decision that cannot be resolved from the PRD or Execution Contract", LLMText: redact.String(res.Text)}
			}
			if strings.Contains(text, ChangesRequired) || strings.Contains(text, "CHANGES REQUIRED") {
				return Result{Decision: ChangesRequired, Reason: "agent/LLM review requires changes: " + clip(strings.TrimSpace(redact.String(res.Text)), 500), LLMText: redact.String(res.Text)}
			}
			if strings.Contains(text, Approved) {
				return Result{Decision: Approved, Reason: "agent/LLM review approved", LLMText: redact.String(res.Text)}
			}
		}
	}
	if in.Packet.TaskID == "" {
		return Result{Decision: ChangesRequired, Reason: "PR is missing execution/phase context"}
	}
	return Result{Decision: Approved, Reason: "deterministic review found no blocking issues"}
}

func looksSecret(s string) bool {
	low := strings.ToLower(s)
	return strings.Contains(low, "-----begin") || strings.Contains(low, "ghp_") || strings.Contains(low, "api_key=")
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
