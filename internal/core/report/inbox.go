package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/abcdrepo"
	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/record/match"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// inboxRelPath is the inbox's root relative to the caller's home.
var inboxRelPath = abcdhome.Rel("inbox")

// Names inside the inbox.
const (
	promotedDirName = "promoted"
	promotedLogName = "promoted.jsonl"
	lockFileName    = ".lock"
)

// fileMode keeps the inbox's records the account's own business; its folders
// are made at abcdhome.DirMode.
const fileMode = 0o600

// lockTimeout bounds how long a promotion waits for another one.
const lockTimeout = 3 * time.Second

// idFamily is the report id's family tag: a report is `rpt-<stamp>`, where the
// stamp is the shared record-id mint's time-ordered sixteen digits (adr-45).
// The id is an inbox handle, not a record in any repository.
const idFamily = "rpt"

// GenericSender is the description that stands in for a sender's name in
// anything abcd files from a report (decision 4: identity in the inbox,
// fingerprint in the record).
const GenericSender = "a managed repository"

// AbcdRootCommit is abcd's own identity as git records it: the root commit of
// its repository (abcdrepo.RootCommit, where the reasons it is a pinned
// constant are kept). Every report is about abcd, so a report is promoted only
// in a checkout whose root commit is this one; anywhere else the capture would
// plant an abcd defect in an unrelated repository's ledger.
// TestAbcdRootCommitIsThisCheckouts holds the constant to the checkout the tests
// run in, so it cannot drift silently. A fork shares abcd's root commit and is
// abcd's code, so it promotes.
const AbcdRootCommit = abcdrepo.RootCommit

// abcdRootCommit is the root commit Promote requires; tests repoint it.
var abcdRootCommit = AbcdRootCommit

// SetAbcdRootCommitForTest repoints the root commit Promote accepts, so a test
// can promote into a throwaway repository, and returns the restore.
func SetAbcdRootCommitForTest(sha string) (restore func()) {
	prev := abcdRootCommit
	abcdRootCommit = sha
	return func() { abcdRootCommit = prev }
}

// The states an inbox entry can be in.
const (
	// StateWaiting is a report nobody has acted on.
	StateWaiting = "waiting"
	// StatePromoted is a report filed as a capture; it is kept, not deleted.
	StatePromoted = "promoted"
	// StateUnreadable is a waiting file this abcd cannot read: a later template
	// version, or bytes that are not a report. It is listed, never dropped.
	StateUnreadable = "unreadable"
)

// now is the clock the id and the received stamp read. Tests pin it.
var now = time.Now

// fileNameRe is a report's file name: the received stamp and the sender key.
var fileNameRe = regexp.MustCompile(`^([0-9]{16})-([0-9a-f]{40}|[0-9a-f]{64})\.md$`)

// idRe is a report id as a caller names it.
var idRe = regexp.MustCompile(`^rpt-([0-9]{16})$`)

// Sender is the repository a report comes from: its root-commit key, which is
// what anything committed carries, and its name, which only the inbox shows.
type Sender struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// SenderOf resolves the sender for the checkout at root: the full root-commit
// SHA, and the name of the repository's main checkout directory (a worktree
// reports under its repository's name, not its own directory's). A repository
// with no commit has no key and cannot report.
func SenderOf(root string) (Sender, error) {
	key, err := gitutil.RootCommit(root)
	if err != nil {
		return Sender{}, fmt.Errorf("reading the repository's root commit to key the report on: %w", err)
	}
	if !gitutil.IsFullSHA(key) {
		return Sender{}, fmt.Errorf("%w: the repository has no root commit to key the report on (a repository with no commits cannot report)", ErrRefused)
	}
	return Sender{Key: key, Name: repoName(root)}, nil
}

// repoName is the main checkout's directory name, held to senderNameRe.
func repoName(root string) string {
	dir := root
	if common, err := gitutil.Run(root, "rev-parse", "--path-format=absolute", "--git-common-dir"); err == nil && common != "" {
		if filepath.Base(common) == ".git" {
			dir = filepath.Dir(common)
		}
	}
	name := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			return r
		}
		return '-'
	}, filepath.Base(dir))
	name = strings.TrimLeft(name, ".-_")
	if len(name) > 64 {
		name = name[:64]
	}
	if !senderNameRe.MatchString(name) {
		return "unnamed"
	}
	return name
}

// inboxDir resolves the inbox under the caller's home without touching disk.
func inboxDir() (home, dir string, err error) {
	home, err = os.UserHomeDir()
	if err != nil || home == "" {
		return "", "", fmt.Errorf("cannot resolve the caller's home directory: %v", err)
	}
	return home, filepath.Join(home, filepath.FromSlash(inboxRelPath)), nil
}

// ensureInbox creates the inbox and its promoted folder, one real directory at
// a time and never through a symlink.
func ensureInbox() (string, error) {
	home, dir, err := inboxDir()
	if err != nil {
		return "", err
	}
	if err := fsutil.EnsureRealDirAll(home, inboxRelPath+"/"+promotedDirName, abcdhome.DirMode); err != nil {
		if refused := inboxNotRealDir(err); refused != nil {
			return "", refused
		}
		return "", fmt.Errorf("cannot create the inbox: %w", err)
	}
	return dir, nil
}

// inboxNotRealDir turns fsutil's not-a-real-directory error into the inbox's
// refusal, naming the level that was refused — the home itself, ~/.abcd.noindex, the
// inbox or its promoted folder — home-redacted, so the reader is sent to the
// path that is wrong rather than to an inbox that may not exist
// (iss-2609261106286306). It is a refusal (exit 2), not a failure: the inbox is
// never read or written through anything but real directories
// (iss-2609260552250826). Any other error is nil.
func inboxNotRealDir(err error) error {
	var pe *os.PathError
	if !errors.Is(err, fsutil.ErrNotRealDir) || !errors.As(err, &pe) {
		return nil
	}
	return fmt.Errorf("%w: %s is not a real directory (a symlink or a file occupies it), and the inbox is never read or written through one; refusing",
		ErrRefused, fsutil.RedactHome(pe.Path))
}

// peekInbox returns the inbox directory, or "" when it does not exist yet. It
// refuses, level by level through the same fsutil walk ensureInbox creates by,
// every path the filing verbs refuse: the home, ~/.abcd.noindex, the inbox and its
// promoted folder must each be a real directory, so no verb reads through a
// symlink that another would refuse to write through (iss-2609261106287078).
//
// One case reads as no inbox rather than a refusal: a symlink or a file at the
// home or at ~/.abcd.noindex with no inbox behind it. There is nothing there to read,
// and a machine whose ~/.abcd.noindex is a dotfiles symlink must not be told so at every
// session start for an inbox it never had — the stance the rules loader takes on
// ~/.abcd.noindex/rules.json behind a symlinked ~/.abcd.noindex. Filing into it is refused all
// the same, because that would create the inbox through the link.
func peekInbox() (string, error) {
	home, dir, err := inboxDir()
	if err != nil {
		return "", err
	}
	ok, err := fsutil.ProbeRealDirAll(home, inboxRelPath)
	if err == nil && !ok {
		return "", nil
	}
	if err == nil {
		// The inbox stands; its promoted folder may be absent, never unreal.
		if _, err = fsutil.ProbeRealDirAll(dir, promotedDirName); err == nil {
			return dir, nil
		}
	}
	refused := inboxNotRealDir(err)
	if refused == nil {
		return "", fmt.Errorf("cannot read the inbox: %w", err)
	}
	var pe *os.PathError
	if errors.As(err, &pe) && isAncestor(pe.Path, dir) {
		if behind, lerr := fsutil.ExistsNoFollow(dir); lerr == nil && !behind {
			return "", nil
		}
	}
	return "", refused
}

// isAncestor reports whether level is a directory strictly above path.
func isAncestor(level, path string) bool {
	rel, err := filepath.Rel(level, path)
	return err == nil && rel != "." && !strings.HasPrefix(rel, "..")
}

// Filed is where a report landed.
type Filed struct {
	ID string `json:"id"`
	// Path is the report's location with the home directory written as `~`, so
	// no output carries the account's absolute path.
	Path string `json:"path"`
}

// File stamps a parsed report with its sender and the received time and writes
// it into the inbox by an exclusive create. The file holds what Parse accepted,
// written back by abcd, so nothing the reporter wrote chooses a byte of its name
// or reaches the file unparsed.
func File(r Report, s Sender) (Filed, error) {
	if !senderKeyRe.MatchString(s.Key) {
		return Filed{}, fmt.Errorf("%w: the sender has no root-commit key", ErrRefused)
	}
	if !senderNameRe.MatchString(s.Name) {
		s.Name = "unnamed"
	}
	dir, err := ensureInbox()
	if err != nil {
		return Filed{}, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Filed{}, err
	}
	defer root.Close()
	minter := recordid.Minter{Now: now}
	for range 8 {
		id, err := minter.Mint(idFamily)
		if err != nil {
			return Filed{}, err
		}
		stamp := strings.TrimPrefix(id, idFamily+"-")
		r.ReceivedAt = now().UTC().Truncate(time.Second).Format(time.RFC3339)
		r.SenderKey, r.SenderName = s.Key, s.Name
		name := stamp + "-" + s.Key + ".md"
		err = fsutil.CreateExclusiveIn(root, name, serialize(r), fileMode)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return Filed{}, fmt.Errorf("cannot file the report: %w", err)
		}
		return Filed{ID: id, Path: abcdhome.Display("inbox", name)}, nil
	}
	return Filed{}, fmt.Errorf("cannot file the report: every id drawn this second is taken; try again")
}

// Entry is one report as the inbox shows it.
type Entry struct {
	ID         string `json:"id"`
	State      string `json:"state"`
	ReceivedAt string `json:"received_at"`
	SenderKey  string `json:"sender_key"`
	// SenderName is the sender's name, shown plainly here and nowhere abcd
	// commits anything.
	SenderName string `json:"sender_name,omitempty"`
	Kind       string `json:"kind,omitempty"`
	Severity   string `json:"severity,omitempty"`
	Title      string `json:"title,omitempty"`
	// Unreadable says why a waiting file could not be read, naming the template
	// version when that is the reason.
	Unreadable string `json:"unreadable,omitempty"`
	// PromotedTo is the capture a promoted report became.
	PromotedTo string `json:"promoted_to,omitempty"`
	// Report is the whole report, on Show only.
	Report *Report `json:"report,omitempty"`
	// written orders two reports received in the same second, which the
	// second-grained stamp cannot.
	written time.Time
}

// readEntry reads one report file inside root.
func readEntry(root *os.Root, rel, name, state string) Entry {
	m := fileNameRe.FindStringSubmatch(name)
	e := Entry{ID: idFamily + "-" + m[1], State: state, SenderKey: m[2], ReceivedAt: stampTime(m[1])}
	data, err := fsutil.ReadGuardedInRoot(root, rel, maxFiledBytes)
	if err != nil {
		e.State = StateUnreadable
		switch {
		case errors.Is(err, fsutil.ErrTooBig):
			e.Unreadable = fmt.Sprintf("larger than the %d-byte bound a filed report is held to", maxFiledBytes)
		default:
			e.Unreadable = "not a regular file abcd can read"
		}
		return e
	}
	r, err := parseFiled(data)
	if err != nil {
		e.State = StateUnreadable
		e.SenderName = EnvelopeSender(data, e.SenderKey)
		var ve *VersionError
		var fe *FieldError
		switch {
		case errors.As(err, &ve):
			e.Unreadable = ve.Error()
		case errors.As(err, &fe):
			e.Unreadable = "not a report this abcd can read: " + fe.Error()
		default:
			e.Unreadable = "not a report this abcd can read"
		}
		return e
	}
	if r.SenderKey != e.SenderKey {
		e.State = StateUnreadable
		e.Unreadable = "its sender key does not match its file name"
		return e
	}
	e.SenderName, e.Kind, e.Severity, e.Title = r.SenderName, r.Kind, r.Severity, r.Title
	e.ReceivedAt = r.ReceivedAt
	e.Report = &r
	return e
}

// stampTime renders the leading twelve digits of a received stamp as RFC 3339.
func stampTime(stamp string) string {
	t, err := time.Parse("060102150405", stamp[:12])
	if err != nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// reportNames lists the report file names in one folder of the inbox. It reads
// the folder and nothing in it, so its cost does not grow with the reports'
// size.
func reportNames(root *os.Root, sub string) ([]string, error) {
	dirRel := "."
	if sub != "" {
		dirRel = sub
	}
	f, err := root.Open(dirRel)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	names, err := f.Readdirnames(-1)
	f.Close()
	if err != nil {
		return nil, err
	}
	out := names[:0]
	for _, name := range names {
		if fileNameRe.MatchString(name) {
			out = append(out, name)
		}
	}
	return out, nil
}

// readReport reads one report file; a test counts the reads through it.
var readReport = readEntry

// readEntries reads the named report files in one folder of the inbox.
func readEntries(root *os.Root, sub, state string, names []string) []Entry {
	out := make([]Entry, 0, len(names))
	for _, name := range names {
		rel := name
		if sub != "" {
			rel = path.Join(sub, name)
		}
		e := readReport(root, rel, name, state)
		if info, err := root.Lstat(rel); err == nil {
			e.written = info.ModTime()
		}
		out = append(out, e)
	}
	return out
}

// scanFor reads the report files in one folder of the inbox whose received
// stamp is stamp, the digits of the one id a caller is looking for, so finding
// one report reads that report and no other.
func scanFor(root *os.Root, sub, state, stamp string) ([]Entry, error) {
	names, err := reportNames(root, sub)
	if err != nil {
		return nil, err
	}
	keep := names[:0]
	for _, name := range names {
		if strings.HasPrefix(name, stamp+"-") {
			keep = append(keep, name)
		}
	}
	return readEntries(root, sub, state, keep), nil
}

// newestFirst orders entries newest first: by the received second in the id,
// then, within one second, by when the file was written, then by id.
func newestFirst(es []Entry) {
	slices.SortFunc(es, func(a, b Entry) int {
		if c := strings.Compare(b.ID[:len(idFamily)+13], a.ID[:len(idFamily)+13]); c != 0 {
			return c
		}
		if c := b.written.Compare(a.written); c != 0 {
			return c
		}
		return strings.Compare(b.ID, a.ID)
	})
}

// ListLimit is how many waiting reports a listing reads whole: the newest
// ones. The rest are counted from their file names alone.
const ListLimit = 200

// Listing is the inbox's waiting reports, newest first: at most ListLimit of
// them read whole, how many were left out, and the tally of every one that
// waits, the left-out ones included.
type Listing struct {
	Reports []Entry
	Left    int
	Tally   Tally
}

// List returns the newest ListLimit waiting reports, the unreadable ones among
// them, newest first: Waiting's reports alone, for a caller that needs no
// count of the rest. It reads and never writes: an absent inbox is an empty
// list, and nothing is filed.
func List() ([]Entry, error) {
	l, err := Waiting()
	return l.Reports, err
}

// Waiting is List with how many waiting reports it left out and the tally of
// all of them. It reads the inbox's file names, then whole only the reports it
// lists, so no more than ListLimit are read whole however many wait
// (iss-2611150658164454).
func Waiting() (Listing, error) {
	dir, err := peekInbox()
	if err != nil || dir == "" {
		return Listing{Reports: []Entry{}}, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Listing{}, err
	}
	defer root.Close()
	names, err := reportNames(root, "")
	if err != nil {
		return Listing{}, err
	}
	senders := map[string]bool{}
	for _, name := range names {
		senders[fileNameRe.FindStringSubmatch(name)[2]] = true
	}
	out := readEntries(root, "", StateWaiting, newestNames(root, names, ListLimit))
	for i := range out {
		out[i].Report = nil
	}
	newestFirst(out)
	return Listing{Reports: out, Left: len(names) - len(out), Tally: Tally{Reports: len(names), Senders: len(senders)}}, nil
}

// newestNames picks the report file names a listing of the newest limit
// reads whole: the ones newestFirst would put first, by received second, then,
// within the oldest second it reaches, by when each file was written, read
// from its file information alone, then by stamp. So however many reports
// share that second, no more than limit are read whole. It picks them, it does
// not order them: names within a newer second come back by name, and the
// caller sorts what it reads with newestFirst.
func newestNames(root *os.Root, names []string, limit int) []string {
	sorted := slices.Clone(names)
	slices.SortFunc(sorted, func(a, b string) int { return strings.Compare(b, a) })
	if len(sorted) <= limit {
		return sorted
	}
	second := sorted[limit-1][:12]
	start := limit - 1
	for start > 0 && sorted[start-1][:12] == second {
		start--
	}
	end := limit
	for end < len(sorted) && sorted[end][:12] == second {
		end++
	}
	if end == limit {
		return sorted[:limit]
	}
	type named struct {
		name    string
		written time.Time
	}
	group := make([]named, 0, end-start)
	for _, name := range sorted[start:end] {
		g := named{name: name}
		if info, err := root.Lstat(name); err == nil {
			g.written = info.ModTime()
		}
		group = append(group, g)
	}
	slices.SortStableFunc(group, func(a, b named) int {
		if c := b.written.Compare(a.written); c != 0 {
			return c
		}
		return strings.Compare(b.name[:16], a.name[:16])
	})
	out := sorted[:start:start]
	for _, g := range group[:limit-start] {
		out = append(out, g.name)
	}
	return out
}

// Tally is the greeting's two numbers.
type Tally struct {
	Reports int `json:"reports"`
	Senders int `json:"senders"`
}

// Count returns how many reports wait and from how many repositories. It reads
// file names only, so the greeting costs one directory listing however large
// the reports are, and an unreadable report counts: it waits like any other.
func Count() (Tally, error) {
	dir, err := peekInbox()
	if err != nil || dir == "" {
		return Tally{}, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Tally{}, err
	}
	senders := map[string]bool{}
	var t Tally
	for _, e := range entries {
		m := fileNameRe.FindStringSubmatch(e.Name())
		if m == nil || e.IsDir() {
			continue
		}
		t.Reports++
		senders[m[2]] = true
	}
	t.Senders = len(senders)
	return t, nil
}

// Show returns one report, waiting or promoted, whole. The id is checked for
// its shape before anything is read, and it is only ever compared with the
// names already in the inbox: it never becomes a path.
func Show(id string) (Entry, error) {
	m := idRe.FindStringSubmatch(id)
	if m == nil {
		return Entry{}, fmt.Errorf("%w: %q is not a report id (rpt- and sixteen digits)", ErrRefused, id)
	}
	dir, err := peekInbox()
	if err != nil {
		return Entry{}, err
	}
	if dir == "" {
		return Entry{}, fmt.Errorf("%w: no report %s in the inbox", ErrRefused, id)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Entry{}, err
	}
	defer root.Close()
	for _, where := range []struct{ sub, state string }{{"", StateWaiting}, {promotedDirName, StatePromoted}} {
		es, err := scanFor(root, where.sub, where.state, m[1])
		if err != nil {
			return Entry{}, err
		}
		for _, e := range es {
			if e.ID != id {
				continue
			}
			if e.State == StatePromoted {
				e.PromotedTo = promotedTo(root, id)
			}
			return e, nil
		}
	}
	return Entry{}, fmt.Errorf("%w: no report %s in the inbox", ErrRefused, id)
}

// promotion is one line of the promoted log.
type promotion struct {
	Report  string `json:"report"`
	Capture string `json:"capture"`
	// Path is the capture's repository-relative path, so a promotion resumed
	// after a failed move can name it again.
	Path string `json:"path,omitempty"`
	At   string `json:"at"`
}

// promotionOf reads the last line of the promoted log naming report id, and
// whether there is one.
func promotionOf(root *os.Root, id string) (promotion, bool) {
	data, err := fsutil.ReadGuardedInRoot(root, promotedLogName, 4<<20)
	if err != nil {
		return promotion{}, false
	}
	var found promotion
	ok := false
	for _, line := range strings.Split(string(data), "\n") {
		var p promotion
		if json.Unmarshal([]byte(line), &p) == nil && p.Report == id && p.Capture != "" {
			found, ok = p, true
		}
	}
	return found, ok
}

// promotedTo reads the capture id a report became from the promoted log.
func promotedTo(root *os.Root, id string) string {
	p, _ := promotionOf(root, id)
	return p.Capture
}

// Promoted is what a promotion filed.
type Promoted struct {
	Report  string `json:"report"`
	Capture string `json:"capture"`
	// Path is the capture's repository-relative path.
	Path string `json:"path"`
	// Redacted and Degraded are the capture redactor's own report, relayed so
	// the person who promoted can see the text was altered.
	Redacted int    `json:"redacted,omitempty"`
	Degraded string `json:"redaction_degraded,omitempty"`
	// Resumed says this call completed an earlier promotion that filed its
	// capture but did not finish moving the report: nothing new was filed.
	Resumed bool `json:"resumed,omitempty"`
	// Match is the filing-time match's outcome (itd-2609212137116617) when
	// the promotion asked for one: the links written onto the capture, the
	// near misses, or why nothing was compared.
	Match *match.Outcome `json:"match,omitempty"`
}

// Source is the capture source a promoted report is filed under.
const Source = "managed-repo"

// Promote files a waiting report as a capture in the ledger of the repository
// at ledgerRoot, which must be abcd's own checkout by the root commit it stores
// (gitutil.RootCommitAsStored, past replace refs, grafts and a commit-graph),
// through capture's own core, so the promoted report is an
// ordinary ledger record, redacted by the ledger's own scanner before it is
// written. The capture carries the sender's root-commit key and GenericSender,
// never the sender's name, and the report's id as its evidence. The report is
// then moved to the promoted folder and kept. Promotions are serialised by the
// inbox's lock, so two sessions cannot file one report twice.
//
// The promotion is recorded in the promoted log before the report is moved, so
// a move that fails leaves a report still waiting whose capture is already on
// record. Promoting it again files nothing: it finishes the move and names the
// capture the first attempt filed (Resumed).
//
// mc, when non-nil, runs capture's filing-time match (itd-2609212137116617)
// on the report's own title and prose, and the capture carries a typed link
// naming each likely double, exactly as a capture filed by hand does. nil
// files the capture unmatched.
func Promote(ledgerRoot, id string, mc *match.Config) (Promoted, error) {
	m := idRe.FindStringSubmatch(id)
	if m == nil {
		return Promoted{}, fmt.Errorf("%w: %q is not a report id (rpt- and sixteen digits)", ErrRefused, id)
	}
	root, err := gitutil.RootCommitAsStored(ledgerRoot)
	if err != nil {
		return Promoted{}, fmt.Errorf("reading this repository's root commit, which must be abcd's to promote a report: %w", err)
	}
	if root != abcdRootCommit {
		here := "has no root commit"
		if root != "" {
			here = "has root commit " + root
		}
		return Promoted{}, fmt.Errorf("%w: a report is about abcd and is promoted only in abcd's own checkout "+
			"(root commit %s); this repository %s. Run it from a checkout of abcd", ErrRefused, abcdRootCommit, here)
	}
	dir, err := peekInbox()
	if err != nil {
		return Promoted{}, err
	}
	if dir == "" {
		return Promoted{}, fmt.Errorf("%w: no report %s in the inbox", ErrRefused, id)
	}
	if dir, err = ensureInbox(); err != nil {
		return Promoted{}, err
	}
	var out Promoted
	err = fsutil.WithFileLock(filepath.Join(dir, lockFileName), lockTimeout, func() error {
		root, err := os.OpenRoot(dir)
		if err != nil {
			return err
		}
		defer root.Close()
		waiting, err := scanFor(root, "", StateWaiting, m[1])
		if err != nil {
			return err
		}
		var e *Entry
		for i := range waiting {
			if waiting[i].ID == id {
				e = &waiting[i]
			}
		}
		if e == nil {
			if to := promotedTo(root, id); to != "" {
				return fmt.Errorf("%w: report %s was already promoted to %s", ErrRefused, id, to)
			}
			return fmt.Errorf("%w: no waiting report %s in the inbox", ErrRefused, id)
		}
		if e.State == StateUnreadable {
			return fmt.Errorf("%w: report %s is unreadable (%s) and cannot be promoted", ErrRefused, id, e.Unreadable)
		}
		name := m[1] + "-" + e.SenderKey + ".md"
		move := func(capID string) error {
			if err := root.Rename(name, path.Join(promotedDirName, name)); err != nil {
				return fmt.Errorf("filed %s and recorded it, but the report could not be moved to the promoted folder (%w); "+
					"promote it again to finish, which files nothing new", capID, err)
			}
			return nil
		}
		if done, ok := promotionOf(root, id); ok {
			out = Promoted{Report: id, Capture: done.Capture, Path: done.Path, Resumed: true}
			return move(done.Capture)
		}
		req := captureRequest(ledgerRoot, id, *e.Report)
		req.Match = mc
		res, err := capture.Capture(req)
		if err != nil {
			// Capture writes transactionally and sweeps its reservation on any
			// failure, so nothing is filed: the report still waits, and the
			// promotion is refused (exit 2) whatever the ledger's reason.
			return fmt.Errorf("%w: the capture was refused, and the report still waits: %w", ErrRefused, err)
		}
		out = Promoted{Report: id, Capture: res.ID, Path: res.Path, Redacted: res.Redacted, Degraded: res.Degraded, Match: res.Match}
		line, err := json.Marshal(promotion{Report: id, Capture: res.ID, Path: res.Path, At: now().UTC().Format(time.RFC3339)})
		if err != nil {
			return err
		}
		if err := fsutil.AppendLineIn(root, promotedLogName, line, fileMode); err != nil {
			return fmt.Errorf("filed %s, but could not record the promotion, and the report still waits; "+
				"delete that capture before promoting again: %w", res.ID, err)
		}
		return move(res.ID)
	})
	if errors.Is(err, fsutil.ErrLockContention) {
		return Promoted{}, fmt.Errorf("%w: another promotion holds the inbox; retry", ErrRefused)
	}
	return out, err
}

// captureRequest composes the capture a report becomes. Every free-text value
// has the sender's name replaced by GenericSender, whatever its case, so the
// name reaches no file abcd writes into a repository (criterion 7), and every
// record id the sender wrote is made one word (senderIDs), so the capture cites
// nothing of this repository's.
func captureRequest(ledgerRoot, id string, r Report) capture.CaptureRequest {
	named := nameScrubber(r.SenderName)
	rewrote := false
	scrub := func(s string) string {
		out, n := senderIDs(named(s))
		rewrote = rewrote || n > 0
		return out
	}
	// The report's own words, which the filing-time match compares: the
	// provenance lines below are the same on every promoted report, and
	// matched on them two unrelated reports would link each other.
	own := scrub(r.Title) + "\n\n" + scrub(r.Prose)
	var b strings.Builder
	b.WriteString(own)
	b.WriteString("\n")
	if r.Remedy != "" {
		fmt.Fprintf(&b, "\nRemedy the reporter proposes: %s\n", scrub(r.Remedy))
	}
	fmt.Fprintf(&b, "\nReported by %s (root commit %s) through the abcd inbox as %s, a %s against abcd %s, surface %s.\n",
		GenericSender, r.SenderKey, id, r.Kind, scrub(r.AbcdVersion), scrub(r.Surface))
	fmt.Fprintf(&b, "\nEvidence:\n\n- %s (the report, kept in the inbox)\n", id)
	for _, e := range r.Evidence {
		fmt.Fprintf(&b, "- %s\n", scrub(e))
	}
	foundAt := scrub(r.Surface)
	if rewrote {
		b.WriteString("\nEvery record id the report names is its sender's own, not this repository's, " +
			"so each is written as one word, family and number together, and cites nothing here.\n")
	}
	// Every new issue carries a remedy (ruling BX3 of 2026-09-29), and a
	// promoted report's is always the machine value (ruling H12), so the
	// record is filed and a drain skips it until a person writes a real
	// remedy. Pending the person's ruling CL1, outside text never becomes a
	// drain-eligible remedy without a person naming it: the reporter's
	// proposal stays in the body above, for a person to adopt with
	// `capture remedy`.
	return capture.CaptureRequest{
		RepoRoot:    ledgerRoot,
		Text:        b.String(),
		Severity:    capture.Severity(r.Severity),
		Category:    capture.Category(r.Category),
		Source:      capture.Source(Source),
		FoundDuring: fmt.Sprintf("abcd inbox report %s from %s (root commit %s)", id, GenericSender, r.SenderKey),
		FoundAt:     foundAt,
		Remedy:      issueschema.MachineRemedy,
		MatchText:   own,
	}
}

// senderIDRe is a record family abcd resolves that starts a word and is
// followed by a number, whatever run of separators stands between them. The
// families are recordid.CitedFamilies, the list recordid.CitedIDRe is built
// from, never a copy kept here: a copy missed the decision records (dcn) and
// let a sender's dcn-N cite abcd's own (iss-2610160608389169).
var senderIDRe = regexp.MustCompile(`(?i)(^|[^a-z0-9])(` +
	strings.Join(recordid.CitedFamilies(), "|") + `)[^a-z0-9]+([0-9])`)

// senderIDs writes every record id in s as one word, family and number
// together (the sender's iss-12 becomes iss12), and returns how many it
// rewrote. A report's ids name records in its sender's ledger. Copied into a
// capture as written, a long one fails record-lint's prose_citation_resolves
// and a short one silently cites this repository's own record of that number.
// The one-word form is outside the cited grammar, and stays so when capture
// derives the record's slug from the text: the slug joins words with hyphens,
// which is why any separator is taken out, not only the hyphen. The number
// survives, so a reader can still ask the sender about it.
func senderIDs(s string) (string, int) {
	n := 0
	out := senderIDRe.ReplaceAllStringFunc(s, func(m string) string {
		n++
		sm := senderIDRe.FindStringSubmatch(m)
		return sm[1] + sm[2] + sm[3]
	})
	return out, n
}

// nameScrubber returns a function replacing every occurrence of name that
// stands as a word with GenericSender. A directory name reaches prose spelt many
// ways, so the match is case-insensitive and reads the name as its parts — split
// at `-`, `_`, `.` and a lower-to-upper case change — joined by any one of those
// separators, a space, or nothing: `acme-secret`, `acme_secret`, `acme secret`,
// `acmesecret` and `AcmeSecret` are one name. Where the name is the last segment
// of a forge address (`host/owner/name`, `host:owner/name`), the owner segment
// goes with it, since an organisation names a sender as surely as a repository
// does; the host is kept.
//
// A word boundary is still required, so a short name does not rewrite ordinary
// words that happen to contain it ("cap" inside "capture"): the match may not
// run on into a letter, nor into a digit where the name's own edge is a digit.
// A letter-to-digit change is a boundary, so `acme-secret2` is caught.
//
// A name that is a common word (commonName) is replaced only as the last
// segment of a forge address, never as a word: rewriting every `cli` or `go`
// in the prose would turn the account into nonsense and protect nothing, since
// the word identifies no one, while the owner segment beside it in an address
// does.
func nameScrubber(name string) func(string) string {
	parts := nameParts(name)
	if len(parts) == 0 {
		return func(s string) string { return s }
	}
	quoted := make([]string, len(parts))
	for i, p := range parts {
		quoted[i] = regexp.QuoteMeta(p)
	}
	forge := `(?:([a-z0-9-]+(?:\.[a-z0-9-]+)+[/:])[a-z0-9._-]+/)` // a forge address's host, then its owner
	if !commonName(parts) {
		forge += `?`
	}
	re := regexp.MustCompile(`(?i)` + forge + `(` + strings.Join(quoted, `[-_.\s]?`) + `)`)
	return func(s string) string {
		var b strings.Builder
		last := 0
		for _, m := range re.FindAllStringSubmatchIndex(s, -1) {
			nameStart, nameEnd := m[4], m[5]
			if runsOn(s, nameStart-1, s[nameStart]) || runsOn(s, nameEnd, s[nameEnd-1]) {
				continue
			}
			keep := m[0]
			if m[2] >= 0 {
				keep = m[3] // keep the host, drop the owner with the name
			}
			b.WriteString(s[last:keep])
			b.WriteString(GenericSender)
			last = m[1]
		}
		b.WriteString(s[last:])
		return b.String()
	}
}

// commonNames are single words a repository directory is often named that
// prose also uses as words: what a repository holds or is for, the fallback
// name repoName gives a directory it cannot use, and abcd's own name, which
// every report mentions. The list is short on purpose; a name of three letters
// or fewer is common whatever it spells.
var commonNames = map[string]bool{
	"unnamed": true, "abcd": true,
	"app": true, "apps": true, "backend": true, "blog": true, "build": true, "client": true, "code": true,
	"config": true, "core": true, "data": true, "demo": true, "deploy": true, "docs": true, "dotfiles": true,
	"example": true, "examples": true, "frontend": true, "home": true, "infra": true, "main": true,
	"notes": true, "plugin": true, "plugins": true, "project": true, "repo": true, "sandbox": true,
	"scratch": true, "scripts": true, "server": true, "service": true, "site": true, "temp": true,
	"template": true, "test": true, "tests": true, "tools": true, "utils": true, "website": true, "work": true,
}

// commonName reports whether a name spelt from parts is a common word: one
// part that is three letters or fewer, or one of commonNames.
func commonName(parts []string) bool {
	if len(parts) != 1 {
		return false
	}
	w := strings.ToLower(parts[0])
	return len(w) <= 3 || commonNames[w]
}

// nameParts splits a directory name into the words it is spelt from.
func nameParts(name string) []string {
	var parts []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			parts = append(parts, cur.String())
			cur.Reset()
		}
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c == '-' || c == '_' || c == '.':
			flush()
			continue
		case c >= 'A' && c <= 'Z' && i > 0 && name[i-1] >= 'a' && name[i-1] <= 'z':
			flush()
		}
		cur.WriteByte(c)
	}
	flush()
	return parts
}

// runsOn reports whether the byte at s[i] continues a word whose edge byte is
// edge: a letter always does, and a digit does when the edge is a digit.
func runsOn(s string, i int, edge byte) bool {
	if !wordByte(s, i) {
		return false
	}
	c := s[i]
	isDigit := func(c byte) bool { return c >= '0' && c <= '9' }
	return !isDigit(c) || isDigit(edge)
}

// wordByte reports whether s[i] exists and is an ASCII letter or digit.
func wordByte(s string, i int) bool {
	if i < 0 || i >= len(s) {
		return false
	}
	c := s[i]
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}
