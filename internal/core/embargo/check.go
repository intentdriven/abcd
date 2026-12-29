package embargo

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/embargo/storepath"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"golang.org/x/text/unicode/norm"
)

// The kinds of finding the outbound check reports (adr-2610120558328615,
// decision 3).
const (
	KindAdvisoryID         = "advisory_id"          // an unpublished advisory's GHSA id
	KindReservedCVE        = "reserved_cve_id"      // a CVE id reserved for one
	KindAdvisoryTitle      = "advisory_title"       // its title, unless it was moved to the public track
	KindStorePath          = "store_path"           // where the private records live
	KindUnlistedAdvisoryID = "unlisted_advisory_id" // an advisory id the store does not hold, not --allow'ed
	KindEmbargoedRecord    = "embargoed_record"     // a record the store holds for an advisory not yet published
)

// maxCheckText caps one text the check reads (a file, stdin, a commit
// message); maxCheckGit caps one git answer (a range's commit list, one
// commit's patch). Over either, the check refuses rather than read part.
const (
	maxCheckText = 1 << 20
	maxCheckGit  = 64 << 20
)

// MaxTextBytes is the largest single text the check reads, for a caller that
// sorts out an oversize one before asking.
const MaxTextBytes = maxCheckText

// staleIntake is how old an intake may be before the check warns that the
// deny set may miss an advisory reported since.
const staleIntake = 24 * time.Hour

// snippetRunes caps a finding's masked line.
const snippetRunes = 200

// minTitleRunes is the shortest title the check matches on its own. A title
// of a word or two ("Parser bug") would match ordinary prose everywhere, so
// below this length only the advisory's id and reserved CVE id are refused;
// the command page names the limit.
const minTitleRunes = 12

// ghsaShapeRe is any text of a GitHub advisory id's shape, in the lower case
// the check matches in.
var ghsaShapeRe = regexp.MustCompile(`ghsa-[2-9cfghjmpqrvwx]{4}-[2-9cfghjmpqrvwx]{4}-[2-9cfghjmpqrvwx]{4}`)

// placeholderGHSA reports whether id, in canonGHSA's form, is of the
// placeholder form documentation and tests use (GHSA-xxxx-xxxx-xxxx): each
// four-character group one character repeated. GitHub's ids are random, so a
// real one of this form is vanishingly unlikely. The form exempts an id from
// the unlisted rule only: an advisory the store holds is refused by its id
// whatever its form.
func placeholderGHSA(id string) bool {
	groups := strings.Split(strings.TrimPrefix(id, "GHSA-"), "-")
	if len(groups) != 3 {
		return false
	}
	for _, g := range groups {
		if len(g) != 4 || strings.Count(g, g[:1]) != 4 {
			return false
		}
	}
	return true
}

// CheckRequest is one outbound check. Range is a commit range `<a>..<b>`
// whose messages and added lines are read; each of Files is a path, or "-"
// for Stdin. Allow names advisory ids of other projects, already public, that
// may appear. Records are record ids a caller is about to name in public (an
// announcement's item, itd-2609151838312703 C5): each the store holds for an
// advisory not yet published is refused. Now is the clock; nil is the system
// clock.
type CheckRequest struct {
	Home     string
	RepoRoot string
	Range    string
	Files    []string
	Stdin    io.Reader
	Allow    []string
	Records  []string
	Now      func() time.Time
	// Texts is text the caller already holds, each entry judged as a text of
	// its own under the same limit as a file (MaxTextBytes). A finding in one
	// names it "text N", N its place here from 1.
	Texts []string

	// commits reads the range; CheckContext sets it.
	commits func(top string) ([]commitText, error)
}

// CheckFinding is one place the check refuses. It names where the match is
// (Source, Where, Line) and never repeats it: Snippet is the line with every
// matched span starred out, whole, the way the scanner masks an identifier.
type CheckFinding struct {
	Kind    string `json:"kind"`
	Source  string `json:"source"`
	Where   string `json:"where,omitempty"`
	Line    int    `json:"line"`
	Snippet string `json:"snippet"`
}

// CheckResult is what the check read and found. UnderEmbargo counts the
// ids under embargo, each once however many stores hold it; IntakeAt is the
// oldest intake of the stores read, nil when one has had none; IntakeStale
// warns that it is more than a day old, so a report made since is not yet
// in the set. The result never carries a store's location.
type CheckResult struct {
	NoStore      bool           `json:"no_store"`
	Note         string         `json:"note,omitempty"`
	UnderEmbargo int            `json:"under_embargo"`
	IntakeAt     *time.Time     `json:"intake_at"`
	IntakeStale  bool           `json:"intake_stale"`
	Commits      int            `json:"commits"`
	Files        int            `json:"files"`
	Allowed      []string       `json:"allowed"`
	Findings     []CheckFinding `json:"findings"`
}

// Clean reports a check with nothing to refuse.
func (r CheckResult) Clean() bool { return len(r.Findings) == 0 }

// needle is one entry of the deny set, normalised the way the text is.
type needle struct {
	text     string
	kind     string
	boundary bool // the match must not continue a word on either side
	pathEnd  bool // the match must not continue a path segment's name after it
}

// denySet is what the check refuses, built from the stores' states.
type denySet struct {
	needles  []needle
	held     map[string]bool // every id a store holds, canonGHSA's form
	allowed  map[string]bool // --allow'ed ids, canonGHSA's form
	ownPub   map[string]bool // ids GitHub lists as this repository's published advisories, canonGHSA's form
	unlisted bool            // refuse an id of that shape no store holds
	embargo  int
	counted  map[string]bool // the ids embargo counts, canonGHSA's form
}

// heldStore is one store the check read: its folder and its state.
type heldStore struct {
	root string
	st   State
}

// CheckContext is the outbound embargo check. It reads the commit range and the
// files, and reports every unpublished advisory's id, its reserved CVE id, its
// title (unless the advisory was moved to the public track, which is fixed in
// the open) and the store's location, plus any advisory id the store does not
// hold that --allow does not name and GitHub does not list among this
// repository's published advisories (publishedOnGitHub, asked only when the
// inputs name such an id). Inputs are read before the store, so a refusal to
// read one is the same with or without a store.
//
// The deny set is the union of every store under this home
// (storepath.Reachable): this checkout's own, verified as every sub-verb
// verifies it, and whatever else sits at worktrees/<key>/embargo there,
// whatever repository it belongs to and whether or not git still lists it,
// read and never written (readOtherStore): a store whose checkout was
// deleted keeps its records under embargo, and a folder with no state file
// holds nothing. The Note counts the stores read with no live registration,
// naming none. No root commit decides which stores are read, so a shallow
// clone or rewritten history reads the same stores. A place that cannot be
// examined, a state file that cannot be read or is of the wrong shape, and
// a store this repository registered under another home refuse the check.
// Only with no store of its own and nothing at any place under this home is
// nothing under embargo, and the check passes saying so. A store under
// another home that this repository never registered is not read.
//
// The reads of the commit range end when ctx ends.
func CheckContext(ctx context.Context, req CheckRequest) (CheckResult, error) {
	req.commits = func(top string) ([]commitText, error) { return readRange(ctx, top, req.Range) }
	return runCheck(req)
}

// runCheck is the check once the caller has said how a range is read. A
// check of texts alone gives no reader, and then a range is refused.
func runCheck(req CheckRequest) (CheckResult, error) {
	if req.commits == nil {
		if strings.TrimSpace(req.Range) != "" {
			return CheckResult{}, refuse("a commit range was not read", "check a commit range with CheckContext")
		}
		req.commits = func(string) ([]commitText, error) { return nil, nil }
	}
	now := clock(req.Now)
	if strings.TrimSpace(req.Range) == "" && len(req.Files) == 0 && len(req.Records) == 0 && len(req.Texts) == 0 {
		return CheckResult{}, refusal.Wrap(refusal.EmbargoMissingInput,
			refuse("there is nothing to check", "name a commit range with --range <a>..<b>, or a text with --file <path> (- for stdin)"))
	}
	for _, id := range req.Records {
		if !recordid.CitedIDRe.MatchString(id) {
			return CheckResult{}, refuse("a record to check is not a record id", "pass each as its id in canonical form, such as iss-N")
		}
	}
	top, err := gitutil.Toplevel(req.RepoRoot)
	if err != nil {
		return CheckResult{}, refuse("this is not inside a git checkout", "run it from the repository's checkout")
	}
	allowed, allowList, err := parseAllow(req.Allow)
	if err != nil {
		return CheckResult{}, err
	}
	texts, err := readCheckFiles(req.Files, req.Stdin)
	if err != nil {
		return CheckResult{}, err
	}
	for i, body := range req.Texts {
		if len(body) > maxCheckText {
			return CheckResult{}, refuse(fmt.Sprintf("held text %d of the check is over the check's 1 MiB limit; nothing was checked", i+1), "split the text")
		}
		texts = append(texts, checkText{body: body, held: i + 1})
	}
	commits, err := req.commits(top)
	if err != nil {
		return CheckResult{}, err
	}
	res := CheckResult{Allowed: allowList, Findings: []CheckFinding{}, Commits: len(commits), Files: len(texts)}

	reach, err := reachable(req.Home, top)
	if err != nil {
		return CheckResult{}, err
	}
	if reach.Own == "" && len(reach.Others) == 0 {
		res.NoStore = true
		res.Note = "nothing is under embargo on this machine: there is no embargo store under this home"
		return res, nil
	}
	var stores []heldStore
	if reach.Own != "" {
		s, err := registered(storepath.Location{Path: reach.Own, Registered: true}, top)
		if err != nil {
			return CheckResult{}, err
		}
		st, err := s.Verify()
		if err != nil {
			return CheckResult{}, atStore(err, s.Root)
		}
		stores = append(stores, heldStore{root: s.Root, st: st})
	}
	for _, root := range reach.Others {
		st, err := readOtherStore(root)
		if err != nil {
			return CheckResult{}, atStore(err, root)
		}
		stores = append(stores, heldStore{root: root, st: st})
	}
	ds, err := buildDenySet(stores, allowed)
	if err != nil {
		return CheckResult{}, err
	}
	res.UnderEmbargo = ds.embargo
	res.Note = notLiveNote(reach.NotLive)
	res.IntakeAt = oldestIntake(stores)
	res.IntakeStale = res.IntakeAt == nil || now.Sub(*res.IntakeAt) > staleIntake

	commitFindings, textFindings := ds.scanInputs(commits, texts)
	// An id the stores do not hold may be one of this repository's own
	// advisories, already published: GitHub is asked for those once, and
	// only when the inputs name such an id. An answer that cannot be had
	// leaves each refused, never passed.
	unlisted := func(f CheckFinding) bool { return f.Kind == KindUnlistedAdvisoryID }
	if slices.ContainsFunc(commitFindings, unlisted) || slices.ContainsFunc(textFindings, unlisted) {
		if pub, ok := publishedOnGitHub(top); ok {
			ds.ownPub = pub
			commitFindings, textFindings = ds.scanInputs(commits, texts)
		} else {
			res.Note = joinNotes(res.Note, unaskedNote)
		}
	}
	res.Findings = append(res.Findings, commitFindings...)
	// A record is named by its place among those asked, never by its id: the
	// caller holds the id, and a finding repeats nothing it matched. It is
	// under embargo when any store read links it to an unpublished advisory.
	for i, id := range req.Records {
		if slices.ContainsFunc(stores, func(h heldStore) bool { return embargoedRecord(h.st, id) }) {
			res.Findings = append(res.Findings, CheckFinding{Kind: KindEmbargoedRecord, Source: "record " + strconv.Itoa(i+1)})
		}
	}
	res.Findings = append(res.Findings, textFindings...)
	return res, nil
}

// unaskedNote is the check's note when it found an advisory id the stores do
// not hold and could not ask GitHub whether this repository published it.
const unaskedNote = "GitHub could not be asked which advisory ids this repository has published, so each id no store holds stays refused"

func joinNotes(a, b string) string {
	if a == "" {
		return b
	}
	return a + "; " + b
}

// publishedOnGitHub is the advisory ids GitHub lists as this repository's
// published advisories, read through the person's own gh from the
// repository origin names; ok is false when there is no such origin or the
// listing cannot be had. GitHub's answer is untrusted: only an id of the
// advisory shape, listed as published, is taken, and nothing else of it is
// kept.
func publishedOnGitHub(top string) (map[string]bool, bool) {
	repo, err := originRepo(top)
	if err != nil {
		return nil, false
	}
	list, err := listAdvisories(top, repo, "published")
	if err != nil {
		return nil, false
	}
	pub := map[string]bool{}
	for _, a := range list {
		if a.State == "published" && ghsaShapeRe.MatchString(strings.ToLower(a.GHSAID)) && len(a.GHSAID) == len("GHSA-xxxx-xxxx-xxxx") {
			pub[canonGHSA(a.GHSAID)] = true
		}
	}
	return pub, true
}

// scanInputs scans each commit's message, added lines and file names, and
// each text.
func (ds denySet) scanInputs(commits []commitText, texts []checkText) (commitFindings, textFindings []CheckFinding) {
	findings := []CheckFinding{}
	for _, c := range commits {
		findings = append(findings, ds.scanMessage(c)...)
		for _, add := range c.added {
			where := "added line in " + ds.nameOr(add.path, "a file the commit changes")
			for _, run := range add.runs {
				findings = append(findings, ds.scan(run.text, "commit "+c.sha, where, run.line)...)
			}
			named := ds.scan(add.path, "commit "+c.sha, "a file name the commit adds", 0)
			for i := range named {
				named[i].Snippet = ""
			}
			findings = append(findings, named...)
		}
	}
	commitFindings, findings = findings, []CheckFinding{}
	for i, t := range texts {
		src := "stdin"
		switch {
		case t.held > 0:
			src = "text " + strconv.Itoa(t.held)
		case t.name != "-":
			src = "file " + ds.nameOr(t.name, "argument "+strconv.Itoa(i+1))
		}
		findings = append(findings, ds.scan(t.body, src, "", 1)...)
	}
	return commitFindings, findings
}

// scanMessage scans a commit's message in the converted form, and then the
// bytes git stores wherever they differ from it: the stored form adds a finding
// only of a kind and line the converted form did not report, so a message both
// forms read alike is reported once. Where the two differ, or the stored bytes
// are not UTF-8, no line is quoted: each form masks only what it matched.
func (ds denySet) scanMessage(c commitText) []CheckFinding {
	source := "commit " + c.sha
	found := ds.scan(c.message, source, "message", 1)
	alike := strings.TrimRight(c.stored, "\n") == strings.TrimRight(c.message, "\n")
	if alike && utf8.ValidString(c.stored) {
		return found
	}
	converted := len(found)
	for _, f := range ds.scan(c.stored, source, "message", 1) {
		if !slices.ContainsFunc(found[:converted], func(g CheckFinding) bool { return g.Kind == f.Kind && g.Line == f.Line }) {
			found = append(found, f)
		}
	}
	for i := range found {
		found[i].Snippet = ""
	}
	return found
}

// embargoedRecord reports whether a store's state links id to an advisory not yet
// published: the records whose advisory ids the deny set refuses, a closed or
// public-track advisory's included.
func embargoedRecord(st State, id string) bool {
	for _, a := range st.Advisories {
		if a.PublishedAt == nil && a.IssueID == id {
			return true
		}
	}
	return false
}

// canonGHSA is an advisory id in GitHub's own spelling, however it was
// typed: the GHSA prefix upper case, the three groups lower case.
func canonGHSA(id string) string {
	id = strings.TrimSpace(id)
	if len(id) < 5 || !strings.EqualFold(id[:5], "GHSA-") {
		return id
	}
	return "GHSA-" + strings.ToLower(id[5:])
}

// parseAllow reads the --allow ids: each of an advisory id's shape, returned
// as a set and as a sorted list to print.
func parseAllow(ids []string) (map[string]bool, []string, error) {
	set := map[string]bool{}
	for _, id := range ids {
		up := canonGHSA(id)
		if !validGHSAID(up) {
			return nil, nil, refuse("an --allow value is not a GitHub advisory id", "pass each as GHSA-xxxx-xxxx-xxxx")
		}
		set[up] = true
	}
	list := make([]string, 0, len(set))
	for id := range set {
		list = append(list, id)
	}
	slices.Sort(list)
	return set, list, nil
}

type checkText struct {
	name string
	body string
	// held is a CheckRequest.Texts entry's place from 1, and 0 for a text read
	// by name.
	held int
}

// readCheckFiles reads each named text whole, within its cap; "-" is stdin.
// A text that cannot be read, or is over the cap, refuses the check: a part
// read is a part unchecked.
func readCheckFiles(names []string, stdin io.Reader) ([]checkText, error) {
	var out []checkText
	for _, name := range names {
		var data []byte
		var err error
		if name == "-" {
			if stdin == nil {
				return nil, refuse("--file - names stdin, and there is no stdin to read", "pipe the text in, or name a file")
			}
			data, err = io.ReadAll(io.LimitReader(stdin, maxCheckText+1))
			if err == nil && len(data) > maxCheckText {
				err = fsutil.ErrTooBig
			}
		} else {
			p := name
			if r, rerr := filepath.EvalSymlinks(name); rerr == nil {
				p = r
			}
			data, err = fsutil.ReadGuarded(p, maxCheckText)
		}
		if err != nil {
			why := "could not be read"
			if errors.Is(err, fsutil.ErrTooBig) {
				why = "could not be read within the check's 1 MiB limit"
			}
			return nil, refuse(fmt.Sprintf("text %d of the check %s; nothing was checked", len(out)+1, why), "name a readable regular file, or split the text")
		}
		out = append(out, checkText{name: name, body: string(data)})
	}
	return out, nil
}

// commitText is what one commit of the range makes public: its message, as git
// converts it from the encoding its header names and as the commit stores it,
// and the lines it adds, file by file.
type commitText struct {
	sha     string
	message string
	stored  string
	added   []fileAdds
}

type fileAdds struct {
	path string
	runs []addedRun
}

// addedRun is a hunk's added lines, joined, and the new-side line of the first.
type addedRun struct {
	line int
	text string
}

// readRange reads every commit of `<a>..<b>`, oldest first. Both ends are
// resolved to commits before git sees the range, so neither can reach git as
// an option. Every git call is isolated (no hook, no repository-configured
// program) and reads the objects as stored (RunCappedBytesAsStoredContext):
// no refs/replace entry, graft file or commit-graph changes a commit's
// message, parents or patch from the ones a push sends. A message is read
// twice: %B, converted from the encoding the commit's header names, and the
// stored bytes (storedMessages), which are what a push sends when the header
// does not match them. The patch passes
// --no-ext-diff and --no-textconv so no diff
// driver or text conversion the repository configures runs, or decides what
// the check reads; --text keeps a file marked binary from hiding its lines.
// A merge commit is read for the lines it adds against every one of its
// parents (mergeAdds), so a line the merge itself adds (a conflict
// resolution, an evil merge) is read, and a line it brings in from a parent
// is not: one from a parent in the range is read in the commit of the range
// that added it, and one from a parent reachable from the range's start is
// taken as already out, as the default branch is when a branch merges it.
func readRange(ctx context.Context, top, rng string) ([]commitText, error) {
	rng = strings.TrimSpace(rng)
	if rng == "" {
		return nil, nil
	}
	a, b, ok := strings.Cut(rng, "..")
	if !ok || a == "" || b == "" || strings.HasPrefix(b, ".") {
		return nil, refuse("--range is not of the form <a>..<b>", "name the range's two ends, for example origin/main..HEAD")
	}
	from, err1 := gitutil.ResolveCommit(top, a)
	to, err2 := gitutil.ResolveCommit(top, b)
	if err1 != nil || err2 != nil {
		return nil, refuse("an end of --range names no commit in this repository", "name two commits, branches or tags this checkout holds")
	}
	list, err := gitutil.RunCappedBytesAsStoredContext(ctx, top, "", maxCheckGit, "rev-list", "--reverse", from+".."+to, "--")
	if err != nil {
		return nil, refuse("git could not list the range's commits", "narrow the range, then run it again")
	}
	shas := strings.Fields(string(list))
	for _, sha := range shas {
		if !gitutil.IsFullSHA(sha) {
			return nil, refuse("git listed the range in a form this abcd does not read", "run it again; if it persists, report it")
		}
	}
	stored, err := storedMessages(ctx, top, shas)
	if err != nil {
		return nil, err
	}
	var out []commitText
	for i, sha := range shas {
		msg, err := gitutil.RunCappedBytesAsStoredContext(ctx, top, "", maxCheckText, "log", "-1", "--no-show-signature", "--encoding=UTF-8", "--format=%B", sha, "--")
		if err != nil {
			return nil, refuse("a commit message of the range could not be read within the check's limit", "narrow the range, then run it again")
		}
		parents, err := gitutil.RunCappedBytesAsStoredContext(ctx, top, "", maxCheckText, "log", "-1", "--no-show-signature", "--format=%P", sha, "--")
		if err != nil {
			return nil, refuse("a commit of the range could not be read within the check's limit", "narrow the range, then run it again")
		}
		ps := strings.Fields(string(parents))
		for _, p := range ps {
			if !gitutil.IsFullSHA(p) {
				return nil, refuse("git listed a commit's parents in a form this abcd does not read", "run it again; if it persists, report it")
			}
		}
		var added []fileAdds
		if len(ps) < 2 {
			// --root reads a commit with no parent whatever log.showRoot
			// says: a merge leaves a line from that parent to it.
			added, err = commitAdds(ctx, top, "log", "-1", "--no-show-signature", "--format=", "-p", "--root", sha)
		} else {
			added, err = mergeAdds(ctx, top, sha, ps)
		}
		if err != nil {
			return nil, err
		}
		out = append(out, commitText{sha: sha, message: string(msg), stored: stored[i], added: added})
	}
	return out, nil
}

// storedMessages is each commit's message byte for byte as git stores it, what
// follows the commit's first blank line, in the order asked. One `git cat-file
// --batch` reads the whole range, capped as the check's other git answers are.
func storedMessages(ctx context.Context, top string, shas []string) ([]string, error) {
	// Each answer is a header line, the commit and a newline.
	limit := min(len(shas)*(maxCheckText+128), maxCheckGit)
	objects, err := gitutil.CatFileBatchContext(ctx, top, shas, limit)
	if err != nil {
		return nil, refuse("a commit message of the range could not be read within the check's limit", "narrow the range, then run it again")
	}
	out := make([]string, len(objects))
	for i, o := range objects {
		if o.Missing || o.Type != "commit" || len(o.Content) > maxCheckText {
			return nil, refuse("a commit message of the range could not be read within the check's limit", "narrow the range, then run it again")
		}
		_, out[i], _ = strings.Cut(o.Content, "\n\n")
	}
	return out, nil
}

// commitAdds runs git with args (a commit's patch, or a diff between two
// commits) under the check's patch options and reads the lines it adds.
func commitAdds(ctx context.Context, top string, args ...string) ([]fileAdds, error) {
	full := append(args, "--no-ext-diff", "--no-textconv", "--text", "--no-color", "--no-renames", "--no-relative",
		"--unified=0", "--src-prefix=a/", "--dst-prefix=b/", "--")
	patch, err := gitutil.RunCappedBytesAsStoredContext(ctx, top, "", maxCheckGit, full...)
	if err != nil {
		return nil, refuse("a commit of the range could not be read within the check's limit", "narrow the range, then run it again")
	}
	return parseAddedLines(patch)
}

// mergeAdds is what a merge commit adds against every one of its parents: a
// file is kept when the merge changes it against each parent, and a line of
// it when each parent's diff adds it at the same line of the merge's tree.
// Consecutive kept lines stay one run, so a token wrapped across them still
// reads whole.
func mergeAdds(ctx context.Context, top, sha string, parents []string) ([]fileAdds, error) {
	type lines map[int]string
	var perParent []map[string]lines
	var order []string
	for i, p := range parents {
		adds, err := commitAdds(ctx, top, "diff", p, sha)
		if err != nil {
			return nil, err
		}
		m := map[string]lines{}
		for _, fa := range adds {
			ls := m[fa.path]
			if ls == nil {
				ls = lines{}
				m[fa.path] = ls
				if i == 0 {
					order = append(order, fa.path)
				}
			}
			for _, run := range fa.runs {
				for j, text := range strings.Split(run.text, "\n") {
					ls[run.line+j] = text
				}
			}
		}
		perParent = append(perParent, m)
	}
	var out []fileAdds
	for _, path := range order {
		kept := lines{}
		for n, text := range perParent[0][path] {
			kept[n] = text
		}
		changedInEach := true
		for _, m := range perParent[1:] {
			ls, ok := m[path]
			if !ok {
				changedInEach = false
				break
			}
			for n, text := range kept {
				if other, ok := ls[n]; !ok || other != text {
					delete(kept, n)
				}
			}
		}
		if !changedInEach {
			continue
		}
		nums := make([]int, 0, len(kept))
		for n := range kept {
			nums = append(nums, n)
		}
		slices.Sort(nums)
		fa := fileAdds{path: path}
		for i, n := range nums {
			if i > 0 && n == nums[i-1]+1 {
				last := &fa.runs[len(fa.runs)-1]
				last.text += "\n" + kept[n]
				continue
			}
			fa.runs = append(fa.runs, addedRun{line: n, text: kept[n]})
		}
		out = append(out, fa)
	}
	return out, nil
}

var hunkRe = regexp.MustCompile(`^@@ -\d+(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// parseAddedLines reads a --unified=0 patch: per file, each hunk's added
// lines and where they start. A hunk's header says how many lines it holds,
// and exactly those are read as its body, so an added line that itself
// begins "+++ " or "diff --git" is never taken for a header.
func parseAddedLines(patch []byte) ([]fileAdds, error) {
	var out []fileAdds
	bad := refuse("git's patch for a commit of the range is not in the form this abcd reads; nothing was judged clean", "run it again; if it persists, report it")
	sc := bufio.NewScanner(bytes.NewReader(patch))
	sc.Buffer(make([]byte, 64<<10), maxCheckGit)
	cur := -1
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "diff --git "):
			out = append(out, fileAdds{})
			cur = len(out) - 1
		case strings.HasPrefix(line, "+++ ") && cur >= 0:
			out[cur].path = patchPath(strings.TrimPrefix(line, "+++ "))
		case strings.HasPrefix(line, "@@ ") && cur >= 0:
			m := hunkRe.FindStringSubmatch(line)
			if m == nil {
				return nil, bad
			}
			removed, added := count(m[1]), count(m[3])
			start, _ := strconv.Atoi(m[2])
			var b strings.Builder
			first := true
			for removed+added > 0 {
				if !sc.Scan() {
					return nil, bad
				}
				body := sc.Text()
				switch {
				case strings.HasPrefix(body, "\\"):
				case strings.HasPrefix(body, "-") && removed > 0:
					removed--
				case strings.HasPrefix(body, "+") && added > 0:
					// An empty added line is kept, a leading one too, so the
					// run's lines stay at their place in the file.
					if !first {
						b.WriteByte('\n')
					}
					first = false
					b.WriteString(body[1:])
					added--
				default:
					return nil, bad
				}
			}
			if count(m[3]) > 0 {
				out[cur].runs = append(out[cur].runs, addedRun{line: start, text: b.String()})
			}
		}
	}
	if sc.Err() != nil {
		return nil, bad
	}
	return out, nil
}

// count is a hunk header's line count: absent means one.
func count(s string) int {
	if s == "" {
		return 1
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// patchPath is a "+++ " header's path: the b/ prefix dropped, a C-quoted
// path unquoted. A deleted file's /dev/null is no path.
func patchPath(p string) string {
	if strings.HasPrefix(p, `"`) {
		if u, err := strconv.Unquote(p); err == nil {
			p = u
		}
	}
	if p == "/dev/null" {
		return ""
	}
	return strings.TrimPrefix(p, "b/")
}

// notLiveNote is the check's note for n stores read with no live worktree
// registration, a count that names no path; "" for none.
func notLiveNote(n int) string {
	switch n {
	case 0:
		return ""
	case 1:
		return "1 embargo store under this home was read with no live worktree registration; its records stay under embargo"
	}
	return fmt.Sprintf("%d embargo stores under this home were read with no live worktree registration; their records stay under embargo", n)
}

// oldestIntake is the oldest intake of the stores read, nil when one has
// had none: the deny set is as stale as its stalest part.
func oldestIntake(stores []heldStore) *time.Time {
	var oldest *time.Time
	for _, h := range stores {
		if h.st.IntakeAt == nil {
			return nil
		}
		if oldest == nil || h.st.IntakeAt.Before(*oldest) {
			oldest = h.st.IntakeAt
		}
	}
	return oldest
}

// hold marks every id st holds as held, and as unpublished when st holds it
// so, whatever another store says of it.
func (ds *denySet) hold(st State, unpublished map[string]bool) {
	for _, a := range st.Advisories {
		ds.held[canonGHSA(a.GHSAID)] = true
		unpublished[canonGHSA(a.GHSAID)] = unpublished[canonGHSA(a.GHSAID)] || a.PublishedAt == nil
	}
	for _, p := range st.Pending {
		ds.held[canonGHSA(p.GHSAID)] = true
		unpublished[canonGHSA(p.GHSAID)] = true
	}
}

// buildDenySet is the deny set of every store read: each entry under embargo
// in any of them (embargoed), one that one store holds published and another
// unpublished counting as unpublished; and, while any is, each store's
// location on this machine in every form a text could name it (absolute,
// home-relative, and the worktree-store fragment under that store's own
// key). The relative paths inside any store (StateRel, DraftDirRel) are not
// in the set: abcd's own source names them, and they say nothing of where
// this machine keeps its records.
func buildDenySet(stores []heldStore, allowed map[string]bool) (denySet, error) {
	ds := denySet{held: map[string]bool{}, allowed: allowed, unlisted: true}
	unpublished := map[string]bool{}
	for _, h := range stores {
		ds.hold(h.st, unpublished)
	}
	for id := range allowed {
		if unpublished[id] {
			return denySet{}, refuse("an --allow value names an id an embargo store holds unpublished, which stays under embargo",
				"drop it from --allow; only an advisory already public may be allowed")
		}
	}
	for _, h := range stores {
		ds.addEmbargoed(h.st, "", denyForRange)
	}
	if ds.embargo == 0 {
		return ds, nil
	}
	for _, h := range stores {
		ds.addStorePaths(h.root)
	}
	return ds, nil
}

// addStorePaths adds the location of the store at root in every form a text
// could name it: absolute (as given and resolved), home-relative, and the
// worktree-store fragment under the store's own key. The fragment is the
// store's own: its key is its parent folder's name, which need not be any
// root the history has now.
func (ds *denySet) addStorePaths(root string) {
	key := filepath.Base(filepath.Dir(root))
	forms := []string{root, storepath.Resolve(root), "worktrees/" + key + "/" + StoreName}
	if home, err := os.UserHomeDir(); err == nil {
		for _, hd := range []string{filepath.Clean(home), storepath.Resolve(home)} {
			for _, r := range []string{root, storepath.Resolve(root)} {
				if rel, err := filepath.Rel(hd, r); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
					forms = append(forms, "~/"+filepath.ToSlash(rel))
				}
			}
		}
	}
	for _, f := range forms {
		ds.add(filepath.ToSlash(f), KindStorePath, false)
	}
}

// countOnce counts id as under embargo, once however many stores hold it.
func (ds *denySet) countOnce(id string) {
	if ds.counted == nil {
		ds.counted = map[string]bool{}
	}
	if id = canonGHSA(id); !ds.counted[id] {
		ds.counted[id] = true
		ds.embargo++
	}
}

// denyMode names which deny set addEmbargoed builds. The two differ only in
// a closed advisory's title, and the type keeps a caller from passing a bare
// bool that silently builds the other set.
type denyMode int

const (
	// denyForPublication is the set a text that leaves for GitHub is held
	// to: the text another advisory publishes, or a closing text its
	// reporter reads. A closed advisory stays private on GitHub, so its
	// title stays in this set.
	denyForPublication denyMode = iota + 1
	// denyForRange is the range and file check's set. A closed advisory's
	// title was chosen by its reporter and nothing will ever publish it, so
	// held there forever a title such as "Merge pull request" would refuse
	// every range after it; this set drops it.
	denyForRange
)

// addEmbargoed adds every advisory under embargo but the one with id skip:
// each not yet published (a closed one stays private on GitHub, so it stays
// in the set), by its id and reserved CVE id, and by its title unless it was
// moved to the public track (that issue is fixed in the open), is shorter
// than minTitleRunes, or is closed while mode is denyForRange; and each
// pending a severity, the same way. Its id and CVE id stay in every set. Any
// mode but denyForRange keeps a closed advisory's title, so a mode not
// named here (the zero denyMode included) holds more, never less.
func (ds *denySet) addEmbargoed(st State, skip string, mode denyMode) {
	dropClosedTitles := mode == denyForRange
	for _, a := range st.Advisories {
		if a.PublishedAt != nil || (skip != "" && canonGHSA(a.GHSAID) == canonGHSA(skip)) {
			continue
		}
		ds.countOnce(a.GHSAID)
		ds.add(a.GHSAID, KindAdvisoryID, true)
		if a.CVEID != nil {
			ds.add(*a.CVEID, KindReservedCVE, true)
		}
		if (a.ClosedAt == nil || !dropClosedTitles) && (a.Verdict == nil || *a.Verdict != VerdictPublicTrack) {
			ds.addTitle(a.Title)
		}
	}
	// An advisory pending a severity has no record and no verdict, and is
	// under embargo all the same.
	for _, p := range st.Pending {
		if skip != "" && canonGHSA(p.GHSAID) == canonGHSA(skip) {
			continue
		}
		ds.countOnce(p.GHSAID)
		ds.add(p.GHSAID, KindAdvisoryID, true)
		if p.CVEID != nil {
			ds.add(*p.CVEID, KindReservedCVE, true)
		}
		ds.addTitle(p.Title)
	}
}

// addTitle adds an advisory's title, unless it is shorter than minTitleRunes.
func (ds *denySet) addTitle(title string) {
	if n, _ := normalise(title); utf8.RuneCountInString(strings.TrimSpace(n)) >= minTitleRunes {
		ds.add(title, KindAdvisoryTitle, true)
	}
}

// othersDenySet is the deny set an advisory's own text is held to before it
// is published or closed: every other advisory still under embargo, by id,
// reserved CVE id and title, a closed one's title included (it is private on
// GitHub still), so publishing one never discloses another. An advisory id
// the store does not hold is not refused here: an advisory may cite another
// project's, already public.
func othersDenySet(st State, self string) denySet {
	ds := denySet{}
	ds.addEmbargoed(st, self, denyForPublication)
	return ds
}

// kindPrivateRecordID is the kind of a private record id the store holds,
// in the set a closing text is held to (closingDenySet).
const kindPrivateRecordID = "private_record_id"

// closingDenySet is the set a closing text is held to before its reporter
// reads it: othersDenySet, the location of the store at root in every form
// the range check refuses (addStorePaths), and every private record id the
// store holds, this advisory's own included and a published one's too,
// since those records never leave the store.
func closingDenySet(st State, self, root string) denySet {
	ds := othersDenySet(st, self)
	ds.addStorePaths(root)
	for _, a := range st.Advisories {
		ds.add(a.IssueID, kindPrivateRecordID, true)
	}
	return ds
}

func (ds *denySet) add(text, kind string, boundary bool) {
	n, _ := normalise(text)
	n = strings.TrimSpace(n)
	if n == "" {
		return
	}
	for _, have := range ds.needles {
		if have.text == n && have.kind == kind {
			return
		}
	}
	ds.needles = append(ds.needles, needle{text: n, kind: kind, boundary: boundary, pathEnd: kind == KindStorePath})
}

// span is one match, in byte offsets of the original text.
type span struct {
	start, end int
	kind       string
}

// matches finds every match of the deny set in text, overlapping matches
// merged into the one that starts first (the longer on a tie).
func (ds denySet) matches(text string) []span {
	// An id is found wherever it stands in the text.
	found := append(ds.search(text, norm.NFKC, false), ds.search(text, norm.NFKD, true)...)
	slices.SortFunc(found, func(a, b span) int {
		if a.start != b.start {
			return a.start - b.start
		}
		return b.end - a.end
	})
	var merged []span
	for _, sp := range found {
		if n := len(merged); n > 0 && sp.start < merged[n-1].end {
			if sp.end > merged[n-1].end {
				merged[n-1].end = sp.end
			}
			continue
		}
		merged = append(merged, sp)
	}
	return merged
}

// search is the matches in text folded in form; idsOnly leaves out titles and
// store paths.
func (ds denySet) search(text string, form norm.Form, idsOnly bool) []span {
	norm, at := fold(text, form)
	var found []span
	toOrig := func(s, e int) span {
		end := len(text)
		if e < len(at) {
			end = at[e]
			if end == at[e-1] { // the whole of the character the match ends in
				_, size := utf8.DecodeRuneInString(text[end:])
				end += size
			}
		}
		return span{start: at[s], end: end}
	}
	for _, n := range ds.needles {
		if idsOnly && (!n.boundary || n.kind == KindAdvisoryTitle) {
			continue
		}
		for off := 0; ; {
			i := strings.Index(norm[off:], n.text)
			if i < 0 {
				break
			}
			s, e := off+i, off+i+len(n.text)
			off = s + 1
			// A title stands on its own; an id only has to end.
			stands := idEnds(text, norm, at, e)
			if n.kind == KindAdvisoryTitle {
				stands = wordEdge(norm, s, e)
			}
			if n.boundary && !stands {
				continue
			}
			if n.pathEnd && continuesName(norm, e) {
				continue
			}
			sp := toOrig(s, e)
			sp.kind = n.kind
			found = append(found, sp)
		}
	}
	for _, loc := range ghsaShapeRe.FindAllStringIndex(norm, -1) {
		if !ds.unlisted {
			break
		}
		id := canonGHSA(norm[loc[0]:loc[1]])
		if ds.held[id] || ds.allowed[id] || ds.ownPub[id] || placeholderGHSA(id) || !idEnds(text, norm, at, loc[1]) {
			continue
		}
		sp := toOrig(loc[0], loc[1])
		sp.kind = KindUnlistedAdvisoryID
		found = append(found, sp)
	}
	return found
}

// scan reports the matches in one text. firstLine is the line the text's
// first line has in its source; 0 means the text is a name, not lines.
func (ds denySet) scan(text, source, where string, firstLine int) []CheckFinding {
	spans := ds.matches(text)
	if len(spans) == 0 {
		return nil
	}
	masked := []byte(text)
	for _, sp := range spans {
		for i := sp.start; i < sp.end; {
			r, size := utf8.DecodeRune(masked[i:])
			if r != '\n' {
				for j := 0; j < size; j++ {
					masked[i+j] = 0
				}
				masked[i] = '*'
			}
			i += size
		}
	}
	lines := strings.Split(strings.ReplaceAll(string(masked), "\x00", ""), "\n")
	// A text that is not UTF-8, or holds a NUL, may show in a line what was not
	// matched there, so none of it is quoted.
	quotable := utf8.ValidString(text) && !strings.ContainsRune(text, 0)
	var out []CheckFinding
	for _, sp := range spans {
		n := strings.Count(text[:sp.start], "\n")
		line := 0
		if firstLine > 0 {
			line = firstLine + n
		}
		snippet := ""
		if quotable {
			snippet = capRunes(strings.TrimRight(lines[n], "\r"), snippetRunes)
		}
		out = append(out, CheckFinding{Kind: sp.kind, Source: source, Where: where, Line: line, Snippet: snippet})
	}
	return out
}

// nameOr is name, or fallback when name itself carries a match: a finding
// never repeats what it found, even in the name of where it found it. A name
// that is not UTF-8 may show what was not matched, so it gets fallback too.
func (ds denySet) nameOr(name, fallback string) string {
	if name == "" || !utf8.ValidString(name) || len(ds.matches(name)) > 0 {
		return fallback
	}
	return name
}

// normalise is text folded the way the deny set is matched, and the offset in
// text each byte of the result came from. The fold is NFKC (fullwidth and
// other compatibility forms become their plain letters and digits), then
// lower case; every dash (Unicode's dash punctuation and the minus sign)
// becomes the hyphen-minus; an invisible format character (a zero-width
// space, a soft hyphen, a direction mark) is dropped, and so is a NUL, which
// is every other byte of a UTF-16 text; every run of white
// space becomes one space, except that a run holding a line break between a
// hyphen that ends a word and a word that goes on is dropped, so a token
// wrapped at its hyphen ("GHSA-xxxx-xxxx-" at a line's end, "xxxx" on the
// next) reads whole. Each byte of a normalisation segment the fold changed
// maps to the segment's start; an unchanged one maps byte for byte.
func normalise(text string) (string, []int) { return fold(text, norm.NFKC) }

// fold is normalise in the given compatibility form.
func fold(text string, form norm.Form) (string, []int) {
	var b strings.Builder
	at := make([]int, 0, len(text))
	put := func(r rune, off int) {
		var buf [utf8.UTFMax]byte
		n := utf8.EncodeRune(buf[:], r)
		b.Write(buf[:n])
		for j := 0; j < n; j++ {
			at = append(at, off)
		}
	}
	spaceAt, spaceBreaks := -1, false // a run of white space not yet written
	var last, beforeLast rune         // the last two runes written
	var it norm.Iter
	it.InitString(form, text)
	for !it.Done() {
		pos := it.Pos()
		seg := string(it.Next())
		exact := seg == text[pos:it.Pos()]
		for k, r := range seg {
			off := pos
			if exact {
				off = pos + k
			}
			switch {
			case unicode.IsSpace(r):
				if spaceAt < 0 {
					spaceAt = off
				}
				spaceBreaks = spaceBreaks || r == '\n' || r == '\r'
				continue
			case r == 0, unicode.Is(unicode.Cf, r):
				continue
			case unicode.Is(unicode.Pd, r) || r == '\u2212':
				r = '-'
			default:
				r = unicode.ToLower(r)
			}
			if spaceAt >= 0 {
				if !(spaceBreaks && last == '-' && isWord(beforeLast) && isWord(r)) {
					put(' ', spaceAt)
					beforeLast, last = last, ' '
				}
				spaceAt, spaceBreaks = -1, false
			}
			put(r, off)
			beforeLast, last = last, r
		}
	}
	if spaceAt >= 0 {
		put(' ', spaceAt)
	}
	return b.String(), at
}

// wordEdge reports whether norm[s:e] stands on its own: where the match
// begins or ends with a letter or digit, the text does not continue it.
func wordEdge(norm string, s, e int) bool {
	first, _ := utf8.DecodeRuneInString(norm[s:])
	last, _ := utf8.DecodeLastRuneInString(norm[:e])
	if isWord(first) && s > 0 {
		if prev, _ := utf8.DecodeLastRuneInString(norm[:s]); isWord(prev) {
			return false
		}
	}
	if isWord(last) && e < len(norm) {
		if next, _ := utf8.DecodeRuneInString(norm[e:]); isWord(next) {
			return false
		}
	}
	return true
}

func isWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// idEnds reports whether the id whose match ends at norm[e] ends there. Only
// an ASCII letter or digit goes on with it, and only one that text itself
// holds directly after it (a NUL aside, which UTF-16 text holds beside every
// byte). Nothing written before an id hides it.
func idEnds(text, norm string, at []int, e int) bool {
	if e == len(norm) || !isASCIIWord(norm[e]) || !isASCIIWord(text[at[e]]) {
		return true
	}
	prev, _ := utf8.DecodeLastRuneInString(strings.TrimRight(text[:at[e]], "\x00"))
	return unicode.Is(unicode.Cf, prev)
}

// isASCIIWord reports whether b is an ASCII letter or digit.
func isASCIIWord(b byte) bool { return b < utf8.RuneSelf && isWord(rune(b)) }

// continuesName reports whether the path segment ending at norm[e] goes on
// past it: a store path followed by more of a name (embargo-old, embargo.bak)
// names a sibling folder, not the store. A dot that ends a sentence does not
// continue it.
func continuesName(norm string, e int) bool {
	name := func(b byte) bool {
		return b >= 'a' && b <= 'z' || b >= '0' && b <= '9' || b == '-' || b == '_' || b >= 0x80
	}
	for ; e < len(norm) && norm[e] == '.'; e++ {
	}
	return e < len(norm) && name(norm[e])
}

func capRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n]) + "…"
}
