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

// loadArgv is this process's own arguments, the words every gate reads.
var loadArgv = func() []string { return os.Args }

// markReleaseRun marks this waiter as the run of a release its account is
// cutting, so the gates of other accounts hold their full runs while it is
// there. The mark is in the arguments every gate reads, so the process
// replaces itself with them, keeping its pid and start time and so its place
// in the queue, before it waits. A mark already among the words stands only
// when it names a release this account is cutting; any other gives way. It
// returns when there is nothing to mark, and says so and goes on when the
// process cannot be replaced. The error is that the releases could not be
// read, for a caller whose wait does not say it (WaitResult.ReleaseNote).
func markReleaseRun(w io.Writer, root string) error {
	cuts, err := loadReleases(root, loadNow())
	if err != nil {
		return err
	}
	marked := machineload.MarkedRelease(loadArgv())
	if slices.ContainsFunc(cuts, func(c implement.ReleaseCut) bool { return c.Own && c.Release == marked }) {
		return nil
	}
	i := slices.IndexFunc(cuts, func(c implement.ReleaseCut) bool { return c.Own })
	if i < 0 {
		return nil
	}
	err = loadReexec(withReleaseMark(loadArgv(), cuts[i].Release))
	fmt.Fprintf(w, "abcd implement load: could not mark this waiter as release %s's run (%v), so other accounts' full runs do not wait for it; the wait goes on\n",
		cuts[i].Release, err)
	return nil
}

// dropReleaseMark takes release's mark off this waiter, once the account no
// longer holds it (implement.WaitRequest.DropMark): the process replaces
// itself without the mark, keeping its pid and its place, with the time it had
// left as its timeout. It returns only when the process cannot be replaced,
// which the wait's bound (implement.WaitReleaseBound) then ends for the runs
// the mark holds.
func dropReleaseMark(w io.Writer, release string) func(time.Duration) {
	return func(left time.Duration) {
		left = left.Round(time.Second)
		fmt.Fprintf(w, "abcd implement load: release %s is not read as this account's, so this waiter takes its mark off and waits on as any other run, with %s left\n",
			release, left)
		argv := withoutWaiterFlags(loadArgv(), machineload.ReleaseRunFlag, "--timeout")
		err := loadReexec(withWaiterWord(argv, "--timeout="+left.String()))
		fmt.Fprintf(w, "abcd implement load: could not take release %s's mark off this waiter (%v); the wait goes on, and another account's full run may wait for it, %s at most\n",
			release, err, implement.WaitReleaseBound)
	}
}

// withReleaseMark is argv with release's mark as its one mark.
func withReleaseMark(argv []string, release string) []string {
	return withWaiterWord(withoutWaiterFlags(argv, machineload.ReleaseRunFlag), machineload.ReleaseRunFlag+"="+release)
}

// withWaiterWord is argv with word among the waiter's own words: before `--`,
// after which the words are the gated command's.
func withWaiterWord(argv []string, word string) []string {
	at := slices.Index(argv, "--")
	if at < 0 {
		at = len(argv)
	}
	return slices.Insert(slices.Clone(argv), at, word)
}

// withoutWaiterFlags is argv without each of names among the waiter's own
// words, in either spelling, with its value.
func withoutWaiterFlags(argv []string, names ...string) []string {
	out := make([]string, 0, len(argv))
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		if a == "--" {
			return append(out, argv[i:]...)
		}
		name, _, joined := strings.Cut(a, "=")
		switch {
		case !slices.Contains(names, name):
			out = append(out, a)
		case !joined:
			i++ // its value is the next word
		}
	}
	return out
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
	return strings.Join(cuts, "; ") + ", and a run marked as the release's is at the gates here (" + pidList(res.ReleaseRuns) + "), so this full run waits"
}

// releaseBoundText says that marked runs have held this wait for as long as
// they may.
func releaseBoundText(res implement.WaitResult) string {
	return fmt.Sprintf("load gate: runs marked as a release's (%s) have held this run for %s, the longest it waits for them; it goes on in the ordinary order",
		pidList(res.ReleaseRuns), implement.WaitReleaseBound)
}

// sayReleaseSlowed says, for a full run of an account that holds no release
// and starts while one is being cut, what it saw of the release's runs. The
// holding account's own run says nothing.
func sayReleaseSlowed(w io.Writer, res implement.WaitResult) {
	if res.Status != implement.WaitOpen || slices.ContainsFunc(res.ReleaseCuts, func(c implement.ReleaseCut) bool { return c.Own }) {
		return
	}
	seen := "no run of another account marked as the release's was found at the gates here"
	if len(res.ReleaseRuns) > 0 {
		seen = "runs marked as a release's are still at the gates here (" + pidList(res.ReleaseRuns) + "), past the longest this run waits for them"
	}
	for _, c := range res.ReleaseCuts {
		fmt.Fprintf(w, "load gate: %s; %s, so this full run starts; it slows a cut that is running on this computer\n", releaseText(c), seen)
	}
}
