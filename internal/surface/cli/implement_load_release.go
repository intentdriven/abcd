package cli

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/machineload"
)

// releaseRunFlag is the waiter's flag that carries the holder's mark
// (machineload.ReleaseRunFlag).
var releaseRunFlag = strings.TrimPrefix(machineload.ReleaseRunFlag, "--")

// loadReleases reads the releases being cut as the checkout at root last
// fetched them (claim.ReleasesAtGate), for the waiter.
var loadReleases = func(root string, at time.Time) ([]implement.ReleaseCut, error) {
	held, err := claim.ReleasesAtGate(root, at, claim.Options{})
	if err != nil {
		return nil, err
	}
	var out []implement.ReleaseCut
	for _, h := range held {
		out = append(out, implement.ReleaseCut{Release: h.Release, Holder: h.Holder, Until: h.Until, Own: h.Own})
	}
	return out, nil
}

// markReleaseRun marks this waiter as the run of a release its account is
// cutting, so the gates of other accounts hold their full runs while it is
// there. The mark is in the arguments every gate reads, so the process
// replaces itself with them, keeping its pid and start time and so its place
// in the queue, before it waits. It returns when there is nothing to mark, and
// says so and goes on unmarked when the process cannot be replaced.
func markReleaseRun(w io.Writer, root string) {
	// A read that fails is said by the wait itself (WaitResult.ReleaseNote).
	cuts, err := loadReleases(root, loadNow())
	if err != nil {
		return
	}
	i := slices.IndexFunc(cuts, func(c implement.ReleaseCut) bool { return c.Own })
	if i < 0 {
		return
	}
	err = loadReexec(withReleaseMark(os.Args, cuts[i].Release))
	fmt.Fprintf(w, "abcd implement load: could not mark this waiter as release %s's run (%v), so other accounts' full runs do not wait for it; the wait goes on\n",
		cuts[i].Release, err)
}

// withReleaseMark is argv with the mark for release among the waiter's own
// words: before `--`, after which the words are the gated command's.
func withReleaseMark(argv []string, release string) []string {
	at := slices.Index(argv, "--")
	if at < 0 {
		at = len(argv)
	}
	return slices.Insert(slices.Clone(argv), at, machineload.ReleaseRunFlag+"="+release)
}

// releaseText names a release being cut, its holder and when the reservation
// ends.
func releaseText(c implement.ReleaseCut) string {
	until := c.Until.UTC().Format(time.RFC3339)
	if c.Holder == "" {
		return fmt.Sprintf("release %s is held by an unreadable reservation, until %s", c.Release, until)
	}
	return fmt.Sprintf("release %s is being cut by %s, until %s", c.Release, c.Holder, until)
}

// releaseWaitText is the waiting condition of a run held for a release.
func releaseWaitText(res implement.WaitResult) string {
	cuts := make([]string, len(res.ReleaseCuts))
	for i, c := range res.ReleaseCuts {
		cuts[i] = releaseText(c)
	}
	return strings.Join(cuts, "; ") + ", and the release's holder has a run at the gates here (" + pidList(res.ReleaseRuns) + "), so this full run waits"
}

// sayReleaseSlowed says, for a full run of another account that starts while a
// release is being cut, that it slows the release. The holder's own run says
// nothing.
func sayReleaseSlowed(w io.Writer, res implement.WaitResult) {
	if res.Status != implement.WaitOpen || slices.ContainsFunc(res.ReleaseCuts, func(c implement.ReleaseCut) bool { return c.Own }) {
		return
	}
	for _, c := range res.ReleaseCuts {
		fmt.Fprintf(w, "load gate: %s; its holder has no run at the gates here, so this full run starts and slows it\n", releaseText(c))
	}
}
