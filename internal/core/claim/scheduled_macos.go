package claim

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/github"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The macOS suite's latest verdict, as a release cut reads it
// (iss-2612021227080192). The suite runs nightly and in the release workflow, so
// a cut that learned of a red only from the release run learned it after its
// release pull request had merged: on v0.17.0 the nightly was red for three days
// before the cut, and the failed release run sat unseen for 14.8 hours. The
// scheduled refresh (scheduled.go) already asks the forge for the watched
// workflow's latest scheduled and dispatched runs, and for the jobs of the newest
// that completed and of older ones while none reached a macOS verdict
// (ReadRunJobs), and keeps their macOS reading in a file of its own beside the runs' answer,
// which a release that predates it rewrites without touching this one. This
// reads what it kept, from disk and local git alone, so `launch` reaches no
// network (adr-38): `abcd status` does, and every line names it.
//
// A macOS job that failed, timed out or was cancelled on its runner is a verdict
// against the code. The latest such red under two days old stands until a run
// that passed on HEAD's line comes after it: through a later ask of the forge
// that failed, and through later runs that reached no macOS verdict. A job no
// runner ever took (GitHub could not give one, or the run was cancelled first,
// and the siblings fail-fast cancelled after it), jobs that ended with no
// verdict, a green on another line of history, a pass read from an ask over six
// hours old, a newer run still going (one whose jobs are re-run among them,
// which leaves the completed runs until it ends), a run older than two days and
// a reading nobody can vouch for each say only that the verdict is not known.

// The kinds of MacOSSuite.
const (
	// MacOSPassed is a latest run whose every macOS job passed, on a commit that
	// is HEAD or an ancestor of it.
	MacOSPassed = "passed"
	// MacOSFailed is a latest run with a macOS job that failed or timed out on
	// its runner.
	MacOSFailed = "failed"
	// MacOSCancelled is a latest run with a macOS job cancelled on its runner,
	// none failed and none lost: how the forge reports a job past its
	// timeout-minutes, or one stopped by hand.
	MacOSCancelled = "cancelled"
	// MacOSRunnerLost is a latest run with a macOS job no runner ever took
	// (GitHub could not give one, or the run was cancelled first) and none that
	// failed on one; siblings cancelled on their runner beside it are fail-fast's
	// doing, not a verdict.
	MacOSRunnerLost = "runner_lost"
	// MacOSNoVerdict is a latest run whose macOS jobs ended without a verdict,
	// skipped or neutral, with none failed, cancelled or lost.
	MacOSNoVerdict = "no_verdict"
	// MacOSNoRecentRun is no completed run in the last 48 hours, or none at all.
	MacOSNoRecentRun = "no_recent_run"
	// MacOSNotOnHead is a green on a commit that is not HEAD or an ancestor of
	// it, that this checkout does not hold, or that the answer does not name.
	MacOSNotOnHead = "not_on_head"
	// MacOSAskedLongAgo is a pass read from an ask of the forge more than six
	// hours before the cut: a run since, last night's among them, may have
	// failed.
	MacOSAskedLongAgo = "asked_long_ago"
	// MacOSRunning is a reading under a newer run still going, as one whose
	// jobs are being re-run is: the verdict waits for it, so the older run's
	// green is no pass.
	MacOSRunning = "running"
	// MacOSJobsUnread is a latest run whose jobs the forge did not list.
	MacOSJobsUnread = "jobs_unread"
	// MacOSNoMacOSJobs is a latest run that did not succeed and holds no job on
	// a macOS runner: one cancelled before the suite's jobs existed, say.
	MacOSNoMacOSJobs = "no_macos_jobs"
	// MacOSUnknown is a reading that is missing, more than two days old, does
	// not read back, stands after a refresh that failed, or a key that does
	// not read: the scheduled reader's unknown state.
	MacOSUnknown = "unknown"
	// MacOSOff is a repository that names no scheduled workflow, or a latest
	// run that succeeded with no job on a macOS runner: there is no macOS
	// verdict to read.
	MacOSOff = "off"
)

// macOSRefuses reports whether a kind is a verdict against the code.
func macOSRefuses(kind string) bool { return kind == MacOSFailed || kind == MacOSCancelled }

// macOSRecent is how recent the latest run must be to speak for the code being
// cut: two nights, the same span past which a kept answer says nothing.
const macOSRecent = scheduledStale

// macOSAskFresh is how recently the forge must have been asked for a pass to
// stand at a cut: an older ask can hold last night's green while tonight's
// nightly has failed since.
const macOSAskFresh = 6 * time.Hour

// maxMacOSJobs bounds the counts a kept answer may hold.
const maxMacOSJobs = 1000

// keptMacOS is the newest run's macOS jobs as the store keeps them: counts
// alone, so nothing a workflow names reaches a reading. Jobs is how many ran on
// a macOS runner; Passed, Failed (failure or timed_out on their runner),
// Cancelled (cancelled on their runner) and Lost (no runner ever took them)
// count among those; the rest ended without a verdict.
type keptMacOS struct {
	Jobs      int `json:"jobs"`
	Passed    int `json:"passed"`
	Failed    int `json:"failed"`
	Cancelled int `json:"cancelled"`
	Lost      int `json:"lost"`
}

// vetted reports whether the counts can be read: none negative, and none
// counting more jobs than there are.
func (m *keptMacOS) vetted() bool {
	return m.Jobs >= 0 && m.Passed >= 0 && m.Failed >= 0 && m.Cancelled >= 0 && m.Lost >= 0 &&
		m.Jobs <= maxMacOSJobs && m.Passed+m.Failed+m.Cancelled+m.Lost <= m.Jobs
}

// refuses reports whether the counts are a verdict against the code: a job that
// failed on its runner, or one cancelled on it with none lost beside it (a lost
// shard's siblings are cancelled by fail-fast, which says nothing of the code).
func (m *keptMacOS) refuses() bool { return m.Failed > 0 || (m.Cancelled > 0 && m.Lost == 0) }

// passed reports whether there were macOS jobs and every one passed.
func (m *keptMacOS) passed() bool { return m.Jobs > 0 && m.Passed == m.Jobs }

// onMacOS reports whether a job asked for a macOS runner: a label beginning
// "macos" in any case, as GitHub's hosted labels (macos-latest, macos-15) and a
// self-hosted runner's macOS label all do.
func onMacOS(labels []string) bool {
	for _, l := range labels {
		if len(l) >= len("macos") && strings.EqualFold(l[:len("macos")], "macos") {
			return true
		}
	}
	return false
}

// macOSJobs counts a run's macOS jobs. A job skipped or neutral reached no
// verdict and is counted under none: a skipped job never has a runner, and is no
// runner GitHub failed to give. Any other job no runner took is lost whatever it
// concluded, since it ran nothing; one a runner took that concluded failure or
// timed_out failed on it, and one that concluded cancelled was stopped on it.
func macOSJobs(jobs []RunJob) *keptMacOS {
	m := &keptMacOS{}
	for _, j := range jobs {
		if !onMacOS(j.Labels) {
			continue
		}
		m.Jobs++
		switch {
		case greenConclusion(j.Conclusion):
			m.Passed++
		case j.Conclusion == "skipped" || j.Conclusion == "neutral":
		case !j.Runner:
			m.Lost++
		case j.Conclusion == "failure" || j.Conclusion == "timed_out":
			m.Failed++
		case j.Conclusion == "cancelled":
			m.Cancelled++
		}
	}
	return m
}

// keptMacOSRun is one run the macOS reading keeps, whole, so it is judged from
// that file alone: the run as an answer names it, when it was created, the
// counts of its macOS jobs (absent when they were not read) and, when they were
// asked for and not read, the class of why, which only ever picks fixed words.
type keptMacOSRun struct {
	keptRun
	CreatedAt time.Time  `json:"created_at,omitzero"`
	MacOS     *keptMacOS `json:"macos,omitempty"`
	Unread    string     `json:"unread,omitempty"`
}

// vetted reports whether a kept run can be judged and shown.
func (r *keptMacOSRun) vetted() bool {
	return r.keptRun.vetted() && (r.MacOS == nil || r.MacOS.vetted()) &&
		(r.Unread == "" || slices.Contains([]string{failedTimeout, failedOffForge, failedAsking}, r.Unread))
}

// later reports whether r came after o: created later, or the same run ended
// again since, as a re-run of its jobs does.
func (r *keptMacOSRun) later(o *keptMacOSRun) bool {
	if !r.CreatedAt.Equal(o.CreatedAt) {
		return r.CreatedAt.After(o.CreatedAt)
	}
	return r.URL == o.URL && r.CompletedAt.After(o.CompletedAt)
}

// sameEnd reports whether r is o as it last ended: the same run, ended at the
// same time with the same conclusion.
func (r *keptMacOSRun) sameEnd(o *keptMacOSRun) bool {
	return r.URL == o.URL && r.CompletedAt.Equal(o.CompletedAt) && r.Conclusion == o.Conclusion
}

// keptMacOSReading is the macOS reading as the store keeps it, in a file of its
// own beside the runs' answer (scheduledPathSet.macos), which a release that
// predates it never writes, so rewriting the answer cannot erase it: the
// workflow and branch it is of, when the forge was asked, the newest run that
// ended as then read, the latest run whose macOS jobs refused (Red), the runs
// after it whose macOS jobs all passed (Greens, the oldest maxKeptGreens of
// them), and a run created after the newest that ended and still going when the
// forge was asked (Running). The greens are kept, not the latest alone, since the
// red falls when any of them is on HEAD's line, and a later green off it (a
// commit the cut's checkout does not hold yet) must not bring the red back.
// NotRead is the page of an earlier run whose jobs this ask went back for and
// could not read (ReadRunJobs), so a red behind the latest run is not known.
type keptMacOSReading struct {
	Workflow  string          `json:"workflow"`
	Branch    string          `json:"branch"`
	CheckedAt time.Time       `json:"checked_at"`
	Newest    *keptMacOSRun   `json:"newest,omitempty"`
	Red       *keptMacOSRun   `json:"red,omitempty"`
	Greens    []*keptMacOSRun `json:"greens,omitempty"`
	Running   *keptRunning    `json:"running,omitempty"`
	NotRead   string          `json:"not_read,omitempty"`
}

// maxKeptGreens bounds the greens kept after a red so the reading always fits
// the file its reader takes (maxScheduledAnswer, 4,096 bytes), whatever each
// field holds. A kept run encodes to at most 612 bytes: a URL of 256
// (github.MaxRunURL), a conclusion of 32 (the forge's shape), an event of 17, a
// SHA-256 commit of 64, two times of 30 (to the nanosecond), five counts of
// four digits (maxMacOSJobs), an unread class of 9, and 154 of keys and
// punctuation. A run still going encodes to at most 439, the workflow (64,
// maxWorkflowName), branch (64, defaultBranchRe) and time of the reading to 201
// with their keys, and NotRead, a run's page, to 270 with its key. So Newest,
// Red, Running, NotRead and the rest come to at most 2,173 bytes and each green
// adds 613 with its comma: three come to 4,012, and a fourth would reach 4,625.
// TestTheMacOSReadingAtItsCapFits encodes exactly that reading, and keepMacOS
// still declines to write one its reader would refuse (decodeMacOSReading).
// The oldest greens are the ones kept: the default branch only
// grows, so a HEAD that holds a later green's commit holds every earlier one's
// too, and when the oldest green after a red is off HEAD's line so is every one
// after it. Three leave room for a re-run of one of them, which ends again.
const maxKeptGreens = 3

// place puts n, a run whose jobs were read, against the kept red and greens: a
// red as late as the kept one or later replaces it, and the greens not after it
// go; a green after the kept red joins them, and of those the oldest
// maxKeptGreens stay. With no red, no green is kept: a green is kept only to
// answer one.
func (mr *keptMacOSReading) place(n *keptMacOSRun) {
	switch {
	case n.MacOS == nil:
	case n.MacOS.refuses():
		if mr.Red == nil || !mr.Red.later(n) {
			mr.Red = n
		}
		mr.Greens = slices.DeleteFunc(mr.Greens, func(g *keptMacOSRun) bool { return !g.later(mr.Red) })
	case n.MacOS.passed():
		if mr.Red == nil || !n.later(mr.Red) || slices.ContainsFunc(mr.Greens, func(g *keptMacOSRun) bool { return g.sameEnd(n) }) {
			return
		}
		mr.Greens = append(mr.Greens, n)
		slices.SortStableFunc(mr.Greens, func(a, b *keptMacOSRun) int {
			switch {
			case b.later(a):
				return -1
			case a.later(b):
				return 1
			}
			return 0
		})
		if len(mr.Greens) > maxKeptGreens {
			mr.Greens = mr.Greens[:maxKeptGreens]
		}
	}
}

// runningStatuses are the forge's words for a run not yet completed.
var runningStatuses = []string{"requested", "queued", "pending", "waiting", "in_progress"}

// keptRunning is a run still going as the macOS reading keeps it: its page, the
// event that started it, the commit it runs on, when it was created and the
// status the forge listed it under.
type keptRunning struct {
	URL       string    `json:"url"`
	Event     string    `json:"event,omitempty"`
	Commit    string    `json:"commit,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	Status    string    `json:"status"`
}

// vetted reports whether a kept run still going can be shown.
func (r *keptRunning) vetted() bool {
	return github.ValidRunURL(r.URL) && !r.CreatedAt.IsZero() && slices.Contains(runningStatuses, r.Status) &&
		(r.Event == "" || slices.Contains(countedEvents, r.Event)) && (r.Commit == "" || gitutil.IsFullSHA(r.Commit))
}

// keptRunningOf is r as the reading keeps it, or nil when it is not a run still
// going it can vouch for.
func keptRunningOf(r *ScheduledRun) *keptRunning {
	if r == nil {
		return nil
	}
	k := &keptRunning{URL: r.URL, CreatedAt: r.CreatedAt.UTC(), Status: r.Status}
	if slices.Contains(countedEvents, r.Event) {
		k.Event = r.Event
	}
	if gitutil.IsFullSHA(r.Commit) {
		k.Commit = r.Commit
	}
	if !k.vetted() {
		return nil
	}
	return k
}

// readMacOSReading is the kept macOS reading for workflow and how old its asking
// is, as a cut reads it; nil when there is none, it is dated ahead of now, or
// loadMacOSReading refuses it.
func readMacOSReading(paths scheduledPathSet, workflow string, now time.Time) (*keptMacOSReading, time.Duration) {
	mr := loadMacOSReading(paths, workflow)
	if mr == nil {
		return nil, 0
	}
	age := now.Sub(mr.CheckedAt)
	if age < 0 {
		return nil, 0
	}
	return mr, age
}

// loadMacOSReading is the kept macOS reading for workflow, whenever it was
// asked; nil when there is none, or it is about another workflow or holds
// anything that does not read back. A refresh carries its red, greens and counts
// forward from this even when it is dated after the refresh's own clock: one
// that ended while this refresh was asking, `abcd status` freezing its clock
// before the forge answers, holds what this one must not drop. How old it is,
// and whether it is dated ahead, is the reader's question at the cut.
func loadMacOSReading(paths scheduledPathSet, workflow string) *keptMacOSReading {
	return decodeMacOSReading(paths.read(paths.macos), workflow)
}

// decodeMacOSReading is data as a kept macOS reading for workflow, or nil when
// a reader would refuse it: past maxScheduledAnswer, which the store's read
// refuses, or anything loadMacOSReading names. keepMacOS holds what it would
// write to the same test, so it never writes a reading that reads as none.
func decodeMacOSReading(data []byte, workflow string) *keptMacOSReading {
	var mr keptMacOSReading
	if data == nil || len(data) > maxScheduledAnswer || json.Unmarshal(data, &mr) != nil || mr.Workflow != workflow || mr.CheckedAt.IsZero() ||
		!defaultBranchRe.MatchString(mr.Branch) || len(mr.Greens) > maxKeptGreens || (mr.NotRead != "" && !github.ValidRunURL(mr.NotRead)) {
		return nil
	}
	for _, r := range append([]*keptMacOSRun{mr.Newest, mr.Red}, mr.Greens...) {
		if r != nil && !r.vetted() {
			return nil
		}
	}
	if mr.Running != nil && !mr.Running.vetted() {
		return nil
	}
	if mr.Red != nil && (mr.Red.MacOS == nil || !mr.Red.MacOS.refuses()) {
		return nil
	}
	for _, g := range mr.Greens {
		if g == nil || g.MacOS == nil || !g.MacOS.passed() {
			return nil
		}
	}
	return &mr
}

// maxJobsAsked bounds how many runs' jobs one refresh asks for. The jobs
// question's own budget bounds them first, at about a second each.
const maxJobsAsked = 4

// ReadRunJobs reads the jobs of runs (newest created first, as the lookup lists
// them) through jobs, for RefreshScheduledRun's lookup to hand back: the newest
// run that ended, then each older one that ended under two days ago, until one
// reaches a macOS verdict (its macOS jobs all passed, or one failed or was
// cancelled on its runner), succeeded with no macOS job, or maxJobsAsked were
// asked. So a red behind a later run that reached no macOS verdict (a shard
// that lost its runner, jobs skipped) is read as the red it is, by a machine
// that never asked while the red was the newest. A run still going is passed
// over: its jobs hold no verdict yet, and the reading waits for it
// (keptMacOSReading.Running). A question that fails marks its run's JobsErr
// and ends the reading; ctx bounds every question.
func ReadRunJobs(ctx context.Context, runs []ScheduledRun, now time.Time, jobs func(ctx context.Context, i int) ([]RunJob, error)) {
	asked := 0
	for i := range runs {
		r := &runs[i]
		if !r.ended() {
			continue
		}
		if asked == maxJobsAsked || (asked > 0 && now.Sub(r.CompletedAt) > macOSRecent) {
			return
		}
		asked++
		got, err := jobs(ctx, i)
		if err != nil {
			r.JobsErr = err
			return
		}
		r.Jobs, r.JobsRead = got, true
		if m := macOSJobs(got); m.passed() || m.refuses() || (m.Jobs == 0 && greenConclusion(r.Conclusion)) {
			return
		}
	}
}

// unreadJobsWords says why a run's jobs were not read, from its class.
func unreadJobsWords(class string) string {
	switch class {
	case failedTimeout:
		return "the forge did not list them in time"
	case failedOffForge:
		return "origin is not on a forge abcd asks"
	}
	return "the forge's list of them could not be read whole"
}

// keepMacOS keeps the macOS reading of runs, the runs that ended, read at now,
// beside the runs' answer, with running, a newer run still going, when there
// is one. Every run whose jobs were read (ReadRunJobs: the newest, and older
// ones while none reached a macOS verdict) is placed against the kept red and
// greens, oldest first. Counts the forge did not list this time are carried
// forward from the newest run last kept when it is the same run as it last
// ended: a refresh that could not list the jobs says nothing new of them, so it
// must not wipe a red they showed. It answers "" when the newest run's jobs were
// read and kept, or were not asked for, and otherwise the line `abcd status`
// says.
func keepMacOS(paths scheduledPathSet, workflow, branch string, runs []ScheduledRun, running *ScheduledRun, now time.Time) string {
	prev := loadMacOSReading(paths, workflow)
	if prev != nil && prev.Branch != branch {
		prev = nil
	}
	mr := keptMacOSReading{Workflow: workflow, Branch: branch, CheckedAt: now.UTC(), Running: keptRunningOf(running)}
	if prev != nil {
		mr.Red, mr.Greens = prev.Red, prev.Greens
	}
	line := ""
	var read []*keptMacOSRun
	if len(runs) > 0 {
		r := runs[0]
		n := &keptMacOSRun{keptRun: *keptRunOf(r), CreatedAt: r.CreatedAt.UTC()}
		why := ""
		if r.JobsErr != nil {
			why = strings.Join(strings.Fields(redacted(r.JobsErr).text), " ")
			if rs := []rune(why); len(rs) > maxScheduledReason {
				why = string(rs[:maxScheduledReason]) + "..."
			}
		}
		switch {
		case r.JobsRead:
			n.MacOS = macOSJobs(r.Jobs)
		case prev != nil && prev.Newest != nil && prev.Newest.MacOS != nil && prev.Newest.sameEnd(n):
			n.MacOS = prev.Newest.MacOS
			if r.JobsErr != nil {
				line = fmt.Sprintf("the jobs of the latest %s run were not read this time, so the macOS counts kept for it stand: %s: %s", workflow, n.URL, why)
			}
		case r.JobsErr != nil:
			n.Unread = failedClass(r.JobsErr)
			line = fmt.Sprintf("the jobs of the latest %s run, which concluded %s, were not read, so its macOS verdict is not known: %s: %s",
				workflow, n.Conclusion, n.URL, why)
		}
		mr.Newest = n
		read = append(read, n)
		for _, r := range runs[1:] {
			switch {
			case r.JobsRead:
				read = append(read, &keptMacOSRun{keptRun: *keptRunOf(r), CreatedAt: r.CreatedAt.UTC(), MacOS: macOSJobs(r.Jobs)})
			case r.JobsErr != nil && github.ValidRunURL(r.URL):
				// The walk back stopped here, the jobs question's budget spent or
				// refused: a red behind the latest run is not known, and is said so.
				mr.NotRead = r.URL
				if line == "" {
					why := strings.Join(strings.Fields(redacted(r.JobsErr).text), " ")
					if rs := []rune(why); len(rs) > maxScheduledReason {
						why = string(rs[:maxScheduledReason]) + "..."
					}
					line = fmt.Sprintf("the jobs of an earlier %s run, read back to because the latest reached no macOS verdict, were not read, "+
						"so whether the macOS suite failed behind it is not known: %s: %s", workflow, r.URL, why)
				}
			}
		}
	}
	for i := len(read) - 1; i >= 0; i-- {
		mr.place(read[i])
	}
	// A red past two days says nothing of the code being cut, and the greens kept
	// only to answer it go with it.
	if mr.Red != nil && now.Sub(mr.Red.CompletedAt) > macOSRecent {
		mr.Red = nil
	}
	if mr.Red == nil {
		mr.Greens = nil
	}
	data, err := json.Marshal(mr)
	if err == nil && decodeMacOSReading(data, workflow) == nil {
		// A reading its reader would refuse reads as none, and the next refresh
		// would carry nothing from it: the one kept before stands instead.
		if len(data) > maxScheduledAnswer {
			err = fmt.Errorf("it would be %d bytes, past the %d a reading is read back from, so the reading kept before stands", len(data), maxScheduledAnswer)
		} else {
			err = fmt.Errorf("it would not read back, so the reading kept before stands")
		}
	} else if err == nil {
		err = paths.keep(paths.macos, data)
	}
	if err != nil {
		line = "the macOS reading of the latest " + workflow + " run could not be kept: " + redacted(err).text
	}
	return termsafe.Sanitize(line)
}

// MacOSSuite is the macOS suite's latest verdict as a cut reads it: its kind, the
// workflow and the run it was read from, that run's commit, the event that
// started it and when it ended, when the forge was last asked, and the line it
// is said by, which names the run, the commit and the ages it rests on and the
// command that asks again.
type MacOSSuite struct {
	Kind, Workflow, URL, Commit, Event string
	CompletedAt, CheckedAt             time.Time
	Text                               string
}

// ReadMacOSSuite reads the macOS suite's latest verdict for the checkout at root
// from what the scheduled refresh kept, at now. It asks the forge nothing.
//
// A reading in doubt (a refresh that failed or kept nothing since, or an answer
// more than two days old) is no pass and no failure, with one exception: a kept
// red under two days old stands, since a forge that could not answer has not
// said the red was fixed.
func ReadMacOSSuite(ctx context.Context, root string, now time.Time, o Options) MacOSSuite {
	read := readScheduled(ctx, root, now, o)
	d := read.doubt
	unknown := d != nil && (d.Kind == ScheduledUnknown || d.Kind == ScheduledInvalidName)
	var mr *keptMacOSReading
	var age time.Duration
	if read.paths != nil && read.workflow != "" {
		mr, age = readMacOSReading(*read.paths, read.workflow, now)
	}
	switch {
	case mr == nil && unknown:
		return MacOSSuite{Kind: MacOSUnknown, Workflow: read.workflow, Text: termsafe.Sanitize("no macOS verdict can be read: " + d.Text)}
	case mr == nil && read.workflow == "":
		return MacOSSuite{Kind: MacOSOff, Text: "this repository names no scheduled workflow (" + ScheduledWorkflowKey + " in " + scheduledConfigPath +
			" at the default branch's tip), so there is no macOS verdict to read"}
	case mr == nil:
		return MacOSSuite{Kind: MacOSUnknown, Workflow: read.workflow, Text: termsafe.Sanitize("no macOS reading of scheduled " + read.workflow +
			" is kept on this machine, so whether the macOS suite passes is not known; `abcd status` reads it")}
	}
	m := judgeMacOS(ctx, root, now, *mr, age)
	if !unknown {
		return m
	}
	if macOSRefuses(m.Kind) {
		m.Text = termsafe.Sanitize(m.Text + "; a later ask of the forge did not replace it: " + d.Text)
		return m
	}
	text := "no macOS verdict can be read: " + d.Text
	if n := mr.Newest; n != nil {
		text += fmt.Sprintf("; the latest run kept, %s, concluded %s %s", n.URL, n.Conclusion, ranAgo(now.Sub(n.CompletedAt)))
	}
	return MacOSSuite{Kind: MacOSUnknown, Workflow: m.Workflow, URL: m.URL, Commit: m.Commit, Event: m.Event,
		CompletedAt: m.CompletedAt, CheckedAt: m.CheckedAt, Text: termsafe.Sanitize(text)}
}

// judgeMacOS is the verdict the kept reading gives, asked age ago, at now: the
// newest run's, unless a red under two days old came before it and none of the
// greens kept after that red passed on HEAD's line, when the red stands; a pass
// read from an ask over six hours old is none for the cut; and a newer run still
// going makes any verdict but a red wait for it.
func judgeMacOS(ctx context.Context, root string, now time.Time, mr keptMacOSReading, age time.Duration) MacOSSuite {
	asked := "; read from the forge " + ranAgo(age) + ", and `abcd status` reads it again"
	if age > scheduledStale {
		return MacOSSuite{Kind: MacOSUnknown, Workflow: mr.Workflow, CheckedAt: mr.CheckedAt, Text: termsafe.Sanitize(fmt.Sprintf(
			"the macOS reading of scheduled %s was last read from the forge %s, so it says nothing of the latest run; `abcd status` reads it again",
			mr.Workflow, ranAgo(age)))}
	}
	m := judgeRun(ctx, root, now, mr.Workflow, mr.Branch, "the latest", mr.Newest)
	if red := mr.Red; red != nil && !macOSRefuses(m.Kind) && now.Sub(red.CompletedAt) <= macOSRecent {
		answered := slices.ContainsFunc(mr.Greens, func(g *keptMacOSRun) bool {
			return g.later(red) && judgeRun(ctx, root, now, mr.Workflow, mr.Branch, "a", g).Kind == MacOSPassed
		})
		if !answered {
			r := judgeRun(ctx, root, now, mr.Workflow, mr.Branch, "a", red)
			r.Text += "; no run has passed on HEAD's line since, and the latest did not replace it: " + m.Text
			m = r
		}
	}
	if mr.NotRead != "" && !macOSRefuses(m.Kind) {
		m.Text += "; the jobs of an earlier run, read back to because the latest reached no macOS verdict, were not read, " +
			"so whether the macOS suite failed behind it is not known: " + mr.NotRead
	}
	if m.Kind == MacOSPassed && age > macOSAskFresh {
		m.Kind = MacOSAskedLongAgo
		m.Text += "; but that is no pass for this cut, since the forge was asked over six hours ago and a run since may have failed"
	}
	if r := mr.Running; r != nil && m.Kind != MacOSOff {
		going := fmt.Sprintf("a newer %s %s run on the default branch, created %s, was still %s when the forge was asked, so the verdict waits for it: %s",
			runWord(r.Event), mr.Workflow, ranAgo(now.Sub(r.CreatedAt)), strings.ReplaceAll(r.Status, "_", " "), r.URL)
		if macOSRefuses(m.Kind) {
			m.Text += "; " + going
		} else {
			m.Kind, m.Text = MacOSRunning, going+"; until it ends, "+m.Text
		}
	}
	m.CheckedAt = mr.CheckedAt
	m.Text = termsafe.Sanitize(m.Text + asked)
	return m
}

// judgeRun is the verdict one kept run gives at now, of workflow on branch: its
// kind and its line, without the reading's age. which names the run in the line
// ("the latest", or "a" for an earlier one).
func judgeRun(ctx context.Context, root string, now time.Time, workflow, branch, which string, n *keptMacOSRun) MacOSSuite {
	m := MacOSSuite{Workflow: workflow}
	say := func(kind, format string, args ...any) MacOSSuite {
		m.Kind, m.Text = kind, fmt.Sprintf(format, args...)
		return m
	}
	again := fmt.Sprintf("dispatch the suite again (`gh workflow run %s --ref %s`)", workflow, branch)
	if n == nil {
		return say(MacOSNoRecentRun, "the forge lists no completed scheduled or dispatched %s run on the default branch, so there is no macOS verdict", workflow)
	}
	m.URL, m.Commit, m.Event, m.CompletedAt = n.URL, n.Commit, n.Event, n.CompletedAt
	run := fmt.Sprintf("%s %s %s run on the default branch", which, runWord(n.Event), workflow)
	on := ""
	if n.Commit != "" {
		on = ", on " + shortCommit(n.Commit)
	}
	ended := ranAgo(now.Sub(n.CompletedAt))
	if now.Sub(n.CompletedAt) > macOSRecent {
		return say(MacOSNoRecentRun, "no scheduled or dispatched %s run on the default branch has completed in the last 48 hours: the latest ended %s: %s; %s",
			workflow, ended, n.URL, again)
	}
	mac := n.MacOS
	switch {
	case mac == nil:
		why := ""
		if n.Unread != "" {
			why = " (" + unreadJobsWords(n.Unread) + ")"
		}
		return say(MacOSJobsUnread, "the jobs of %s, which concluded %s %s, were not read from the forge%s, so its macOS verdict is not known: %s",
			run, n.Conclusion, ended, why, n.URL)
	case mac.Jobs == 0 && greenConclusion(n.Conclusion):
		return say(MacOSOff, "%s, which ended %s, has no job on a macOS runner, so there is no macOS verdict to read: %s", run, ended, n.URL)
	case mac.Jobs == 0:
		return say(MacOSNoMacOSJobs, "%s%s, which concluded %s %s, has no job on a macOS runner, so whether the macOS suite passes is not known: %s; %s",
			run, on, n.Conclusion, ended, n.URL, again)
	case mac.Failed > 0:
		return say(MacOSFailed, "the macOS suite failed in %s%s, %s: %d of %d macOS jobs %s: %s", run, on, ended, mac.Failed, mac.Jobs,
			plural(mac.Failed, "failed on its runner", "failed on their runners"), n.URL)
	case mac.refuses():
		return say(MacOSCancelled, "the macOS suite was stopped in %s%s, %s: %d of %d macOS jobs %s and none failed; a job past its timeout-minutes, "+
			"or one stopped by hand, ends this way: %s; %s or re-run the job", run, on, ended, mac.Cancelled, mac.Jobs,
			plural(mac.Cancelled, "was cancelled on its runner", "were cancelled on their runners"), n.URL, again)
	case mac.passed():
		return greenOnHead(ctx, root, m, say, run, ended)
	case mac.Lost > 0:
		cancelled := ""
		if mac.Cancelled > 0 {
			cancelled = fmt.Sprintf(", and %d cancelled on their runner after it, as fail-fast stops the rest,", mac.Cancelled)
		}
		return say(MacOSRunnerLost, "the macOS suite reached no verdict in %s%s, %s: %d of %d macOS jobs never got a runner "+
			"(GitHub could not give one, or the run was cancelled first)%s and none failed on one; the run shows which: %s; re-run its failed jobs",
			run, on, ended, mac.Lost, mac.Jobs, cancelled, n.URL)
	}
	return say(MacOSNoVerdict, "the macOS suite reached no verdict in %s%s, %s: %d of %d macOS jobs ended without one (skipped or neutral) and none failed: %s",
		run, on, ended, mac.Jobs-mac.Passed, mac.Jobs, n.URL)
}

// greenOnHead is a green run's reading: a pass only on a commit that is HEAD or
// an ancestor of it, as the history is stored, and otherwise no pass for the cut.
func greenOnHead(ctx context.Context, root string, m MacOSSuite, say func(string, string, ...any) MacOSSuite, run, ended string) MacOSSuite {
	if m.Commit == "" {
		return say(MacOSNotOnHead, "the macOS suite passed in %s, %s, but the kept answer names no commit for it, so it cannot be placed on HEAD's line: %s",
			run, ended, m.URL)
	}
	short := shortCommit(m.Commit)
	if head, err := storedGitCtx(ctx, root, 4096, "rev-parse", "--verify", "--quiet", "HEAD^{commit}"); err == nil && strings.TrimSpace(head) == m.Commit {
		return say(MacOSPassed, "the macOS suite passed in %s, on %s (HEAD), %s: %s", run, short, ended, m.URL)
	}
	// Under ctx, so the cut's budget bounds this git call too; exit 1 is "no".
	_, notAncestor, err := gitutil.RunCappedExitOneAsStoredContext(ctx, root, 4096, "merge-base", "--is-ancestor", m.Commit, "HEAD")
	ancestor := !notAncestor
	switch {
	case err != nil:
		return say(MacOSNotOnHead, "the macOS suite passed in %s, on %s, %s, which this checkout does not hold, so it cannot be placed on HEAD's line "+
			"(fetch the default branch): %s", run, short, ended, m.URL)
	case !ancestor:
		return say(MacOSNotOnHead, "the macOS suite passed in %s, on %s, %s, which is not HEAD or an ancestor of it, so it says nothing of what is cut: %s",
			run, short, ended, m.URL)
	}
	return say(MacOSPassed, "the macOS suite passed in %s, on %s (an ancestor of HEAD), %s: %s", run, short, ended, m.URL)
}

// shortCommit is a commit's first twelve characters.
func shortCommit(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

// plural is one when n is 1, and many otherwise.
func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
