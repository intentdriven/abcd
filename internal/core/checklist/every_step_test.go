package checklist_test

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/intentdriven/abcd/internal/core/checklist"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// every_step_test.go — a sweep of the changes a write makes: from each starting
// state, another program saves at one of the names right before one of the
// steps, and the run then finishes, fails further on, or dies, during the move
// or during its undo. It then asks whether each entry anyone saved can still be
// found on disk, and whether each file that is not at its own name is named, by
// this run or, being on record, by what comes next.
//
// It also fails looks and reads: each one the write makes, and each one made
// from the failing step of those ways back on, once and then from there to the
// end. Such a run has no other program in it, so nothing it says may be of one,
// and where it is refused a read still lists what it listed before.
//
// The package's tests run a selection: every starting state, every step of its
// write by name, every put-back of its longest way back, and every name before
// each of them, with one ending apiece, the endings taken in turn.
// ABCD_CHECKLIST_SWEEP=full runs the whole product instead, which takes several
// minutes.
//
// What it leaves out, so that a clean run is not taken for more than it is: it
// never saves over a folder or into the note inside one; it saves after a step
// has failed only before a put-back, and no step fails twice; it puts no link
// where a write would set one aside; it does not ask where a move's file
// stands before a stopped run is read again; and once another program has saved
// over the record, the files that were already there need not be named.
// way_back_test.go saves at moments of those kinds.

// sweepStates are the states the sweep writes from.
func sweepStates() map[string]func(*testing.T) string {
	states := map[string]func(*testing.T) string{
		"a list beside the folder": func(t *testing.T) string {
			root := newRepo(t)
			if err := checklist.WriteForTest(root, listAt("20", open("first", "First"))); err != nil {
				t.Fatal(err)
			}
			return root
		},
		"drop tips beside the folder": droppedRepo,
		"a list to move with drop tips": func(t *testing.T) string {
			return unmoved(t, droppedList(checklist.Dropped, tipA))
		},
		"what a stopped move left":                 savedAsTheMoveTakesIt,
		"a move killed after it took the old file": killedMove("mkdir"),
		// The folder stands, and what was taken is all in the list.
		"a move killed before it dropped what it took": killedMove(checklist.DropTakenStepForTest),
		"a move of drop tips killed before it dropped what it took": killedMoveOf(
			droppedList(checklist.Dropped, tipA), checklist.DropTakenStepForTest),
		"a drop made anew in the old name and its copy": droppedAnew,
		"an old list with a copy stamped later": func(t *testing.T) string {
			root := unmoved(t, listAt("10", open("first", "First")))
			plant(t, abs(root, mirrorRel), marshal(t, listAt("30", entry("first", "First", checklist.Done))))
			return root
		},
	}
	maps.Copy(states, movingFixtures())
	maps.Copy(states, stopFixtures())
	return states
}

// killedMove is what a move killed before the step at leaves.
func killedMove(at string) func(*testing.T) string {
	return killedMoveOf(listAt("10", entry("first", "First", checklist.Working)), at)
}

// killedMoveOf is killedMove of the list c.
func killedMoveOf(c checklist.Checklist, at string) func(*testing.T) string {
	return func(t *testing.T) (root string) {
		root = unmoved(t, c)
		restore := checklist.SwapStepAtForTest(func(_, name string) error {
			if name == at {
				panic(killed{name})
			}
			return nil
		})
		defer restore()
		defer func() {
			if r := recover(); r != nil {
				if _, ok := r.(killed); !ok {
					panic(r)
				}
			}
		}()
		_ = addEntry(root, "before-the-kill")
		t.Fatalf("the move was not killed before %s", at)
		return root
	}
}

// sweptRun is one write of the sweep. A step number of -1 is none.
type sweptRun struct {
	// at is the step before which the other program saves, at target.
	at     int
	target string
	// fail is the step that fails, kill the step the process dies before.
	fail, kill int
	// blind is the look or read of a tier file that fails, counted from 1
	// among those made once the failing step has failed, or among all where
	// no step does; dark has every later one fail too.
	blind int
	dark  bool
	// unblinded is what the same run says with no look failed.
	unblinded string
}

func (r sweptRun) String() string {
	s := "clean"
	if r.at >= 0 {
		s = fmt.Sprintf("%s saved before step %d", r.target, r.at)
	}
	if r.fail >= 0 {
		s += fmt.Sprintf(", step %d fails", r.fail)
	}
	if r.kill >= 0 {
		s += fmt.Sprintf(", killed before step %d", r.kill)
	}
	if r.blind > 0 {
		s += fmt.Sprintf(", look %d fails", r.blind)
		if r.dark {
			s += " and every later one"
		}
	}
	return s
}

// sweptSeen is what one run did: its steps, and at each the files kept beside.
type sweptSeen struct {
	steps []string
	kept  [][]string
	// looks is how many looks and reads there were to fail, and said what the
	// run said.
	looks int
	said  string
}

// hooks routes the one step hook to the run of each checkout, so runs can go
// side by side.
type hooks struct {
	mu sync.Mutex
	of map[string]func(string) error
}

func (h *hooks) step(root, name string) error {
	h.mu.Lock()
	fn := h.of[root]
	if root == "" {
		for _, only := range h.of {
			fn = only
		}
	}
	h.mu.Unlock()
	if fn == nil {
		return nil
	}
	return fn(name)
}

func (h *hooks) set(root string, fn func(string) error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if fn == nil {
		delete(h.of, root)
		return
	}
	h.of[root] = fn
}

const (
	untoldRel = checklist.UntoldRelPath
	noteRel   = ".abcd/.work.local/checklist.json/the-list-has-moved.txt"
)

// shortName is rel as tierFiles names it.
func shortName(rel string) string { return strings.TrimPrefix(rel, checklist.TierRelPath+"/") }

func keptBeside(name string) bool {
	return strings.HasPrefix(name, "checklist.kept-") || strings.HasPrefix(name, "checklist.taken-") ||
		strings.HasPrefix(name, "checklist.unreadable-")
}

// ownName says name is where a file of the list belongs.
func ownName(name string) bool {
	for _, rel := range []string{liveRel, mirrorRel, oldRel, headsRel, untoldRel, noteRel} {
		if name == shortName(rel) {
			return true
		}
	}
	return false
}

// savedByAnother is what the other program saves at rel.
func savedByAnother(t *testing.T, rel string) []byte {
	switch rel {
	case headsRel:
		return []byte(`{"schema":"abcd/checklist-dropped-heads/v1","items":{"foreign-mark":{"feat/x":"` + tipA + `"}}}` + "\n")
	case untoldRel:
		return []byte("{\"foreign-mark\": true}\n")
	}
	return marshal(t, listAt("30", entry("foreign-mark", "Saved by another program", checklist.Working)))
}

// entriesIn is what a list or a tips' file holds, one string for each version of
// an entry and each commit recorded under one.
func entriesIn(data string) []string {
	var out []string
	if c, err := checklist.Decode([]byte(data)); err == nil {
		for _, it := range c.Items {
			out = append(out, "entry "+it.Title+" "+string(it.State))
			for branch, sha := range it.DroppedHeads {
				out = append(out, "commit "+it.ID+" "+branch+" "+sha)
			}
		}
		return out
	}
	var tips struct {
		Schema string                       `json:"schema"`
		Items  map[string]map[string]string `json:"items"`
	}
	if jsonstrict.Decode([]byte(data), &tips) == nil {
		for id, heads := range tips.Items {
			for branch, sha := range heads {
				out = append(out, "commit "+id+" "+branch+" "+sha)
			}
		}
	}
	return out
}

// lost is each file of before whose content no file of after still has, but for
// the entries excused. Of the record it asks only after what another program
// saved there: its own bytes are rewritten as the writes go.
func lost(before, after map[string]string, excused map[string]bool) []string {
	whole, entries := map[string]bool{}, map[string]bool{}
	for name, data := range after {
		if strings.HasPrefix(name, ".abcd-tmp-") {
			continue
		}
		whole[data] = true
		for _, e := range entriesIn(data) {
			entries[e] = true
		}
	}
	var out []string
	for name, data := range before {
		of := strings.TrimSuffix(name, " (theirs)")
		if strings.HasPrefix(of, ".abcd-tmp-") || of == shortName(untoldRel) && name == of || of == shortName(noteRel) || whole[data] {
			continue
		}
		held := entriesIn(data)
		missing := slices.DeleteFunc(slices.Clone(held), func(e string) bool { return entries[e] || excused[e] })
		switch {
		case data == "a folder" || of == shortName(headsRel) && len(held) == 0:
		case len(held) == 0:
			out = append(out, name+" (its bytes)")
		case len(missing) > 0:
			sort.Strings(missing)
			out = append(out, name+" ("+strings.Join(missing, ", ")+")")
		}
	}
	sort.Strings(out)
	return out
}

// besides is each content of files other than target's, and each entry in
// one.
func besides(files map[string]string, target string) map[string]bool {
	out := map[string]bool{}
	for name, data := range files {
		if name != shortName(target) {
			for _, e := range append(entriesIn(data), data) {
				out[e] = true
			}
		}
	}
	return out
}

// heldTwice is each entry that two files of files hold, or more.
func heldTwice(files map[string]string) map[string]bool {
	once, out := map[string]bool{}, map[string]bool{}
	for _, data := range files {
		in := entriesIn(data)
		slices.Sort(in)
		for _, e := range slices.Compact(in) {
			out[e] = out[e] || once[e]
			once[e] = true
		}
	}
	return out
}

// writeMore is the next write, adding the entry id, and everything it and the
// read after it say.
func writeMore(t *testing.T, root, id, stamp string) string {
	t.Helper()
	var beside checklist.Beside
	kept, err := checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
		c := res.Checklist
		if res.Source == checklist.FromNothing {
			c = listAt(stamp)
		}
		c.Items = append(c.Items, entry(id, id, checklist.Working))
		return c, nil
	}, &beside)
	return saidBy(kept, beside, err) + " " + checklist.Read(root).Reason
}

// eyes routes the looks and reads of each checkout to its run, which says
// whether one fails.
type eyes struct {
	mu sync.Mutex
	of map[string]func() bool
}

func (e *eyes) fails(root string) bool {
	e.mu.Lock()
	fn := e.of[root]
	e.mu.Unlock()
	return fn != nil && fn()
}

func (e *eyes) set(root string, fn func() bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if fn == nil {
		delete(e.of, root)
		return
	}
	e.of[root] = fn
}

// route puts e between the writes and the disk, and returns the restore.
func (e *eyes) route() (restore func()) {
	looks := checklist.SwapLookForTest(func(r *os.Root, name string) (os.FileInfo, error) {
		if e.fails(r.Name()) {
			return nil, &os.PathError{Op: "lstat", Path: name, Err: syscall.EIO}
		}
		return r.Lstat(name)
	})
	reads := checklist.SwapOpenForTest(func(r *os.Root, name string, flag int, perm os.FileMode) (*os.File, error) {
		if e.fails(r.Name()) {
			return nil, &os.PathError{Op: "open", Path: name, Err: syscall.EMFILE}
		}
		return r.OpenFile(name, flag, perm)
	})
	return func() { looks(); reads() }
}

// listed is each entry a read of root lists.
func listed(root string) []string {
	var out []string
	for _, it := range checklist.Read(root).Checklist.Items {
		out = append(out, "entry "+it.Title+" "+string(it.State))
	}
	return out
}

// sweep is one starting state's runs, each in a copy of the state as laid.
type sweep struct {
	hooks *hooks
	eyes  *eyes
	laid  string
	gc    *betweenRuns
}

// lay is a fresh copy of the state: the local tier, its files, links and
// folders, each with its mode and time.
func (s sweep) lay(t *testing.T) string {
	t.Helper()
	root := newRepo(t)
	from, to := abs(s.laid, checklist.TierRelPath), abs(root, checklist.TierRelPath)
	err := filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == from {
			return err
		}
		into := filepath.Join(to, strings.TrimPrefix(p, from))
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.Mkdir(into, info.Mode().Perm())
		case d.Type()&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(target, into)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if err := os.WriteFile(into, data, info.Mode().Perm()); err != nil {
			return err
		}
		return os.Chtimes(into, info.ModTime(), info.ModTime())
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// run lays the state out, writes to it as r says and asks the two questions.
func (s sweep) run(t *testing.T, r sweptRun) (seen sweptSeen, wrong []string) {
	t.Helper()
	// The run may panic: nothing is collected until it ends.
	defer s.gc.begin(t)()
	root := s.lay(t)
	before := tierFiles(t, root)
	// asLaid is the state with the other program's save and nothing of the
	// write's, which is what a refusal may claim to leave.
	asLaid := maps.Clone(before)
	// saved is every content anyone saved that must still be somewhere at the
	// end: the state as laid and the other program's file, less what its save
	// wrote over while no other file held it.
	saved := map[string]string{}
	for name, data := range before {
		saved[name] = data
	}
	// theirToDrop is what the other program's save wrote over and nothing
	// could have kept. It is judged by what was at the name just before the
	// save, never by what is left at the end: an entry that no other file held
	// at that moment, and that either the state as laid held in one file at
	// most or the write, already past dropping its copies, had finished with.
	// An entry the write itself brought down from two holders to one before
	// then is still owed.
	theirToDrop := map[string]bool{}
	laid := maps.Clone(before)
	var readBefore []string
	if r.blind > 0 {
		readBefore = listed(root)
	}
	// Looks are counted over the whole write, or from the failing step where
	// there is one.
	counting := r.fail < 0
	s.eyes.set(root, func() bool {
		if !counting {
			return false
		}
		seen.looks++
		return r.blind > 0 && (seen.looks == r.blind || r.dark && seen.looks > r.blind)
	})
	n := 0
	s.hooks.set(root, func(name string) error {
		i := n
		n++
		seen.steps = append(seen.steps, name)
		var kept []string
		entries, _ := os.ReadDir(abs(root, checklist.TierRelPath))
		for _, e := range entries {
			if keptBeside(e.Name()) {
				kept = append(kept, checklist.TierRelPath+"/"+e.Name())
			}
		}
		seen.kept = append(seen.kept, kept)
		if i == r.at {
			target := r.target
			if k, found := strings.CutPrefix(target, "kept#"); found {
				var at int
				if _, err := fmt.Sscan(k, &at); err != nil || at >= len(kept) {
					target = ""
				} else {
					target = kept[at]
				}
			}
			if fi, err := os.Lstat(abs(root, target)); target != "" && !(err == nil && fi.IsDir()) {
				theirs := savedByAnother(t, target)
				was, stood := tierFiles(t, root)[shortName(target)]
				renameOver(t, root, target, theirs)
				asLaid[shortName(target)] = string(theirs)
				before = tierFiles(t, root)
				if stood {
					elsewhere, twice := besides(before, target), heldTwice(laid)
					finished := slices.ContainsFunc(seen.steps[:i], func(n string) bool { return strings.HasPrefix(n, "drop-") })
					for _, e := range entriesIn(was) {
						theirToDrop[e] = !elsewhere[e] && (!twice[e] || finished)
					}
					if len(entriesIn(was)) == 0 && !elsewhere[was] {
						maps.DeleteFunc(saved, func(_, data string) bool { return data == was })
					}
				}
				saved[shortName(target)+" (theirs)"] = string(theirs)
			}
		}
		if i == r.kill {
			panic(killed{name})
		}
		if i == r.fail {
			counting = true
			return errStop
		}
		return nil
	})
	var beside checklist.Beside
	var kept string
	var err error
	dead := false
	func() {
		defer func() {
			if p := recover(); p != nil {
				if _, ok := p.(killed); !ok {
					panic(p)
				}
				dead = true
			}
		}()
		kept, err = checklist.UpdateKept(root, func(res checklist.Result) (checklist.Checklist, error) {
			c := res.Checklist
			if res.Source == checklist.FromNothing {
				c = listAt("40")
			}
			c.Items = append(c.Items, entry("added", "Title of added", checklist.Working))
			return c, nil
		}, &beside)
	}()
	s.hooks.set(root, nil)
	s.eyes.set(root, nil)

	said := saidBy(kept, beside, err)
	seen.said = said
	claim := err != nil && strings.Contains(err.Error(), "every file is as it was") &&
		!strings.Contains(err.Error(), "not every file is as it was")
	now := tierFiles(t, root)
	same := func(files map[string]string) map[string]string {
		out := maps.Clone(files)
		maps.DeleteFunc(out, func(name, _ string) bool {
			return strings.HasPrefix(name, ".abcd-tmp-") || name == shortName(untoldRel)
		})
		return out
	}
	if r.blind > 0 && err != nil {
		// Where no step fails, a single failed look refuses with nothing
		// changed, or says that something was.
		if r.fail < 0 && !r.dark && !checklist.Wrote(err) && !maps.Equal(same(asLaid), same(now)) {
			wrong = append(wrong, fmt.Sprintf("changed files and does not say so: %v\nbefore: %q\nafter: %q", err, same(asLaid), same(now)))
		}
		for _, of := range []string{"not as this write expected", "written over since", "is not as the change read it"} {
			if strings.Contains(said, of) && !strings.Contains(r.unblinded, of) {
				wrong = append(wrong, fmt.Sprintf("speaks of another program's save over a failed look: %s", said))
			}
		}
		readNow := listed(root)
		for _, e := range readBefore {
			if !slices.Contains(readNow, e) {
				wrong = append(wrong, fmt.Sprintf("a read no longer lists %q\nsaid: %s\nnow: %q", e, said, now))
			}
		}
	}
	if claim {
		if !maps.Equal(same(asLaid), same(now)) {
			wrong = append(wrong, fmt.Sprintf("says every file is as it was: %v\nbefore: %q\nafter: %q", err, same(asLaid), same(now)))
		}
	}
	said += " " + checklist.Read(root).Reason
	// A later write clears the temporary files, and judges what a move took.
	anHourOn(t, root)
	releasedCleanup(t, root)
	if dead {
		said += " " + writeMore(t, root, "later", "45")
	}
	after := tierFiles(t, root)
	if gone := lost(saved, after, theirToDrop); len(gone) > 0 {
		wrong = append(wrong, fmt.Sprintf("no file holds any longer: %q\nsaid: %s", gone, said))
	}
	if err == nil && !dead && r.target != liveRel {
		found := false
		for _, data := range after {
			found = found || slices.Contains(entriesIn(data), "entry Title of added "+string(checklist.Working))
		}
		if !found {
			wrong = append(wrong, "the write went through and no file holds its entry")
		}
	}
	var unsaid []string
	for name := range after {
		// The other program's save over the record takes what was on it.
		if r.target == untoldRel && r.at >= 0 {
			if _, was := before[name]; was || dead {
				continue
			}
		}
		if ownName(name) || strings.HasPrefix(name, ".abcd-tmp-") || strings.Contains(said, name) {
			continue
		}
		unsaid = append(unsaid, name)
	}
	if len(unsaid) == 0 {
		return seen, wrong
	}
	// Such a name has to be on record, so that what comes next gives it, or that
	// has to give it anyway; and no entry may go on the way.
	record := after[shortName(untoldRel)]
	later := writeMore(t, root, "much-later", "50")
	then := tierFiles(t, root)
	if gone := lost(saved, then, theirToDrop); len(gone) > 0 {
		wrong = append(wrong, fmt.Sprintf("after the next write no file holds: %q\nsaid: %s", gone, later))
	}
	unsaid = slices.DeleteFunc(unsaid, func(name string) bool {
		_, there := then[name]
		return strings.Contains(later, name) || there && strings.Contains(record+then[shortName(untoldRel)], name) || !there
	})
	if len(unsaid) > 0 {
		sort.Strings(unsaid)
		wrong = append(wrong, fmt.Sprintf("there, on no record and never named: %q\nsaid: %s", unsaid, said+later))
	}
	return seen, wrong
}

// laterSteps is the steps after at that an ending is made at: the next one, the
// folder's making and the last.
func laterSteps(steps []string, at int) []int {
	var out []int
	add := func(i int) {
		if i > at && i < len(steps) && !slices.Contains(out, i) {
			out = append(out, i)
		}
	}
	add(at + 1)
	add(slices.Index(steps, "mkdir"))
	add(len(steps) - 1)
	return out
}

// backSteps is the steps of the way back among steps.
func backSteps(steps []string) []int {
	var out []int
	for i, name := range steps {
		if name == "put-back" {
			out = append(out, i)
		}
	}
	return out
}

func TestEveryStepWithAnotherProgramSaving(t *testing.T) {
	// No run asserts that a byte reached the disk, and thousands of runs
	// flushing theirs would take the package past its time limit.
	t.Setenv(fsutil.SkipFlushEnv, "1")
	// Held until the parallel subtests have ended. Some states are laid by a
	// panic, and s.run collects between runs.
	t.Cleanup(holdCollections())
	gc := &betweenRuns{}
	// No run asks git about the files, which are in no repository, or about
	// the caller.
	t.Cleanup(checklist.SwapGitForTest(func(string, ...string) (string, error) { return "", nil }))
	withoutGit(t)
	states := sweepStates()
	laid := map[string]string{}
	for what, lay := range states {
		laid[what] = lay(t)
	}
	h := &hooks{of: map[string]func(string) error{}}
	t.Cleanup(checklist.SwapStepAtForTest(h.step))
	e := &eyes{of: map[string]func() bool{}}
	t.Cleanup(e.route())
	for _, what := range slices.Sorted(maps.Keys(states)) {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			s := sweep{hooks: h, eyes: e, laid: laid[what], gc: gc}
			runs, failed := 0, 0
			var keys, first []string
			do := func(r sweptRun) sweptSeen {
				seen, wrong := s.run(t, r)
				runs++
				if len(wrong) == 0 {
					return seen
				}
				failed++
				key := "no other save"
				if r.at >= 0 && r.at < len(seen.steps) {
					name := shortName(r.target)
					if strings.HasPrefix(r.target, "kept#") {
						name = "a kept file"
					}
					key = name + " saved before " + seen.steps[r.at]
				}
				switch {
				case r.blind > 0:
					from := "the write itself"
					if r.fail >= 0 && r.fail < len(seen.steps) {
						from = "failing at " + seen.steps[r.fail]
					}
					key = fmt.Sprintf("a look fails, %s, on every later one %v", from, r.dark)
				case r.kill >= 0:
					key += ", killed"
				case r.fail >= 0:
					key += ", a later step fails"
				default:
					key += ", goes on"
				}
				if !slices.Contains(keys, key) {
					keys = append(keys, key)
					first = append(first, fmt.Sprintf("%s (%s)\n%s", key, r, strings.Join(wrong, "\n")))
				}
				return seen
			}
			clean := do(sweptRun{at: -1, fail: -1, kill: -1})
			if !slices.Contains(clean.steps, "write-list") {
				t.Fatalf("steps of a clean write: %v", clean.steps)
			}
			// targets is every name of the list's files at step i: the fixed
			// ones, the drop tips' only where this write has them, and each
			// file then kept beside.
			targets := func(seen sweptSeen, i int) []string {
				out := []string{liveRel, mirrorRel, oldRel, untoldRel}
				if slices.Contains(clean.steps, "write-tips") {
					out = append(out, headsRel)
				}
				for k := range seen.kept[i] {
					out = append(out, fmt.Sprintf("kept#%d", k))
				}
				return out
			}
			// wayBack is the longest way back there is from a step, with each of
			// its put-backs killed.
			wayBack := func(from int) sweptSeen {
				back := do(sweptRun{at: -1, fail: from, kill: -1})
				for _, k := range backSteps(back.steps) {
					do(sweptRun{at: -1, fail: from, kill: k})
				}
				return back
			}
			// The ways back the other program saves on: from the last step, and
			// from the folder's making.
			froms := []int{len(clean.steps) - 1}
			if j := slices.Index(clean.steps, "mkdir"); j >= 0 {
				froms = append(froms, j)
			}
			if os.Getenv("ABCD_CHECKLIST_SWEEP") != "full" {
				turn := 0
				// one is a saving of another program, run to its end and to one
				// other ending.
				one := func(at int, target string, before int) {
					goes := do(sweptRun{at: at, target: target, fail: before, kill: -1})
					from, last := max(at, before), len(goes.steps)-1
					if from >= last {
						return
					}
					turn++
					switch {
					case turn%4 == 0:
						do(sweptRun{at: at, target: target, fail: before, kill: from + 1})
					case turn%4 == 1 || before >= 0:
						do(sweptRun{at: at, target: target, fail: before, kill: last})
					case turn%4 == 2:
						do(sweptRun{at: at, target: target, fail: last, kill: -1})
					default:
						back := do(sweptRun{at: at, target: target, fail: from + 1, kill: -1})
						if ks := backSteps(back.steps); len(ks) > 0 {
							do(sweptRun{at: at, target: target, fail: from + 1, kill: ks[turn/4%len(ks)]})
						}
					}
				}
				for i, name := range clean.steps {
					if slices.Index(clean.steps, name) != i {
						continue
					}
					for _, target := range targets(clean, i) {
						one(i, target, -1)
					}
				}
				for _, j := range froms {
					back := wayBack(j)
					for _, k := range backSteps(back.steps) {
						if k <= j {
							continue
						}
						for _, target := range targets(back, k) {
							one(k, target, j)
						}
					}
				}
			} else {
				// each runs one saving of another program to every ending: the
				// write goes on, fails at a later step or is killed there, and
				// is killed on each step of the longest way back.
				each := func(at int, target string, before int) {
					goes := do(sweptRun{at: at, target: target, fail: before, kill: -1})
					for _, j := range laterSteps(goes.steps, max(at, before)) {
						do(sweptRun{at: at, target: target, fail: before, kill: j})
						if before >= 0 {
							continue
						}
						back := do(sweptRun{at: at, target: target, fail: j, kill: -1})
						if j == len(goes.steps)-1 {
							for _, k := range backSteps(back.steps) {
								if k > j {
									do(sweptRun{at: at, target: target, fail: j, kill: k})
								}
							}
						}
					}
				}
				for i := range clean.steps {
					for _, target := range targets(clean, i) {
						each(i, target, -1)
					}
				}
				for _, j := range froms {
					back := wayBack(j)
					for _, k := range backSteps(back.steps) {
						if k <= j {
							continue
						}
						for _, target := range targets(back, k) {
							each(k, target, j)
						}
					}
				}
			}
			// blinds fails each look and read there is from one failing step
			// on, -1 for none.
			blinds := func(from int) {
				base := do(sweptRun{at: -1, fail: from, kill: -1})
				for n := 1; n <= base.looks; n++ {
					for _, dark := range []bool{false, true} {
						do(sweptRun{at: -1, fail: from, kill: -1, blind: n, dark: dark, unblinded: base.said})
					}
				}
			}
			blinds(-1)
			if os.Getenv("ABCD_CHECKLIST_SWEEP") != "full" {
				for _, j := range froms {
					blinds(j)
				}
			} else {
				for j := range clean.steps {
					blinds(j)
				}
			}
			t.Logf("%d runs, %d failed", runs, failed)
			if failed > 0 {
				sort.Strings(keys)
				t.Errorf("%d of %d runs left an entry in no file or a file unnamed:\n%s", failed, runs, strings.Join(keys, "\n"))
				t.Log(strings.Join(first[:min(len(first), 8)], "\n\n"))
			}
		})
	}
}
