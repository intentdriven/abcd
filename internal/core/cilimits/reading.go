// Package cilimits reads how long a managed repository's test jobs take on the
// forge, warns while a job still has room under the first time limit it would
// meet, and prepares, never applies, a raise inside the envelope the person set
// (iss-2612060929398072). It is the first slice of that work: the reading, the
// warning rule, the envelope's reader and the prepared raise. Management on
// auto, and anything that writes the forge's settings, are out of it.
//
// The core asks the forge through a Forge its front door hands it, and returns
// data; the front doors word it. The decisions it follows are
// dcn-2612070904135095 (where durations are read), dcn-2612070904215756 (the
// warning rule) and dcn-2612070904170284 (where the envelope lives and who
// writes it), with the person's rulings of 8 December: the merge queue's check
// timeout is never proposed past 120 minutes, and the CLI's warning and the
// dashboard read the same figures.
package cilimits

import (
	"sort"
	"strings"
	"time"
)

// Run is one run of the workflow as the forge lists it.
type Run struct {
	ID         int64
	Event      string
	HeadBranch string
	Conclusion string
	CreatedAt  time.Time
	URL        string
}

// Job is one job of a run, with when it started and when it ended.
type Job struct {
	Name       string
	Conclusion string
	Started    time.Time
	Completed  time.Time
}

// Sample is one passed job's duration, from one counted run.
type Sample struct {
	Job      string
	RunURL   string
	At       time.Time
	Duration time.Duration
}

// countedEvents are the events whose passed runs measure the suite: the merge
// queue's, the schedule's and a run a person started by hand. A pull-request
// run stands lanes down, so its durations do not compare (dcn-2612070904135095).
var countedEvents = map[string]bool{"merge_group": true, "schedule": true, "workflow_dispatch": true}

// queueBranchPrefix is the head branch the merge queue tests an entry on, for
// the default branch named after it.
const queueBranchPrefix = "gh-readonly-queue/"

// isCounted reports whether run r measures the suite under the reading rule: it
// passed, it was started by the merge queue, the schedule or a person's
// dispatch, it ran for the default branch, and it was created at or after
// since. A failed or cancelled run measures the limit, not the suite.
func isCounted(r Run, branch string, since time.Time) bool {
	if r.Conclusion != "success" || !countedEvents[r.Event] || r.CreatedAt.Before(since) || branch == "" {
		return false
	}
	if r.Event == "merge_group" {
		return strings.HasPrefix(r.HeadBranch, queueBranchPrefix+branch+"/")
	}
	return r.HeadBranch == branch
}

// readSamples is the passed jobs of the counted runs, oldest first. jobs is asked
// once for each counted run; a run whose jobs cannot be read is an error, so a
// trend is never drawn from part of the record. A job that did not pass, or
// whose times do not make a positive duration, is left out.
func readSamples(runs []Run, branch string, since time.Time, jobs func(Run) ([]Job, error)) ([]Sample, error) {
	var out []Sample
	for _, r := range runs {
		if !isCounted(r, branch, since) {
			continue
		}
		js, err := jobs(r)
		if err != nil {
			return nil, err
		}
		for _, j := range js {
			d := j.Completed.Sub(j.Started)
			if j.Conclusion != "success" || j.Started.IsZero() || d <= 0 {
				continue
			}
			out = append(out, Sample{Job: j.Name, RunURL: r.URL, At: j.Started, Duration: d})
		}
	}
	sort.SliceStable(out, func(i, k int) bool { return out[i].At.Before(out[k].At) })
	return out, nil
}
