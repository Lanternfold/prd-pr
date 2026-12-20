package prreview

import (
	"context"
	"strings"

	"github.com/lanternfold/prd-pr/internal/llm"
	"github.com/lanternfold/prd-pr/internal/packet"
	"github.com/lanternfold/prd-pr/internal/redact"
)

const (
	Approved         = "APPROVED"
	ChangesRequired  = "CHANGES_REQUIRED"
	HumanEscalation  = "HUMAN_REVIEW"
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
	if strings.Contains(strings.ToLower(diff+" "+prd), "unresolved product decision") {
		return Result{Decision: HumanEscalation, Reason: "review identified a material product decision that cannot be resolved from the PRD or Execution Contract"}
	}
	if adapter != nil {
		res, err := adapter.Complete(ctx, llm.Request{
			Role:   llm.RoleReview,
			Prompt: "Review this PR against the PRD. Reply APPROVED or CHANGES_REQUIRED. Diff: " + clip(diff, 2000),
		})
		if err == nil {
			text := strings.ToUpper(res.Text)
			if strings.Contains(text, ChangesRequired) || strings.Contains(text, "CHANGES REQUIRED") {
				return Result{Decision: ChangesRequired, Reason: "agent/LLM review requires changes", LLMText: redact.String(res.Text)}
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
