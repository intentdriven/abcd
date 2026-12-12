// Package dashboard builds the product thinker's dashboard's one reading of
// the project (spc-2610040741034208, "One snapshot for every viewer"): an
// immutable snapshot holding every panel's part of the board model, every
// text field redacted as it is built (D20), every machine-wide source cut to
// this project as it is read (D35), and nothing read from the network (D19).
// The server holds the current snapshot behind an atomic pointer that every
// request reads (Holder); one goroutine rebuilds it when a cheap fingerprint
// changes. It writes nothing anywhere, and never writes to a stream: the
// front door in internal/surface/dashboard serves what it holds.
package dashboard

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/rules"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/statusline"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// The snapshot's rhythm (D8, D26).
const (
	// PollEvery is how often the fingerprint is read.
	PollEvery = 2 * time.Second
	// FreshEvery is the least time between two rebuilds Live's refresh asks
	// for, for the whole server.
	FreshEvery = 5 * time.Second
	// backstopEvery rebuilds a snapshot this old even when the fingerprint
	// stands, since a source the fingerprint does not watch (an uncommitted
	// edit in the working tree, a session's status line) may have moved.
	backstopEvery = 30 * time.Second
	// busyEvery is the least time between two rebuilds that only the
	// account-wide folders asked for: every session's status line rewrites
	// its fill file on each refresh, and every launch its ledger entry,
	// whichever project they are in.
	busyEvery = 10 * time.Second
)

// buildTimeout bounds one build's reads: git's, under one bound for the
// build, and each of the fill, ledger, report and drain readers', under a
// bound of its own from when they start together, at which the build stops
// waiting for it. A variable so a test can shorten it.
var buildTimeout = 20 * time.Second

// The file readers a build calls; variables so a test can hold one back.
var (
	readPayloads      = statusline.ReadLastPayloads
	readLedger        = runner.ReadLedger
	readLatestPreview = launch.ReadLatestPreview
	readDrain         = loop.ReadDrain
)

// fileReaders is the file readers one build calls, taken from the variables
// once, when the build starts. A reader the build stops waiting for may run
// on past the build, so it calls what the build took and never reads the
// variables again: a run left going cannot meet a test putting them back.
type fileReaders struct {
	payloads func(string) ([]rules.FillRecord, error)
	ledger   func(string, runner.LedgerQuery) (runner.LedgerListing, error)
	preview  func(context.Context, string, time.Time) (launch.PreviewSummary, bool, error)
	drain    func(string) (loop.DrainState, bool, error)
}

// currentReaders is the file readers the variables hold now.
func currentReaders() fileReaders {
	return fileReaders{payloads: readPayloads, ledger: readLedger, preview: readLatestPreview, drain: readDrain}
}

// flight lets one run of a reader go at a time: a build that finds the last
// run still going does not start another beside it.
type flight struct{ running atomic.Bool }

// readers is a holder's flight for each reader a build calls.
type readers struct {
	session, spend, preview, drain flight
}

// Bounds on what one build reads.
const (
	maxStatusBytes   = 8 << 20
	maxCheckouts     = 64
	maxFingerprinted = 20000
)

// Sources says where the snapshot reads: the checkout the dashboard serves,
// the person's home, and the clock.
type Sources struct {
	// Root is the checkout the dashboard serves (the main checkout or a
	// linked worktree).
	Root string
	// Home is the person's home folder, holding abcd's home.
	Home string
	// Now is the clock; nil is time.Now.
	Now func() time.Time
}

func (s Sources) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Snapshot is one reading of the project. It is immutable once built: every
// request reads the same one until the next replaces it.
type Snapshot struct {
	generation uint64
	builtAt    time.Time
	board      Board
	encoded    []byte
	sections   map[string][32]byte
	// drain is the drain's state as this checkout keeps it, read only, for
	// the panels of steps 12 and 13 (lanes, hand-backs).
	drain drainPart
}

// drainPart is what the snapshot keeps of the drain's state.
type drainPart struct {
	read      bool
	live      bool
	lanes     int
	handBacks int
}

// Generation is the snapshot's generation: it moves when a section changes.
func (s *Snapshot) Generation() uint64 { return s.generation }

// BuiltAt is when the snapshot was built.
func (s *Snapshot) BuiltAt() time.Time { return s.builtAt }

// BoardJSON is the board model as `/board.json` serves it. The bytes are the
// caller's own copy.
func (s *Snapshot) BoardJSON() []byte { return bytes.Clone(s.encoded) }

// Change is what the live stream sends when the generation moves: the new
// generation and the sections whose part changed (D8).
type Change struct {
	Generation uint64   `json:"generation"`
	Sections   []string `json:"sections"`
}

// project is this project as the snapshot cuts machine-wide sources to it
// (D35): its root commit and its checkouts, the main one first.
type project struct {
	rootCommit string
	checkouts  []string
	// spellings is every way the checkouts are written: as the server was
	// started and as git records them, beside their resolved paths, for the
	// redaction.
	spellings []string
}

// owns reports whether path is one of the project's checkouts.
func (p project) owns(path string) bool {
	if path == "" || !filepath.IsAbs(path) {
		return false
	}
	return slices.Contains(p.checkouts, realClean(path))
}

// realClean is path cleaned and with its symlinks resolved where it exists.
func realClean(path string) string {
	path = filepath.Clean(path)
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return path
}

// readProject reads the project the checkout at root belongs to: its root
// commit and every checkout `git worktree list` names, all on that root
// commit. A checkout git cannot answer for is a project of one checkout with
// no root commit, whose machine-wide rows nothing matches.
func readProject(ctx context.Context, root string) (p project) {
	p = project{checkouts: []string{realClean(root)}}
	spell := func(path string) {
		if c := filepath.Clean(path); filepath.IsAbs(c) && !slices.Contains(p.spellings, c) {
			p.spellings = append(p.spellings, c)
		}
	}
	spell(root)
	defer func() {
		for _, c := range p.checkouts {
			spell(c)
		}
	}()
	if sha, err := gitutil.RootCommitContext(ctx, root); err == nil && gitutil.IsFullSHA(sha) {
		p.rootCommit = strings.ToLower(sha)
	}
	wts, err := gitutil.ListWorktreesContext(ctx, root, gitutil.MaxWorktreeListing)
	if err != nil {
		return p
	}
	var cs []string
	for _, wt := range wts {
		if wt.Bare || wt.Path == "" || !filepath.IsAbs(wt.Path) {
			continue
		}
		spell(wt.Path)
		c := realClean(wt.Path)
		if !slices.Contains(cs, c) {
			cs = append(cs, c)
		}
		if len(cs) == maxCheckouts {
			break
		}
	}
	for _, c := range p.checkouts {
		if !slices.Contains(cs, c) {
			cs = append(cs, c)
		}
	}
	p.checkouts = cs
	return p
}

// build reads every source once and returns the snapshot it makes, its
// generation still to be set. A source that cannot be read reads as not
// recorded yet; a build never fails. fl holds the readers' flights, one per
// holder.
func build(ctx context.Context, src Sources, fl *readers) *Snapshot {
	// The snapshot is every viewer's, so the request that happened to ask
	// for it does not end its reads by going away: only the build's own
	// bound does.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), buildTimeout)
	defer cancel()
	now := src.now().UTC()
	rd := currentReaders()
	proj := readProject(ctx, src.Root)
	// The file readers start together, each under a bound of its own, so a
	// slow one never spends the time of one after it.
	session := begin(ctx, &fl.session, func(context.Context) *rules.FillRecord { return readSession(rd.payloads, src.Home, proj) })
	spend := begin(ctx, &fl.spend, func(context.Context) spendState { return readSpend(rd.ledger, src.Home, proj) })
	preview := begin(ctx, &fl.preview, func(rctx context.Context) *launch.PreviewSummary { return readPreview(rctx, rd.preview, proj, now) })
	drain := begin(ctx, &fl.drain, func(context.Context) drainPart { return readDrainPart(rd.drain, src.Root) })
	in := statusInputs{
		now:      now,
		checkout: readCheckout(ctx, src.Root, proj),
		session:  session.wait(),
		spend:    spend.wait(),
		preview:  preview.wait(),
	}
	board := Board{Schema: BoardSchema, BuiltAt: now.Format(time.RFC3339), Legend: legend(),
		Status: StatusSection{Tiles: statusTiles(in)}}
	redactModel(newRedactor(src.Home, proj.spellings, proj.rootCommit), &board)
	snap := &Snapshot{builtAt: now, board: board, drain: drain.wait()}
	return snap
}

// reading is one run of a reader a build started, or none when the
// reader's last run was still going.
type reading[T any] struct {
	done   chan T
	ctx    context.Context
	cancel context.CancelFunc
}

// begin starts read under a bound of buildTimeout from now, detached from
// ctx's cancellation as the build is, and handed to read for what it can
// bound. While f's last run has not returned it starts nothing, and the
// reading reads as not recorded yet.
func begin[T any](ctx context.Context, f *flight, read func(context.Context) T) reading[T] {
	if !f.running.CompareAndSwap(false, true) {
		return reading[T]{}
	}
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), buildTimeout)
	r := reading[T]{done: make(chan T, 1), ctx: rctx, cancel: cancel}
	go func() {
		v := read(rctx)
		// Cleared before the answer is handed over, so the next build never
		// finds a run that has already answered still going.
		f.running.Store(false)
		r.done <- v
	}()
	return r
}

// wait is what the run read, or the zero value, read as not recorded yet,
// when its bound passed first. An answer already in hand when the bound
// passes is taken. A run left going is told its bound passed and ends by
// its own bounds; its result is dropped.
func (r reading[T]) wait() T {
	var zero T
	if r.done == nil {
		return zero
	}
	defer r.cancel()
	select {
	case v := <-r.done:
		return v
	case <-r.ctx.Done():
		select {
		case v := <-r.done:
			return v
		default:
			return zero
		}
	}
}

// readCheckout is the checkout tile's source: the repository's name (the
// main checkout's folder name, never its path), the branch, and how many
// files git lists as changed.
func readCheckout(ctx context.Context, root string, proj project) checkoutState {
	entries, err := gitutil.StatusContext(ctx, root, maxStatusBytes, gitutil.StatusOptions{})
	if err != nil {
		return checkoutState{}
	}
	c := checkoutState{read: true, repo: filepath.Base(proj.checkouts[0]), changes: len(entries)}
	if out, err := gitutil.RunCappedContext(ctx, root, 4096, "symbolic-ref", "--quiet", "--short", "HEAD"); err == nil {
		c.branch = strings.TrimSpace(out)
	}
	return c
}

// readSession is this project's newest session's last payload: the newest
// fill record whose root commit is the project's (D35). Every other
// project's session is dropped.
func readSession(read func(string) ([]rules.FillRecord, error), home string, proj project) *rules.FillRecord {
	if proj.rootCommit == "" {
		return nil
	}
	recs, err := read(home)
	if err != nil {
		return nil
	}
	for _, r := range recs {
		if strings.EqualFold(r.RootCommit, proj.rootCommit) {
			rec := r
			return &rec
		}
	}
	return nil
}

// readSpend adds up this project's launches (D35): a launch whose checkout
// is not one of the project's is dropped. It counts as runner's own totals
// count (LedgerTotals.add): only a key route's cost is spend, and the rest
// is an estimate; a cost is recorded only when the entry carries one in USD
// that reads as a cost.
func readSpend(read func(string, runner.LedgerQuery) (runner.LedgerListing, error), home string, proj project) spendState {
	listing, err := read(home, runner.LedgerQuery{All: true})
	if err != nil {
		return spendState{}
	}
	s := spendState{read: true}
	keys := map[string]bool{}
	for _, e := range listing.Entries {
		if !proj.owns(e.Repo) {
			continue
		}
		s.launches++
		c := e.Cost
		if c == nil || c.Unit != oracle.CostUSD || !oracle.ReadableCost(c.Amount) {
			continue
		}
		if e.Route == runner.RouteKey && e.Key != "" {
			if oracle.ReadableCost(s.keySpend + c.Amount) {
				s.keySpend += c.Amount
			}
			s.keySpendKnown = true
			keys[e.Key] = true
		} else {
			if oracle.ReadableCost(s.estimate + c.Amount) {
				s.estimate += c.Amount
			}
			s.estimateKnown = true
		}
	}
	s.keys = len(keys)
	return s
}

// readPreview is the newest dry run's report among the project's checkouts.
func readPreview(ctx context.Context, read func(context.Context, string, time.Time) (launch.PreviewSummary, bool, error), proj project, now time.Time) *launch.PreviewSummary {
	var best *launch.PreviewSummary
	for _, c := range proj.checkouts {
		p, ok, err := read(ctx, c, now)
		if err != nil || !ok {
			continue
		}
		if best == nil || p.At.After(best.At) {
			pp := p
			best = &pp
		}
	}
	return best
}

// readDrainPart reads the drain's state through its read-only reader.
func readDrainPart(read func(string) (loop.DrainState, bool, error), root string) drainPart {
	st, live, err := read(root)
	if err != nil {
		return drainPart{}
	}
	return drainPart{read: true, live: live, lanes: len(st.Lanes), handBacks: len(st.HandBacks)}
}

// sectionsOf is each section's part of b, hashed, so two snapshots tell
// which sections changed.
func sectionsOf(b Board) map[string][32]byte {
	status, _ := json.Marshal(b.Status)
	return map[string][32]byte{SectionStatus: sha256.Sum256(status)}
}

// Holder holds the current snapshot behind an atomic pointer every request
// reads, and rebuilds it: when the fingerprint changes (Run), and when Live
// asks for a fresh one, at most once every FreshEvery for the whole server
// (Fresh). A rebuild that changes no section keeps the generation and sends
// no change.
type Holder struct {
	src         Sources
	build       func(context.Context) *Snapshot
	fingerprint func() string
	// busyFingerprint is the account-wide folders' part, which rebuilds at
	// most once every busyEvery.
	busyFingerprint func() string

	cur atomic.Pointer[Snapshot]

	// mu serialises rebuilds.
	mu       sync.Mutex
	gen      uint64
	lastFP   string
	lastBusy string

	// freshMu guards lastFresh, when the last rebuild Fresh asked for
	// ended, and freshing, true while one runs.
	freshMu   sync.Mutex
	lastFresh time.Time
	freshing  bool

	subsMu sync.Mutex
	subs   map[chan Change]struct{}
}

// NewHolder is a holder reading src. Nothing is read until the first
// request asks for the board.
func NewHolder(src Sources) *Holder {
	h := &Holder{src: src, subs: map[chan Change]struct{}{}}
	fl := &readers{}
	h.build = func(ctx context.Context) *Snapshot { return build(ctx, src, fl) }
	fp := newFingerprinter(src)
	h.fingerprint = fp.read
	h.busyFingerprint = fp.readBusy
	return h
}

// Current is the current snapshot, building the first one if none is held.
func (h *Holder) Current(ctx context.Context) *Snapshot {
	if s := h.cur.Load(); s != nil {
		return s
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if s := h.cur.Load(); s != nil {
		return s
	}
	h.lastFP, h.lastBusy = h.fingerprint(), h.busyFingerprint()
	return h.rebuildLocked(ctx)
}

// Fresh rebuilds the snapshot for Live's refresh (D26), at most once every
// FreshEvery for the whole server, and returns the snapshot then current;
// rebuilt is false when the limit held it. The limit counts from when the
// last such rebuild ended, and while one runs another is not started. It
// changes nothing in the project.
func (h *Holder) Fresh(ctx context.Context) (snap *Snapshot, rebuilt bool) {
	h.freshMu.Lock()
	now := h.src.now()
	if d := now.Sub(h.lastFresh); h.freshing || !h.lastFresh.IsZero() && d < FreshEvery && d > -FreshEvery {
		h.freshMu.Unlock()
		return h.Current(ctx), false
	}
	h.freshing = true
	h.freshMu.Unlock()
	defer func() {
		h.freshMu.Lock()
		h.freshing = false
		h.lastFresh = h.src.now()
		h.freshMu.Unlock()
	}()
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lastFP, h.lastBusy = h.fingerprint(), h.busyFingerprint()
	return h.rebuildLocked(ctx), true
}

// Poll reads the fingerprint once and rebuilds when it moved or the
// snapshot is past the backstop's age. Before any request has asked for the
// first snapshot it reads nothing at all: the project is read for an
// admitted request, never for a poll alone.
func (h *Holder) Poll(ctx context.Context) {
	h.mu.Lock()
	defer h.mu.Unlock()
	cur := h.cur.Load()
	if cur == nil {
		return
	}
	fp, busy := h.fingerprint(), h.busyFingerprint()
	age := h.src.now().Sub(cur.builtAt)
	switch {
	case fp != h.lastFP:
	case busy != h.lastBusy && age >= busyEvery:
	case age >= backstopEvery:
	default:
		return
	}
	h.lastFP, h.lastBusy = fp, busy
	h.rebuildLocked(ctx)
}

// Run polls every PollEvery until ctx ends.
func (h *Holder) Run(ctx context.Context) {
	t := time.NewTicker(PollEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			h.Poll(ctx)
		}
	}
}

// rebuildLocked builds a snapshot and makes it current, moving the
// generation and telling every subscriber when a section changed. h.mu is
// held.
func (h *Holder) rebuildLocked(ctx context.Context) *Snapshot {
	next := h.build(ctx)
	next.sections = sectionsOf(next.board)
	prev := h.cur.Load()
	var changed []string
	if prev == nil {
		for name := range next.sections {
			changed = append(changed, name)
		}
	} else {
		for name, sum := range next.sections {
			if prev.sections[name] != sum {
				changed = append(changed, name)
			}
		}
	}
	slices.Sort(changed)
	if len(changed) > 0 {
		h.gen++
	}
	next.generation = h.gen
	next.board.Generation = h.gen
	next.encoded, _ = json.Marshal(next.board)
	h.cur.Store(next)
	if prev != nil && len(changed) > 0 {
		h.publish(Change{Generation: h.gen, Sections: changed})
	}
	return next
}

// Subscribe is a stream of changes for one live connection, and the
// function that ends it. A subscriber that has not taken the last change
// misses none it needs: the page fetches the whole model on any change, so
// a change sent while one waits is dropped.
func (h *Holder) Subscribe() (<-chan Change, func()) {
	ch := make(chan Change, 1)
	h.subsMu.Lock()
	h.subs[ch] = struct{}{}
	h.subsMu.Unlock()
	var once sync.Once
	return ch, func() {
		once.Do(func() {
			h.subsMu.Lock()
			delete(h.subs, ch)
			h.subsMu.Unlock()
		})
	}
}

func (h *Holder) publish(c Change) {
	h.subsMu.Lock()
	defer h.subsMu.Unlock()
	for ch := range h.subs {
		select {
		case ch <- c:
		default:
		}
	}
}

// fingerprinter reads the cheap fingerprint the poll compares: HEAD and the
// index, and the sizes and modification times of the record folders, the
// brief, the run and drain state, the away record, the launch ledger, the
// status line's fill files, the dry runs' reports, the reservation refs as
// last fetched, the spot-check store's local ref and the load gate's hold
// records. It reads no file's content and runs no git.
type fingerprinter struct {
	src  Sources
	once sync.Once
	// paths are this project's own; busy are abcd's account-wide folders,
	// which every session and launch on the account moves.
	paths []string
	busy  []string
}

func newFingerprinter(src Sources) *fingerprinter { return &fingerprinter{src: src} }

// resolve fixes the paths the fingerprint stats, asking git once for the
// checkout's own and common git folders.
func (f *fingerprinter) resolve() {
	root := f.src.Root
	rel := func(p string) string { return filepath.Join(root, filepath.FromSlash(p)) }
	f.paths = []string{
		rel(".abcd/development/intents"), rel(".abcd/development/specs"), rel(".abcd/development/brief"),
		rel(recordid.IssuesRelDir), rel(".abcd/work/decisions"),
		rel(".abcd/.work.local/run"), rel(".abcd/.work.local/mode"), rel(".abcd/.work.local/logs/launch"),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if dir, err := gitutil.RevParseAbsPathContext(ctx, root, "--git-dir"); err == nil {
		f.paths = append(f.paths, filepath.Join(dir, "HEAD"), filepath.Join(dir, "index"))
	}
	if common, err := gitutil.RevParseAbsPathContext(ctx, root, "--git-common-dir"); err == nil {
		f.paths = append(f.paths, filepath.Join(common, "packed-refs"), filepath.Join(common, "refs", "heads"),
			filepath.Join(common, "refs", "remotes", "origin"), filepath.Join(common, "refs", "abcd"))
	}
	if home := f.src.Home; home != "" {
		if sha, err := gitutil.RootCommitContext(ctx, root); err == nil && gitutil.IsFullSHA(sha) {
			f.paths = append(f.paths, abcdhome.Path(home, "away", strings.ToLower(sha)))
		}
		f.busy = []string{abcdhome.Path(home, "agents"), abcdhome.Path(home, "fill"), abcdhome.Path(home)}
	}
}

// read is the project's own part of the fingerprint.
func (f *fingerprinter) read() string {
	f.once.Do(f.resolve)
	return f.hash(f.paths)
}

// readBusy is the account-wide folders' part of the fingerprint.
func (f *fingerprinter) readBusy() string {
	f.once.Do(f.resolve)
	return f.hash(f.busy)
}

// hash is a hash of every entry under paths: its name, size, mode and
// modification time, at most maxFingerprinted entries, never following a
// symlink. abcd's home itself is read one level deep, for the load gate's
// hold records beside the folders.
func (f *fingerprinter) hash(paths []string) string {
	h := sha256.New()
	n := 0
	stamp := func(p string, info fs.FileInfo) {
		n++
		h.Write([]byte(p))
		h.Write([]byte(info.Mode().String()))
		h.Write([]byte(info.ModTime().UTC().Format(time.RFC3339Nano)))
		var size [8]byte
		for i, s := 0, info.Size(); i < 8; i, s = i+1, s>>8 {
			size[i] = byte(s)
		}
		h.Write(size[:])
	}
	home := ""
	if f.src.Home != "" {
		home = abcdhome.Path(f.src.Home)
	}
	for _, p := range paths {
		info, err := os.Lstat(p)
		if err != nil {
			h.Write([]byte(p + "\x00absent"))
			continue
		}
		stamp(p, info)
		if !info.IsDir() {
			continue
		}
		if p == home {
			entries, err := os.ReadDir(p)
			if err != nil {
				continue
			}
			for _, e := range entries {
				if !strings.HasPrefix(e.Name(), "load-wait") || n >= maxFingerprinted {
					continue
				}
				if info, err := e.Info(); err == nil {
					stamp(filepath.Join(p, e.Name()), info)
				}
			}
			continue
		}
		_ = filepath.WalkDir(p, func(q string, d fs.DirEntry, err error) error {
			if err != nil || q == p {
				return nil
			}
			if n >= maxFingerprinted {
				return filepath.SkipAll
			}
			if info, err := d.Info(); err == nil {
				stamp(q, info)
			}
			return nil
		})
	}
	return string(h.Sum(nil))
}
