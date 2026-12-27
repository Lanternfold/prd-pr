package engine

import (
	"context"
	"os"
	"path/filepath"

	"github.com/lanternfold/prd-pr/internal/apprun"
	"github.com/lanternfold/prd-pr/internal/bootstrap"
	"github.com/lanternfold/prd-pr/internal/human"
	"github.com/lanternfold/prd-pr/internal/prd"
	"github.com/lanternfold/prd-pr/internal/state"
	"github.com/lanternfold/prd-pr/internal/target"
)

func (e *Engine) resolveTarget(doc *prd.Document, prdPath, studioDest string) target.Decision {
	ws := e.opts.Cwd
	if ws == "" {
		ws, _ = os.Getwd()
	}
	return target.Resolve(target.Input{
		Doc:         doc,
		PRDPath:     prdPath,
		Workspace:   ws,
		StudioDest:  studioDest,
		ProductRoot: studioDest,
	})
}

func targetHuman(dec target.Decision) Result {
	h := human.Request{
		Kind:    human.KindTargetIdentity,
		Reason:  dec.Reason,
		Needed:  dec.Question,
		Urgency: human.UrgencyHigh,
	}
	return Result{WaitingForHuman: true, Human: &h, Execution: Execution{RefusalReason: dec.Question}}
}

func (e *Engine) openExistingProduct(ctx context.Context, abs string, doc *prd.Document, sel bootstrap.Selection, dest string, dec target.Decision) (Result, error) {
	if err := bootstrap.WritePRD(abs, dest); err != nil {
		return Result{Execution: Execution{RefusalReason: err.Error()}}, nil
	}
	if wrote, _, err := bootstrap.EnsureCursorRules(dest, sel); err != nil {
		return Result{Execution: Execution{RefusalReason: "cursor rules: " + err.Error()}}, nil
	} else {
		_ = wrote
	}
	_ = apprun.Save(dest, apprun.ForType(sel.Type))
	res, err := e.Prepare(ctx, Request{ProductRoot: dest, PRDPath: filepath.Join(dest, "PRD.md"), PRDOnly: true})
	if err != nil {
		return res, err
	}
	res.ProjectType = sel.Type
	res.ProjectLocation = dest
	if res.Execution.ProductRoot == "" {
		res.Execution.ProductRoot = dest
	}
	e.persistBootstrapMeta(dest, abs, sel, dest)
	e.persistLifecycle(dest, dec, state.LifecycleContinue)
	if res.WaitingForHuman {
		return res, nil
	}
	if res.Execution.RefusalReason == "" {
		_ = e.ensureRulesetForRoot(ctx, dest, doc)
	}
	return res, nil
}

func (e *Engine) persistLifecycle(root string, dec target.Decision, path string) {
	store, err := state.Open(root)
	if err != nil {
		return
	}
	g, err := store.Lock()
	if err != nil {
		return
	}
	defer func() { _ = g.Unlock() }()
	st, err := g.Load()
	if err != nil {
		return
	}
	st.LifecyclePath = path
	st.TargetCase = dec.Case
	st.InspectedExisting = dec.Inspected
	_ = g.AppendEvent(state.Event{
		Kind: state.KindResult,
		Name: state.EventTargetResolved,
		Payload: state.Payload(map[string]any{
			"case": dec.Case, "path": path, "root": dec.Root, "reason": dec.Reason, "existing": dec.Existing,
		}),
	})
	if dec.Inspected {
		_ = g.AppendEvent(state.Event{
			Kind:    state.KindResult,
			Name:    state.EventExistingInspected,
			Payload: state.Payload(map[string]string{"root": dec.Root, "reason": dec.Reason}),
		})
	}
	_ = g.Save(st)
}

func orchestratorOrdinaryRefuse(dest string) Result {
	return refused(dest, "refusing to use the PRD→PR orchestrator repository as a product workspace")
}
