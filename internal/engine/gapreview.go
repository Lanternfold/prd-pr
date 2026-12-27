package engine

import (
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/lanternfold/prd-pr/internal/gaps"
	"github.com/lanternfold/prd-pr/internal/human"
	"github.com/lanternfold/prd-pr/internal/prd"
	"github.com/lanternfold/prd-pr/internal/stack"
	"github.com/lanternfold/prd-pr/internal/state"
)

// materialGapReview runs the conservative preflight review after PRD parsing and
// before implementation, and persists its result (REQ-006, AC-003).
func (e *Engine) materialGapReview(g *state.Guard, st state.State, root, prdPath string, doc *prd.Document, phaseID prd.PhaseID) (gaps.Report, map[string]string, stack.Detection) {
	decisions := gaps.LoadDecisions(root)
	det := stack.Detect(root, stack.FromPRD(doc))
	rep := gaps.Review(gaps.Input{
		Doc:       doc,
		Root:      root,
		PRDDir:    filepath.Dir(prdPath),
		Phase:     phaseID,
		Detection: det,
		Decisions: decisions,
	})
	_ = gaps.Persist(root, rep)
	counts := map[string]int{}
	for _, f := range rep.Findings {
		counts[f.Severity]++
	}
	_ = g.AppendEvent(state.Event{
		Kind:    state.KindResult,
		Name:    state.EventPreflightReviewed,
		RunID:   st.CurrentRunID,
		PhaseID: string(phaseID),
		Payload: state.Payload(map[string]any{"phase": string(phaseID), "counts": counts, "kind": det.Kind}),
	})
	return rep, decisions, det
}

// pauseForFinding creates a persistent human-wait for one material finding (REQ-010, REQ-015, REQ-016).
func (e *Engine) pauseForFinding(g *state.Guard, st state.State, root string, phaseID prd.PhaseID, f gaps.Finding) (Result, error) {
	kind := human.KindBlocked
	if f.Severity == gaps.DecisionRequired {
		kind = human.KindArchitecture
	}
	st.CurrentPhaseID = string(phaseID)
	h, err := e.requestHumanLocked(g, st, root, human.Request{
		Kind:    kind,
		Reason:  f.ID,
		Phase:   string(phaseID),
		Needed:  f.Question,
		Urgency: human.UrgencyHigh,
	})
	if err != nil {
		return Result{}, err
	}
	ex := Execution{
		SchemaVersion: 1,
		RunID:         st.CurrentRunID,
		ProjectID:     st.ProjectID,
		PhaseID:       string(phaseID),
		ProductRoot:   root,
		RefusalReason: f.Message,
		RecordedAt:    e.opts.Now().UTC().Format(time.RFC3339Nano),
	}
	_ = writeExecution(g, ex)
	return Result{Execution: ex, WaitingForHuman: true, Human: &h}, nil
}

// isPreflightFinding reports whether a human request came from the material-gap review.
func isPreflightFinding(reason string) bool {
	for _, p := range []string{"artifact:", "technology:", "privacy:", "architecture:"} {
		if strings.HasPrefix(reason, p) {
			return true
		}
	}
	return false
}

func decisionLines(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k, v := range m {
		out = append(out, k+": "+v)
	}
	sort.Strings(out)
	return out
}

func deferredLines(r gaps.Report) []string {
	var out []string
	for _, f := range r.Findings {
		if f.Severity == gaps.Deferred {
			out = append(out, f.Message)
		}
	}
	return out
}
