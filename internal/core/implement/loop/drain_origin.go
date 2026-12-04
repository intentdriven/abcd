package loop

// drain_origin.go is where a drain move reads its ledger (spc-2610161044461448
// step 1; iss-2610160957404827, iss-2610161015448977; dcn-2610161040350256).
// Every account draining one repository shares origin and nothing else, and a
// checkout falls behind origin within hours, so a move never plans from the
// checkout's own ledger when it has a remote named origin: under the drain's
// lock, before any judgement or reservation, it fetches the reservations and
// origin's default branch and reads one snapshot of the ledger out of the
// commit it fetched. The plan, the lane's start check, the judgement's remedy
// digest and the reservation's footprint all read that snapshot.
//
// A move that cannot read origin plans nothing: a fetch that fails, a default
// branch the fetch could not read, or no default branch of origin this checkout
// can name. It records the failure as an origin outage probe in the drain's
// state and waits as the outage gate waits, on implement.DefaultSchedule: a
// move before the next probe is due looks at nothing, and one at or after it
// fetches again. A probe failing HourlyFor into the schedule's hourly stage
// gives up, as the outage gate does, and the drain ends with stopped "origin".
// It never plans from what the checkout last saw.
//
// The dry run fetches nothing: it plans from origin's default branch as last
// fetched and says how old that view is, how many commits the checkout is
// behind it, and which issues open here origin has already finished.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/drainrule"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// Why a drain move could not read origin: the kinds an origin wait records.
const (
	// DrainOriginFetch: the fetch from origin failed.
	DrainOriginFetch = "fetch"
	// DrainOriginDefaultBranch: the fetch could not read origin's default
	// branch (renamed since this checkout last knew it), or its commit could
	// not be resolved.
	DrainOriginDefaultBranch = "default-branch"
	// DrainOriginHead: this checkout names no default branch of origin (no
	// origin/HEAD, and no origin/main, master, trunk or develop).
	DrainOriginHead = "origin-head"
)

// DrainStoppedOrigin is why a drain ended that waited on origin through the
// outage schedule's hourly stage and gave up.
const DrainStoppedOrigin = "origin"

// drainOriginKinds are the kinds a drain's state may record.
var drainOriginKinds = []string{DrainOriginFetch, DrainOriginDefaultBranch, DrainOriginHead}

// DrainOrigin is the view of origin's default branch a plan was read from.
type DrainOrigin struct {
	// Ref is the branch as a person names it (origin/main), and Commit its
	// commit as fetched.
	Ref    string `json:"ref"`
	Commit string `json:"commit"`
	// FetchedAt is when abcd last fetched here, nil when nothing here stamped
	// a fetch; AgeMinutes is the view's age then, at the plan's time.
	FetchedAt  *time.Time `json:"fetched_at"`
	AgeMinutes int        `json:"age_minutes"`
	// Behind counts the commits of Ref this checkout's HEAD lacks.
	Behind int `json:"behind"`
	// Finished are the issues open in this checkout's ledger that Ref holds
	// resolved or wontfix: the work a stale checkout would repeat.
	Finished []string `json:"finished"`
}

// DrainOriginWait is a drain waiting on origin: since when, why (one of the
// DrainOrigin* kinds), the probes that failed, and when the next is due.
type DrainOriginWait struct {
	Since       time.Time `json:"since"`
	Kind        string    `json:"kind"`
	Probes      int       `json:"probes"`
	NextProbeAt time.Time `json:"next_probe_at"`
	// HourlySince is the probe that began the hourly stage, nil before it.
	HourlySince *time.Time `json:"hourly_since,omitempty"`
}

// written reports whether w is one the drain writes: a known kind and at least
// one probe.
func (w *DrainOriginWait) written() bool {
	return w == nil || slices.Contains(drainOriginKinds, w.Kind) && w.Probes > 0
}

// DrainPreview is `abcd drain --dry-run`: the plan, and the view of origin it
// was read from. Origin is nil in two cases, and the plan is then the
// checkout's own ledger: in a checkout with no remote named origin, where
// OriginUnread is empty, since there is no origin to read; and when origin's
// default branch as last fetched cannot be read (this checkout names none, or
// its commit does not resolve), where OriginUnread says why.
type DrainPreview struct {
	capture.DrainPlan
	Origin       *DrainOrigin `json:"origin"`
	OriginUnread string       `json:"origin_unread,omitempty"`
	// OrderDrawnAtFirstMove is true when this copy has no key yet, so the
	// preview takes each group oldest first: this copy's own order within
	// each group is drawn at its first move, which mints the key, and the
	// dry run, which writes nothing, mints none.
	OrderDrawnAtFirstMove bool `json:"order_drawn_at_first_move"`
	// BundleMax is the cap the next move bundles under: a running drain's
	// own, or the one a drain started now would take from the files.
	// Bundles are the lanes with members the plan would open under it, each
	// leading issue with the members its next lane would take, and
	// BundleNote what may make each smaller; both empty under a cap of 1
	// (drain_bundle.go).
	BundleMax  PaceValue            `json:"bundle_max"`
	Bundles    []DrainBundlePreview `json:"bundles,omitempty"`
	BundleNote string               `json:"bundle_note,omitempty"`
	// BundleMaxIgnored names a repository's drain.bundle_max above the cap
	// it may only lower, which the files' cap ignored; "" when none was.
	BundleMaxIgnored string `json:"bundle_max_ignored,omitempty"`
}

// previewBundleCap is the cap the next move bundles under: a running drain's,
// which it keeps, or the files' for a drain the move would start. A drain
// state that cannot be read is the move's to refuse; the preview reads the
// files then, as it plans without the state.
func previewBundleCap(repoRoot string) (PaceValue, string, error) {
	if st, live, err := readDrain(repoRoot); err == nil && live && st.BundleMax != nil {
		return *st.BundleMax, "", nil
	}
	roots, _ := layered.RootsFor(repoRoot)
	return resolveBundleMax(roots)
}

// withBundles is pv with the bundles its plan would open.
func withBundles(repoRoot string, pv DrainPreview) (DrainPreview, error) {
	limit, ignored, err := previewBundleCap(repoRoot)
	if err != nil {
		return DrainPreview{}, err
	}
	pv.BundleMax, pv.BundleMaxIgnored = limit, ignored
	pv.Bundles = previewBundles(pv.DrainPlan, limit.Value, planArea(repoRoot, pv.DrainPlan))
	if len(pv.Bundles) > 0 {
		pv.BundleNote = bundleSmallerNote
	}
	return pv, nil
}

// DrainDryRun plans the drain as its next move would, from origin's default
// branch as last fetched, and fetches and writes nothing.
func DrainDryRun(repoRoot string, now time.Time) (DrainPreview, error) {
	if _, err := drainrule.Load(repoRoot); err != nil {
		return DrainPreview{}, err
	}
	has, err := claim.HasOrigin(repoRoot)
	if err != nil {
		return DrainPreview{}, err
	}
	var pv DrainPreview
	if has {
		v, _, why := lastFetchedOrigin(repoRoot)
		if why == "" {
			// The order is this copy's as its next move draws it, the key
			// read and never minted: the dry run writes nothing. A copy with
			// no key yet draws its own order at its first move, which mints
			// the key, so until then the preview takes each group oldest
			// first and says so.
			spread := ""
			if key := claim.OwnCopyKey(repoRoot); key != "" {
				spread = drainSpread(repoRoot, key)
			}
			// The dry run holds no context: the front door passes none. Every
			// git its plan from origin's view starts, the ledger's cat-file
			// batch, the reader's identity and the release-tag listing among
			// them, goes through procgroup.RunToEOF, so a start that never
			// returns is abandoned at RunToEOF's start bound
			// (iss-2612022354309162). The plan over the checkout's own ledger,
			// below, reaches a config read that does not (dcn-2612030404540158).
			plan, origin, err := planFromOrigin(context.Background(), repoRoot, v, now, spread)
			if err != nil {
				return DrainPreview{}, err
			}
			if spread == "" {
				pv.OrderDrawnAtFirstMove = true
				plan.Order += "; this copy has no key yet, so this preview takes each group oldest first: its own order within each group is drawn at this copy's first move"
			}
			pv.DrainPlan, pv.Origin = plan, origin
			return withBundles(repoRoot, pv)
		}
		pv.OriginUnread = why + "; this plan reads the checkout's own ledger, and a drain move plans nothing until origin's default branch can be read"
	}
	if pv.DrainPlan, err = capture.PlanDrain(capture.DrainPlanRequest{RepoRoot: repoRoot}); err != nil {
		return pv, err
	}
	return withBundles(repoRoot, pv)
}

// originView is origin's default branch as this checkout last fetched it.
type originView struct {
	ref, commit string
}

// lastFetchedOrigin is origin's default branch as last fetched (the ref the
// lane's worktree is cut from, gitutil.DefaultRef), or the kind of wait and
// why there is none. The ref's commit is resolved as stored
// (gitutil.RunCappedAsStored), as the lane's base is (worktreeStage), so the
// commit whose ledger is read is the one the ref names, never one a
// refs/replace entry stands in for it.
func lastFetchedOrigin(repoRoot string) (v originView, kind, why string) {
	ref := gitutil.DefaultRef(repoRoot)
	if !strings.HasPrefix(ref, "refs/remotes/"+claim.Remote+"/") {
		return originView{}, DrainOriginHead, "this checkout names no default branch of " + claim.Remote + " (no origin/HEAD, and no origin/main, master, trunk or develop)"
	}
	sha, err := gitutil.RunCappedAsStored(repoRoot, 4096, "rev-parse", "--verify", "--quiet", ref+"^{commit}", "--")
	if err != nil || !gitutil.IsFullSHA(sha) {
		return originView{}, DrainOriginDefaultBranch, "could not resolve " + gitutil.ShortRef(ref) + "'s commit"
	}
	return originView{ref: ref, commit: sha}, "", ""
}

// drainSpread is the key a drain on origin draws its own order within each
// group from (capture.DrainPlanRequest.Spread): the holder git's identity
// names, read with no network act and so empty when it names none, and the
// copy's key, which alone then tells copies apart; so two accounts, and one
// person's two copies, take a group in different orders, each the same at
// every move. "" when neither can be told, which takes each group oldest first.
func drainSpread(repoRoot, copyKey string) string {
	holder := strings.ToLower(claim.ReaderHolder(repoRoot, claim.Options{}))
	if holder == "" && copyKey == "" {
		return ""
	}
	return holder + "\x00" + copyKey
}

// treeFiles reports which of the paths named v's commit holds as a file (a
// blob: a regular file or a symbolic link), through one `git cat-file
// --batch-check` asking each path on its own line. A directory is not a file,
// nor is a submodule's gitlink, nor a path the commit does not hold (one
// beneath a gitlink or through a symbolic link among them), so an issue
// naming any of them sorts with those naming a directory or no path; and
// since each path is resolved on its own, a directory asked beside a path
// beneath it is still a directory, and the answer is one line per path,
// whatever lies beneath.
func treeFiles(repoRoot string, v originView) func([]string) (map[string]bool, error) {
	return func(paths []string) (map[string]bool, error) {
		out := map[string]bool{}
		types, err := gitutil.TreePathTypes(repoRoot, v.commit, paths)
		if err != nil {
			return nil, err
		}
		for i, kind := range types {
			if kind == "blob" {
				out[paths[i]] = true
			}
		}
		return out, nil
	}
}

// planFromOrigin plans the drain from the ledger v's commit holds, each group
// in spread's order, and describes the view at now, its release-tag listing
// and its read of when origin was last fetched bound to ctx (originViewOf).
func planFromOrigin(ctx context.Context, repoRoot string, v originView, now time.Time, spread string) (capture.DrainPlan, *DrainOrigin, error) {
	ledger, err := treeLedger(repoRoot, v)
	if err != nil {
		return capture.DrainPlan{}, nil, err
	}
	plan, err := capture.PlanDrainContext(ctx, capture.DrainPlanRequest{RepoRoot: repoRoot, Ledger: ledger, Spread: spread, Files: treeFiles(repoRoot, v)})
	if err != nil {
		return capture.DrainPlan{}, nil, err
	}
	return plan, originViewOf(ctx, repoRoot, v, ledger, now), nil
}

// originViewOf is the view v at now, whose ledger is the one read out of
// its commit: when it was fetched, how many commits this checkout is behind
// it, counted in history as stored (gitutil.RunCappedAsStored), and the
// issues open here that it holds finished. When it was fetched is read under
// ctx (claim.LastFetchedContext), and a read that ctx or the start bound ends
// answers it as unknown (iss-2612022354309162).
func originViewOf(ctx context.Context, repoRoot string, v originView, ledger *capture.TreeLedger, now time.Time) *DrainOrigin {
	o := &DrainOrigin{Ref: gitutil.ShortRef(v.ref), Commit: v.commit, Finished: []string{}}
	if at := claim.LastFetchedContext(ctx, repoRoot); !at.IsZero() {
		o.FetchedAt = &at
		if age := now.Sub(at); age > 0 {
			o.AgeMinutes = int(age / time.Minute)
		}
	}
	if out, err := gitutil.RunCappedAsStored(repoRoot, 64, "rev-list", "--count", "HEAD.."+v.commit, "--"); err == nil {
		o.Behind, _ = strconv.Atoi(strings.TrimSpace(out))
	}
	terminal := ledger.Terminal()
	for _, id := range openHere(repoRoot) {
		if _, found := slices.BinarySearch(terminal, id); found {
			o.Finished = append(o.Finished, id)
		}
	}
	return o
}

// maxLedgerBatch caps what one move's read of the open records may answer:
// each distinct record once, headers included. A ledger past it is refused,
// not buffered.
const maxLedgerBatch = 64 << 20

// treeLedger reads the issue ledger's status folders out of v's commit: every
// file's name, and the content of each record in open/. The records are read
// through one `git cat-file --batch`, so a move starts the same few processes
// however long the ledger is; each is first judged as baseTree.blob judges
// one (a regular file, within issueschema.RecordReadLimit), and only those it
// would read are asked for, each distinct object once: records that name one
// blob share its one read and its one text. What the batch answers is bounded
// by maxLedgerBatch, and a ledger past it is refused before anything is read.
func treeLedger(repoRoot string, v originView) (*capture.TreeLedger, error) {
	at := baseTree{root: repoRoot, sha: v.commit}
	source := gitutil.ShortRef(v.ref) + " at " + shortSHA(v.commit)
	entries, err := at.list(recordid.IssuesRelDir+"/", true)
	if err != nil {
		return nil, fmt.Errorf("reading the ledger of %s: %w", source, err)
	}
	l := &capture.TreeLedger{Source: source}
	// want maps each file read to its object's place in the batch.
	want := map[int]int{}
	asked := map[string]int{}
	var objects []string
	budget := 0
	for _, e := range entries {
		rest, _ := strings.CutPrefix(e.path, recordid.IssuesRelDir+"/")
		folder, name, ok := strings.Cut(rest, "/")
		if !ok || strings.Contains(name, "/") {
			continue
		}
		f := capture.LedgerFile{Folder: folder, Path: e.path}
		if folder == string(capture.StateOpen) && strings.HasPrefix(name, "iss-") {
			if err := at.readable(e, issueschema.RecordReadLimit); err != nil {
				f.Unread = err.Error()
			} else {
				k, seen := asked[e.object]
				if !seen {
					k = len(objects)
					asked[e.object], objects = k, append(objects, e.object)
					// The answer is the header and the content, as the
					// listing sized it, and the newline after.
					budget += len(e.object) + 32 + int(e.size)
				}
				want[len(l.Files)] = k
			}
		}
		l.Files = append(l.Files, f)
	}
	if budget > maxLedgerBatch {
		return nil, fmt.Errorf("reading the ledger of %s: its open records come to %d bytes, past the %d MiB one move reads; nothing was read", source, budget, maxLedgerBatch>>20)
	}
	got, err := gitutil.CatFileBatch(repoRoot, objects, budget)
	if err != nil {
		return nil, fmt.Errorf("reading the ledger of %s: %w", source, err)
	}
	// One text per object, which every file naming it shares: a slice of the
	// batch's one answer, trimmed at the end as a single read's answer is
	// (gitutil.RunCapped), and never a copy of it, so the move holds about
	// what the batch read, within the ceiling.
	texts := make([]string, len(got))
	for k, o := range got {
		if !o.Missing && o.Type == "blob" {
			texts[k] = strings.TrimRight(o.Content, " \t\r\n")
		}
	}
	for i, k := range want {
		switch o := got[k]; {
		case o.Missing:
			l.Files[i].Unread = "the base holds no object " + o.Name
		case o.Type != "blob":
			l.Files[i].Unread = fmt.Sprintf("the base holds it as a %s, not a regular file", o.Type)
		default:
			l.Files[i].Text = texts[k]
		}
	}
	l.Intents = func() (intent.Corpus, error) { return treeIntents(at, source) }
	return l, nil
}

// maxIntentBatch caps what one read of a commit's intent store may answer.
const maxIntentBatch = 64 << 20

// treeIntents reads the intent store out of the commit at holds, as
// intent.LoadTree parses it: every file one level under a bucket, each judged
// as a regular file within the store's cap before its content is asked for,
// through one `git cat-file --batch`. A bucket the commit holds as anything
// but a directory is refused, as intent.Load refuses a linked bucket.
func treeIntents(at baseTree, source string) (intent.Corpus, error) {
	entries, err := at.list(intent.IntentsRelDir+"/", true)
	if err != nil {
		return intent.Corpus{}, fmt.Errorf("reading the intent store of %s: %w", source, err)
	}
	var files []intent.TreeFile
	want := map[int]int{}
	var objects []string
	budget := 0
	for _, e := range entries {
		rest, _ := strings.CutPrefix(e.path, intent.IntentsRelDir+"/")
		bucket, name, ok := strings.Cut(rest, "/")
		if !ok {
			if slices.Contains(intent.Buckets, bucket) {
				return intent.Corpus{}, fmt.Errorf("intent: %s/%s in %s is not a directory (refusing to follow)", intent.IntentsRelDir, bucket, source)
			}
			continue
		}
		if strings.Contains(name, "/") || !slices.Contains(intent.Buckets, bucket) {
			continue
		}
		f := intent.TreeFile{Bucket: bucket, Path: e.path}
		if err := at.readable(e, intent.MaxFileBytes); err != nil {
			f.Unread = err.Error()
		} else {
			want[len(files)] = len(objects)
			objects = append(objects, e.object)
			budget += len(e.object) + 32 + int(e.size)
		}
		files = append(files, f)
	}
	if budget > maxIntentBatch {
		return intent.Corpus{}, fmt.Errorf("reading the intent store of %s: its files come to %d bytes, past the %d MiB one move reads", source, budget, maxIntentBatch>>20)
	}
	got, err := gitutil.CatFileBatch(at.root, objects, budget)
	if err != nil {
		return intent.Corpus{}, fmt.Errorf("reading the intent store of %s: %w", source, err)
	}
	for i, k := range want {
		switch o := got[k]; {
		case o.Missing:
			files[i].Unread = "the commit holds no object " + o.Name
		case o.Type != "blob":
			files[i].Unread = fmt.Sprintf("the commit holds it as a %s, not a regular file", o.Type)
		default:
			files[i].Text = o.Content
		}
	}
	return intent.LoadTree(files)
}

// openHere is the ids this checkout's ledger holds in open/, by file name.
func openHere(repoRoot string) []string {
	entries, err := os.ReadDir(filepath.Join(repoRoot, filepath.FromSlash(recordid.IssuesRelDir), string(capture.StateOpen)))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if id, _, ok := recordid.SplitRecordFilename("iss", e.Name()); ok {
			out = append(out, recordid.CanonCitedID(id))
		}
	}
	slices.Sort(out)
	return out
}

// movePlan is a move's plan. In a checkout with no remote named origin it is
// the checkout's own ledger, as it has always been. Otherwise it is origin's
// default branch, fetched now; a move that cannot read it returns the rule
// alone and wait, the words of the wait, having recorded the probe in st (a
// move before the next probe is due fetches nothing). probed reports whether
// st changed. A move that reads origin clears the wait, and recovered says so.
// keepWaiting never gives up on origin: the caller has a bound of its own.
// ctx is the drain's, and bounds the plan's release-tag listing and its read
// of when origin was fetched. Every git the plan from origin's view starts
// goes through procgroup.RunToEOF's start bound, as the dry run's does; the
// fetch before it (claim.Fetch) does not, nor does the config read the plan
// over the checkout's own ledger reaches (dcn-2612030404540158).
func movePlan(ctx context.Context, repoRoot string, st *DrainState, rule drainrule.Rule, now time.Time, keepWaiting bool) (plan capture.DrainPlan, origin *DrainOrigin, wait, recovered string, probed bool, err error) {
	has, err := claim.HasOrigin(repoRoot)
	if err != nil {
		return plan, nil, "", "", false, err
	}
	if !has {
		plan, err = capture.PlanDrainContext(ctx, capture.DrainPlanRequest{RepoRoot: repoRoot})
		return plan, nil, "", "", false, err
	}
	if w := st.OriginWait; w != nil && now.Before(w.NextProbeAt) {
		at := w.NextProbeAt.UTC().Format(time.RFC3339)
		return capture.RuleOnlyPlan(rule), nil, fmt.Sprintf("%s could not be read at the last move (%s), so the drain plans nothing before %s, when it looks again: it never plans from what this checkout last saw; run `abcd drain` again at or after %s",
			claim.Remote, originKindWords(w.Kind), at, at), "", false, nil
	}
	kind, why := "", ""
	gap, ferr := claim.Fetch(repoRoot, claim.Options{Now: func() time.Time { return now }})
	v, unreadKind, unread := lastFetchedOrigin(repoRoot)
	switch {
	case ferr != nil:
		kind, why = DrainOriginFetch, "could not fetch "+claim.Remote+": "+termsafe.Sanitize(ferr.Error())
	case gap != "":
		kind, why = DrainOriginDefaultBranch, termsafe.Sanitize(gap)+"; if its default branch was renamed, `git remote set-head origin --auto` names the new one"
	case unreadKind == DrainOriginHead:
		kind, why = DrainOriginHead, unread+"; run `git remote set-head origin --auto` and `git fetch origin`"
	case unreadKind != "":
		kind, why = unreadKind, "could not read "+claim.Remote+"'s default branch: "+unread
	}
	if kind != "" {
		w := &DrainOriginWait{Since: now, Kind: kind, Probes: 1}
		if prev := st.OriginWait; prev != nil {
			w.Since, w.Probes, w.HourlySince = prev.Since, prev.Probes+1, prev.HourlySince
		}
		// The schedule as the outage gate keeps it: the first failed move
		// opens the wait, the next three wait one minute, five and ten, the
		// probe after them begins the hourly stage, and a probe failing
		// HourlyFor into that stage gives up.
		s := implement.DefaultSchedule
		failures := w.Probes - 1
		if w.HourlySince == nil && failures >= len(s.Waits) {
			hourly := now
			w.HourlySince = &hourly
		}
		st.OriginWait = w
		if !keepWaiting && w.HourlySince != nil && s.GivesUp(*w.HourlySince, now) {
			st.Stopped, st.EndedAt = DrainStoppedOrigin, &now
			return capture.RuleOnlyPlan(rule), nil, fmt.Sprintf("%s, so the move plans nothing, and the drain gives up on %s as the outage gate gives up: %s has not been read since %s, %d probe(s) failed, hourly for %d hours since %s; the drain stops here with %d lane(s) opened; the next `abcd drain` begins a new drain, waiting again if %s still cannot be read",
				why, claim.Remote, claim.Remote, w.Since.UTC().Format(time.RFC3339), w.Probes, int(s.HourlyFor/time.Hour), w.HourlySince.UTC().Format(time.RFC3339), len(st.Lanes), claim.Remote), "", true, nil
		}
		w.NextProbeAt = s.Next(now, failures)
		at := w.NextProbeAt.UTC().Format(time.RFC3339)
		return capture.RuleOnlyPlan(rule), nil, fmt.Sprintf("%s, so the move plans nothing: it never plans from what this checkout last saw; it waits on %s as for an outage (probe %d since %s) and looks again at or after %s; run `abcd drain` again then",
			why, claim.Remote, w.Probes, w.Since.UTC().Format(time.RFC3339), at), "", true, nil
	}
	// The copy's key is minted before the first plan draws the order from
	// it, so the order a move asks a judgement in is the one the next move
	// keeps (the first reservation would otherwise mint it in between).
	key, err := claim.CopyKey(repoRoot)
	if err != nil {
		return plan, nil, "", "", false, err
	}
	if plan, origin, err = planFromOrigin(ctx, repoRoot, v, now, drainSpread(repoRoot, key)); err != nil {
		return plan, nil, "", "", false, err
	}
	if w := st.OriginWait; w != nil {
		recovered = fmt.Sprintf("%s answered again after %d failed probe(s) since %s", claim.Remote, w.Probes, w.Since.UTC().Format(time.RFC3339))
		st.OriginWait, probed = nil, true
	}
	return plan, origin, "", recovered, probed, nil
}

// originKindWords is a wait's kind in words.
func originKindWords(kind string) string {
	switch kind {
	case DrainOriginFetch:
		return "the fetch failed"
	case DrainOriginDefaultBranch:
		return "its default branch could not be read"
	}
	return "this checkout names no default branch of " + claim.Remote + "; run `git remote set-head origin --auto` and `git fetch origin`"
}
