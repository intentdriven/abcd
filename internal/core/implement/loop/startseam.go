package loop

import "context"

// StartAskForTest stands ask in for a drive start's ask of origin for its
// default branch's tip (remoteHeadTip) until restore is called: a seam for
// the front door's tests of a start the person stops, which cannot reach the
// loop's own. Never called outside tests.
func StartAskForTest(ask func() (branch, tip string, err error)) (restore func()) {
	was := remoteHeadTip
	remoteHeadTip = func(context.Context, func(context.Context, string, ...string) (string, error), string, string) (string, string, error) {
		return ask()
	}
	return func() { remoteHeadTip = was }
}
