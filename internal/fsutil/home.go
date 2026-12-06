package fsutil

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/intentdriven/abcd/internal/termsafe"
)

// ErrHomeScopeSymlinked is the refusal for a home-scoped path whose DIRECTORY
// is a symbolic link: ~/.abcd.noindex itself, or a directory below it on the way to the
// file. It is the one rule every reader and writer of the caller's machine
// scope applies, stated for the rules loader in AGENTS.md: a dotfiles-symlinked
// ~/.abcd.noindex can never host a file abcd trusts. HomeScopeLink returns it wrapped
// in a *HomeScopeLinkError, so errors.Is finds it.
var ErrHomeScopeSymlinked = errors.New("fsutil: a directory of this home-scoped path is a symlink")

// HomeScopeLinkError names the symlinked directory in tilde form. Its message
// is the whole operator-facing sentence, the remedy included, so every reader
// and writer that refuses says the same thing.
type HomeScopeLinkError struct {
	// Link is the symlinked directory in tilde form ("~/.abcd.noindex").
	Link string
}

func (e *HomeScopeLinkError) Error() string {
	return e.Link + " is a symlink, which abcd refuses rather than follows; replace the link with a real directory to keep abcd's files there"
}

func (e *HomeScopeLinkError) Unwrap() error { return ErrHomeScopeSymlinked }

// HomeScopeLink is the check behind that rule. rel is a slash path relative to
// home (".abcd/path-entry", ".abcd/credentials.json"); every DIRECTORY
// component of it — ~/.abcd.noindex first, never home itself and never the leaf, whose
// own guard is the reader's or the writer's — is Lstat'd, and the first that
// is a symlink is refused with a *HomeScopeLinkError naming it in tilde form
// (wrapping ErrHomeScopeSymlinked). A component that is absent, or that this
// uid cannot search, is not a link and ends the walk: nothing below it can be
// reached through a link that is not there.
//
// It judges by path, so it answers for the layout and not for a race: a
// caller that must hold the answer through its use — every reader and writer of
// a file there — reaches the file through OpenHomeScope or EnsureHomeScope,
// which judge each level the same way and keep the descriptor of the directory
// judged. A caller may still call HomeScopeLink first to refuse early, before
// any other work, in the same words.
//
// It exists because every home-scoped primitive guards the LEAF (O_NOFOLLOW,
// an Lstat of the file) and resolves the directories above it through the
// kernel, which follows a link without comment. A ~/.abcd.noindex symlinked into a
// dotfiles checkout therefore hosted a path-entry that decides which binary the
// hook shims execute, a cache attestation that decides which binary is promoted
// onto PATH, and a credentials.json written into a repository — while the rules
// loader beside them refused its rules.json there (iss-2609281017573862,
// iss-2609260958587561). One check, called by all of them, is what keeps the
// rule from drifting per reader.
//
// home itself is deliberately not judged: a home directory reached through a
// link (/home -> /usr/home, a relocated account) is the machine's layout, not a
// declaration the caller could have made somewhere else, and refusing it would
// refuse every account laid out that way.
//
// rel must be a clean relative path (ValidRelPath); anything else is refused
// with an *os.PathError wrapping os.ErrInvalid rather than judged. An escaping
// rel ("../x/f") leaves home before any directory below it is reached, and an
// absolute one would judge home itself, so passing either would vouch for a
// path the walk never covered.
func HomeScopeLink(home, rel string) error {
	if !ValidRelPath(rel) {
		return &os.PathError{Op: "homescopelink", Path: rel, Err: os.ErrInvalid}
	}
	dir := path.Dir(rel)
	if dir == "." {
		return nil
	}
	cur := home
	shown := "~"
	for _, part := range strings.Split(dir, "/") {
		cur = filepath.Join(cur, part)
		shown += "/" + part
		fi, err := os.Lstat(cur)
		if err != nil {
			return nil
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return &HomeScopeLinkError{Link: shown}
		}
	}
	return nil
}

// ErrHomeScopeExposed is the refusal for a home-scoped declaration whose
// DIRECTORY another account can change: one every account can write (sticky or
// not), or one owned by an account that is neither the caller nor root. The
// declaration file's own guards judge who wrote the file; anyone who can write
// the directory can rename or hard-link a file of the caller's own shape in
// under the declaration's name, so those guards would judge a file the caller
// never put there (iss-2609290656480443). ReadHomeDeclaration returns it
// wrapped in a *HomeScopeExposedError, so errors.Is finds it.
//
// A directory its group can write is refused too, unless that group's sole
// member is the directory's owner and it carries no access ACL
// (ownersPrivateGroup): under a user-private-group umask of 002, a
// ~/.abcd.noindex made by hand is 0775 and its group is the caller alone, so
// nobody else can write it. That is the product thinker's ruling of
// 2026-10-11 on iss-2609290703091174, and the shape Debian's OpenSSH admits for
// the same umask.
var ErrHomeScopeExposed = errors.New("fsutil: a directory of this home-scoped path can be changed by another account")

// HomeScopeExposedError names the exposed directory in tilde form. Its message
// is the whole operator-facing sentence, the remedy included.
type HomeScopeExposedError struct {
	// Dir is the exposed directory in tilde form ("~/.abcd.noindex").
	Dir string
	// Perm is the directory's permission bits, judged on its descriptor.
	Perm os.FileMode
	// Foreign is true when the refusal is the owner, not the mode.
	Foreign bool
	// Group is true when the directory's group write bit is part of the
	// refusal: its group holds an account other than its owner, or its
	// members could not be read.
	Group bool
}

func (e *HomeScopeExposedError) Error() string {
	if e.Foreign {
		return e.Dir + " is owned by another account, or its owner could not be read, so nothing in it is necessarily yours; abcd reads no declaration there"
	}
	switch {
	case e.Perm&0o002 != 0 && e.Group:
		return fmt.Sprintf("%s can be written by every account (mode %04o), so nothing in it is necessarily yours; `chmod go-w %s`", e.Dir, uint32(e.Perm), e.Dir)
	case e.Perm&0o002 != 0:
		return fmt.Sprintf("%s can be written by every account (mode %04o), so nothing in it is necessarily yours; `chmod o-w %s`", e.Dir, uint32(e.Perm), e.Dir)
	default:
		return fmt.Sprintf("%s can be written by its group (mode %04o), which holds an account other than its owner or whose members could not be read, so nothing in it is necessarily yours; `chmod g-w %s`", e.Dir, uint32(e.Perm), e.Dir)
	}
}

func (e *HomeScopeExposedError) Unwrap() error { return ErrHomeScopeExposed }

// homeScopeDirOwner reads the owner of a directory level from the FileInfo of
// its own descriptor. It is a var because a test process cannot create a
// directory another account owns; production never reassigns it.
var homeScopeDirOwner = func(fi os.FileInfo) (uint32, bool) {
	sys, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return sys.Uid, true
}

func swapHomeScopeDirOwnerForTest(fn func(os.FileInfo) (uint32, bool)) (restore func()) {
	prev := homeScopeDirOwner
	homeScopeDirOwner = fn
	return func() { homeScopeDirOwner = prev }
}

// vetDeclarationDir is ReadHomeDeclaration's judgement of one directory level
// below home, made on the FileInfo of the descriptor that was opened and
// confirmed to be the level vetted, so it judges the directory the read goes
// through and not a name: refused when every account can write it, when its
// group can and that group is not its owner's alone (ownersPrivateGroup), or
// when it is owned by an account that is neither this uid nor root (root can
// replace anything anywhere, so refusing it would protect nothing).
func vetDeclarationDir(st os.FileInfo, full, shown string) error {
	perm := st.Mode().Perm()
	uid, owned := homeScopeDirOwner(st)
	group := perm&0o020 != 0 && !(owned && ownersPrivateGroup(full, st, uid))
	if perm&0o002 != 0 || group {
		return &HomeScopeExposedError{Dir: shown, Perm: perm, Group: group}
	}
	if !owned || (uid != uint32(os.Getuid()) && uid != 0) {
		return &HomeScopeExposedError{Dir: shown, Perm: perm, Foreign: true}
	}
	return nil
}

// ownersPrivateGroup reports whether the group of the directory fi describes
// has exactly one member, its owner uid, and path carries no access ACL: then
// the group write bit lets nobody else write it. A group whose members cannot
// be read is not. Nor is a path with an access ACL (hasAccessACL), whatever its
// group: there the group bits show the ACL's mask, the most any named entry
// may be granted, so a write bit in them can be another account's.
func ownersPrivateGroup(path string, fi os.FileInfo, owner uint32) bool {
	sys, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return false
	}
	members, ok := groupMembers(sys.Gid)
	return ok && len(members) == 1 && members[0] == owner && !hasAccessACL(path)
}

// hasAccessACL reports whether path carries an access ACL beyond its mode bits
// (probeAccessACL). It is a var so a test on any platform can stand one in;
// production never reassigns it.
var hasAccessACL = probeAccessACL

func swapAccessACLForTest(fn func(string) bool) (restore func()) {
	prev := hasAccessACL
	hasAccessACL = fn
	return func() { hasAccessACL = prev }
}

// groupMembers is every account in the group gid, as uids, and whether they
// could be read. It is a var because a test cannot make a group; production
// never reassigns it.
var groupMembers = accountFileGroupMembers

// swapGroupMembersForTest stands fn in for groupMembers and, so a test of the
// private-group admission does not turn on whether the host's filesystem
// keeps ACLs, stands in no access ACL; a test of the ACL reading swaps
// hasAccessACL after it.
func swapGroupMembersForTest(fn func(uint32) ([]uint32, bool)) (restore func()) {
	prev, prevACL := groupMembers, hasAccessACL
	groupMembers = fn
	hasAccessACL = func(string) bool { return false }
	return func() { groupMembers, hasAccessACL = prev, prevACL }
}

// SwapGroupMembersForTest is swapGroupMembersForTest for the packages whose refusal
// of a level its group can write needs proving. Tests only.
func SwapGroupMembersForTest(fn func(uint32) ([]uint32, bool)) (restore func()) {
	return swapGroupMembersForTest(fn)
}

// accountFileGroupMembers reads gid's members from /etc/passwd and
// /etc/group (groupMembersFrom), where the name service switch reads those
// files alone. On darwin they do not hold the machine's accounts (directory
// services do), so the members are unread there, and a group-writable
// directory is refused.
func accountFileGroupMembers(gid uint32) ([]uint32, bool) {
	if runtime.GOOS == "darwin" {
		return nil, false
	}
	return groupMembersFrom(systemAccountSources, gid)
}

// accountSources are the files groupMembersFrom reads: the name service
// switch's configuration, the first of nsswitch that exists (glibc's own, then
// the vendor copy a distribution that ships one under /usr/etc falls back
// to), and the account files.
type accountSources struct {
	nsswitch      []string
	passwd, group string
}

// systemAccountSources are the machine's. A var so a test can point
// groupMembersFrom elsewhere; production never reassigns it.
var systemAccountSources = accountSources{
	nsswitch: []string{"/etc/nsswitch.conf", "/usr/etc/nsswitch.conf"},
	passwd:   "/etc/passwd",
	group:    "/etc/group",
}

// groupMembersFrom is gid's members from src's account files
// (membersFromAccountFiles), read only when the name service switch takes
// accounts and groups from local sources alone (switchReadsLocalSources). A
// switch that names a directory service (sss, ldap, winbind, nis) takes
// accounts and group members from where the files do not show, with no `+`
// line in either file to say so, so then the members are unread and a
// group-writable directory is refused. No switch configuration at all is
// glibc's built-in default, which reads the files (compat, whose `+` lines
// membersFromAccountFiles already refuses); one that exists and cannot be
// read is unread.
func groupMembersFrom(src accountSources, gid uint32) ([]uint32, bool) {
	for _, p := range src.nsswitch {
		conf, err := os.ReadFile(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil || !switchReadsLocalSources(conf) {
			return nil, false
		}
		break
	}
	passwd, err := os.ReadFile(src.passwd)
	if err != nil {
		return nil, false
	}
	group, err := os.ReadFile(src.group)
	if err != nil {
		return nil, false
	}
	return membersFromAccountFiles(passwd, group, gid)
}

// switchReadsLocalSources reports whether an nsswitch.conf takes the databases
// that decide who is in a group (passwd, group, and initgroups, which sets a
// login's supplementary groups) from local sources alone: every source their
// lines name is `files`, `compat` or `systemd`. A database the file does not
// name takes glibc's default, which is the files. An action (`[NOTFOUND=return]`,
// `[SUCCESS=merge]`) only orders or merges the sources its line names, so it
// adds none; one whose bracket is left open is not read as local.
//
// systemd counts as local. The accounts it adds (systemd-homed, userdb
// records, dynamic users) are this machine's, and one it puts in the owner's
// private group already writes, without abcd, every file the owner's umask
// leaves group-writable (shell startup files, ~/.gitconfig), so admitting a
// group-writable home under it gives that account no reach it lacked. A
// directory service (sss, ldap, winbind, nis) is another matter: its members
// cannot be known from this machine at all, so it, and any source not named
// here, makes the members unread and a group-writable home is refused, naming
// the repair (`chmod g-w`).
func switchReadsLocalSources(conf []byte) bool {
	for _, line := range strings.Split(string(conf), "\n") {
		line, _, _ = strings.Cut(line, "#")
		db, services, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(db)) {
		case "passwd", "group", "initgroups":
		default:
			continue
		}
		rest := services
		for {
			before, after, bracket := strings.Cut(rest, "[")
			for _, svc := range strings.Fields(before) {
				if svc != "files" && svc != "compat" && svc != "systemd" {
					return false
				}
			}
			if !bracket {
				break
			}
			_, tail, closed := strings.Cut(after, "]")
			if !closed {
				return false
			}
			rest = tail
		}
	}
	return true
}

// membersFromAccountFiles is gid's members from the account files' contents,
// counted as Debian's OpenSSH counts them: every account whose primary group
// gid is, and every account the group's line lists, each as its uid, sorted
// and once. A group the group file does not hold, or a listed name no
// account in the password file carries, is unread (false): an account the
// files do not show could be a member. So is any group when either file
// carries an NSS compat line (`+` or `-` first: `+::::::`, `+@netgroup`,
// `-name`), which pulls accounts or members in from NIS or LDAP that the files
// do not show, or edits them (iss-2609290703091174).
func membersFromAccountFiles(passwd, group []byte, gid uint32) ([]uint32, bool) {
	if defersToNetwork(passwd) || defersToNetwork(group) {
		return nil, false
	}
	want := strconv.FormatUint(uint64(gid), 10)
	uids := map[string]uint32{}
	var members []uint32
	for _, line := range strings.Split(string(passwd), "\n") {
		f := strings.Split(line, ":")
		if len(f) < 4 || strings.HasPrefix(line, "#") {
			continue
		}
		uid, err := strconv.ParseUint(f[2], 10, 32)
		if err != nil {
			continue
		}
		uids[f[0]] = uint32(uid)
		if f[3] == want {
			members = append(members, uint32(uid))
		}
	}
	found := false
	for _, line := range strings.Split(string(group), "\n") {
		f := strings.Split(line, ":")
		if len(f) < 4 || strings.HasPrefix(line, "#") || f[2] != want {
			continue
		}
		found = true
		for _, name := range strings.Split(f[3], ",") {
			if name = strings.TrimSpace(name); name == "" {
				continue
			}
			uid, ok := uids[name]
			if !ok {
				return nil, false
			}
			members = append(members, uid)
		}
	}
	if !found {
		return nil, false
	}
	slices.Sort(members)
	return slices.Compact(members), true
}

// defersToNetwork reports whether an account file carries an NSS compat line,
// one whose first character is `+` or `-`.
func defersToNetwork(file []byte) bool {
	for _, line := range strings.Split(string(file), "\n") {
		if line = strings.TrimSpace(line); strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") {
			return true
		}
	}
	return false
}

// ErrHomeScopeSwapped is the refusal for a directory of a home-scoped path that
// was a real directory when judged and was something else by the time it was
// opened: the descriptor OpenHomeScope obtained is not the directory its Lstat
// vetted, and that directory is not a symlink now either (a symlink found there
// is refused as a *HomeScopeLinkError, which names it).
var ErrHomeScopeSwapped = errors.New("fsutil: a directory of this home-scoped path was replaced while it was opened")

// homeScopeVetted runs between OpenHomeScope's Lstat of one directory level and
// its open of that level. It does nothing in production; it is a var so a
// detector can swap the level for a symlink inside that window, which a real
// race cannot be relied on to hit, and so prove the open refuses what it did
// not vet. dir is the level's full path.
var homeScopeVetted = func(dir string) {}

// SwapHomeScopeVettedForTest substitutes the hook that runs between a home
// scope level's vetting Lstat and its open, and returns the restore. It is
// exported because the writers whose refusal needs proving live in other
// packages (credential, oracle, ahoy). Tests only; never called in production
// code, and never safe to call from a parallel test.
func SwapHomeScopeVettedForTest(fn func(dir string)) (restore func()) {
	prev := homeScopeVetted
	homeScopeVetted = fn
	return func() { homeScopeVetted = prev }
}

// OpenHomeScope opens the directory dir below home (a slash path, ".abcd" or
// ".abcd/history") as an *os.Root, walking it one level at a time relative to
// the descriptor of the level above, so HomeScopeLink's rule holds against a
// race and not only against a layout. It is the descriptor form of that rule:
// HomeScopeLink judges each level by path and the caller then reaches the file
// by path again, so a process running as the same uid that swaps ~/.abcd.noindex for a
// symlink between the judgement and the use reads or writes through the link
// (iss-2609281310017733). Here every use goes through the returned root, and
// the root is the very directory each level's judgement was made about.
//
// Each level is judged and then opened: Lstat relative to the level above
// (never following), a symlink refused with a *HomeScopeLinkError naming it, a
// non-directory refused with ErrNotRealDir, then the level opened relative to
// the same descriptor and confirmed with os.SameFile to be the directory the
// Lstat vetted. The confirmation is what os.Root alone cannot give: it follows
// a symlink that stays inside the root, and a dotfiles ~/.abcd.noindex usually points
// inside home. A level replaced between its Lstat and its open is refused — as
// a *HomeScopeLinkError when a symlink stands there now, and as
// ErrHomeScopeSwapped otherwise. The guarantee is the one an openat with
// O_NOFOLLOW gives, which the standard library does not expose on every
// platform abcd builds for: the directory held is the one that stood at that
// name, a real directory, when it was vetted; a rename of it afterwards moves
// it without changing what the root refers to.
//
// home itself is opened by path and never judged, for HomeScopeLink's reason
// (decision 2): a home reached through a link is the machine's layout. dir is
// held to ValidRelPath, or is "." for home itself. An absent level returns the
// Lstat's error, which os.IsNotExist recognises. The caller closes the root.
func OpenHomeScope(home, dir string) (*os.Root, error) {
	return openHomeScope(home, dir, false, 0, nil)
}

// OpenHomeDeclarationScope is OpenHomeScope for a reader that takes every
// file below dir as the caller's word, as ReadHomeDeclaration takes one:
// each directory level below home is also judged on its own descriptor, and
// one every account can write, or one owned by an account that is neither
// this uid nor root, is refused with a *HomeScopeExposedError naming it
// (ErrHomeScopeExposed), because whoever can change the directory can put a
// file of the caller's own shape in it. The files read through the root
// still need their own guards (ReadHomeDeclarationDenyingIn).
func OpenHomeDeclarationScope(home, dir string) (*os.Root, error) {
	return openHomeScope(home, dir, false, 0, vetDeclarationDir)
}

// EnsureHomeScope is OpenHomeScope for a writer: each missing level is created
// at perm (a single mkdir relative to the level above, which never follows a
// link at the name it creates) before it is judged and opened, so the walk
// that creates ~/.abcd.noindex is the same walk that proves it. It is what a writer
// uses in place of os.MkdirAll, which follows a symlinked ~/.abcd.noindex and creates
// under its target. A level that already exists keeps its mode.
func EnsureHomeScope(home, dir string, perm os.FileMode) (*os.Root, error) {
	return openHomeScope(home, dir, true, perm, nil)
}

// EnsureHomeDeclarationScope is EnsureHomeScope for a writer of a file that
// ReadHomeDeclaration will later take as the caller's word: each level, made
// or found, is also judged as OpenHomeDeclarationScope judges it, so a
// writer never writes a declaration into a directory its reader would
// refuse (*HomeScopeExposedError, ErrHomeScopeExposed), and nothing that
// follows the write is done on a file another account could have placed.
func EnsureHomeDeclarationScope(home, dir string, perm os.FileMode) (*os.Root, error) {
	return openHomeScope(home, dir, true, perm, vetDeclarationDir)
}

// openHomeScope is OpenHomeScope and EnsureHomeScope; vet, when non-nil, is
// also given the FileInfo of each level's own descriptor, once that descriptor
// is confirmed to be the level vetted, and its error ends the walk.
func openHomeScope(home, dir string, create bool, perm os.FileMode, vet func(st os.FileInfo, full, shown string) error) (*os.Root, error) {
	if dir != "." && !ValidRelPath(dir) {
		return nil, &os.PathError{Op: "openhomescope", Path: dir, Err: os.ErrInvalid}
	}
	cur, err := os.OpenRoot(home)
	if err != nil {
		// The home is named as the walk names every level, in tilde form.
		var pe *os.PathError
		if errors.As(err, &pe) {
			return nil, &os.PathError{Op: "openhomescope", Path: "~", Err: pe.Err}
		}
		return nil, err
	}
	if dir == "." {
		return cur, nil
	}
	full := home
	shown := "~"
	for _, part := range strings.Split(dir, "/") {
		full = filepath.Join(full, part)
		shown += "/" + part
		next, err := openHomeScopeLevel(cur, part, full, shown, create, perm, vet)
		cur.Close()
		if err != nil {
			return nil, err
		}
		cur = next
	}
	return cur, nil
}

// openHomeScopeLevel is one level of openHomeScope: part, inside parent, judged
// and then opened as the directory that was judged.
func openHomeScopeLevel(parent *os.Root, part, full, shown string, create bool, perm os.FileMode, vet func(os.FileInfo, string, string) error) (*os.Root, error) {
	if create {
		if err := parent.Mkdir(part, perm); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
	}
	fi, err := parent.Lstat(part)
	if err != nil {
		return nil, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return nil, &HomeScopeLinkError{Link: shown}
	}
	if !fi.IsDir() {
		return nil, &os.PathError{Op: "openhomescope", Path: shown, Err: ErrNotRealDir}
	}
	homeScopeVetted(full)
	next, err := parent.OpenRoot(part)
	if err != nil {
		return nil, swappedLevel(parent, part, shown, err)
	}
	st, err := next.Stat(".")
	if err != nil {
		next.Close()
		return nil, err
	}
	if !os.SameFile(fi, st) {
		next.Close()
		return nil, swappedLevel(parent, part, shown, ErrHomeScopeSwapped)
	}
	if vet != nil {
		if err := vet(st, full, shown); err != nil {
			next.Close()
			return nil, err
		}
	}
	return next, nil
}

// swappedLevel names a level whose open did not reach the directory that was
// vetted: a symlink standing there now is refused as the link it is, so the
// operator reads the same sentence the unraced refusal gives; anything else is
// reported with err.
func swappedLevel(parent *os.Root, part, shown string, err error) error {
	if fi, lerr := parent.Lstat(part); lerr == nil && fi.Mode()&os.ModeSymlink != 0 {
		return &HomeScopeLinkError{Link: shown}
	}
	if errors.Is(err, ErrHomeScopeSwapped) {
		return &os.PathError{Op: "openhomescope", Path: shown, Err: err}
	}
	// A failed open names the level as the walk names every level, in tilde
	// form, keeping the error it wraps.
	var pe *os.PathError
	if errors.As(err, &pe) {
		return &os.PathError{Op: "openhomescope", Path: shown, Err: pe.Err}
	}
	return err
}

// ReadHomeDeclaration is ReadDeclaration for a declaration file named by its
// place in the caller's home: home joined with rel (a slash path,
// ".abcd/trusted-roots"). It is the read every home-scoped declaration goes
// through, and it adds the one fact ReadDeclaration cannot see from a path —
// that no directory between home and the file is a symlink — and holds it
// through the read: the directory is opened by OpenHomeScope, and the file is
// judged and read relative to that descriptor, never by its path again
// (iss-2609281310017733).
//
// The order keeps AGENTS.md's rule exactly: a file that is not there is
// DeclarationAbsent whatever the directories are, so a symlinked ~/.abcd.noindex
// holding no such file reads as absent and costs its owner nothing; a file
// that IS there behind a symlinked directory is DeclarationBehindSymlink,
// refused before a byte of it is read. The Lstat that decides absence follows
// the directories, which is what lets a file behind a link be found in order to
// be refused; it decides nothing else.
//
// The file's own guards are ReadDeclaration's, applied to the descriptor: a
// leaf that is not a regular file is DeclarationNotRegular, one writable by
// group or other or owned by another uid is DeclarationWritableByOthers or
// DeclarationForeignOwner, and a leaf replaced between its judgement and its
// open is judged again from scratch, as ReadDeclaration judges one: read when
// the replacement passes every guard, refused by the guard it fails, and
// DeclarationUnreadable with ErrDeclarationSwapped when it is still being
// replaced after declarationAttempts judgements. A directory level
// replaced while it was opened is DeclarationBehindSymlink when a symlink
// stands there now and DeclarationUnreadable otherwise.
//
// Each directory level below home is judged too, on the descriptor opened for
// it: one every account can write, one its group can write when that group is
// not its owner's alone, or one owned by an account that is neither this uid
// nor root, is DeclarationDirectoryExposed with a
// *HomeScopeExposedError naming it, because whoever can change the directory
// can put a file of the caller's own shape in it under the declaration's name
// (iss-2609290656480443). The check follows the absence check, so an exposed
// directory holding no such file still reads as absent; home itself is not
// judged, for HomeScopeLink's reason.
//
// A rel that is not a clean relative path is DeclarationUnreadable before
// anything is looked at: it names no place in the home to read.
func ReadHomeDeclaration(home, rel string, limit int64) ([]byte, DeclarationRefusal, error) {
	return ReadHomeDeclarationDenying(home, rel, limit, 0)
}

// ReadHomeDeclarationDenying is ReadHomeDeclaration for a file whose reader
// refuses more of its mode than a declaration's group- and other-write: deny
// holds the permission bits that refuse it (0o077 for a secret no one else
// may read). The bits are judged on the fstat of the file that was opened,
// never on a path, so a file swapped or re-moded after any check by path is
// judged as the file that is read (iss-2609281310017733). A refusal is
// DeclarationExposed with a *DeclarationModeError naming the mode. Every other
// guard, and its order, is ReadHomeDeclaration's.
func ReadHomeDeclarationDenying(home, rel string, limit int64, deny os.FileMode) ([]byte, DeclarationRefusal, error) {
	if !ValidRelPath(rel) {
		return nil, DeclarationUnreadable, &os.PathError{Op: "readhomedeclaration", Path: rel, Err: os.ErrInvalid}
	}
	p := filepath.Join(home, filepath.FromSlash(rel))
	if _, err := os.Lstat(p); err != nil {
		return nil, DeclarationAbsent, declarationReadError("~/"+rel, err)
	}
	root, err := openHomeScope(home, path.Dir(rel), false, 0, vetDeclarationDir)
	switch {
	case err == nil:
	case errors.Is(err, ErrHomeScopeSymlinked):
		return nil, DeclarationBehindSymlink, err
	case errors.Is(err, ErrHomeScopeExposed):
		return nil, DeclarationDirectoryExposed, err
	case notPresent(err):
		return nil, DeclarationAbsent, err
	default:
		return nil, DeclarationUnreadable, err
	}
	defer root.Close()
	return readDeclarationIn(root, path.Base(rel), p, limit, deny.Perm())
}

// ReadHomeDeclarationDenyingIn is ReadHomeDeclarationDenying over a directory
// the caller already holds: dir is the directory of rel under home, opened by
// the caller's own walk (EnsureHomeScope or OpenHomeScope), and the file is
// read relative to that descriptor rather than by walking home again. A caller
// that writes through dir reads through it too, so a same-uid swap of the
// directory between its walk and the read cannot make it read one directory
// and write another (iss-2609290300313698). Every guard on the file, and its
// order, is ReadHomeDeclarationDenying's; an absent file is DeclarationAbsent
// with an error satisfying os.ErrNotExist.
func ReadHomeDeclarationDenyingIn(dir *os.Root, home, rel string, limit int64, deny os.FileMode) ([]byte, DeclarationRefusal, error) {
	if !ValidRelPath(rel) {
		return nil, DeclarationUnreadable, &os.PathError{Op: "readhomedeclaration", Path: rel, Err: os.ErrInvalid}
	}
	return readDeclarationIn(dir, path.Base(rel), filepath.Join(home, filepath.FromSlash(rel)), limit, deny.Perm())
}

// readDeclarationIn is ReadDeclaration for the file leaf directly inside root:
// the same guards in the same order, with the Lstat, the open and the confirming
// fstat all relative to root's descriptor. p is the file's full path, which the
// owner lookup (ownerUID, the package's test seam) and the vetting hook are
// given; the owner is confirmed again on the opened descriptor, so the lookup
// by path cannot vouch for a file other than the one read. deny is judged on
// that same descriptor (ReadHomeDeclarationDenying).
//
// A leaf replaced between its Lstat and its open is judged again from scratch,
// up to declarationAttempts times, exactly as ReadDeclaration judges one: the
// benign replacement is a concurrent abcd's WriteFileAtomic, and refusing it on
// sight made a reader refuse its own ~/.abcd.noindex/config.json
// (iss-2609291157309818). Every guard runs again on the replacement, so one
// that is not a same-owner regular file this reader's mode rules admit is
// refused by the guard that judges it; one still unsettled after the last
// attempt is DeclarationUnreadable with ErrDeclarationSwapped.
func readDeclarationIn(root *os.Root, leaf, p string, limit int64, deny os.FileMode) ([]byte, DeclarationRefusal, error) {
	for attempt := 1; ; attempt++ {
		raw, refusal, err := readDeclarationInOnce(root, leaf, p, limit, deny)
		if errors.Is(err, ErrDeclarationSwapped) && attempt < declarationAttempts {
			// Replaced after the vetting: judge the replacement from scratch.
			continue
		}
		return raw, refusal, err
	}
}

// declarationReadError is err from a lookup, stat or read of a declaration,
// naming the declaration as shown (its file name, or its path under the home in
// tilde form) and keeping the operation and the error it wraps. An error naming
// no path is returned as it is.
func declarationReadError(shown string, err error) error {
	var pe *os.PathError
	if errors.As(err, &pe) {
		return &os.PathError{Op: pe.Op, Path: shown, Err: pe.Err}
	}
	return err
}

// readDeclarationInOnce is one vetting and one read of readDeclarationIn.
func readDeclarationInOnce(root *os.Root, leaf, p string, limit int64, deny os.FileMode) ([]byte, DeclarationRefusal, error) {
	fi, err := root.Lstat(leaf)
	if err != nil {
		return nil, DeclarationAbsent, err
	}
	if !fi.Mode().IsRegular() {
		return nil, DeclarationNotRegular, ErrNotRegular
	}
	if err := CallersAlone(p, fi); err != nil {
		if errors.Is(err, ErrDeclarationWritable) {
			return nil, DeclarationWritableByOthers, err
		}
		return nil, DeclarationForeignOwner, err
	}
	declarationVetted(p)
	f, err := root.OpenFile(leaf, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, DeclarationUnreadable, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, DeclarationUnreadable, declarationReadError(leaf, err)
	}
	if !st.Mode().IsRegular() || !os.SameFile(fi, st) {
		return nil, DeclarationUnreadable, ErrDeclarationSwapped
	}
	if sys, ok := st.Sys().(*syscall.Stat_t); !ok || sys.Uid != uint32(os.Getuid()) {
		return nil, DeclarationForeignOwner, ErrDeclarationForeignOwner
	}
	if perm := st.Mode().Perm(); perm&deny != 0 {
		return nil, DeclarationExposed, &DeclarationModeError{Perm: perm}
	}
	if st.Size() > limit {
		return nil, DeclarationUnreadable, ErrTooBig
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, DeclarationUnreadable, declarationReadError(leaf, err)
	}
	if int64(len(data)) > limit {
		return nil, DeclarationUnreadable, ErrTooBig
	}
	return data, DeclarationOK, nil
}

// HomeDeclarationNames reads the line-oriented path declaration at rel under
// home through ReadHomeDeclaration and reports whether one of its entries names
// target. It is the one reader behind every "declare this checkout" opt-in —
// ~/.abcd.noindex/trusted-roots for the rules resolver, ~/.abcd.noindex/local-transcript-roots
// for the transcript store, and through HomeDeclarationEntry
// ~/.abcd.noindex/dogfood-roots, whose lines carry fields after the path — so a
// hardening of what a declaration must be, or of how an entry is matched,
// lands once and reaches every caller (iss-2609090951283654).
//
// An entry is a trimmed line that is neither blank nor a "#" comment and is
// absolute: a relative entry names a different directory per caller and names
// nothing here. Each entry is compared in two spellings, as written and
// symlink-resolved, against target in the same two spellings, because a
// declared path need not be resolved and a caller's target may be either.
// The comparison key is FoldPath under fold; fold is a parameter, not a call to
// CaseFoldingFS, so each caller holds the predicate in a variable a test can
// force and the case-folding branch is provable on a case-sensitive host
// (iss-2609090951297149).
//
// ignored is empty when there is no declaration (the ordinary case, never a
// diagnostic) or when it was read; otherwise it is the terminal-safe clause
// saying why a present declaration was not honoured, for the caller to render
// in its own voice. A declaration that was not honoured names nothing.
func HomeDeclarationNames(home, rel string, limit int64, target string, fold bool) (declared bool, ignored string) {
	_, declared, ignored = homeDeclarationLookup(home, rel, limit, target, fold, false)
	return declared, ignored
}

// HomeDeclarationEntry is HomeDeclarationNames for a declaration whose entries
// carry fields after the path: a line is the path, then tab-separated fields,
// and fields are the trimmed fields of the first entry whose path names target
// (empty for a path-only line). The path field is matched, and the declaration
// vetted, exactly as HomeDeclarationNames does both; only the split differs,
// and it is the caller's choice, so a declaration of checkouts alone keeps
// reading a whole line as one path. A field left empty between two tabs stays
// in its place as "".
func HomeDeclarationEntry(home, rel string, limit int64, target string, fold bool) (fields []string, declared bool, ignored string) {
	return homeDeclarationLookup(home, rel, limit, target, fold, true)
}

// homeDeclarationLookup is HomeDeclarationNames and HomeDeclarationEntry: tabbed
// says whether a line is a path followed by tab-separated fields or a path
// alone.
func homeDeclarationLookup(home, rel string, limit int64, target string, fold, tabbed bool) (fields []string, declared bool, ignored string) {
	raw, refusal, err := ReadHomeDeclaration(home, rel, limit)
	switch refusal {
	case DeclarationOK:
	case DeclarationAbsent:
		return nil, false, ""
	case DeclarationBehindSymlink, DeclarationDirectoryExposed:
		return nil, false, termsafe.Sanitize(RedactHomeAt(err.Error(), home))
	case DeclarationNotRegular:
		return nil, false, "it is not a regular file"
	case DeclarationWritableByOthers:
		return nil, false, "it is writable by others, so its contents are not necessarily yours"
	case DeclarationForeignOwner:
		return nil, false, "it is not owned by this session's uid"
	default:
		// The reason names the home in tilde form, whatever path the read's
		// own error carried.
		return nil, false, "it could not be read (" + termsafe.Sanitize(RedactHomeAt(err.Error(), home)) + ")"
	}
	want := []string{FoldPath(filepath.Clean(target), fold), FoldPath(resolveOrClean(target), fold)}
	for _, line := range strings.Split(string(raw), "\n") {
		entry := strings.TrimSpace(line)
		var rest []string
		if tabbed {
			parts := strings.Split(entry, "\t")
			entry = strings.TrimSpace(parts[0])
			for _, f := range parts[1:] {
				rest = append(rest, strings.TrimSpace(f))
			}
		}
		if entry == "" || strings.HasPrefix(entry, "#") || !filepath.IsAbs(entry) {
			continue
		}
		for _, cand := range []string{filepath.Clean(entry), resolveOrClean(entry)} {
			key := FoldPath(cand, fold)
			if key == want[0] || key == want[1] {
				if rest == nil {
					rest = []string{}
				}
				return rest, true, ""
			}
		}
	}
	return nil, false, ""
}

// resolveOrClean is EvalSymlinks with a lexical fallback, so a declared path
// that does not currently exist (a bind mount not mounted) still compares.
func resolveOrClean(p string) string {
	if real, err := filepath.EvalSymlinks(p); err == nil {
		return real
	}
	return filepath.Clean(p)
}

// NarrowToOwner takes the group and other bits off the directory at p when this
// uid owns it, and reports whether it did. It is how abcd keeps its home
// readable only by the account it belongs to: a home made at the umask (0755)
// by an earlier abcd or a hand-run mkdir is narrowed to 0700 the next time abcd
// runs, which closes every folder below it without walking them.
//
// It only ever narrows, and only the one directory named: the owner's bits are
// kept as they are, nothing below p is touched, and nothing is created. A path
// that is absent, not a directory, or a symlink is left alone and is not an
// error, and a symlink is never followed (the path is opened O_NOFOLLOW, and
// the open must reach the very directory the Lstat saw). A directory owned by
// another account, or whose owner cannot be read, is left as it stands; the
// readers that refuse such a directory refuse it as before. The mode is judged
// and changed on the opened descriptor, so the directory changed is the one
// judged.
func NarrowToOwner(p string) (bool, error) {
	fi, err := os.Lstat(p)
	if err != nil || fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() || fi.Mode().Perm()&0o077 == 0 {
		return false, nil
	}
	f, err := os.OpenFile(p, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY, 0)
	if err != nil {
		return false, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return false, err
	}
	if !st.IsDir() || !os.SameFile(fi, st) {
		return false, nil
	}
	if uid, ok := homeScopeDirOwner(st); !ok || uid != uint32(os.Getuid()) {
		return false, nil
	}
	perm := st.Mode().Perm()
	if perm&0o077 == 0 {
		return false, nil
	}
	if err := f.Chmod(perm &^ 0o077); err != nil {
		return false, err
	}
	return true, nil
}
