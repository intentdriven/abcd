package cilimits

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// Forge is what the reading asks the forge, handed in by the front door: the
// workflow's runs created at or after since, and one run's jobs.
type Forge interface {
	// Runs answers truncated when the forge held more runs in the window
	// than one reading asks for, so the oldest of them went unread.
	Runs(ctx context.Context, workflow, branch string, since time.Time) (runs []Run, truncated bool, err error)
	Jobs(ctx context.Context, runID int64) ([]Job, error)
}

// Report is one reading: the workflow and branch read, the merge queue's check
// timeout the mirror records, whether an envelope is set, each test job's
// figure and the raise prepared for it, and when it was read. Unread says in
// one line why nothing is reported; it never guesses.
type Report struct {
	Workflow string    `json:"workflow,omitempty"`
	Branch   string    `json:"branch,omitempty"`
	ReadAt   time.Time `json:"read_at"`
	Unread   string    `json:"unread,omitempty"`
	// Truncated says the forge held more runs in the window than the reading
	// asks for, so its oldest runs went unread and the window read is shorter.
	Truncated bool `json:"truncated,omitempty"`
	// Rule is the warning rule's numbers in force and where they came from,
	// and QueueCeilingMinutes the envelope's queue ceiling, 0 with none.
	Rule                Rule `json:"rule"`
	QueueCeilingMinutes int  `json:"queue_ceiling_minutes,omitempty"`
	QueueMinutes        int  `json:"queue_minutes,omitempty"`
	Envelope            bool `json:"envelope"`
	// EnvelopeError is why a present envelope was not read; no raise is then
	// proposed.
	EnvelopeError string   `json:"envelope_error,omitempty"`
	Figures       []Figure `json:"figures,omitempty"`
	Raises        []Raise  `json:"raises,omitempty"`
	// Next is each warning's next move, by job: the speed work first, then the
	// raise the envelope allows or the plain word that only speed work is left.
	Next map[string]string `json:"next,omitempty"`
}

// Rule is the warning rule's numbers as a reading applied them: the window
// and horizon in days, the fraction, and "defaults" or "envelope".
type Rule struct {
	WindowDays  int     `json:"window_days"`
	HorizonDays int     `json:"horizon_days"`
	Fraction    float64 `json:"fraction"`
	Source      string  `json:"source"`
}

// Warnings is the figures whose warning holds.
func (r Report) Warnings() []Figure {
	var out []Figure
	for _, f := range r.Figures {
		if f.Warning {
			out = append(out, f)
		}
	}
	return out
}

// Paths the reading reads in the checkout.
const (
	configRelPath   = ".abcd/config.json"
	workflowsRelDir = ".github/workflows"
	rulesetsRelDir  = ".abcd/work/rulesets"
	maxReadBytes    = 1 << 20
	// maxRunsRead bounds how many runs' jobs one reading asks for.
	maxRunsRead = 60
)

// CacheRelPath is the local tier's copy of the last reading, which the bare
// board reads while the warning holds. The forge keeps the series; abcd stores
// none, only this one reading (dcn-2612070904135095).
const CacheRelPath = ".abcd/.work.local/ci-limits.json"

var workflowNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}\.ya?ml$`)

// Read takes one reading at the checkout root, asking forge, on branch, the
// default branch. With no scheduled workflow named, no workflow file, no test
// job with a cap, no forge answer or no passed runs, the report says so in
// Unread and carries no figure.
func Read(ctx context.Context, root, branch string, forge Forge, now time.Time) Report {
	rep := read(ctx, root, branch, forge, now)
	// A reason can carry a path under the home folder (a forge error, a file
	// that would not read); it is redacted before it is printed, kept or put
	// in --json, as the front doors' stderr lines are.
	rep.Unread = fsutil.RedactHome(rep.Unread)
	rep.EnvelopeError = fsutil.RedactHome(rep.EnvelopeError)
	return rep
}

// read is Read before its reasons are redacted.
func read(ctx context.Context, root, branch string, forge Forge, now time.Time) Report {
	rep := Report{ReadAt: now.UTC(), Branch: branch}
	workflow, err := scheduledWorkflow(root)
	if err != nil {
		rep.Unread = err.Error()
		return rep
	}
	rep.Workflow = workflow
	if branch == "" {
		rep.Unread = "the default branch is not known, so no run is read"
		return rep
	}
	data, err := readIn(root, path.Join(workflowsRelDir, workflow))
	if err != nil {
		rep.Unread = fmt.Sprintf("%s cannot be read: %v", path.Join(workflowsRelDir, workflow), err)
		return rep
	}
	limits, err := readLimits(data)
	if err != nil {
		rep.Unread = err.Error()
		return rep
	}
	if len(limits) == 0 {
		rep.Unread = "the workflow " + workflow + " holds no test job with a cap above the short gates', so nothing is measured"
		return rep
	}
	env, err := readEnvelope(root)
	if err != nil {
		rep.EnvelopeError = err.Error()
	}
	rep.Envelope = env != nil
	rep.QueueMinutes = queueMinutes(root)
	p := env.Params(Defaults)
	rep.Rule = Rule{WindowDays: int(p.Window.Hours() / 24), HorizonDays: int(p.Horizon.Hours() / 24), Fraction: p.Fraction, Source: "defaults"}
	if env != nil {
		rep.Rule.Source = "envelope"
		rep.QueueCeilingMinutes = env.QueueCeiling()
	}
	since := now.Add(-p.Window)
	if forge == nil {
		rep.Unread = "no forge to ask, so no run is read"
		return rep
	}
	runs, truncated, err := forge.Runs(ctx, workflow, branch, since)
	if err != nil {
		rep.Unread = "the forge's runs were not read: " + err.Error()
		return rep
	}
	rep.Truncated = truncated
	var counted []Run
	for _, r := range runs {
		if isCounted(r, branch, since) {
			counted = append(counted, r)
		}
	}
	counted = spread(counted, maxRunsRead)
	if len(counted) == 0 {
		rep.Unread = "no passed run of " + workflow + " on " + branch + " in the window, so nothing is measured"
		return rep
	}
	samples, err := readSamples(counted, branch, since, func(r Run) ([]Job, error) { return forge.Jobs(ctx, r.ID) })
	if err != nil {
		rep.Unread = "a run's jobs were not read: " + err.Error()
		return rep
	}
	for _, l := range limits {
		f := evaluate(l, samples, now, p)
		if f.Runs == 0 {
			continue
		}
		rep.Figures = append(rep.Figures, f)
		if !f.Warning {
			continue
		}
		if rep.Next == nil {
			rep.Next = map[string]string{}
		}
		speed := "speed work first: a shard, or a job of its own, for the slowest package"
		if env == nil && rep.EnvelopeError != "" {
			rep.Next[f.Job] = speed + "; no raise is proposed: the envelope could not be read (" + EnvelopeRelPath + ")"
			continue
		}
		if env == nil {
			rep.Next[f.Job] = speed + "; no raise is proposed while no envelope is set (" + EnvelopeRelPath + ")"
			continue
		}
		r, why := propose(f, l, env, rep.QueueMinutes)
		if r == nil {
			rep.Next[f.Job] = speed + "; " + why
			continue
		}
		rep.Raises = append(rep.Raises, *r)
		rep.Next[f.Job] = speed + "; then the prepared raise, which only the person applies: " + raiseWords(*r)
	}
	if len(rep.Figures) == 0 {
		rep.Unread = "no passed run measured a test job with a cap, so nothing is measured"
	}
	return rep
}

// spread keeps at most n of runs, oldest first, taken evenly across them, so a
// window crowded with queue entries is still read from its start to its end.
func spread(runs []Run, n int) []Run {
	sort.SliceStable(runs, func(i, k int) bool { return runs[i].CreatedAt.Before(runs[k].CreatedAt) })
	if len(runs) <= n {
		return runs
	}
	out := make([]Run, 0, n)
	for i := range n {
		out = append(out, runs[i*(len(runs)-1)/(n-1)])
	}
	return out
}

// raiseWords words a prepared raise in its fixed order.
func raiseWords(r Raise) string {
	s := fmt.Sprintf("the %s's cap from %d to %d minutes", r.Job, r.JobCapFrom, r.JobCapTo)
	if r.QueueTo > 0 {
		s = fmt.Sprintf("the merge queue's check timeout from %d to %d minutes first, then %s", r.QueueFrom, r.QueueTo, s)
	}
	if r.Cut {
		s += ", cut at the ceiling"
	}
	return s
}

// scheduledWorkflow is the workflow the checkout's configuration names as its
// scheduled workflow (status.scheduled_workflow).
func scheduledWorkflow(root string) (string, error) {
	data, err := readIn(root, configRelPath)
	if err != nil {
		return "", errors.New("the configuration names no scheduled workflow (status.scheduled_workflow in " + configRelPath + "), so no run is read")
	}
	var cfg struct {
		Status struct {
			Workflow string `json:"scheduled_workflow"`
		} `json:"status"`
	}
	if json.Unmarshal(data, &cfg) != nil || cfg.Status.Workflow == "" {
		return "", errors.New("the configuration names no scheduled workflow (status.scheduled_workflow in " + configRelPath + "), so no run is read")
	}
	if !workflowNameRe.MatchString(cfg.Status.Workflow) {
		return "", errors.New("status.scheduled_workflow is not the file name of a workflow, so no run is read")
	}
	return cfg.Status.Workflow, nil
}

// queueMinutes is the merge queue's check timeout the ruleset mirror records
// for the default branch, 0 when no mirror file names one.
func queueMinutes(root string) int {
	entries, err := os.ReadDir(path.Join(root, rulesetsRelDir))
	if err != nil {
		return 0
	}
	best := 0
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".json") || path.Join(rulesetsRelDir, name) == EnvelopeRelPath {
			continue
		}
		data, err := readIn(root, path.Join(rulesetsRelDir, name))
		if err != nil {
			continue
		}
		var rs struct {
			Rules []struct {
				Type       string `json:"type"`
				Parameters struct {
					Timeout int `json:"check_response_timeout_minutes"`
				} `json:"parameters"`
			} `json:"rules"`
		}
		if json.Unmarshal(data, &rs) != nil {
			continue
		}
		for _, r := range rs.Rules {
			if r.Type == "merge_queue" && r.Parameters.Timeout > best {
				best = r.Parameters.Timeout
			}
		}
	}
	return best
}

// readIn reads rel under root, refusing an escape and a non-regular file.
func readIn(root, rel string) ([]byte, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return fsutil.ReadGuardedInRoot(r, rel, maxReadBytes)
}

// WriteCache keeps rep in the local tier for the bare board, readable by its
// owner alone.
func WriteCache(root string, rep Report) error {
	data, err := json.Marshal(rep)
	if err != nil {
		return err
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer r.Close()
	if err := r.MkdirAll(path.Dir(CacheRelPath), 0o755); err != nil {
		return err
	}
	return fsutil.WriteFileAtomicInRoot(r, CacheRelPath, data, 0o600)
}

// ReadCache reads the kept reading; nil and no error when none is kept.
func ReadCache(root string) (*Report, error) {
	data, err := readIn(root, CacheRelPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rep Report
	if err := jsonstrict.Decode(data, &rep); err != nil {
		return nil, fmt.Errorf("%s does not parse: %v", CacheRelPath, err)
	}
	// The kept file sits in the local tier, where anything that writes there
	// can plant one, so its names are held to the shape a reading writes.
	for _, f := range rep.Figures {
		if f.Limit != "watchdog" && f.Limit != "job cap" {
			return nil, fmt.Errorf("%s names a limit that is neither the watchdog nor a job cap", CacheRelPath)
		}
		if !plainJobName(f.Job) {
			return nil, fmt.Errorf("%s names a job that is not a plain name of at most %d bytes", CacheRelPath, maxJobName)
		}
	}
	for _, r := range rep.Raises {
		if !plainJobName(r.Job) {
			return nil, fmt.Errorf("%s names a job that is not a plain name of at most %d bytes", CacheRelPath, maxJobName)
		}
	}
	return &rep, nil
}

// maxJobName bounds a job's name in a kept reading, as the forge's reader
// bounds it.
const maxJobName = 256

// plainJobName reports whether s is a job's name a reading could have
// written: not empty, at most maxJobName bytes, valid UTF-8, no control byte.
func plainJobName(s string) bool {
	if s == "" || len(s) > maxJobName || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
