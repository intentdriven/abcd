package matrix

// handback.go takes a run's made copies on to their judging (spc-2610161949559050
// step 8): a code task's copies to the reviewer cells as self-contained blinded
// requests, whose answers are scored and recorded (recordReviews), and a
// writing task's copies to its judging packet, drawn with what would sign each
// copy withheld (drawJudging, writeJudging), whose session verdicts are then
// validated and recorded (recordVerdicts). Each is the host's to carry: a host
// reviewer cell's request is handed to a fresh host sub-agent, and a judging
// packet to the person's judging session. A runner reviewer cell's request is
// answered by its own runner when abcd lab matrix launch asks it (judge.go),
// as a runner builder cell's copy is made.
//
// A code task's repeats past its pilot are sized here too (SizeRepeats, spec
// step 13): once every pilot copy holds its trial, each builder cell is handed
// off the copies the power estimate asks of it, within repeats.max and the
// spending cap's remainder, before any review of the task is drawn.

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// ReviewHandOff is one reviewer cell's request about one copy: the opaque
// label the copy goes under, the request's text, and whether the host carries
// it (a host reviewer cell's) or its launch asks its own runner (a runner's).
type ReviewHandOff struct {
	Reviewer string       `json:"reviewer"`
	Label    string       `json:"label"`
	State    HandOffState `json:"state"`
	Request  string       `json:"request"`
	// Reason is how a runner reviewer's answer came out where its launch
	// recorded it: launched, answered or failed and why.
	Reason string `json:"reason,omitempty"`
}

// reviewAskRel is a code task's pending review in its run's directory: the
// copies under their labels, and each label's request.
func reviewAskRel(run, task, name string) string { return run + "/review/" + task + "/" + name }

// reviewAsked is a code task's review as the run asked for it.
type reviewAsked struct {
	SchemaVersion int            `json:"schema_version"`
	Run           string         `json:"run"`
	Task          string         `json:"task"`
	Copies        []ReviewedCopy `json:"copies"`
	Requests      []string       `json:"requests"`
	// Apart is every copy handed to no reviewer, and why: one a reviewer cannot
	// be shown whole, and, in an experiment's own draw, one no request could be
	// made for, over which a draw made by hand is refused instead.
	Apart []ApartCopy `json:"apart,omitempty"`
}

// ApartCopy is a copy its checks judged and no reviewer is asked about.
type ApartCopy struct {
	Key    TrialKey `json:"key"`
	Reason string   `json:"reason"`
}

// ReviewLeftOut is each copy of task the drawn review hands to no reviewer,
// and why.
func ReviewLeftOut(repoRoot, labID, run, task string) ([]ApartCopy, error) {
	proc, err := lab.OpenProcedure(repoRoot, labID)
	if err != nil {
		return nil, err
	}
	defer proc.Close()
	a, _, err := readAsked(proc, run, task)
	return a.Apart, err
}

// ReviewRequests assembles, once, a blinded request for each of code task's
// copies the hidden tests judged (passed or failed, never one set apart), each
// from the frozen tree and the copy's clone read as data, under a fresh opaque
// label, and records them with the copies' known truth. Every reviewer cell
// is handed every request. A task asked for already is returned as it was
// asked. It holds the run's sizing lock while it draws, so no copy is handed
// off past the pilot (SizeRepeats) while the review is drawn from the copies
// there are.
func ReviewRequests(repoRoot, home, labID, run, task string) ([]ReviewHandOff, error) {
	if !runIDRe.MatchString(run) || !validID(task) {
		return nil, fmt.Errorf("%q and %q are not a run and a task", clip(run), clip(task))
	}
	proc, err := lab.OpenProcedureAs(repoRoot, labID, byHand)
	if err != nil {
		return nil, err
	}
	defer proc.Close()
	if _, _, err := readRun(proc, run); err != nil {
		return nil, err
	}
	var out []ReviewHandOff
	err = proc.WithStateLock(sizingLock(run), sizingLockWait, func() error {
		var err error
		out, err = reviewRequests(context.Background(), proc, repoRoot, home, run, task, false)
		return err
	})
	if errors.Is(err, fsutil.ErrLockContention) {
		return nil, fmt.Errorf("a sizing of the run %s has held its copies for %s, so the review of %s is not drawn: %w", run, sizingLockWait, task, err)
	}
	return out, err
}

// reviewRequests is ReviewRequests once it holds the run's sizing lock. unasked
// says an experiment's launch draws it, with nobody there to act on a refusal:
// a copy no request can be made for is kept apart with its reason, a task with
// none to ask about is drawn empty, and no copy is seeded, since the plan the
// person said yes to prices one reading of each try.
func reviewRequests(ctx context.Context, proc *lab.Procedure, repoRoot, home, run, task string, unasked bool) ([]ReviewHandOff, error) {
	rec, d, err := readRun(proc, run)
	if err != nil {
		return nil, err
	}
	var decl Task
	for _, t := range d.Tasks {
		if t.ID == task {
			decl = t
		}
	}
	if decl.Kind != KindCode {
		return nil, fmt.Errorf("the run declares no code task %s", task)
	}
	if raw, err := proc.ReadState(reviewAskRel(run, task, "asked.json")); err == nil {
		var a reviewAsked
		if err := jsonstrict.Decode(raw, &a); err != nil || a.Run != run || a.Task != task || len(a.Requests) != len(a.Copies) {
			return nil, fmt.Errorf("the review asked of %s does not read as its own", task)
		}
		return reviewHandOffs(proc, rec, a)
	}
	// No hand finishes an experiment's copy later, so none holds its draw up.
	if !unasked {
		if err := awaitHost(proc, run, task, "its review"); err != nil {
			return nil, err
		}
	}
	trials, err := readTrials(proc, run, run+"/trials")
	if err != nil {
		return nil, err
	}
	var judged []TrialRecord
	for _, t := range trials {
		// A copy that changed nothing has nothing to review.
		if t.Key.Task == task && t.Score != nil && !t.changedNothing() && (t.Status == StatusPassed || t.Status == StatusFailed) {
			judged = append(judged, t)
		}
	}
	if len(judged) == 0 && !unasked {
		return nil, fmt.Errorf("the code task %s has no copy its checks judged and that changed anything, so there is nothing to review", task)
	}
	reviewed := false
	for _, p := range rec.Cells {
		reviewed = reviewed || p.Role == RoleReviewer
	}
	if !reviewed {
		return nil, fmt.Errorf("the run pins no reviewer cell, so there is no review of %s to draw", task)
	}
	// The seeded copies are made first, each recorded as it is proved, so a
	// draw cut short resumes from them, and their labels are taken before the
	// copies' own are drawn.
	taken := map[string]bool{}
	var seeds []seedRecord
	if !unasked {
		if seeds, err = seedTask(proc, repoRoot, home, rec, decl, judged, taken); err != nil {
			return nil, fmt.Errorf("the review of %s is not drawn: %w", task, err)
		}
	}
	labels := make([]string, len(judged))
	for i := range labels {
		if labels[i], err = mintLabelApart(taken); err != nil {
			return nil, err
		}
		taken[labels[i]] = true
	}
	a := reviewAsked{SchemaVersion: ReviewSchema, Run: run, Task: task, Copies: []ReviewedCopy{}, Requests: []string{}}
	apart := func(key TrialKey, reason string) {
		reason = clipTo(termsafe.SanitizeLine(reason), maxReasonBytes)
		if err := screen(repoRoot, []screened{{lab.StateFile{Rel: reviewAskRel(run, task, "asked.json")}, []byte(reason)}}); err != nil {
			reason = "no request could be made for it, for a reason the secret screen refuses"
		}
		a.Apart = append(a.Apart, ApartCopy{Key: key, Reason: reason})
	}
	store := cloneStore(home, rec.RootSHA)
	var files []lab.StateFile
	// Each request is screened on its own as well as in asked.json, so a
	// refusal names the copy's label and not only the record holding it.
	var screens []screened
	for i, t := range judged {
		alias, err := readAlias(proc, run, t.Key)
		if err != nil {
			return nil, err
		}
		actx, cancel := context.WithTimeout(ctx, complianceDeadline)
		req, man, err := assembleReview(actx, reviewInputs{RepoRoot: repoRoot, Frozen: rec.FrozenCommit,
			Dir: cloneDir(store, run, alias), Store: store, Run: run, Label: labels[i]})
		cancel()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		// A verdict on the part shown would count as a review of the try.
		if why := man.unshown(); why != "" {
			apart(t.Key, why)
			continue
		}
		if errors.Is(err, errNothingShown) {
			apart(t.Key, err.Error())
			continue
		}
		// A declared check runs on an export that leaves the same paths out.
		if t.CheckUsed() == ScoredByDeclaredCheck {
			man.IgnoredPaths = 0
		}
		if err != nil && unasked {
			apart(t.Key, err.Error())
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("copy %s's review request is not assembled: %w", t.Key, err)
		}
		body, err := encodeReviewRequest(req)
		if err != nil {
			return nil, err
		}
		mb, err := json.Marshal(man)
		if err != nil {
			return nil, err
		}
		own := []screened{{lab.StateFile{Rel: reviewAskRel(run, task, "request-"+labels[i]), Data: body}, body},
			{lab.StateFile{Rel: reviewAskRel(run, task, "manifest-"+labels[i]+".json"), Data: mb}, mb}}
		if unasked {
			var refusal *screenRefusal
			if err := screen(repoRoot, own); errors.As(err, &refusal) {
				apart(t.Key, "its change is refused by the secret screen, so it was handed to no reviewer")
				continue
			} else if err != nil {
				return nil, fmt.Errorf("the review of %s is not drawn: %w", task, err)
			}
		}
		truth := TruthFailing
		if t.Status == StatusPassed {
			truth = TruthPassing
		}
		a.Copies = append(a.Copies, ReviewedCopy{Label: labels[i], Key: t.Key, Truth: truth, IgnoredPaths: man.IgnoredPaths})
		a.Requests = append(a.Requests, string(body))
		files = append(files, own[1].StateFile)
		screens = append(screens, own[0])
	}
	// A seeded copy keeps its source copy's key, and is asked about under a
	// label of its own like any copy.
	for _, sd := range seeds {
		if !sd.Seeded {
			continue
		}
		mb, err := json.Marshal(sd.Manifest)
		if err != nil {
			return nil, err
		}
		a.Copies = append(a.Copies, ReviewedCopy{Label: sd.Label, Key: sd.Source, Truth: TruthSeeded})
		a.Requests = append(a.Requests, sd.Request)
		files = append(files, lab.StateFile{Rel: reviewAskRel(run, task, "manifest-"+sd.Label+".json"), Data: mb})
		screens = append(screens, screened{lab.StateFile{Rel: reviewAskRel(run, task, "request-"+sd.Label), Data: []byte(sd.Request)}, []byte(sd.Request)})
	}
	// The copies are put in the order of their labels, which are drawn at
	// random, so a request's place says nothing of whose copy it is.
	order := make([]int, len(a.Copies))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool { return a.Copies[order[i]].Label < a.Copies[order[j]].Label })
	shuffled := reviewAsked{SchemaVersion: a.SchemaVersion, Run: run, Task: task, Copies: []ReviewedCopy{}, Requests: []string{}, Apart: a.Apart}
	for _, i := range order {
		shuffled.Copies = append(shuffled.Copies, a.Copies[i])
		shuffled.Requests = append(shuffled.Requests, a.Requests[i])
	}
	data, err := encodeCheck(shuffled)
	if err != nil {
		return nil, err
	}
	files = append(files, lab.StateFile{Rel: reviewAskRel(run, task, "asked.json"), Data: data})
	// A request is a copy's words, and it is stored here and handed to every
	// reviewer cell, a provider's among them, so it passes the secret screen
	// first, as a trial does: one refusal draws nothing.
	for _, f := range files {
		screens = append(screens, screened{f, f.Data})
	}
	if err := screen(repoRoot, screens); err != nil {
		return nil, fmt.Errorf("the review of %s is not drawn: %w", task, err)
	}
	if err := proc.WriteStates(files...); err != nil {
		return nil, err
	}
	return reviewHandOffs(proc, rec, shuffled)
}

// reviewHandOffs is every reviewer cell's request about every copy asked.
func reviewHandOffs(proc stateReader, rec RunRecord, a reviewAsked) ([]ReviewHandOff, error) {
	var out []ReviewHandOff
	for _, p := range rec.Cells {
		if p.Role != RoleReviewer {
			continue
		}
		for i, c := range a.Copies {
			h := ReviewHandOff{Reviewer: p.Cell, Label: c.Label, State: HandOffWaiting, Request: a.Requests[i]}
			if p.Source != SourceHost {
				h.State = HandOffAwaitingRunner
				call, err := readJudgeCall(proc, rec.RunID, RoleReviewer, a.Task, p.Cell, c.Label)
				if err != nil {
					return nil, err
				}
				if call != nil {
					h.State, h.Reason = HandOffLaunched, string(call.State)+": "+call.Reason
				}
			}
			out = append(out, h)
		}
	}
	return out, nil
}

// RecordReviewAnswers reads each host reviewer cell's answer about each label
// it was asked about (answers[reviewer][label]), each as untrusted input, and
// records the reviews, once, scored first: one answer that does not validate
// records nothing. An answer from a runner reviewer cell is refused, since the
// host never stands in for a runner.
func RecordReviewAnswers(repoRoot, labID, run, task string, answers map[string]map[string][]byte) (int, error) {
	if !runIDRe.MatchString(run) || !validID(task) {
		return 0, fmt.Errorf("%q and %q are not a run and a task", clip(run), clip(task))
	}
	proc, err := lab.OpenProcedureAs(repoRoot, labID, byHand)
	if err != nil {
		return 0, err
	}
	rec, _, err := readRun(proc, run)
	var a reviewAsked
	if err == nil {
		var raw []byte
		if raw, err = proc.ReadState(reviewAskRel(run, task, "asked.json")); err == nil {
			if derr := jsonstrict.Decode(raw, &a); derr != nil || a.Run != run || a.Task != task {
				err = fmt.Errorf("the review asked of %s does not read as its own", task)
			}
		}
	}
	proc.Close()
	if err != nil {
		return 0, fmt.Errorf("the reviews of %s are not recorded: %w", task, err)
	}
	labels := map[string]bool{}
	for _, c := range a.Copies {
		labels[c.Label] = true
	}
	cells := map[string]CellPin{}
	for _, p := range rec.Cells {
		if p.Role == RoleReviewer {
			cells[p.Cell] = p
		}
	}
	reviewers := make([]string, 0, len(answers))
	for r := range answers {
		reviewers = append(reviewers, r)
	}
	sort.Strings(reviewers)
	var verdicts []ReviewVerdict
	for _, r := range reviewers {
		p, ok := cells[r]
		switch {
		case !ok:
			return 0, fmt.Errorf("the run pins no reviewer cell %s", clip(r))
		case p.Source != SourceHost:
			return 0, fmt.Errorf("the reviewer cell %s runs on %s, and the host never answers for a runner", r, p.Source)
		}
		ls := make([]string, 0, len(answers[r]))
		for l := range answers[r] {
			ls = append(ls, l)
		}
		sort.Strings(ls)
		for _, l := range ls {
			if !labels[l] {
				return 0, fmt.Errorf("the reviewer %s answered about %s, which the review never asked about", r, clip(l))
			}
			v, err := parseReviewAnswer(answers[r][l], r, l)
			if err != nil {
				return 0, fmt.Errorf("the reviewer %s's answer about %s: %w", r, l, err)
			}
			verdicts = append(verdicts, v)
		}
	}
	if len(verdicts) == 0 {
		return 0, errors.New("no answer was given, so no review is recorded")
	}
	return len(verdicts), recordReviews(repoRoot, labID, run, task, a.Copies, verdicts)
}

// declares reports whether d declares task id of kind.
func declares(d Declaration, id string, kind TaskKind) bool {
	for _, t := range d.Tasks {
		if t.ID == id {
			return t.Kind == kind
		}
	}
	return false
}

// DrawWriting draws writing task's judging from its made copies, once, and
// writes the packet and the key beside the run's record: every copy's text is
// read as the run kept it, its alias withheld with every other name that
// could sign it (the run's checkout, its clone store, the copy's clone, every
// task, cell, route and model, and every maker), and its sources are read from
// the frozen commit. good and bad are the calibration examples the person
// gives, and judges how many subsets to draw.
func DrawWriting(repoRoot, home, labID, run, task, good, bad string, judges int) (JudgingPacket, JudgingKey, error) {
	if !runIDRe.MatchString(run) || !validID(task) {
		return JudgingPacket{}, JudgingKey{}, fmt.Errorf("%q and %q are not a run and a task", clip(run), clip(task))
	}
	proc, err := lab.OpenProcedure(repoRoot, labID)
	if err != nil {
		return JudgingPacket{}, JudgingKey{}, err
	}
	rec, d, err := readRun(proc, run)
	var in judgingInputs
	if err == nil {
		in, err = writingInputsOf(proc, repoRoot, home, rec, d, task)
	}
	proc.Close()
	if err != nil {
		return JudgingPacket{}, JudgingKey{}, err
	}
	in.Good, in.Bad, in.Judges = good, bad, judges
	var seed [32]byte
	if _, err := rand.Read(seed[:]); err != nil {
		return JudgingPacket{}, JudgingKey{}, err
	}
	p, k, err := drawJudging(in, seed)
	if err != nil {
		return JudgingPacket{}, JudgingKey{}, err
	}
	return p, k, writeJudging(repoRoot, labID, p, k)
}

// writingInputsOf is the judging inputs of writing task id of run rec: every
// made, compliant copy's kept text and alias, and the sources at the frozen
// commit.
func writingInputsOf(proc *lab.Procedure, repoRoot, home string, rec RunRecord, d Declaration, id string) (judgingInputs, error) {
	var task *Task
	var tasks []string
	for i := range d.Tasks {
		tasks = append(tasks, d.Tasks[i].ID)
		if d.Tasks[i].ID == id {
			task = &d.Tasks[i]
		}
	}
	if task == nil || task.Kind != KindWriting {
		return judgingInputs{}, fmt.Errorf("the run declares no writing task %s", id)
	}
	if err := awaitHost(proc, rec.RunID, id, "its judging"); err != nil {
		return judgingInputs{}, err
	}
	trials, err := readTrials(proc, rec.RunID, rec.RunID+"/trials")
	if err != nil {
		return judgingInputs{}, err
	}
	in := judgingInputs{Run: rec.RunID, Task: *task, Tasks: tasks, Cells: rec.Cells, RepoRoot: repoRoot,
		Store: cloneStore(home, rec.RootSHA), GuestsMayJudge: d.Judging.GuestsMayJudge}
	for _, t := range trials {
		if t.Key.Task != id || t.Status != StatusPassed {
			continue
		}
		text, err := proc.ReadState(writingRel(rec.RunID, t.Key))
		if err != nil {
			return judgingInputs{}, fmt.Errorf("copy %s's text is not kept: %w", t.Key, err)
		}
		alias, err := readAlias(proc, rec.RunID, t.Key)
		if err != nil {
			return judgingInputs{}, err
		}
		in.Copies = append(in.Copies, writingCopy{Key: t.Key, Alias: alias, Text: string(text)})
	}
	ctx, cancel := context.WithTimeout(context.Background(), complianceDeadline)
	defer cancel()
	src, err := readFrozenMaterial(ctx, repoRoot, rec.FrozenCommit, task.Source)
	if err != nil {
		return judgingInputs{}, fmt.Errorf("the sources of %s could not be read at the frozen commit: %w", id, err)
	}
	for _, s := range task.Source {
		in.Sources = append(in.Sources, namedText{Name: s, Text: src[s]})
	}
	return in, nil
}

// RecordVerdicts validates a judging session's verdict file against the packet
// and key the run drew for task, and records it, once; host is the host's own
// GitHub login, whose rankings are reported apart as self-blinded, or "".
func RecordVerdicts(repoRoot, labID, run, task string, data []byte, host string) (JudgingResult, error) {
	return recordVerdicts(repoRoot, labID, run, task, data, host)
}

// SizingState is where a code task's repeats past its pilot stand.
type SizingState string

const (
	// SizingSized: the task's repeats are sized and the sizing recorded, and
	// every copy it sized is handed off.
	SizingSized SizingState = "sized"
	// SizingAwaitingPilot: a pilot copy of the task holds no trial yet, so its
	// repeats are not sized until each does.
	SizingAwaitingPilot SizingState = "awaiting_pilot"
	// SizingNotSized: the task's repeats stay at the pilot, and the note says
	// why: no smallest difference declared, no two cells compared, or a review
	// drawn from the pilot's copies already.
	SizingNotSized SizingState = "not_sized"
	// SizingHeld: another sizing, or a review's draw, held the run's sizing
	// lock past the wait, so this sizing did nothing. A sizing sizes, before
	// it lets go, any pilot that ended while it held the lock; a review's
	// draw sizes nothing, and a launch sizes the run again.
	SizingHeld SizingState = "held"
)

// What held a cell short of the repeats its power estimate asks for.
const (
	// HeldByMax: repeats.max, the most the person consented to.
	HeldByMax = "repeats.max"
	// HeldBySpendCap: the spending cap's remainder, at the cell's declared
	// cost per copy, after what the run spent and holds for its copies in
	// flight.
	HeldBySpendCap = "the spending cap's remainder"
	// HeldByUnreckoned: a metered cell whose copies' spend the run cannot
	// reckon against its cap (no cap, or a spend neither recorded nor
	// declared), so none is added.
	HeldByUnreckoned = "a spend the run cannot reckon"
	// HeldByRefused: the cell was refused before its copies started.
	HeldByRefused = "its cell was refused"
)

// heldByAll is every reason a cell's sizing can be held, and none.
var heldByAll = []string{"", HeldByMax, HeldBySpendCap, HeldByUnreckoned, HeldByRefused}

// sizingSchema is a sizing record's schema version.
const sizingSchema = 1

// sizingLockWait is how long a sizing, or a review's draw, waits for another
// to let go of the run's sizing lock: long enough for a review's draw, and
// for a sizing's last pass, which sizes the waiter's pilot.
var sizingLockWait = 30 * time.Second

// spendEpsilon absorbs a sum of declared costs a binary fraction cannot hold
// exactly, so a remainder that covers a copy to the cent is not read short.
const spendEpsilon = 1e-9

// sizingRel is a run's sizing record of a code task (task.json), or its lock.
func sizingRel(run, name string) string { return run + "/sizing/" + name }

// sizingLock is the run's sizing lock: held by a sizing and by a review's
// draw, so no copy is handed off past the pilot while a review is drawn from
// the copies there are.
func sizingLock(run string) string { return sizingRel(run, "run.lock") }

// CellSizing is one builder cell's repeats past the pilot.
type CellSizing struct {
	Cell string `json:"cell"`
	// Passed and Counted are the cell's pilot: its passes, and its attempts
	// that count (passes and failures).
	Passed  int `json:"passed"`
	Counted int `json:"counted"`
	// Needed is the attempts the power estimate asks of the cell; Repeats is
	// the repeats it is sized to, its pilot's among them; HeldBy is what held
	// it short of Needed, "" where nothing did.
	Needed  int    `json:"needed"`
	Repeats int    `json:"repeats"`
	HeldBy  string `json:"held_by,omitempty"`
}

// TaskSizing is how a code task's repeats past its pilot were sized
// (decision 8): from the pilot's pass rates by the power estimate, to detect
// the declared smallest difference, capped by repeats.max and by the spending
// cap's remainder. A sized task's record is written once, before any copy it
// sizes is handed off; Handed is the copies this call handed off, and no part
// of the record.
type TaskSizing struct {
	SchemaVersion int          `json:"schema_version"`
	Run           string       `json:"run"`
	Task          string       `json:"task"`
	State         SizingState  `json:"state"`
	MinDifference *float64     `json:"min_difference,omitempty"`
	Cells         []CellSizing `json:"cells"`
	Note          string       `json:"note"`
	Handed        []HandOff    `json:"handed,omitempty"`
}

// SizeRepeats sizes the repeats past the pilot of each of run's code tasks
// whose pilot is done, in the lab labID of the checkout at repoRoot, and
// hands off the copies it sizes, each in its own clone in the clone store
// under the account's home at home, as the run's start hands off the pilot's
// (Launcher.handOff): a host cell's for the host to make, a runner cell's
// awaiting its launch. Each builder cell is sized to the attempts the power
// estimate asks of it, from its pilot, to detect the declared smallest
// difference (neededRepeats), and never past repeats.max, which the person
// consented to; a metered cell is handed off only the copies the spending
// cap's remainder covers at its declared cost per copy, one cell at a time in
// turn, so the cells stay level as far as the remainder goes. A task is sized
// once, its record written before its copies are handed off, so a sizing cut
// short hands off the rest when asked again and never sizes twice. It holds
// the run's sizing lock throughout, so two hand-backs ending the same pilot
// size it once, and before it lets go reads the run's trials again and sizes
// once more any pilot that ended meanwhile, whose own hand-back may have given
// up waiting. One that finds the lock held past its wait sizes nothing and
// says so (SizingHeld); a launch sizes the run again. Every code task is
// answered: sized, awaiting its pilot, held, or not sized and why.
func SizeRepeats(repoRoot, home, labID, run string) ([]TaskSizing, error) {
	if !runIDRe.MatchString(run) {
		return nil, fmt.Errorf("%q is not a run id", clip(run))
	}
	if !filepath.IsAbs(home) {
		return nil, errors.New("the account's home, which holds the clone store, is not an absolute path")
	}
	proc, err := lab.OpenProcedure(repoRoot, labID)
	if err != nil {
		return nil, err
	}
	defer proc.Close()
	// The run is read before its lock is taken, so a lock is only ever made
	// beside a run that is recorded.
	if _, _, err := readRun(proc, run); err != nil {
		return nil, err
	}
	var out []TaskSizing
	ran := false
	err = proc.WithStateLock(sizingLock(run), sizingLockWait, func() error {
		ran = true
		var err error
		out, err = sizePasses(proc, &Launcher{RepoRoot: repoRoot, Home: home}, run)
		return err
	})
	if !ran && errors.Is(err, fsutil.ErrLockContention) {
		// A sizing holding the lock sizes this caller's pilot before it lets
		// go (sizePasses), but a review's draw sizes nothing, so the caller
		// is told where the sizing is asked again. Its hand-back is not
		// refused: its trial is written, and waiting refuses nothing.
		_, d, rerr := readRun(proc, run)
		if rerr != nil {
			return nil, rerr
		}
		for _, task := range d.Tasks {
			if task.Kind == KindCode {
				out = append(out, TaskSizing{SchemaVersion: sizingSchema, Run: run, Task: task.ID, State: SizingHeld, Cells: []CellSizing{},
					Note: fmt.Sprintf("another sizing or a review draw of the run held its sizing for %s, so this sizes nothing of %s; "+
						"abcd lab matrix launch sizes the run again", sizingLockWait, task.ID)})
			}
		}
		return out, nil
	}
	return out, err
}

// maxSizingPasses bounds how often one sizing reads the run again for pilots
// that ended while it held the lock; past it, the hand-backs that ended them
// size them, or a launch does.
const maxSizingPasses = 4

// sizePasses sizes the run (sizeLocked) until a pass ends with the trials it
// began from, so a pilot ended by a hand-back that waited on the lock, and
// may have given up waiting, is sized before the lock is let go. Each task is
// answered once, with every copy any pass handed off.
func sizePasses(proc *lab.Procedure, l *Launcher, run string) ([]TaskSizing, error) {
	var out []TaskSizing
	at := map[string]int{}
	for pass := 0; pass < maxSizingPasses; pass++ {
		before, err := readTrials(proc, run, run+"/trials")
		if err != nil {
			return out, err
		}
		got, err := sizeLocked(proc, l, run)
		for _, s := range got {
			i, seen := at[s.Task]
			if !seen {
				at[s.Task] = len(out)
				out = append(out, s)
				continue
			}
			s.Handed = append(out[i].Handed, s.Handed...)
			out[i] = s
		}
		if err != nil {
			return out, err
		}
		afterSizingPass()
		now, err := readTrials(proc, run, run+"/trials")
		if err != nil {
			return out, err
		}
		if len(now) == len(before) {
			break
		}
	}
	return out, nil
}

// afterSizingPass is called once each pass of a sizing is done, before the
// run's trials are read again; a test hooks it to end a pilot mid-sizing.
var afterSizingPass = func() {}

// sizeLocked is SizeRepeats once it holds the run's sizing lock.
func sizeLocked(proc *lab.Procedure, l *Launcher, run string) ([]TaskSizing, error) {
	rec, d, err := readRun(proc, run)
	if err != nil {
		return nil, err
	}
	// The clone store is keyed on the run's root commit, so the run must be
	// keyed on its lab's before any clone in it is made or deleted.
	if rec.RootSHA != proc.Entry().RootSHA {
		return nil, fmt.Errorf("the run %s is keyed on another repository's root commit than its lab, so it is not sized", run)
	}
	handed, err := readHandOffs(proc, run)
	if err != nil {
		return nil, err
	}
	trials, err := readTrials(proc, run, run+"/trials")
	if err != nil {
		return nil, err
	}
	sz := sizer{proc: proc, l: l, rec: rec, d: d, byKey: map[TrialKey]HandOff{}, tried: map[TrialKey]TrialRecord{}}
	for _, h := range handed {
		sz.byKey[h.Key] = h
	}
	for _, t := range trials {
		sz.tried[t.Key] = t
	}
	for _, p := range rec.Cells {
		if p.Role == RoleBuilder {
			sz.builders = append(sz.builders, p)
		}
	}
	sz.perCopy = map[string]*Money{}
	for _, c := range d.Builders {
		sz.perCopy[c.ID] = c.CostPerCopy
	}
	calls, err := readJudgeCalls(proc, rec, d)
	if err != nil {
		return nil, err
	}
	kept, err := readSpending(proc, run)
	if err != nil {
		return nil, err
	}
	sz.left, sz.unreckoned = spendLeft(rec, d, trials, handed, calls, kept)
	// Every sizing recorded before is resumed first, so each metered copy it
	// still hands off is held against the remainder before a fresh task is
	// sized from it, whichever task the run declares first.
	got := map[string]TaskSizing{}
	var fresh []Task
	for _, task := range d.Tasks {
		if task.Kind != KindCode {
			continue
		}
		s, recorded, err := sz.recorded(task)
		if !recorded && err == nil {
			fresh = append(fresh, task)
			continue
		}
		got[task.ID] = s
		if err != nil {
			return inTaskOrder(d, got), err
		}
	}
	for _, task := range fresh {
		s, err := sz.task(task)
		got[task.ID] = s
		if err != nil {
			return inTaskOrder(d, got), err
		}
	}
	return inTaskOrder(d, got), nil
}

// inTaskOrder is the sizings in got in the order the run declares their tasks.
func inTaskOrder(d Declaration, got map[string]TaskSizing) []TaskSizing {
	var out []TaskSizing
	for _, task := range d.Tasks {
		if s, ok := got[task.ID]; ok {
			out = append(out, s)
		}
	}
	return out
}

// spendLeft is run rec's spending cap's remainder as a sizing reckons it: the
// cap, less what its trials spent and what the copies its launches began
// without a trial may spend (newSpendBudget), less each metered copy handed
// off and awaiting its runner at its cell's declared cost per copy, since its
// launch will spend that. unreckoned says why the remainder cannot be
// reckoned, "" where it can.
func spendLeft(rec RunRecord, d Declaration, trials []TrialRecord, handed []HandOff, calls []judgeCall, kept []spending) (left float64, unreckoned string) {
	if rec.SpendCap == nil {
		return 0, "the run names no spending cap"
	}
	b := newSpendBudget(rec, d, trials, handed, calls, kept)
	if b.unknown != "" {
		return 0, "the spend of " + b.unknown + " is neither recorded nor declared"
	}
	tried := map[TrialKey]bool{}
	for _, t := range trials {
		tried[t.Key] = true
	}
	left = rec.SpendCap.Amount - b.spent
	for _, h := range handed {
		if tried[h.Key] || !h.Source.Metered() || h.State != HandOffAwaitingRunner {
			continue
		}
		c := b.perCopy[h.Key.Cell]
		if c == nil {
			return 0, "copy " + h.Key.String() + " awaits its runner and its cell declares no cost_per_copy"
		}
		left -= c.Amount
	}
	return left, ""
}

// sizer sizes one run's code tasks in turn, the spending cap's remainder
// carried from each to the next.
type sizer struct {
	proc       *lab.Procedure
	l          *Launcher
	rec        RunRecord
	d          Declaration
	builders   []CellPin
	byKey      map[TrialKey]HandOff
	tried      map[TrialKey]TrialRecord
	perCopy    map[string]*Money
	left       float64
	unreckoned string
}

// recorded hands off the rest of task's sizing recorded before; recorded is
// false, with nothing done, where none is.
func (sz *sizer) recorded(task Task) (TaskSizing, bool, error) {
	run := sz.rec.RunID
	s := TaskSizing{SchemaVersion: sizingSchema, Run: run, Task: task.ID, Cells: []CellSizing{}}
	raw, err := sz.proc.ReadState(sizingRel(run, task.ID+".json"))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return s, false, nil
	case err != nil:
		return s, true, err
	}
	if err := jsonstrict.Decode(raw, &s); err != nil || s.SchemaVersion != sizingSchema || s.Run != run || s.Task != task.ID ||
		s.State != SizingSized || s.Handed != nil || len(s.Cells) > maxCells {
		return TaskSizing{Run: run, Task: task.ID}, true, fmt.Errorf("task %s's sizing record does not read as its own", task.ID)
	}
	for _, c := range s.Cells {
		if !slices.Contains(heldByAll, c.HeldBy) {
			return TaskSizing{Run: run, Task: task.ID}, true, fmt.Errorf("task %s's sizing record does not read as its own", task.ID)
		}
	}
	// A review drawn while the sizing still had copies to hand off was drawn
	// from the copies there were, once: a copy handed off past it would be
	// built and scored and never reviewed. The record is kept, as every
	// record is, and the rest of its copies are never handed off. A sizing
	// that handed off every copy it names was reviewed whole, and stays sized.
	if !sz.unhanded(task, s) {
		s, err = sz.handOff(task, s, true)
		return s, true, err
	}
	if _, err := sz.proc.ReadState(reviewAskRel(run, task.ID, "asked.json")); err == nil {
		s.State = SizingNotSized
		s.Note = "the review of " + task.ID + " was drawn before every copy its sizing names was handed off, and a review is drawn once, " +
			"from every copy, so no more copies are handed off; the cells show the sizing as it was recorded"
		return s, true, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return s, true, err
	}
	s, err = sz.handOff(task, s, true)
	return s, true, err
}

// unhanded reports whether sizing s names a copy of task past the pilot that
// has neither a hand-off nor a trial.
func (sz *sizer) unhanded(task Task, s TaskSizing) bool {
	for _, c := range s.Cells {
		for r := sz.d.Repeats.Pilot + 1; r <= c.Repeats && r <= MaxRepeats; r++ {
			key := TrialKey{Task: task.ID, Cell: c.Cell, Repeat: r}
			_, handed := sz.byKey[key]
			_, tried := sz.tried[key]
			if !handed && !tried {
				return true
			}
		}
	}
	return false
}

// task sizes task, which has no sizing recorded.
func (sz *sizer) task(task Task) (TaskSizing, error) {
	run := sz.rec.RunID
	s := TaskSizing{SchemaVersion: sizingSchema, Run: run, Task: task.ID, Cells: []CellSizing{}}
	pilot := sz.d.Repeats.Pilot
	var pending []string
	counts := make([]pilotCount, len(sz.builders))
	tops := make([]int, len(sz.builders))
	for i, p := range sz.builders {
		tops[i] = pilot
		for r := 1; r <= MaxRepeats; r++ {
			key := TrialKey{Task: task.ID, Cell: p.Cell, Repeat: r}
			h, handed := sz.byKey[key]
			t, tried := sz.tried[key]
			if !handed && !tried {
				if r <= pilot {
					pending = append(pending, key.String())
				}
				if r > pilot {
					break
				}
				continue
			}
			tops[i] = max(tops[i], r)
			switch {
			case tried && t.Passed():
				counts[i].passed++
				counts[i].counted++
			case tried && t.Failed():
				counts[i].counted++
			case tried:
			case h.State == HandOffRefused:
				counts[i].refused = true
			case h.State == HandOffInterrupted:
			default:
				pending = append(pending, key.String())
			}
		}
	}
	switch {
	case len(pending) > 0:
		s.State = SizingAwaitingPilot
		s.Note = fmt.Sprintf("%d copies of %s hold no trial yet (%s); its repeats past the pilot are sized once every copy handed off is back",
			len(pending), task.ID, strings.Join(pending, ", "))
		return s, nil
	case sz.d.Repeats.MinDifference == nil:
		s.State = SizingNotSized
		s.Note = "the run declares no repeats.min_difference, the smallest difference in pass rate that would change a choice, so " +
			task.ID + "'s repeats stay at the pilot and no comparison of it is ranked"
		return s, nil
	}
	if _, err := sz.proc.ReadState(reviewAskRel(run, task.ID, "asked.json")); err == nil {
		s.State = SizingNotSized
		s.Note = "the review of " + task.ID + " was drawn from the pilot's copies, and a review is drawn once, from every copy, so no copy is added past the pilot"
		return s, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return s, err
	}
	delta := *sz.d.Repeats.MinDifference
	need := neededRepeats(counts, delta)
	if slices.Max(need) == 0 {
		s.State = SizingNotSized
		s.Note = "no two of " + task.ID + "'s builder cells are compared on attempts that count, so the power estimate asks nothing past the pilot"
		return s, nil
	}
	s.State, s.MinDifference = SizingSized, &delta
	extra := make([]int, len(sz.builders))
	for i, p := range sz.builders {
		c := CellSizing{Cell: p.Cell, Passed: counts[i].passed, Counted: counts[i].counted, Needed: need[i], Repeats: tops[i]}
		if counts[i].refused {
			c.HeldBy = HeldByRefused
		} else if want := tops[i] + max(0, need[i]-counts[i].counted); want > sz.d.Repeats.Max {
			c.Repeats, c.HeldBy = max(tops[i], sz.d.Repeats.Max), HeldByMax
		} else {
			c.Repeats = want
		}
		extra[i] = c.Repeats - tops[i]
		s.Cells = append(s.Cells, c)
	}
	// A metered cell's copies are handed off one cell at a time in turn while
	// the remainder covers the next at its cell's declared cost.
	granted := make([]int, len(sz.builders))
	for i, p := range sz.builders {
		if !p.Source.Metered() || extra[i] == 0 {
			granted[i] = extra[i]
		}
	}
	for more := true; more; {
		more = false
		for i, p := range sz.builders {
			if granted[i] >= extra[i] || !p.Source.Metered() || sz.unreckoned != "" || sz.perCopy[p.Cell] == nil {
				continue
			}
			if cost := sz.perCopy[p.Cell].Amount; cost <= sz.left+spendEpsilon {
				sz.left -= cost
				granted[i]++
				more = true
			}
		}
	}
	var held []string
	for i, p := range sz.builders {
		if granted[i] == extra[i] {
			continue
		}
		c := &s.Cells[i]
		c.Repeats = tops[i] + granted[i]
		c.HeldBy = HeldBySpendCap
		switch {
		case sz.unreckoned != "":
			c.HeldBy = HeldByUnreckoned
			held = append(held, p.Cell+" is held at "+strconv.Itoa(c.Repeats)+": "+sz.unreckoned)
		case sz.perCopy[p.Cell] == nil:
			c.HeldBy = HeldByUnreckoned
			held = append(held, p.Cell+" is held at "+strconv.Itoa(c.Repeats)+": it spends and declares no cost_per_copy")
		default:
			held = append(held, fmt.Sprintf("%s is held at %d: the spending cap's remainder covers %d of its %d copies", p.Cell, c.Repeats, granted[i], extra[i]))
		}
	}
	s.Note = fmt.Sprintf("sized from the pilot to detect a difference of %.2f in pass rate, capped at repeats.max (%d)", delta, sz.d.Repeats.Max)
	if len(held) > 0 {
		s.Note += "; " + strings.Join(held, "; ")
	}
	data, err := encodeCheck(s)
	if err != nil {
		return s, err
	}
	if err := screen(sz.l.RepoRoot, []screened{{lab.StateFile{Rel: sizingRel(run, task.ID+".json"), Data: data}, data}}); err != nil {
		return s, err
	}
	if err := sz.proc.WriteState(sizingRel(run, task.ID+".json"), data); err != nil {
		return s, err
	}
	return sz.handOff(task, s, false)
}

// handOff hands off each copy sizing s sizes that is not handed off yet, in
// cell order and then by repeat. resumed is a sizing recorded before: each
// metered copy it hands off now is held against the remainder the next task
// is sized from. Its record is written, so a failure is marked as raised
// after a write.
func (sz *sizer) handOff(task Task, s TaskSizing, resumed bool) (TaskSizing, error) {
	run := sz.rec.RunID
	hidden, _, err := readHiddenRecord(sz.proc, run, task.ID)
	if err != nil {
		return s, afterWrite(err)
	}
	pins := map[string]CellPin{}
	for _, p := range sz.builders {
		pins[p.Cell] = p
	}
	store := cloneStore(sz.l.Home, sz.rec.RootSHA)
	for _, c := range s.Cells {
		pin, ok := pins[c.Cell]
		if !ok || c.Repeats > sz.d.Repeats.Max {
			return s, afterWrite(fmt.Errorf("task %s's sizing names cell %s at %d repeats, which the run does not pin at most %d", task.ID, c.Cell, c.Repeats, sz.d.Repeats.Max))
		}
		for r := sz.d.Repeats.Pilot + 1; r <= c.Repeats; r++ {
			key := TrialKey{Task: task.ID, Cell: c.Cell, Repeat: r}
			if _, ok := sz.byKey[key]; ok {
				continue
			}
			if _, ok := sz.tried[key]; ok {
				continue
			}
			if err := sz.dropLeftover(store, key); err != nil {
				return s, afterWrite(fmt.Errorf("task %s's repeats are sized and recorded, and copy %s is not handed off: %w; "+
					"its sizing hands off the rest when the run is sized again", task.ID, key, err))
			}
			h, err := sz.l.handOff(sz.rec, store, task, pin, key, hidden)
			if err != nil {
				return s, afterWrite(fmt.Errorf("task %s's repeats are sized and recorded, and copy %s is not handed off: %w; "+
					"its sizing hands off the rest when the run is sized again", task.ID, key, err))
			}
			sz.byKey[key] = h
			s.Handed = append(s.Handed, h)
			if resumed && pin.Source.Metered() && h.State == HandOffAwaitingRunner && sz.perCopy[pin.Cell] != nil {
				sz.left -= sz.perCopy[pin.Cell].Amount
			}
		}
	}
	return s, nil
}

// dropLeftover deletes the clone a sizing cut short left for copy key, which
// has no hand-off and no trial, so the copy is made afresh: its alias was
// recorded and its clone begun, and no copy was ever handed it, since its
// hand-off is written only once the clone is made and admitted. Only the
// clone at the alias the run records is deleted, under the run's folder in
// the clone store, which must be a real directory; a copy with no alias has
// no clone.
// The caller holds the run's sizing lock, and no other writer makes a copy
// past the pilot.
func (sz *sizer) dropLeftover(store string, key TrialKey) error {
	alias, err := readAlias(sz.proc, sz.rec.RunID, key)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return err
	}
	folder := filepath.Join(store, sz.rec.RunID)
	if _, err := os.Lstat(folder); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if !fsutil.IsRealDir(folder) {
		return fmt.Errorf("the run's folder in the clone store is not a real directory, so the clone a sizing cut short left for copy %s is kept", key)
	}
	dir := cloneDir(store, sz.rec.RunID, alias)
	if err := removeClone(dir); err != nil {
		return fmt.Errorf("the clone a sizing cut short left for copy %s could not be deleted: %w", key, err)
	}
	return nil
}
