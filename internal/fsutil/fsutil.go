// Package fsutil holds the durable-write and path-safety primitives shared by
// the ~/.abcd.noindex and repo .abcd store writers. It is transport-agnostic: no
// stdout, no os.Exit, no CLI knowledge.
//
// It is the single home for the atomic temp-file+fsync+rename write and the
// "is this a real directory, not a symlink" check: the ahoy, capture, and
// memory store writers all route through WriteFileAtomic /
// WriteFileAtomicPreserveMode / IsRealDir rather than keep divergent copies
// (the one-canonical-primitive invariant, guarded by
// TestNoNonCanonicalAtomicWritePrimitives).
//
// Directory validation is the same story one level up. IsRealDir answers the
// question; EnsureRealDir and EnsureRealDirAll are the create-then-prove
// sequence built on it, and the lifeboat voyage log, the intent record store and
// the transcript store all call them rather than each carrying the sequence
// (iss-2609091128479544).
//
// Every flush to stable storage goes through Flush, the one place a test binary
// that opted in with SkipFlushEnv skips it; a shipped binary always flushes.
//
// An append-only log has its own primitive, AppendLineIn: one line, one
// O_APPEND write, so concurrent writers land whole lines (the lifeboat voyage
// ledger and the implement run log both write through it).
//
// Each read/write primitive comes in two forms. The plain form takes a path and
// guards the LEAF only; the …InRoot form takes an *os.Root and resolves every
// component inside it, which is what contains a path whose ANCESTOR is a symlink
// planted by untrusted content. Any path that arrives as data — a committed
// configuration value, a packed manifest entry — belongs in the …InRoot form.
package fsutil

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// ErrNotRegular and ErrTooBig are the guarded-read sentinels: a non-regular leaf
// (symlink/FIFO/device/directory) and a file over the caller's byte cap.
var (
	ErrNotRegular = errors.New("fsutil: not a regular file")
	ErrTooBig     = errors.New("fsutil: file exceeds size cap")
)

// ReadGuarded opens path once, read-only, with O_NOFOLLOW (refuse a symlinked
// leaf) and O_NONBLOCK (a FIFO/device leaf returns immediately instead of
// blocking the open forever), then validates on the SAME descriptor that it is a
// regular file within limit bytes before reading through a LimitReader — so no
// symlink swap between stat and read, no non-regular leaf, and no size overrun
// can reach the caller. It is the shared trust-boundary read primitive for any
// file inside a repo working tree that untrusted content could have replaced
// with a symlink to /dev/zero or an endless device. The raw open error is
// returned so callers can test os.IsNotExist / syscall.ELOOP; a non-regular or
// oversize file returns ErrNotRegular / ErrTooBig.
func ReadGuarded(path string, limit int64) ([]byte, error) {
	return readGuarded(path, limit, nil)
}

// FirstPieceBytes is the size of the first piece ReadGuardedPrefix reads; each
// later piece is twice the one before it.
const FirstPieceBytes = 4 << 10

// ReadGuardedPrefix is ReadGuarded for a caller that needs only the start of a
// file, a header. It opens and judges the file as ReadGuarded does, on the one
// descriptor, so a file over limit is refused even when its start would have
// been enough. It then reads in pieces, calling enough after each with all it
// has read, and returns at the first true without reading the rest. A file
// enough never accepts is returned whole. ErrTooBig also refuses a file that
// grew so far that the bytes read pass limit; growth beyond the piece enough
// accepted goes unseen, where ReadGuarded would refuse it.
func ReadGuardedPrefix(path string, limit int64, enough func(read []byte) bool) ([]byte, error) {
	f, fi, err := OpenRegular(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if fi.Size() > limit {
		return nil, ErrTooBig
	}
	var data []byte
	for piece := int64(FirstPieceBytes); ; piece *= 2 {
		// Never ask for more than the one byte past the cap that proves growth.
		n := int(min(piece, limit-int64(len(data))+1))
		data = slices.Grow(data, n)
		got, err := io.ReadFull(f, data[len(data):len(data)+n])
		data = data[:len(data)+got]
		if int64(len(data)) > limit {
			return nil, ErrTooBig
		}
		switch {
		case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
			return data, nil
		case err != nil:
			return nil, err
		case enough(data):
			return data, nil
		}
	}
}

// OpenRegular is the open half of ReadGuarded, for a caller that reads through
// the descriptor itself rather than taking the whole file into memory (a
// ReaderAt consumer such as debug/buildinfo over a binary). It opens path once,
// read-only, with O_NOFOLLOW and O_NONBLOCK, and judges the SAME descriptor with
// fstat: a symlinked leaf fails the open (ELOOP, returned raw), and anything but
// a regular file — a FIFO swapped in after the caller's lstat included — is
// closed and refused with ErrNotRegular instead of blocking. The FileInfo
// returned is the descriptor's own; the caller closes the file.
func OpenRegular(path string) (*os.File, os.FileInfo, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, err
	}
	fi, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	if !fi.Mode().IsRegular() {
		f.Close()
		return nil, nil, ErrNotRegular
	}
	return f, fi, nil
}

// readGuarded is ReadGuarded, and when vetted is non-nil it also confirms on
// the opened descriptor that the file is the one vetted describes (os.SameFile),
// refusing a replacement with ErrDeclarationSwapped.
func readGuarded(path string, limit int64, vetted os.FileInfo) ([]byte, error) {
	f, fi, err := OpenRegular(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if vetted != nil && !os.SameFile(vetted, fi) {
		return nil, ErrDeclarationSwapped
	}
	if fi.Size() > limit {
		return nil, ErrTooBig
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		// Grew past the cap between fstat and read (a size TOCTOU).
		return nil, ErrTooBig
	}
	return data, nil
}

// DeclarationRefusal names which of ReadDeclaration's guards refused a
// home-scoped declaration file. It exists so each caller can render the refusal
// in its own voice — the rules loader says a root "re-admitted nothing", the
// transcript store says "transcripts stay in ~/.abcd.noindex/transcripts" — while the
// judgement itself is made in exactly one place.
//
// DeclarationAbsent is separated from DeclarationUnreadable deliberately: no
// declaration is the ordinary case and not a diagnostic, whereas a declaration
// that is there and cannot be read is something the operator needs told.
type DeclarationRefusal int

const (
	// DeclarationOK: the file passed every guard and its bytes were returned.
	DeclarationOK DeclarationRefusal = iota
	// DeclarationAbsent: there is no declaration (the ordinary case).
	DeclarationAbsent
	// DeclarationNotRegular: a symlink, directory, FIFO or device.
	DeclarationNotRegular
	// DeclarationWritableByOthers: mode carries group or other write.
	DeclarationWritableByOthers
	// DeclarationForeignOwner: owned by another uid, or the owner could not be read.
	DeclarationForeignOwner
	// DeclarationUnreadable: it passed the guards but the read itself failed.
	DeclarationUnreadable
	// DeclarationBehindSymlink: the file is there, but a directory between the
	// home and it (~/.abcd.noindex first) is a symlink (ReadHomeDeclaration only).
	DeclarationBehindSymlink
	// DeclarationExposed: the opened file's mode carries a permission bit its
	// reader denies — a secret group or other can read
	// (ReadHomeDeclarationDenying only). The error is a *DeclarationModeError.
	DeclarationExposed
	// DeclarationDirectoryExposed: the file is there, but a directory between
	// the home and it (~/.abcd.noindex first) can be written by every account or is
	// owned by another (ReadHomeDeclaration only). The error is a
	// *HomeScopeExposedError naming the directory.
	DeclarationDirectoryExposed
)

// ErrDeclarationWritable and ErrDeclarationForeignOwner are the two guards that
// are ReadDeclaration's own, rather than ReadGuarded's. They are returned as
// errors as well as refusals so that a caller which checks only `err` — the
// shape a drop-in replacement of ReadGuarded takes — still fails closed.
var (
	ErrDeclarationWritable     = errors.New("fsutil: declaration is writable by group or other")
	ErrDeclarationForeignOwner = errors.New("fsutil: declaration is not owned by this session's uid")
	// ErrDeclarationSwapped: the file opened is not the one the guards judged
	// (replaced between the vetting lstat and the open).
	ErrDeclarationSwapped = errors.New("fsutil: declaration was replaced between its vetting and its read")
)

// DeclarationModeError is the error of a DeclarationExposed refusal: Perm is
// the permission bits of the file that was opened, judged on its own
// descriptor, so a caller can name the mode it refused and the chmod that
// repairs it.
type DeclarationModeError struct {
	Perm os.FileMode
}

func (e *DeclarationModeError) Error() string {
	return fmt.Sprintf("fsutil: declaration's mode %04o carries a permission bit its reader refuses", uint32(e.Perm))
}

// ownerUID is the package's own view of OwnerUID, held as a var for the same
// reason caseFoldingFS is: the foreign-owner branch cannot be provoked on a host
// where the test process can create only its own files, so substituting the
// lookup is the only way a detector can prove the refusal — and, with it left
// alone, that a declaration the caller really owns is admitted unchanged.
var ownerUID = OwnerUID

// SwapOwnerUIDForTest substitutes the owner lookup ReadDeclaration uses and
// returns the restore. It is exported because the callers whose refusals need
// proving live in other packages (rules, history, ahoy) and a second uid is not
// something a test process can create. Tests only; never called in production
// code, and never safe to call from a parallel test.
func SwapOwnerUIDForTest(fn func(string) (uint32, error)) (restore func()) {
	prev := ownerUID
	ownerUID = fn
	return func() { ownerUID = prev }
}

// declarationVetted runs between ReadDeclaration's vetting lstat and its open.
// It does nothing in production; it is a var so a detector can rename a
// different file into place inside that window, which a real race cannot be
// relied on to hit, and so prove the read refuses what it did not vet and
// re-vets what replaced it.
var declarationVetted = func(string) {}

// inRootVetted is declarationVetted for ReadGuardedInRoot: it runs between the
// vetting lstat and the open, does nothing in production, and exists for the
// same detectors.
var inRootVetted = func(*os.Root, string) {}

// declarationAttempts bounds how many times ReadDeclaration,
// ReadHomeDeclaration and ReadGuardedInRoot vet a path whose file was replaced
// between the vetting and the open before they refuse it. A replacement is not refused on sight
// because the ordinary one is benign: another abcd process of the same user
// rewriting the file through WriteFileAtomic, a temp file renamed over it,
// which lands inside that window often enough on a loaded machine to make one
// of two concurrent abcd processes refuse its own configuration
// (iss-2609290518278152). Each attempt judges the file then at the path from
// scratch, so a replacement that fails a guard is refused by that guard; the
// bound only stops a replacement that never settles from holding the read
// forever, and one that outlasts it is still refused, as the swap it is.
const declarationAttempts = 8

// ReadDeclaration is the guarded read for a HOME-SCOPED DECLARATION FILE — a
// record in the caller's own home that re-admits something abcd would otherwise
// refuse (~/.abcd.noindex/trusted-roots re-admits a marker root, ~/.abcd.noindex/path-entry
// names the binary the hook shims execute, ~/.abcd.noindex/local-transcript-roots pulls
// a repo's transcripts into its own tree).
//
// It is ReadGuarded plus the two facts that make the file the CALLER'S WORD:
//
//   - not writable by group or other (Perm()&0o022 == 0), so nobody else could
//     have written what it says;
//   - owned by this session's uid, so it is not another account's declaration
//     being honoured as though it were this one's.
//
// A declaration this process does not own, or one anyone can write, is not the
// caller's word and re-admits nothing. That is the whole reason this is one
// primitive rather than a guard each caller writes: the three records differ in
// what they declare, not in what makes a declaration trustworthy, and the one
// that skipped the two checks was the one whose consequence is code execution
// (iss-2609091927085132).
//
// The permission and owner checks run on an Lstat BEFORE the open, so a symlink
// is judged as itself rather than through its target; the read then re-opens
// with O_NOFOLLOW, re-validates on its own descriptor, and confirms with
// os.SameFile that the descriptor is the file the lstat vetted, so the
// lstat→open window can promote no file into a read that the guards did not
// judge. The bytes returned are always those of a descriptor that is the very
// file an Lstat passed through every guard.
//
// A file renamed into place inside that window is not read and not refused on
// sight: the whole judgement runs again on whatever the path names now, up to
// declarationAttempts times. A same-owner, owner-only-writable regular file —
// the rewrite a concurrent abcd makes through WriteFileAtomic — passes and is
// read; a symlink, FIFO, device or directory, a file writable by group or
// other, and a file another uid owns are each refused by the guard that judges
// them, exactly as they would be had they been there before the first Lstat. A
// replacement still unsettled after the last attempt is DeclarationUnreadable
// with ErrDeclarationSwapped.
//
// The returned error is ALWAYS non-nil when the refusal is not DeclarationOK, so
// a caller that inspects only the error still fails closed. Callers that need to
// say WHICH guard refused — and to keep "absent" silent while reporting
// "unreadable" — switch on the refusal instead.
func ReadDeclaration(path string, limit int64) ([]byte, DeclarationRefusal, error) {
	for attempt := 1; ; attempt++ {
		fi, err := os.Lstat(path)
		if err != nil {
			return nil, DeclarationAbsent, err
		}
		if !fi.Mode().IsRegular() {
			return nil, DeclarationNotRegular, ErrNotRegular
		}
		if err := CallersAlone(path, fi); err != nil {
			if errors.Is(err, ErrDeclarationWritable) {
				return nil, DeclarationWritableByOthers, err
			}
			return nil, DeclarationForeignOwner, err
		}
		declarationVetted(path)
		raw, err := readGuarded(path, limit, fi)
		if errors.Is(err, ErrDeclarationSwapped) && attempt < declarationAttempts {
			// Replaced after the vetting: judge the replacement from scratch.
			continue
		}
		if err != nil {
			return nil, DeclarationUnreadable, err
		}
		return raw, DeclarationOK, nil
	}
}

// CallersAlone is the half of ReadDeclaration's judgement that makes a path the
// caller's word, for a path the caller has already stat'd (fi describes it): nil
// when fi carries no group or other write bit AND path is owned by this
// session's uid. Otherwise ErrDeclarationWritable (someone else could write it)
// or ErrDeclarationForeignOwner (another uid owns it, or its owner could not be
// read). It is exported so a check on something other than a declaration file —
// a directory whose contents are trusted, such as the harness data directory
// ahoy promotes a binary out of — applies this one test rather than a copy of
// it (iss-2609260057111315).
//
// Ownership is looked up through path (OwnerUID follows symlinks), so a caller
// that must judge a link as itself Lstat's and refuses it before calling, as
// ReadDeclaration does.
func CallersAlone(path string, fi os.FileInfo) error {
	return heldBy(path, fi, false, false)
}

// CallersOrRootsAlone is CallersAlone for a directory a trusted file is reached
// through, which root may own as well as the caller: nil when fi carries no
// group or other write bit AND path is owned by this session's uid or by root.
// Root can replace anything anywhere, so refusing a root-owned 0755 system
// directory would protect nothing, while a group-writable one (a root:admin
// 0775 /usr/local/bin) lets every member of that group choose its contents.
// The errors are CallersAlone's.
func CallersOrRootsAlone(path string, fi os.FileInfo) error {
	return heldBy(path, fi, true, false)
}

// CallersAloneOrPrivateGroup is CallersAlone that also admits a group write
// bit when that group's sole member is the path's owner (ownersPrivateGroup):
// under a user-private-group umask of 002 such a file is writable by its owner
// alone. That is the ruling ReadHomeDeclaration applies to the directories of a
// home-scoped path (ErrHomeScopeExposed). Where the group's members cannot be
// read, darwin among them, or the path carries an access ACL, whose mask the
// group bits then show, the bit is refused as CallersAlone refuses it.
func CallersAloneOrPrivateGroup(path string, fi os.FileInfo) error {
	return heldBy(path, fi, false, true)
}

// CallersOrRootsAloneOrPrivateGroup is CallersOrRootsAlone with the admission
// CallersAloneOrPrivateGroup makes.
func CallersOrRootsAloneOrPrivateGroup(path string, fi os.FileInfo) error {
	return heldBy(path, fi, true, true)
}

func heldBy(path string, fi os.FileInfo, rootToo, privateGroup bool) error {
	// An unreadable owner is refused too: "I could not learn who owns this" and
	// "I own this" are different answers, and a fail-closed gate must not spell
	// them the same way.
	owner, err := ownerUID(path)
	if WritableByOthers(fi) && !(privateGroup && err == nil && fi.Mode().Perm()&0o002 == 0 && ownersPrivateGroup(path, fi, owner)) {
		return ErrDeclarationWritable
	}
	if err != nil || (owner != uint32(os.Getuid()) && (!rootToo || owner != 0)) {
		return ErrDeclarationForeignOwner
	}
	return nil
}

// WritableByOthers reports whether fi's mode carries a group or other write
// bit: the one test of "someone else could write this" that CallersAlone
// applies, exported for a check that judges the mode alone, such as a harness
// binary a runner is about to start, which root may own.
func WritableByOthers(fi os.FileInfo) bool {
	return fi.Mode().Perm()&0o022 != 0
}

// ReadGuardedInRoot is ReadGuarded resolved inside an os.Root containment
// scope. rel is a slash-separated path relative to root; every component is
// resolved by the OS within root, so a symlinked ANCESTOR directory — the shape
// a hostile clone commits as git mode 120000, `etclink -> /etc` or
// `home -> ../../..` — cannot walk the read outside the root. ValidRelPath is
// lexical and cannot see a symlink, so containment must rest here, not on it.
//
// It keeps every guarantee ReadGuarded gives at the leaf: a symlinked leaf is
// refused (lstat, never followed), the descriptor is confirmed to be the very
// file that was vetted (os.SameFile closes the lstat→open swap; a replacement
// is vetted again from scratch, up to declarationAttempts times, so the benign
// rewrite a concurrent WriteFileAtomicInRoot makes is read and anything that
// is not a regular file is still refused), a non-regular
// leaf returns ErrNotRegular, O_NONBLOCK stops a FIFO or device blocking the
// open, and the caller's byte cap is enforced against both the fstat size and
// the bytes actually read.
//
// Errors are returned raw where the OS raised them, so a caller can still test
// os.IsNotExist; a path that escapes the root is NOT an os.IsNotExist error, so
// a caller skipping absent files fails closed on the escape rather than treating
// it as "the file is not there".
func ReadGuardedInRoot(root *os.Root, rel string, limit int64) ([]byte, error) {
	for attempt := 1; ; attempt++ {
		data, err := readGuardedInRootOnce(root, rel, limit)
		if errors.Is(err, errReplacedInRoot) {
			if attempt < declarationAttempts {
				// Replaced after the vetting: judge the replacement from scratch.
				continue
			}
			return nil, ErrNotRegular
		}
		return data, err
	}
}

// errReplacedInRoot is readGuardedInRootOnce's word for a descriptor that is
// not the file its lstat vetted. It never leaves the package: ReadGuardedInRoot
// re-vets on it and, once declarationAttempts is spent, refuses with
// ErrNotRegular, the sentinel its callers already refuse on.
var errReplacedInRoot = errors.New("fsutil: file was replaced between its vetting and its read")

// readGuardedInRootOnce is one vetting and one read of ReadGuardedInRoot.
func readGuardedInRootOnce(root *os.Root, rel string, limit int64) ([]byte, error) {
	fi, err := root.Lstat(rel)
	if err != nil {
		return nil, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return nil, ErrNotRegular
	}
	if !fi.Mode().IsRegular() {
		return nil, ErrNotRegular
	}
	inRootVetted(root, rel)
	f, err := root.OpenFile(rel, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, ErrNotRegular
	}
	if !os.SameFile(fi, st) {
		// Swapped between the lstat and the open. os.Root already stops the
		// swap escaping the root, but the descriptor is no longer the file that
		// was vetted, so it is not read; the caller vets what replaced it.
		return nil, errReplacedInRoot
	}
	if st.Size() > limit {
		return nil, ErrTooBig
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		// Grew past the cap between fstat and read (a size TOCTOU).
		return nil, ErrTooBig
	}
	return data, nil
}

// WriteFileAtomic writes data to path durably: a temp file in the target
// directory is written, chmod'd to perm on its open descriptor, flushed,
// fsync'd, then renamed over the target, and finally the parent directory is
// fsync'd best-effort so the rename survives a crash. Parent directories are
// created as needed.
//
// The rename is the commit point: a reader sees either the old file or the
// complete new one, never a half-written file. os.Rename does not follow a
// symlink at the leaf — a pre-planted symlink at path is replaced by the real
// file, not written through. The mode is set with fchmod on the open descriptor
// (never chmod-by-name on the closed temp), so the enumerable temp name cannot
// be swapped for a symlink between close and chmod and have the mode applied to
// an attacker-chosen target.
func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".abcd-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := Flush(tmp); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return err
	}
	syncParent(dir)
	return nil
}

// WriteFileAtomicPreserveMode is WriteFileAtomic that keeps the target's
// existing permission bits when it already exists, defaulting to 0644 for a new
// file. It is the canonical form for the store writers that rewrite a file in
// place and must not silently reset its mode.
func WriteFileAtomicPreserveMode(path string, data []byte) error {
	perm := os.FileMode(0o644)
	fi, err := os.Stat(path)
	switch {
	case err == nil:
		perm = fi.Mode().Perm()
	case !notPresent(err):
		// A real stat fault (a transient I/O error, ELOOP, EACCES) is NOT
		// "absent" — defaulting to 0644 here would silently widen an existing
		// restrictive mode, contrary to the contract. Fail closed, like paths.go.
		return err
	}
	return WriteFileAtomic(path, data, perm)
}

// WriteFileAtomicInRoot is WriteFileAtomic resolved inside an os.Root
// containment scope: rel is a slash-separated path relative to root, and the
// missing parents, the temp file, the rename, and the parent fsync all happen
// through root. A symlinked ancestor committed by a hostile repo therefore
// cannot land the write outside the root — the counterpart of
// ReadGuardedInRoot, and the reason a write path validated only lexically is not
// contained.
//
// The commit point and the ordering are WriteFileAtomic's: write, fchmod on the
// open descriptor (never chmod-by-name), fsync, close, rename, parent fsync.
// The temp name is unpredictable so the enumerable-name swap WriteFileAtomic
// guards against has nothing to aim at.
func WriteFileAtomicInRoot(root *os.Root, rel string, data []byte, perm os.FileMode) error {
	return writeAtomicInRoot(root, rel, data, perm, true, time.Time{}, nil)
}

// WriteFileAtomicCheckedInRoot is WriteFileAtomicInRoot that asks check once the
// new file is on the disk and only the rename is left. An error from check is
// answered as it is, with the target as it was.
func WriteFileAtomicCheckedInRoot(root *os.Root, rel string, data []byte, perm os.FileMode, check func() error) error {
	return writeAtomicInRoot(root, rel, data, perm, true, time.Time{}, check)
}

// WriteRebuildableInRoot is WriteFileAtomicInRoot without the two flushes, for
// output a later run makes again from its source and nothing else reads back
// after a power cut. The containment and the commit point are the same: a reader
// sees the old file or the complete new one. What it gives up is only surviving
// a power cut, and it saves two F_FULLFSYNCs a file on macOS, about 12 ms each:
// a site of 6,678 files spent over two minutes on them.
func WriteRebuildableInRoot(root *os.Root, rel string, data []byte, perm os.FileMode) error {
	return writeAtomicInRoot(root, rel, data, perm, false, time.Time{}, nil)
}

// WriteRebuildableAtInRoot is WriteRebuildableInRoot with the modification time
// set before the name appears: a reader, or a crash, sees the old file or the
// complete new one with its final time, and never the new content under another.
func WriteRebuildableAtInRoot(root *os.Root, rel string, data []byte, perm os.FileMode, at time.Time) error {
	return writeAtomicInRoot(root, rel, data, perm, false, at, nil)
}

func writeAtomicInRoot(root *os.Root, rel string, data []byte, perm os.FileMode, durable bool, at time.Time, check func() error) error {
	dir := path.Dir(rel)
	if dir != "." {
		if err := root.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	tmp, tmpRel, err := createTempInRoot(root, dir, 0o600)
	if err != nil {
		return err
	}
	abandon := func(err error) error {
		tmp.Close()
		_ = root.Remove(tmpRel)
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		return abandon(err)
	}
	if err := tmp.Chmod(perm); err != nil {
		return abandon(err)
	}
	if durable {
		if err := Flush(tmp); err != nil {
			return abandon(err)
		}
	}
	if err := tmp.Close(); err != nil {
		_ = root.Remove(tmpRel)
		return err
	}
	if !at.IsZero() {
		if err := root.Chtimes(tmpRel, at, at); err != nil {
			_ = root.Remove(tmpRel)
			return err
		}
	}
	if check != nil {
		if err := check(); err != nil {
			_ = root.Remove(tmpRel)
			return err
		}
	}
	if err := root.Rename(tmpRel, rel); err != nil {
		_ = root.Remove(tmpRel)
		return err
	}
	if durable {
		syncDirInRoot(root, dir)
	}
	return nil
}

// WriteFileAtomicPreserveModeInRoot is WriteFileAtomicInRoot that keeps the
// target's existing permission bits when it already exists, defaulting to 0644
// for a new file — the contained counterpart of
// WriteFileAtomicPreserveMode.
func WriteFileAtomicPreserveModeInRoot(root *os.Root, rel string, data []byte) error {
	return WriteFileAtomicModeOfInRoot(root, rel, rel, data)
}

// WriteFileAtomicModeOfInRoot is WriteFileAtomicPreserveModeInRoot with the
// mode taken from the file at from (root-relative) rather than the target: a
// file moved to a new path, as a record moving between status folders is,
// keeps the mode it had instead of taking the 0644 a new file defaults to.
// With from equal to rel it is WriteFileAtomicPreserveModeInRoot.
func WriteFileAtomicModeOfInRoot(root *os.Root, rel, from string, data []byte) error {
	perm := os.FileMode(0o644)
	fi, err := root.Lstat(from)
	switch {
	case err == nil:
		if fi.Mode().IsRegular() {
			perm = fi.Mode().Perm()
		}
	case !notPresent(err):
		// A real stat fault (a transient I/O error, an escaping path, EACCES) is
		// NOT "absent" — defaulting to 0644 here would silently widen an existing
		// restrictive mode, and an escaping path must refuse rather than proceed.
		return err
	}
	return WriteFileAtomicInRoot(root, rel, data, perm)
}

// createTempInRoot creates an exclusively-owned temp file in dir inside root at
// perm (under the umask), returning it and its root-relative path.
// os.CreateTemp cannot be used here: it resolves a path outside any containment
// scope, which is precisely what the root exists to prevent.
func createTempInRoot(root *os.Root, dir string, perm os.FileMode) (*os.File, string, error) {
	var buf [8]byte
	for range 100 {
		if _, err := rand.Read(buf[:]); err != nil {
			return nil, "", err
		}
		rel := ".abcd-tmp-" + hex.EncodeToString(buf[:])
		if dir != "." {
			rel = dir + "/" + rel
		}
		f, err := root.OpenFile(rel, os.O_RDWR|os.O_CREATE|os.O_EXCL, perm)
		if err == nil {
			return f, rel, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, "", err
		}
	}
	return nil, "", errors.New("fsutil: could not create a temp file in the containment root")
}

// syncDirInRoot fsyncs dir inside root so a crash right after the rename cannot
// lose it. Some filesystems refuse a directory fsync; that is tolerated.
func syncDirInRoot(root *os.Root, dir string) {
	d, err := root.Open(dir)
	if err != nil {
		return
	}
	_ = Flush(d)
	_ = d.Close()
}

// syncParent fsyncs the directory so a crash right after the rename cannot lose
// it. Some filesystems refuse a directory fsync; that is tolerated.
func syncParent(dir string) {
	d, err := os.Open(dir)
	if err != nil {
		return
	}
	_ = Flush(d)
	_ = d.Close()
}

// IsRealDir reports whether path is a directory and NOT a symlink. It lstats
// (never following) so a symlink pointing at a directory reads as false — the
// owned-directory guard the store re-runs on every mutating call.
//
// It checks the LEAF only: every ancestor component is resolved by the kernel,
// so a symlinked parent passes. It is a check at one moment, and an open after
// it walks the path again: OpenRealDir holds the handle it opens to the
// directory its own lstat saw, so a level swapped for a link between that lstat
// and its open is refused rather than followed, and OpenRealDirIn walks down
// from a trusted base following no link at any level, so a level above the leaf
// swapped for a link at any moment before the open is refused too. Where a
// write must be contained against a
// symlinked ancestor too, route it through CreateExclusiveIn under an os.Root
// opened at the trust boundary. os.Root resolves every component, ancestors
// included, and refuses a path that would escape the root, so an ancestor
// symlinked out of the tree cannot redirect the write; it does NOT refuse every
// symlink, and an ancestor linked to somewhere inside the root is followed, the
// write landing at its in-root target. Where each level must be a real
// directory rather than merely inside the root, walk it with EnsureRealDirAll
// (or ProbeRealDirAll to read) (iss-2610112206165535).
func IsRealDir(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.IsDir() && fi.Mode()&os.ModeSymlink == 0
}

// SameFile reports whether paths a and b both exist and name one file. It
// follows symlinks and compares the files themselves (os.SameFile), not their
// spellings, so a symlinked path, or a letter case that a case-insensitive file
// system ignores, still matches.
func SameFile(a, b string) bool {
	fa, err := os.Stat(a)
	if err != nil {
		return false
	}
	fb, err := os.Stat(b)
	return err == nil && os.SameFile(fa, fb)
}

// ErrNotRealDir is the directory-validation sentinel: the path exists, and it is
// a symlink or a non-directory rather than a real directory. Callers map it onto
// their own typed refusal with errors.Is.
var ErrNotRealDir = errors.New("fsutil: not a real directory")

// EnsureRealDir creates dir at perm if it is absent — a single, non-following
// Mkdir, never MkdirAll — and then PROVES the result is a real directory rather
// than a symlink or a non-directory. It is the canonical directory-validation
// primitive: exactly one place knows that "create it" and "prove it" are two
// steps and that the second one is not optional.
//
// The proof is the part a bare os.Mkdir cannot give. Mkdir on an existing
// symlink returns EEXIST whether the link points at a directory the caller meant
// or at somewhere it never did, so the ErrExist branch on its own accepts a
// planted redirect; the Lstat afterwards is what refuses it. Creating one level
// at a time is the other half — MkdirAll on a leaf follows a symlinked ancestor
// and creates directories under its target — which is why EnsureRealDirAll walks
// rather than delegating to MkdirAll.
//
// perm is the mode a NEW directory is created with, and it is a parameter
// because callers differ legitimately: 0o700 for a private store under the
// caller's home, 0o755 for a record directory in a shared worktree. An
// already-existing dir keeps whatever mode it has — Mkdir returns ErrExist
// without touching it — so this never widens or narrows a directory the caller
// made themselves, and consolidating callers onto it changes no directory's mode.
//
// A create that fails for any other reason returns os.Mkdir's error unwrapped
// enough for errors.Is and os.IsPermission. A path occupied by the wrong kind of
// thing returns ErrNotRealDir inside an *os.PathError, so the offending path is
// in the message and the class is testable.
func EnsureRealDir(dir string, perm os.FileMode) error {
	if err := os.Mkdir(dir, perm); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	if !IsRealDir(dir) {
		return &os.PathError{Op: "ensurerealdir", Path: dir, Err: ErrNotRealDir}
	}
	return nil
}

// EnsureRealDirAll is EnsureRealDir over a chain: it creates every missing level
// of rel under base and proves EACH level real, so a symlinked ANCESTOR is
// refused rather than followed. That is the guarantee os.MkdirAll cannot make,
// and the one a caller's private copy carried as a documented hole before this
// primitive absorbed it.
//
// base must already exist and is itself proved real; nothing above it is created
// or inspected. The bound is deliberate rather than incidental — a walk that ran
// to the filesystem root would refuse the platform's own symlinked prefixes
// (/tmp and /var are symlinks on macOS, and the test temp directory lives under
// one) — so the caller's trusted root is where the proof starts.
//
// rel is a slash-separated relative path held to ValidRelPath: a path that
// arrives as data has no business creating directories, and a caller that joins
// an untrusted segment onto its root gets a refusal rather than an escape.
func EnsureRealDirAll(base, rel string, perm os.FileMode) error {
	if !IsRealDir(base) {
		return &os.PathError{Op: "ensurerealdir", Path: base, Err: ErrNotRealDir}
	}
	if !ValidRelPath(rel) {
		return &os.PathError{Op: "ensurerealdir", Path: rel, Err: os.ErrInvalid}
	}
	dir := base
	for _, seg := range strings.Split(rel, "/") {
		dir = filepath.Join(dir, seg)
		if err := EnsureRealDir(dir, perm); err != nil {
			return err
		}
	}
	return nil
}

// ProbeRealDirAll is EnsureRealDirAll's read-only counterpart: it walks rel
// under base one level at a time, creating nothing, so a reader refuses exactly
// the levels the creating walk refuses. ok is true when base and every level of
// rel stand as real directories. A missing level ends the walk with ok false and
// a nil error — there is nothing under it to read. A level a symlink or a
// non-directory occupies, base included, is ErrNotRealDir inside an
// *os.PathError naming that level, the error EnsureRealDirAll returns for it, so
// a reading verb and a writing verb refuse the same path in the same terms. Any
// other lstat failure is returned, so the probe fails closed.
func ProbeRealDirAll(base, rel string) (ok bool, err error) {
	if !ValidRelPath(rel) {
		return false, &os.PathError{Op: "proberealdir", Path: rel, Err: os.ErrInvalid}
	}
	dir := base
	for _, seg := range append([]string{""}, strings.Split(rel, "/")...) {
		dir = filepath.Join(dir, seg)
		fi, err := os.Lstat(dir)
		if notPresent(err) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
			return false, &os.PathError{Op: "ensurerealdir", Path: dir, Err: ErrNotRealDir}
		}
	}
	return true, nil
}

// CreateExclusiveIn writes data to rel INSIDE root, failing if rel already
// exists. It is the canonical primitive for a durable write-once file that must
// (a) stay contained under a directory even against a symlinked ancestor, (b)
// never replace an existing file, and (c) appear only whole.
//
// It is deliberately not WriteFileAtomic. That primitive's contract is atomic
// REPLACEMENT — a temp file renamed over the target — and a rename clobbers
// whatever stands at the name. Here the name is taken with a hard link instead:
// the content is written to an unpredictable temp name in rel's own directory,
// flushed and closed, and only then linked to rel, and link(2) refuses a name
// that exists, whatever it is (a dangling symlink included), exactly as the
// O_EXCL create it replaces did. So the final name appears only once its
// content is complete: a process killed part-way leaves at most a stray temp
// name, never a short record that every later exclusive create would refuse.
// Of concurrent creators exactly one links first, and the rest are refused.
// Both names are resolved through root (os.Root.Link is linkat with no
// follow flag), so neither can be steered out of it.
//
// When the link is refused as unsupported or not permitted (a filesystem with
// no hard links, such as FAT or exFAT, or one that has them but refuses this
// link, as Linux does under protected_hardlinks on a uid-squashing mount), the
// name is claimed with an O_EXCL create of an empty file, over which the
// complete temp file is then renamed. Either route is exclusive and leaves the
// file whole; the fallback's one gap is a crash in the instant between the claim
// and the rename, which leaves an empty file rather than none, a window two
// syscalls wide rather than the whole write.
//
// rel is slash-separated and relative to root, and its directory must exist.
// Every error that carries a path names rel, never the temp name, a failed
// write, flush or close as much as a refusal: an existing rel is a *fs.PathError
// satisfying errors.Is(err, fs.ErrExist) and os.IsExist, so a caller can map it
// to its own typed refusal. perm is the new file's mode under the umask. Every
// failure removes the temp name, and the success path removes it too, leaving
// rel the file's only link. The parent directory is flushed afterwards, so the
// new name survives a crash, as WriteFileAtomic's does.
func CreateExclusiveIn(root *os.Root, rel string, data []byte, perm os.FileMode) error {
	dir := path.Dir(rel)
	tmp, tmpRel, err := createTempInRoot(root, dir, perm)
	if err != nil {
		return namedFor(rel, err)
	}
	abandon := func(err error) error {
		tmp.Close()
		_ = root.Remove(tmpRel)
		return namedFor(rel, err)
	}
	if err := exclusiveWrite(tmp, data); err != nil {
		return abandon(err)
	}
	if err := Flush(tmp); err != nil {
		return abandon(err)
	}
	if err := tmp.Close(); err != nil {
		_ = root.Remove(tmpRel)
		return namedFor(rel, err)
	}
	err = linkIn(root, tmpRel, rel)
	switch {
	case err == nil:
		// Best-effort: rel is complete and in place, so a failure to drop the
		// temp name must not report the create as failed; a retry would only be
		// refused by the file this call made.
		_ = root.Remove(tmpRel)
	case noHardLinks(err):
		err = claimThenRename(root, tmpRel, rel, perm)
	default:
		_ = root.Remove(tmpRel)
	}
	if err != nil {
		return namedFor(rel, err)
	}
	// Fsync the PARENT, for the same reason WriteFileAtomic does: syncing the
	// file makes its CONTENT durable, not its NAME. A caller that writes this file
	// and then durably records a pointer to it would otherwise survive a crash
	// holding the pointer and no directory entry — a pointer to nothing, which is
	// the exact state such a caller's rollback exists to prevent. Best-effort:
	// some filesystems refuse a directory fsync.
	syncDirInRoot(root, dir)
	return nil
}

// noHardLinks reports whether a link's refusal sends CreateExclusiveIn to its
// claim-then-rename route: ENOTSUP or EOPNOTSUPP (a filesystem with no hard
// links, on macOS and on Linux), or EPERM, which Linux returns both for a
// filesystem that cannot link and for one that can but refuses this link (under
// protected_hardlinks, when a uid-squashing mount makes the new file read as
// another account's). Taking the fallback for a filesystem that could link costs
// nothing in correctness: the result is exclusive and whole either way.
func noHardLinks(err error) bool {
	return errors.Is(err, errors.ErrUnsupported) || errors.Is(err, syscall.EPERM)
}

// claimThenRename is CreateExclusiveIn's route when the link is refused as
// unsupported or not permitted: claim rel with an O_EXCL create, so a name that exists is refused as
// before, then rename the complete temp file over the empty claim. It removes
// the temp name, and the claim when the rename fails.
func claimThenRename(root *os.Root, tmpRel, rel string, perm os.FileMode) error {
	claim, err := root.OpenFile(rel, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
	if err != nil {
		_ = root.Remove(tmpRel)
		return err
	}
	if err := claim.Close(); err != nil {
		_ = root.Remove(tmpRel)
		_ = root.Remove(rel)
		return err
	}
	if err := root.Rename(tmpRel, rel); err != nil {
		_ = root.Remove(tmpRel)
		_ = root.Remove(rel)
		return err
	}
	return nil
}

// namedFor restates a refusal met on the temp name or the link as one on rel,
// the caller's path, in the shape an O_EXCL open of rel gave: a *fs.PathError
// carrying the same cause, so errors.Is and os.IsExist read it unchanged.
func namedFor(rel string, err error) error {
	var le *os.LinkError
	if errors.As(err, &le) {
		op := le.Op
		if op == "linkat" {
			op = "openat"
		}
		return &fs.PathError{Op: op, Path: rel, Err: le.Err}
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return &fs.PathError{Op: pe.Op, Path: rel, Err: pe.Err}
	}
	return err
}

// exclusiveWrite writes CreateExclusiveIn's content. It is a variable so a test
// can stop a write part-way and look at what a crash at that instant leaves.
var exclusiveWrite = func(f *os.File, data []byte) error {
	_, err := f.Write(data)
	return err
}

// linkIn is the hard link CreateExclusiveIn names its file with. It is a
// variable so a test can stand in a filesystem that has no hard links.
var linkIn = (*os.Root).Link

// ErrNotOneLine is AppendLineIn's refusal: the payload is empty or carries a line
// break, so one call would not append exactly one record.
var ErrNotOneLine = errors.New("fsutil: payload is not exactly one line")

// AppendLineIn appends line, plus a terminating newline, to rel INSIDE root. It
// is the canonical append-only log write: the file is opened O_APPEND|O_CREATE
// and the record reaches it in ONE write call, so the kernel positions every
// write at the end of the file and two writers — two goroutines or two
// processes — each land whole lines rather than interleaving within one. That
// is the whole contract a JSON-lines log needs, and it is why this is neither
// WriteFileAtomic (which replaces) nor CreateExclusiveIn (which refuses an
// existing file).
//
// line must be one line: empty, or carrying '\n' or '\r', is ErrNotOneLine and
// nothing is opened. The newline is added here, so a caller cannot forget it and
// run two records together. rel is resolved inside root, so a symlinked ancestor
// is refused rather than followed, and the leaf gets the refusal its read twin
// ReadGuardedInRoot applies: a symlink or anything but a regular file at rel is
// ErrNotRegular, even when the symlink stays inside the root, so a log leaf
// planted as a link onto another file of the store can never append into it. A
// new file is created at perm, and an existing one keeps its mode. A short write
// is reported as io.ErrShortWrite.
func AppendLineIn(root *os.Root, rel string, line []byte, perm os.FileMode) error {
	if len(line) == 0 || strings.ContainsAny(string(line), "\n\r") {
		return ErrNotOneLine
	}
	f, err := openAppendIn(root, rel, perm)
	if err != nil {
		return err
	}
	buf := make([]byte, 0, len(line)+1)
	buf = append(append(buf, line...), '\n')
	n, err := f.Write(buf)
	if err == nil && n != len(buf) {
		err = io.ErrShortWrite
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// beforeAppendOpen, when set, runs between openAppendIn's pre-open Lstat and
// its open. It is a test seam, nil outside tests: it lets a test plant a leaf
// in the window a racer would, deterministically.
var beforeAppendOpen func(root *os.Root, rel string)

// openAppendIn opens rel for appending, creating it at perm when absent, without
// ever asking the kernel for a NON-exclusive create relative to the root's
// directory descriptor. That single call — openat(dirfd, O_CREAT|O_APPEND) — was
// observed on darwin to fail with ENOENT for some of several writers racing to
// create the same file, which would drop the first records of a shared log. The
// sequence below uses only the two opens that behave under the race: a plain
// open of an existing file, and an exclusive create that exactly one racer wins
// while the others see ErrExist and fall back to the plain open.
//
// The leaf is vetted as ReadGuardedInRoot vets it, and the refusal rests on
// Lstat and SameFile, not on the open's flags: os.Root resolves an in-root leaf
// symlink itself (it retries an ELOOP by reading the link), so the O_NOFOLLOW
// the opens carry does not refuse one. An Lstat before the open refuses a
// symlink or a non-regular file before anything is created. After the open, the
// descriptor must be a regular file, and an unconditional second Lstat of rel
// must see a regular file that is the same file as the descriptor — and the
// same one the first Lstat saw, when it saw one. So a link planted at the leaf
// between the first Lstat and the open, which the open follows, is refused and
// its target is never written. O_NONBLOCK stays, so a FIFO swapped in cannot
// hang the writer. A hard link to another file passes SameFile and is out of
// this refusal's reach.
func openAppendIn(root *os.Root, rel string, perm os.FileMode) (*os.File, error) {
	pre, lerr := root.Lstat(rel)
	switch {
	case lerr == nil && !pre.Mode().IsRegular():
		return nil, ErrNotRegular
	case lerr != nil && !errors.Is(lerr, os.ErrNotExist):
		return nil, lerr
	}
	if beforeAppendOpen != nil {
		beforeAppendOpen(root, rel)
	}
	const flag = os.O_APPEND | os.O_WRONLY | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	f, err := root.OpenFile(rel, flag, 0)
	if err != nil && errors.Is(err, os.ErrNotExist) {
		f, err = root.OpenFile(rel, flag|os.O_CREATE|os.O_EXCL, perm)
		if err != nil && errors.Is(err, os.ErrExist) {
			f, err = root.OpenFile(rel, flag, 0)
		}
	}
	if err != nil {
		if errors.Is(err, syscall.ELOOP) {
			return nil, ErrNotRegular
		}
		return nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !st.Mode().IsRegular() || (lerr == nil && !os.SameFile(pre, st)) {
		f.Close()
		return nil, ErrNotRegular
	}
	post, err := root.Lstat(rel)
	if err != nil {
		f.Close()
		return nil, err
	}
	if !post.Mode().IsRegular() || !os.SameFile(post, st) {
		f.Close()
		return nil, ErrNotRegular
	}
	return f, nil
}
