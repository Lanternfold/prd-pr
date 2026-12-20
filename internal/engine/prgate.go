package engine

import (
	"context"
	"fmt"
	"strings"

	"github.com/lanternfold/prd-pr/internal/diagnose"
	"github.com/lanternfold/prd-pr/internal/docsync"
	"github.com/lanternfold/prd-pr/internal/human"
	"github.com/lanternfold/prd-pr/internal/prreview"
	"github.com/lanternfold/prd-pr/internal/redact"
	"github.com/lanternfold/prd-pr/internal/review"
	"github.com/lanternfold/prd-pr/internal/state"
)

func prMetadataBody(st state.State) string {
	return prMetadataBodyFor("", st)
}

// prMetadataBodyFor builds the PR body (REQ-067): originating PRD, run, phase,
// and the requirements/acceptance criteria the phase implements when known.
func prMetadataBodyFor(root string, st state.State) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Created by prdpr.\n\nOriginating PRD: %s\nExecution/run: %s\nPhase: %s\n",
		firstNonEmpty(st.PRDPath, "(product PRD.md)"),
		firstNonEmpty(st.CurrentRunID, "-"),
		firstNonEmpty(st.CurrentPhaseID, "-"),
	)
	if root != "" {
		if ex, err := loadExecution(root); err == nil {
			if pkt, err := loadPacket(root, ex.PacketRef); err == nil {
				if len(pkt.Requirements) > 0 {
					var ids []string
					for _, r := range pkt.Requirements {
						ids = append(ids, r.ID)
					}
					fmt.Fprintf(&b, "Requirements: %s\n", strings.Join(ids, ", "))
				}
				if len(pkt.AcceptanceCriteria) > 0 {
					var ids []string
					for _, a := range pkt.AcceptanceCriteria {
						ids = append(ids, a.ID)
					}
					fmt.Fprintf(&b, "Acceptance criteria: %s\n", strings.Join(ids, ", "))
				}
			}
		}
	}
	b.WriteString("\nAuto-merge is off unless explicitly enabled.\n")
	return redact.String(b.String())
}

func (e *Engine) reviewPRLocked(ctx context.Context, g *state.Guard, st state.State, root string) state.State {
	pkt, _ := loadPacket(root, "")
	if ex, err := loadExecutionFromGuard(g); err == nil && ex.PacketRef != "" {
		if p, perr := loadPacket(root, ex.PacketRef); perr == nil {
			pkt = p
		}
	}
	v := loadVerification(root)
	changed := append(append([]string{}, v.ChangedFiles...), v.UntrackedFiles...)
	docs := docsync.Check(root, changed)
	res := prreview.Review(ctx, prreview.BuildInput(pkt, changed, docs.Missing), e.opts.LLM)
	st.Repository.ReviewIterations++
	st.Repository.AgentReview = res.Decision
	st.Repository.AgentReviewReason = res.Reason
	if res.Decision == prreview.HumanEscalation {
		st.Repository.AgentReview = state.AgentReviewChanges
		h := human.Request{
			Kind:    human.KindProductQuestion,
			Reason:  res.Reason,
			Needed:  res.Reason,
			Urgency: human.UrgencyHigh,
		}
		_, _ = e.requestHumanLocked(g, st, root, h)
		st.CurrentState = state.StateWaitingForHuman
	} else if res.Decision == prreview.ChangesRequired {
		st = e.returnToImplementationLocked(g, st, root, res.Reason)
	}
	_ = g.AppendEvent(state.Event{
		Kind:    state.KindResult,
		Name:    state.EventPRReviewed,
		RunID:   st.CurrentRunID,
		PhaseID: st.CurrentPhaseID,
		Payload: state.Payload(map[string]any{
			"decision": res.Decision, "reason": res.Reason, "iteration": st.Repository.ReviewIterations,
		}),
	})
	return st
}

// returnToImplementationLocked sends CHANGES_REQUIRED back to implementation as
// a bounded repair attempt. After the repair is verified, committed and pushed,
// the PR is updated, checks rerun and the PR is reviewed again (REQ-036).
func (e *Engine) returnToImplementationLocked(g *state.Guard, st state.State, root, reason string) state.State {
	rev := review.Result{
		SchemaVersion: 1,
		Repair:        true,
		Diagnosis: diagnose.Report{
			Actionable:      true,
			Classification:  "pr_review_changes_required",
			Origin:          diagnose.OriginLocalPhase,
			Summary:         "PR review requires changes: " + reason,
			ConsumesAttempt: true,
			Confidence:      0.9,
		},
	}
	if _, err := e.prepareRepairLocked(g, st, root, rev); err != nil {
		st2, _ := g.Load()
		return st2
	}
	st2, err := g.Load()
	if err != nil {
		st.CurrentState = state.StateRepairing
		return st
	}
	st2.Repository = st.Repository
	_ = g.Save(st2)
	return st2
}
