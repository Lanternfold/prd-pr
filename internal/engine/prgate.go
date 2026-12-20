package engine

import (
	"context"
	"fmt"

	"github.com/lanternfold/prd-pr/internal/human"
	"github.com/lanternfold/prd-pr/internal/prreview"
	"github.com/lanternfold/prd-pr/internal/state"
)

func prMetadataBody(st state.State) string {
	return fmt.Sprintf("Created by prdpr.\n\nOriginating PRD: %s\nExecution/run: %s\nPhase: %s\n\nAuto-merge is off unless explicitly enabled.\n",
		firstNonEmpty(st.PRDPath, "(product PRD.md)"),
		firstNonEmpty(st.CurrentRunID, "-"),
		firstNonEmpty(st.CurrentPhaseID, "-"),
	)
}

func (e *Engine) reviewPRLocked(ctx context.Context, g *state.Guard, st state.State, root string) state.State {
	pkt, _ := loadPacket(root, "")
	if ex, err := loadExecutionFromGuard(g); err == nil && ex.PacketRef != "" {
		if p, perr := loadPacket(root, ex.PacketRef); perr == nil {
			pkt = p
		}
	}
	res := prreview.Review(ctx, prreview.Input{Packet: pkt}, e.opts.LLM)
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
