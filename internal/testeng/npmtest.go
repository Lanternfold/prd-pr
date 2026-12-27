package testeng

import (
	"context"
	"time"

	"github.com/lanternfold/prd-pr/internal/fsguard"
	"github.com/lanternfold/prd-pr/internal/proc"
)

func (e *Engine) runNpmTest(ctx context.Context, jail *fsguard.Jail, ch Check) Check {
	c := ch
	c.Kind = KindNpmTest
	if c.Command.Program == "" {
		c.Outcome = OutcomeFail
		c.Detail = "no declared package manager command"
		return c
	}
	bin, err := e.opts.lookPath()(c.Command.Program)
	if err != nil || bin == "" {
		c.Outcome = OutcomeError
		c.Detail = c.Command.Program + " binary not found on PATH"
		c.ExitCode = -1
		return c
	}
	start := e.opts.now()
	timeout := e.opts.timeout()
	runCtx := ctx
	var cancel context.CancelFunc
	if timeout > 0 {
		runCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	res := e.opts.runner().Run(runCtx, proc.Spec{
		Name: bin,
		Args: c.Command.Args,
		Dir:  jail.Root(),
	})
	c.DurationMS = e.opts.now().Sub(start).Milliseconds()
	if c.DurationMS == 0 {
		c.DurationMS = time.Since(start).Milliseconds()
	}
	c.Stdout = boundLog(res.Stdout)
	c.Stderr = boundLog(res.Stderr)
	c.ExitCode = res.ExitCode
	if res.TimedOut {
		c.Outcome = OutcomeTimeout
		c.Detail = "test timed out"
		c.ExitCode = -1
		return c
	}
	if res.Err != nil && res.ExitCode == -1 {
		c.Outcome = OutcomeError
		c.Detail = res.Err.Error()
		return c
	}
	if res.ExitCode == 0 {
		c.Outcome = OutcomePass
		c.Detail = "package manager test passed"
		return c
	}
	c.Outcome = OutcomeFail
	c.Detail = "package manager test failed"
	return c
}
