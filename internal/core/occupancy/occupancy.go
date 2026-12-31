// Package occupancy records the checkout each running host session started
// in, so a verb that writes records can tell when the main working tree it is
// about to write into is shared with another live session
// (iss-2610240859590333).
//
// On 2026-10-24 a session filed an issue, an intent, an ADR and two
// regenerated indexes into a main checkout another live session was working
// in, folding the peer's untracked draft into the indexes. The rule that a
// concurrent session works in its own worktree held only as prose. The
// session-start hook now writes one marker per session under abcd's home,
// naming the checkout and the host process; a record-writing verb counts the
// markers for its checkout whose host is still running.
//
// A marker is keyed on the host process, not on a heartbeat, so a session
// that ended without a SessionEnd hook (a crash, a killed terminal, a hook the
// host cut short) stops counting the moment its process is gone. One host
// runs one session at a time, so a new marker replaces any other under the
// same host (a /clear or a resume whose SessionEnd never ran), and each Note
// prunes every marker whose host has ended.
//
// The folder is reached through one walk from home and every file through
// that descriptor, with the guards the session-name register has: a symlinked
// ~/.abcd.noindex or folder is refused, and a marker another account owns or
// can write is not read.
package occupancy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/abcdrepo"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// dirLeaf is the markers' folder under abcd's home.
const dirLeaf = "occupancy"

// maxMarkerBytes bounds one marker's read: a marker is a few hundred bytes.
const maxMarkerBytes = 4 << 10

// sessionIDRe is the shape a session id must have to name a file.
var sessionIDRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

// marker is one running session's record.
type marker struct {
	SessionID     string `json:"session_id"`
	Checkout      string `json:"checkout"`
	HostPID       int    `json:"host_pid"`
	HostStartUnix int64  `json:"host_start_unix"`
	HostReadMS    int64  `json:"host_read_ms,omitempty"`
	// HostStartTicks is the host's start on the boot clock
	// (sessionname.Host.StartTicks), where the reading that found the host gave
	// one; absent on macOS, whose reader gives none.
	HostStartTicks int64 `json:"host_start_ticks,omitempty"`
	// HostBootID names the boot HostStartTicks counts from
	// (sessionname.Host.BootID); absent where the reading gave none, and in a
	// marker written before it was kept, which is matched by its start time.
	HostBootID string `json:"host_boot_id,omitempty"`
}

// host is the host process the marker was written for, as that reading saw it.
// A marker holding the host's start on the boot clock is matched by it against
// a reading that holds one too, which is what keeps a session on its host
// across a setting of the wall clock: a run's driver is judged alive on that
// clock, so the session it is must be found on it as well, or a step would
// take its own host for another driver. A marker holding none is matched by
// the start time, which on Linux such a setting moves, and it stays so until
// the session's next start writes it again.
func (m marker) host() sessionname.Host {
	return sessionname.Host{PID: m.HostPID, StartUnix: m.HostStartUnix, Slack: time.Duration(m.HostReadMS) * time.Millisecond,
		StartTicks: m.HostStartTicks, BootID: m.HostBootID}
}

func validID(id string) bool {
	return sessionIDRe.MatchString(id) && id != "." && id != ".."
}

// found is one marker as read: its file name, its bytes, and what they say.
type found struct {
	leaf string
	raw  []byte
	m    marker
}

// open walks to the markers' folder from home, creating it when create is
// set. An absent folder opened without create is (nil, nil).
func open(home string, create bool) (*os.Root, error) {
	if home == "" || !filepath.IsAbs(home) {
		return nil, errors.New("there is no home folder to keep the markers in")
	}
	rel := abcdhome.Rel(dirLeaf)
	if !create {
		if _, err := os.Lstat(filepath.Join(home, filepath.FromSlash(rel))); errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
	}
	return fsutil.EnsureHomeScope(home, rel, abcdhome.DirMode)
}

// readAll reads every marker in dir that passes the guards. A file that does
// not, or that does not parse as the marker its name says, is skipped: it
// names no session this package can vouch for.
func readAll(dir *os.Root, home string) ([]found, error) {
	out, _, err := readAllCounted(dir, home)
	return out, err
}

// PassedOver is what a counted reading of the markers' folder passed over: how many
// files named as markers (ending in .json) it could not read as one, and the first of
// their names in byte order, cleaned for a terminal and bounded, "" where none was.
type PassedOver struct {
	Count int
	First string
}

// maxPassedName bounds the name PassedOver gives.
const maxPassedName = 96

// readAllCounted is readAll, saying also what it passed over among the files named as
// markers (ending in .json): one that is not a regular file, fails a guard or its read,
// or does not parse as the marker its name says.
func readAllCounted(dir *os.Root, home string) ([]found, PassedOver, error) {
	f, err := dir.Open(".")
	if err != nil {
		return nil, PassedOver{}, err
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil {
		return nil, PassedOver{}, err
	}
	var out []found
	count, first := 0, ""
	pass := func(leaf string) {
		if count++; count == 1 || leaf < first {
			first = leaf
		}
	}
	for _, e := range entries {
		leaf := e.Name()
		if !strings.HasSuffix(leaf, ".json") {
			continue
		}
		if !e.Type().IsRegular() {
			pass(leaf)
			continue
		}
		raw, refusal, err := fsutil.ReadHomeDeclarationDenyingIn(dir, home, abcdhome.Rel(dirLeaf, leaf), maxMarkerBytes, 0)
		if err != nil || refusal != fsutil.DeclarationOK {
			pass(leaf)
			continue
		}
		var m marker
		if json.Unmarshal(raw, &m) != nil || m.SessionID+".json" != leaf {
			pass(leaf)
			continue
		}
		out = append(out, found{leaf, raw, m})
	}
	return out, PassedOver{Count: count, First: cleanName(first)}, nil
}

// cleanName is a file's name as a terminal may show it: control and escape sequences
// stripped, and bounded to maxPassedName runes.
func cleanName(leaf string) string {
	s := termsafe.Sanitize(leaf)
	if r := []rune(s); len(r) > maxPassedName {
		s = string(r[:maxPassedName]) + "…"
	}
	return s
}

// removeIfUnchanged removes f's file only when it still holds the bytes f was
// read with, so a marker a session rewrote after the read is kept.
func removeIfUnchanged(dir *os.Root, home string, f found) {
	raw, refusal, err := fsutil.ReadHomeDeclarationDenyingIn(dir, home, abcdhome.Rel(dirLeaf, f.leaf), maxMarkerBytes, 0)
	if err == nil && refusal == fsutil.DeclarationOK && bytes.Equal(raw, f.raw) {
		_ = dir.Remove(f.leaf)
	}
}

// sameHost reports whether two markers name one host process: the same id, and
// the same start, told on the boot clock where both hold it from the same boot
// and otherwise by the start time each was written with.
func sameHost(a, b marker) bool {
	if a.HostPID != b.HostPID {
		return false
	}
	if sessionname.SameBoot(a.HostStartTicks, a.HostBootID, b.HostStartTicks, b.HostBootID) {
		return a.HostStartTicks == b.HostStartTicks
	}
	return a.HostStartUnix == b.HostStartUnix
}

// Note records that the session sessionID, run by host, started in checkout,
// an absolute working-tree top. It replaces any earlier marker for the
// session, removes every other marker under the same host, and prunes those
// whose host tab no longer shows running.
func Note(home, sessionID, checkout string, host sessionname.Host, tab sessionname.Table) error {
	if !validID(sessionID) {
		return errors.New("occupancy: the session id cannot name a marker")
	}
	if !filepath.IsAbs(checkout) || host.PID <= 1 {
		return errors.New("occupancy: a marker needs an absolute checkout and a host process")
	}
	dir, err := open(home, true)
	if err != nil {
		return fmt.Errorf("occupancy: %w", err)
	}
	defer dir.Close()
	mine := marker{
		SessionID: sessionID, Checkout: canonical(checkout),
		HostPID: host.PID, HostStartUnix: host.StartUnix, HostReadMS: host.Slack.Milliseconds(),
		HostStartTicks: host.StartTicks, HostBootID: host.BootID,
	}
	data, err := json.Marshal(mine)
	if err != nil {
		return err
	}
	if err := fsutil.WriteFileAtomicInRoot(dir, sessionID+".json", data, abcdhome.FileMode); err != nil {
		return fmt.Errorf("occupancy: %w", err)
	}
	others, err := readAll(dir, home)
	if err != nil {
		return nil // the marker is written; pruning waits for the next start
	}
	for _, f := range others {
		if f.m.SessionID == sessionID {
			continue
		}
		if sameHost(f.m, mine) || !tab.Alive(f.m.host()) {
			removeIfUnchanged(dir, home, f)
		}
	}
	return nil
}

// SessionOn is the session whose marker names host, "" when none does or the
// markers cannot be read: one host runs one session at a time.
func SessionOn(home string, host sessionname.Host) string {
	s, _ := ReadSessionOn(home, host)
	return s
}

// ReadSessionOn is SessionOn for a caller that must know the difference: an error says
// the markers cannot be read, and "" with none says no marker names host.
func ReadSessionOn(home string, host sessionname.Host) (string, error) {
	s, _, err := ReadSessionOnCounted(home, host)
	return s, err
}

// ReadSessionOnCounted is ReadSessionOn, saying also what marker files it passed over: a
// file in the markers' folder named as a marker that is not a regular file, fails a guard
// or its read, or does not parse as the marker its name says. Any of them may be the
// marker of the session on host, so a caller that must not take a marker it could not
// read for no session takes a count above zero as unsure. The count is of the whole
// folder, the session found or not, and First names one of them for the person to remove
// or repair.
func ReadSessionOnCounted(home string, host sessionname.Host) (session string, passed PassedOver, err error) {
	cannot := func(err error) error {
		return fmt.Errorf("the session markers in %s cannot be read: %w", abcdhome.Display(dirLeaf), err)
	}
	dir, err := open(home, false)
	if err != nil {
		return "", PassedOver{}, cannot(err)
	}
	if dir == nil {
		return "", PassedOver{}, nil
	}
	defer dir.Close()
	all, passed, err := readAllCounted(dir, home)
	if err != nil {
		return "", PassedOver{}, cannot(err)
	}
	for _, f := range all {
		if sessionname.SameHost(f.m.host(), host) {
			return f.m.SessionID, passed, nil
		}
	}
	return "", passed, nil
}

// Session is one running session as its marker names it: its id and the
// checkout it started in, symlinks resolved.
type Session struct {
	ID       string
	Checkout string
}

// Live is every session whose marker names a host still running, sorted by
// id: what a reader telling one session's work from another's needs (the
// away mode's stop check). The process table is read, through readTable,
// only when a marker is found, and nothing is written: a marker whose host has
// ended is left for the next Note to prune. An absent folder is none; markers
// that cannot be read, or a table that cannot, are an error.
func Live(home string, readTable func() (sessionname.Table, error)) ([]Session, error) {
	dir, err := open(home, false)
	if err != nil {
		return nil, fmt.Errorf("occupancy: %w", err)
	}
	if dir == nil {
		return nil, nil
	}
	defer dir.Close()
	all, err := readAll(dir, home)
	if err != nil {
		return nil, fmt.Errorf("occupancy: %w", err)
	}
	if len(all) == 0 {
		return nil, nil
	}
	tab, err := readTable()
	if err != nil {
		return nil, fmt.Errorf("occupancy: %w", err)
	}
	var out []Session
	for _, f := range all {
		if tab.Alive(f.m.host()) {
			out = append(out, Session{ID: f.m.SessionID, Checkout: f.m.Checkout})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Forget removes the session's marker. A missing marker or folder is not an
// error.
func Forget(home, sessionID string) error {
	if !validID(sessionID) {
		return nil
	}
	dir, err := open(home, false)
	if err != nil || dir == nil {
		return err
	}
	defer dir.Close()
	if err := dir.Remove(sessionID + ".json"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// sharers returns the ids of the sessions whose marker names checkout and
// whose host is still running, one per host process, sorted. The process
// table is read, through readTable, only when two or more markers name
// checkout, so a checkout no one else works in costs one folder read and a
// stat of each marker spelt otherwise. A marker whose host has ended is
// removed.
func sharers(home, checkout string, readTable func() (sessionname.Table, error)) ([]string, error) {
	dir, err := open(home, false)
	if err != nil {
		return nil, fmt.Errorf("occupancy: %w", err)
	}
	if dir == nil {
		return nil, nil
	}
	defer dir.Close()
	all, err := readAll(dir, home)
	if err != nil {
		return nil, fmt.Errorf("occupancy: %w", err)
	}
	want := canonical(checkout)
	wantInfo, _ := os.Stat(want)
	var named []found
	for _, f := range all {
		if f.m.Checkout == want || sameDir(f.m.Checkout, wantInfo) {
			named = append(named, f)
		}
	}
	if len(named) < 2 {
		return nil, nil
	}
	tab, err := readTable()
	if err != nil {
		return nil, err
	}
	var live []found
	for _, f := range named {
		if !tab.Alive(f.m.host()) {
			removeIfUnchanged(dir, home, f)
			continue
		}
		dup := false
		for _, l := range live {
			if sameHost(l.m, f.m) {
				dup = true
				break
			}
		}
		if !dup {
			live = append(live, f)
		}
	}
	ids := make([]string, 0, len(live))
	for _, f := range live {
		ids = append(ids, f.m.SessionID)
	}
	sort.Strings(ids)
	return ids, nil
}

// canonical is path with its symlinks resolved where they can be, so a
// checkout reached as /tmp/x and as /private/tmp/x is one checkout.
func canonical(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return filepath.Clean(path)
}

// sameDir reports whether the directory path names is the one want
// describes, so a checkout spelt in another case on a case-insensitive
// filesystem, or in another Unicode normalization, is the same checkout.
func sameDir(path string, want os.FileInfo) bool {
	if want == nil {
		return false
	}
	fi, err := os.Stat(path)
	return err == nil && os.SameFile(fi, want)
}

// mainWorkingTree reports whether root, a working-tree top, is a repository's
// main working tree rather than a linked worktree: git keeps a directory at a
// main tree's .git and a file at a linked one's.
func mainWorkingTree(root string) bool {
	fi, err := os.Stat(filepath.Join(root, ".git"))
	return err == nil && fi.IsDir()
}

// SharedError is Check's refusal: the main working tree a record would be
// written into is one Sessions live sessions work in.
type SharedError struct{ Sessions int }

func (e *SharedError) Error() string {
	return fmt.Sprintf("%d live sessions work in this main checkout, so a record written here lands under all of them. "+
		"Work in a worktree of your own in the machine-scoped store: "+
		"git worktree add %s -b <branch> origin/main, where <root-sha> is what `git rev-list --max-parents=0 HEAD` prints, "+
		"and run this from there. Nothing was written.",
		e.Sessions, abcdhome.Display("worktrees", "<root-sha>", "<name>"))
}

// Check is the one judgement every record writer makes before it writes into
// root (iss-2610240859590333): a *SharedError when root is a main working tree
// two or more live sessions work in, nil when it is a linked worktree or one
// session or none works there, and another error when the count could not be
// made, which the caller reports and writes past: a count it cannot make is
// not evidence that the checkout is shared.
func Check(home, root string, readTable func() (sessionname.Table, error)) error {
	if !mainWorkingTree(root) {
		return nil
	}
	ids, err := sharers(home, root, readTable)
	if err != nil {
		return err
	}
	if len(ids) < 2 {
		return nil
	}
	return &SharedError{Sessions: len(ids)}
}

// treeOf returns the working-tree top a file at path would be written into
// on its cleaned reading: the nearest ancestor of path holding a .git entry,
// a directory at a main working tree's top and a file at a linked one's. The
// path is cleaned and its symlinks resolved first, so a write through a link
// is judged by the tree it lands in; a ".." after a link can land elsewhere
// on the raw reading, which CheckPath judges too. It runs no git subprocess,
// so the hook on the host's file tools stays cheap on every write
// (iss-2610280051498465). ok is false for a relative path and for one in no
// checkout.
func treeOf(path string) (root string, ok bool) {
	if !filepath.IsAbs(path) {
		return "", false
	}
	return treeAt(landing(filepath.Clean(path)))
}

// treeAt is treeOf's walk up from a path already resolved.
func treeAt(dir string) (string, bool) {
	for {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

// maxHops bounds the symlinks landing follows, as the kernel's own limit
// does; a chain longer than that is one the write fails on anyway.
const maxHops = 40

// landing is where a write to the absolute path p lands: each component that
// exists is taken as the kernel takes it, a symlink followed (one whose
// target is not yet made included, since writing through it makes that
// target) and a ".." stepping up from the directory reached so far, not from
// the name spelt before it. The part not yet made is joined as written.
func landing(p string) string {
	hops := 0
	return follow(p, &hops)
}

func follow(p string, hops *int) string {
	vol := filepath.VolumeName(p)
	sep := string(filepath.Separator)
	cur := vol + sep
	for _, c := range strings.Split(p[len(vol):], sep) {
		switch c {
		case "", ".":
			continue
		case "..":
			cur = filepath.Dir(cur)
			continue
		}
		next := filepath.Join(cur, c)
		fi, err := os.Lstat(next)
		if err != nil || fi.Mode()&os.ModeSymlink == 0 || *hops >= maxHops {
			cur = next
			continue
		}
		target, err := os.Readlink(next)
		if err != nil {
			cur = next
			continue
		}
		*hops++
		if !filepath.IsAbs(target) {
			target = cur + sep + target
		}
		cur = follow(target, hops)
	}
	return cur
}

// CheckPath is Check on the working tree a file at path would be written
// into, for a writer that names a file rather than a checkout: the hook on
// the host's own file tools. A path in no checkout is nil, and so is one in
// that tree's local tier: it is ignored and kept for that checkout alone, so
// a file written there lands in no peer's index, and the SCRATCH rule sends
// a linked worktree's handovers and helper scripts to the main checkout's.
//
// A path is judged twice when its spelling and the kernel can disagree: as
// cleaned before it is resolved (how a writer that normalizes the path first
// reads it) and as written (how the kernel resolves a ".." after a symlink).
// Either reading landing in a shared main checkout outside its tier refuses
// the write, so no spelling opens the exemption.
func CheckPath(home, path string, readTable func() (sessionname.Table, error)) error {
	if !filepath.IsAbs(path) {
		return nil
	}
	readings := []string{landing(filepath.Clean(path))}
	if raw := landing(path); raw != readings[0] {
		readings = append(readings, raw)
	}
	tier := filepath.FromSlash(localtier.RelDir)
	var failed error
	for _, at := range readings {
		root, ok := treeAt(at)
		if !ok {
			continue
		}
		if rel, err := filepath.Rel(root, at); err == nil &&
			(rel == tier || strings.HasPrefix(rel, tier+string(filepath.Separator))) {
			continue
		}
		var shared *SharedError
		switch err := Check(home, root, readTable); {
		case errors.As(err, &shared):
			return err
		case err != nil && failed == nil:
			failed = err
		}
	}
	return failed
}

// worktreeCommand is the command that makes a worktree of one's own for the
// repository whose working tree root is (Command).
func worktreeCommand(root string) string {
	return Command(root) + " ahoy worktree add <name>"
}

// Command is how abcd is run in the repository whose working tree root is: its
// own script in a source checkout of abcd, whose plugin binary is stale by
// construction, and the installed abcd anywhere else.
func Command(root string) string {
	if abcdrepo.LooksLikeSourceTree(root) {
		return "scripts/abcd.sh"
	}
	return "abcd"
}

// AgentSessionMarkers are the variables whose presence says an agent's session
// runs a command, whoever's terminal it holds: a harness's own markers, and
// those other agent hosts set for the commands they run. The record writers
// read them (through the CLI's agent test), and every test harness that runs
// a writer in a main-tree fixture clears them, from this one list. They filter
// a cooperating agent's mistakes; an agent that clears them is not told apart
// by any check a process can make.
var AgentSessionMarkers = []string{"CLAUDECODE", "CLAUDE_CODE_SESSION_ID", "CLAUDE_CODE_ENTRYPOINT",
	"AI_AGENT", "OPENCODE", "GEMINI_CLI", "CODEX_SANDBOX", "CURSOR_AGENT"}

// AgentError is the refusal of an agent session's record write into a main
// working tree, whatever the count of live sessions there
// (iss-2612111035265445, dcn-2612111200395493): agents and drains do all
// record writing in a linked worktree. Marker names the variable that says an
// agent's session runs the writer, "" for a write through the host's own file
// tools, which only an agent makes; Record is the record's path under the
// working tree, "" for a verb, which names no one file before it writes, and
// Root that working tree, set with Record.
type AgentError struct {
	Marker  string
	Record  string
	Root    string
	Command string
}

func (e *AgentError) Error() string {
	who := "an agent's session makes this write"
	if e.Marker != "" {
		who = "an agent's session runs this (" + e.Marker + " is set)"
	}
	what := ""
	if e.Record != "" {
		what = ", and " + e.Record + " is a record in one"
	}
	then := "run this from the path it prints"
	if e.Record != "" {
		then = "write the record there"
	}
	return who + ", and an agent writes records only in a linked worktree, never in a repository's main checkout" + what +
		" (dcn-2612111200395493). Make a worktree of your own with `" + e.Command +
		"` and " + then + ". Nothing was written."
}

// personsMainTree reports whether root, a working-tree top, is a main working
// tree a person works in: a main working tree that is not a lab's snapshot. A
// lab's snapshot is a standalone clone under the lab store
// (~/.abcd.noindex/lab/), made for an agent to probe a pinned build in, and is
// not the person's checkout (dcn-2612111810220872).
func personsMainTree(root string) bool {
	return mainWorkingTree(root) && !inLabStore(root)
}

// PersonsMainTreeAt is the person's main working tree a write to path lands
// in (personsMainTree), and where in it: path as the kernel opens it, symlinks
// followed. ok is false for a relative path, a path in no checkout, a linked
// worktree and a lab's snapshot.
func PersonsMainTreeAt(path string) (root, at string, ok bool) {
	if !filepath.IsAbs(path) {
		return "", "", false
	}
	at = landing(filepath.Clean(path))
	root, ok = treeAt(at)
	if !ok || !personsMainTree(root) {
		return "", "", false
	}
	return root, at, true
}

// WorktreeCommand is the command that makes a worktree of one's own for the
// repository whose working tree root is.
func WorktreeCommand(root string) string { return worktreeCommand(root) }

// inLabStore reports whether root lies under the lab store of the account's
// home, symlinks resolved on both sides.
func inLabStore(root string) bool {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return false
	}
	rel, err := filepath.Rel(canonical(abcdhome.Path(home, "lab")), canonical(root))
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// CheckAgent is the judgement every record writer makes for an agent's
// session before it writes into root: an *AgentError when root is a person's
// main working tree, nil when it is a linked worktree, a lab's snapshot or no
// checkout. marker is the variable that says an agent runs the writer; "" is
// a person's own hand use, which is never refused here, so a person working
// alone is never held up.
func CheckAgent(root, marker string) error {
	if marker == "" || !personsMainTree(root) {
		return nil
	}
	return &AgentError{Marker: marker, Command: worktreeCommand(root)}
}

// CheckRecordPath is the judgement of a file the host's own tools are about
// to write, which only an agent writes: an *AgentError when, on either
// reading CheckPath takes of the path, it lands under a record family's
// folder (recordid.FamilyRootDirs) in a person's main working tree, new or
// tracked, whatever the count of live sessions there. A family's folder is
// matched by identity where it exists (os.SameFile) and otherwise by each
// path component folded rune by rune, so no spelling a case-insensitive
// volume resolves to the folder (a long s for an s, a Kelvin sign for a k)
// passes. A relative path and one in no checkout are nil.
func CheckRecordPath(path string) error {
	if !filepath.IsAbs(path) {
		return nil
	}
	readings := []string{landing(filepath.Clean(path))}
	if raw := landing(path); raw != readings[0] {
		readings = append(readings, raw)
	}
	for _, at := range readings {
		root, ok := treeAt(at)
		if !ok || !personsMainTree(root) {
			continue
		}
		rel, err := filepath.Rel(root, at)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		for _, dir := range recordid.FamilyRootDirs() {
			if underFamily(root, parts, dir) {
				return &AgentError{Record: filepath.ToSlash(rel), Root: root, Command: worktreeCommand(root)}
			}
		}
	}
	return nil
}

// underFamily reports whether the path parts, relative to the working tree
// root, lie at or under the family folder dir (slash-separated): each of
// dir's components matches the part at its place folded rune by rune
// (strings.EqualFold, which folds a long s to s and a Kelvin sign to k), or
// the leading parts name the very folder root/dir names.
func underFamily(root string, parts []string, dir string) bool {
	want := strings.Split(dir, "/")
	if len(parts) < len(want) {
		return false
	}
	folded := true
	for i, w := range want {
		if !strings.EqualFold(parts[i], w) {
			folded = false
			break
		}
	}
	if folded {
		return true
	}
	fam, err := os.Stat(filepath.Join(root, filepath.FromSlash(dir)))
	if err != nil {
		return false
	}
	got, err := os.Stat(filepath.Join(append([]string{root}, parts[:len(want)]...)...))
	return err == nil && os.SameFile(fam, got)
}
