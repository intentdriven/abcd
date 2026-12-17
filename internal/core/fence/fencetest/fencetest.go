// Package fencetest is the fence seam's test double, for the tests of a package
// that starts commands through a fence. It fences nothing.
package fencetest

import (
	"context"
	"slices"

	"github.com/intentdriven/abcd/internal/core/fence"
)

// Double is a fence.Fence that starts each command as it was given and keeps
// what it was asked. It is not for concurrent use.
type Double struct {
	// Evidence and CheckErr are Check's answer.
	Evidence fence.Evidence
	CheckErr error
	// WrapErr, when set, refuses every Wrap.
	WrapErr error
	// Refused is Refusals' answer.
	Refused []fence.Refusal

	// Trials are the policies Check was given, and Wrapped those Wrap was.
	Trials, Wrapped []fence.Policy
	// Cleaned counts the cleanups that ran.
	Cleaned int
}

var _ fence.Fence = (*Double)(nil)

// Check keeps the trial's policy and answers with Evidence and CheckErr.
func (d *Double) Check(_ context.Context, _ fence.Admit, trial fence.Policy) (fence.Evidence, error) {
	d.Trials = append(d.Trials, trial)
	return d.Evidence, d.CheckErr
}

// Wrap keeps the policy and gives the command back as it came.
func (d *Double) Wrap(p fence.Policy, argv, env []string) (fence.Command, error) {
	if d.WrapErr != nil {
		return fence.Command{}, d.WrapErr
	}
	d.Wrapped = append(d.Wrapped, p)
	return fence.Command{Argv: slices.Clone(argv), Env: slices.Clone(env), Cleanup: func() error {
		d.Cleaned++
		return nil
	}}, nil
}

// Refusals answers with Refused.
func (d *Double) Refusals(_, _ []byte) []fence.Refusal { return d.Refused }
