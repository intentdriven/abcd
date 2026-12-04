package history

// The store's location — where a transcript lands, and how two repos stay apart
// inside one store (iss-95).
//
// The DEFAULT is user-level and exists by construction:
//
//	~/.abcd.noindex/transcripts/<root-sha>/records/*.md    redacted records
//	~/.abcd.noindex/transcripts/<root-sha>/staging/*.raw   raw, awaiting redaction
//
// Two properties are load-bearing.
//
// It is USER-LEVEL, not repo-level, because a transcript is a session artefact
// of the machine, not a file of the checkout: it must survive a clone being
// deleted, must never be a candidate for `git add`, and must be one corpus a
// person can consult across every repo they work in.
//
// It is KEYED on the repo's root-commit SHA — the same immutable key ahoy's
// registry uses — because a single store still has to answer "this repo's
// transcripts". The key is a directory, so `list`, `show`, `staged` and `drain`
// each read exactly one repo's lane and no cross-repo filter is needed; and it
// is the root SHA rather than a path or a name because a checkout moves, gets
// renamed, and is cloned twice on one machine, while the root commit does not
// change under any of that.
//
// It is CREATED here rather than by `abcd ahoy install`. Requiring install to
// have run made capture fail closed on a machine where it had not: the
// SessionEnd hook logged to stderr, exited 0 (a shutdown hook must), and stored
// nothing — a store that appears wired while the corpus never accrues, which is
// exactly the failure the transcript work exists to prevent (iss-95). Creation
// is safe to do here because it needs no authority the caller does not already
// hold: every level is under the caller's own home (or, opted in, their own
// checkout). What the store still refuses is what `ownedDirsReal` was
// protecting — creating or writing THROUGH a planted symlink. EnsureRealDir
// walks the chain top-down, creates each level itself (never MkdirAll, which
// would create the whole chain without judging any of it), and re-verifies every
// level as a real directory on EVERY call, so a parent swapped between calls is
// caught before the leaf is opened.
//
// The PER-REPO location is an opt-in pull, declared in the caller's home —
// see localDeclared.

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

var (
	// userStoreRelPath is the user-level default, relative to the caller's home.
	userStoreRelPath = abcdhome.Rel("transcripts")

	// LocalRootsRelPath is the home-scoped declaration that pulls a repo's
	// transcripts into that repo, relative to the caller's home.
	LocalRootsRelPath = abcdhome.Rel("local-transcript-roots")

	// LocalRootsDisplay names that file in a diagnostic in tilde form, so a
	// message a user pastes into a shell works and no diagnostic carries the
	// caller's home path (iss-81, fsutil.RedactHome).
	LocalRootsDisplay = abcdhome.Display("local-transcript-roots")

	// legacyStoreRelPath is where the store lived when it was a sub-tree of
	// ahoy's registry namespace. ahoy still owns ~/.abcd.noindex/history/ for
	// index.json and the per-repo meta.json; only the corpus moves out.
	legacyStoreRelPath = abcdhome.Rel("history")
)

const (
	// LocalStoreRelPath is the opt-in per-repo pull-in, relative to the repo
	// root. It is under .abcd/.work.local/ deliberately: that tier is gitignored
	// and per-worktree, so a pulled-in transcript is never a commit candidate and
	// never merge-conflicts between concurrent sessions.
	LocalStoreRelPath = ".abcd/.work.local/transcripts"

	// maxLocalRootsBytes caps the declaration read. A hand-maintained list of
	// checkout paths is a handful of lines; 64 KiB bounds a planted device or an
	// endless file without ever refusing a real one.
	maxLocalRootsBytes = 64 << 10

	// recordsDirName holds the redacted records; stagingDirName the raw ones.
	recordsDirName = "records"
	stagingDirName = "staging"

	// legacyRecordsDirName is the leaf under <root-sha> of legacyStoreRelPath
	// that held the records.
	legacyRecordsDirName  = "transcripts"
	legacyTombstoneName   = "transcripts.moved"
	legacyTombstoneHeader = "The transcript corpus for this repo lives at:\n"
)

// RecordPlace is one place the store's redacted records sit, for a reader
// that sweeps every repository's records at once rather than resolving one
// repository's store (abcd history resweep): Dir is relative to the caller's
// home, or to a checkout when Local is set, and Pattern is the records below
// it, slash-separated, one path.Match pattern per segment. It names records
// only: staging is raw, and is no reader's but a drain's.
type RecordPlace struct {
	Dir     string
	Local   bool
	Pattern string
}

// RecordPlaces is every place a record can sit: the user-level store, a
// record the move off the legacy location left behind, and a checkout's
// opt-in local store.
func RecordPlaces() []RecordPlace {
	return []RecordPlace{
		{Dir: userStoreRelPath, Pattern: "*/" + recordsDirName + "/*.md"},
		{Dir: legacyStoreRelPath, Pattern: "*/" + legacyRecordsDirName + "/*.md"},
		{Dir: LocalStoreRelPath, Local: true, Pattern: "*/" + recordsDirName + "/*.md"},
	}
}

// Resolution is where this repo's transcripts live, and what resolving it had
// to say out loud.
//
// Notes is the out-of-band diagnostic channel, mirroring rules.Resolve: core
// never writes to stdout, so a migration it performed or a declaration it
// declined to honour is returned for the front door to print on stderr. A store
// that quietly moved a corpus, or quietly ignored an opt-in the caller wrote,
// would be indistinguishable from one that did neither.
type Resolution struct {
	Base    string   `json:"base"`
	Records string   `json:"records"`
	Staging string   `json:"staging"`
	Local   bool     `json:"local"`
	Notes   []string `json:"notes"`
}

// Resolve returns this repo's store, creating it when absent, and migrating a
// corpus left at the legacy location into it.
//
// It is the ONE seam every read and write path goes through, so the store can
// never be reached by a path that skipped the creation, the symlink discipline
// or the migration. It is idempotent and cheap: a resolved store is a handful of
// stat calls and, after the first call, a no-op migration.
//
// Front doors call it explicitly as well, in order to PRINT Notes — the verbs
// below discard them, because a verb that printed would be a core package
// speaking to a terminal.
func Resolve(repoRoot, rootSHA string) (Resolution, error) {
	if !gitutil.IsFullSHA(rootSHA) {
		return Resolution{}, errors.New(rootSHAErrMsg)
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return Resolution{}, fmt.Errorf("history: cannot resolve the caller's home directory: %v", err)
	}

	var res Resolution
	local, note := localDeclared(repoRoot)
	if note != "" {
		res.Notes = append(res.Notes, note)
	}

	// The chain is created and checked top-down, so a level that is a symlink is
	// refused BEFORE anything is created beneath it.
	var chain []string
	// boundary and storeRel are where the chain is proved from and the store's
	// path below it, from which the records leaf is opened.
	boundary, storeRel := home, userStoreRelPath
	res.Base = storeBase(home, repoRoot, local)
	if local {
		boundary, storeRel = repoRoot, LocalStoreRelPath
		res.Local = true
		chain = []string{
			filepath.Join(repoRoot, ".abcd"),
			filepath.Join(repoRoot, ".abcd", ".work.local"),
			res.Base,
		}
	} else {
		// abcd's home is created here, first and on its own, so the one
		// mode every writer of it hands is visible at the call
		// (iss-2610032205304585).
		if err := fsutil.EnsureRealDir(abcdhome.Path(home), abcdhome.DirMode); err != nil {
			return Resolution{}, storeDirFault(abcdhome.Path(home), err)
		}
		chain = []string{res.Base}
	}
	res.Records = filepath.Join(res.Base, rootSHA, recordsDirName)
	res.Staging = filepath.Join(res.Base, rootSHA, stagingDirName)
	chain = append(chain, filepath.Join(res.Base, rootSHA), res.Records)
	for _, d := range chain {
		if err := fsutil.EnsureRealDir(d, storeDirPerm); err != nil {
			return Resolution{}, storeDirFault(d, err)
		}
	}
	leafNote, err := narrowRecordsLeaf(boundary, storeRel+"/"+rootSHA+"/"+recordsDirName)
	if err != nil {
		return Resolution{}, err
	}
	if leafNote != "" {
		res.Notes = append(res.Notes, leafNote)
	}

	if n := migrateLegacy(home, rootSHA, res); n != "" {
		res.Notes = append(res.Notes, n)
	}
	return res, nil
}

// storeBase is the directory this repo's store sits under: the checkout's
// local tier when the person declared it (local, from localDeclared), the
// user-level store otherwise. Resolve and PeekStore both take it from here, so
// the reader that creates nothing never looks somewhere the writer does not.
func storeBase(home, repoRoot string, local bool) string {
	if local {
		return filepath.Join(repoRoot, filepath.FromSlash(LocalStoreRelPath))
	}
	return filepath.Join(home, filepath.FromSlash(userStoreRelPath))
}

// storeDirPerm is the mode a store directory is created with. 0o700 because the
// store is private: records are redacted but still a verbatim account of the
// caller's sessions, and staging holds them unredacted. An already-existing
// level keeps whatever mode it has — fsutil.EnsureRealDir never widens or
// narrows a directory the caller made themselves — except the records leaf,
// which narrowRecordsLeaf closes to its owner.
const storeDirPerm = abcdhome.DirMode

// narrowRecordsLeaf removes the group and other bits from the records leaf when
// an earlier binary created it wider (iss-2609291610432030). storeDirPerm only
// governs a directory this store creates, and fsutil.EnsureRealDir leaves an
// existing one alone by contract, so without this step a leaf laid out 0o755
// stays readable by every local account however each record inside is written.
//
// It is the leaf and nothing else. The ancestors are shared ground (~/.abcd.noindex, or
// a checkout's .abcd/.work.local) whose modes other readers depend on; closing
// the leaf is enough, because nothing below it can be listed or opened through a
// directory other accounts cannot search.
//
// The change is made on a descriptor, the shape of fsutil's tightenLock: the
// directory, rel below base (the store's trust boundary, the checkout's root or
// the caller's home), is opened through fsutil.OpenRealDirIn, a walk down from
// base that refuses a symlink or a non-directory at any level and follows none,
// and the open descriptor is checked against a fresh Lstat of the path, so the
// leaf or a level above it swapped for a link after the proof is refused rather
// than followed. The owner comes from fstat on that descriptor. A leaf
// another account owns, or whose owner cannot be read, is refused and never
// changed: its owner can read it whatever its mode, so the store's privacy
// cannot hold there. A failed fchmod on a leaf this account owns is reported as
// a note rather than refused, the way tightenLock is best-effort, because
// refusing would stop capture on a filesystem that has no modes to narrow.
func narrowRecordsLeaf(base, rel string) (string, error) {
	dir := filepath.Join(base, filepath.FromSlash(rel))
	root, err := fsutil.OpenRealDirIn(base, rel)
	if err != nil {
		return "", storeDirFault(dir, err)
	}
	defer root.Close()
	f, err := root.Open(".")
	if err != nil {
		return "", &StorePathError{Path: dir, Msg: "cannot open the records directory: " + err.Error()}
	}
	defer f.Close()
	held, err := f.Stat()
	if err != nil {
		return "", &StorePathError{Path: dir, Msg: "cannot stat the records directory: " + err.Error()}
	}
	if named, err := os.Lstat(dir); err != nil || !os.SameFile(held, named) {
		return "", storeDirFault(dir, fsutil.ErrNotRealDir)
	}
	uid, ok := recordsLeafOwner(held)
	if !ok {
		return "", &StorePathError{Path: dir, Msg: "the owner of the records directory cannot be read; refusing to read or write transcripts in it"}
	}
	if uid != uint32(os.Geteuid()) {
		return "", &StorePathError{Path: dir, Msg: foreignOwnerRefusal(uid)}
	}
	perm := held.Mode().Perm()
	if perm&0o077 == 0 {
		return "", nil
	}
	if err := f.Chmod(perm &^ 0o077); err != nil {
		// The path error names the descriptor, not the store; the errno alone
		// is what the note needs, beside the home-redacted directory.
		var pe *os.PathError
		if errors.As(err, &pe) {
			err = pe.Err
		}
		return fmt.Sprintf("history: could not narrow %s from %#o to owner-only: %v", fsutil.RedactHome(dir), perm, err), nil
	}
	return "", nil
}

// recordsLeafOwner reads the owning uid off the records leaf's fstat, reporting
// false when the platform did not supply one. It is a var so a test can stand a
// second account up without one existing.
var recordsLeafOwner = func(fi os.FileInfo) (uint32, bool) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return st.Uid, true
}

// foreignOwnerRefusal words the refusal of a records leaf another account
// owns. Every verb refuses there, reads included (ruling CB1): the leaf's owner
// can plant or rewrite records a later session reads back as context, so the
// store neither reads nor writes it. The wording names that owner and says the
// store is another account's, because a read verb that reported a refused write
// would describe an act it never attempted (iss-2609291731336469).
func foreignOwnerRefusal(uid uint32) string {
	owner := fmt.Sprintf("uid %d", uid)
	if name, ok := recordsLeafOwnerName(uid); ok {
		owner = fmt.Sprintf("%s (uid %d)", name, uid)
	}
	return "the records directory is owned by another account, " + owner + ", not by this one; refusing to use a transcript store another account controls"
}

// recordsLeafOwnerName resolves the account name of the uid that owns a
// foreign records leaf, reporting false when the platform's account database
// does not know it (a container's bind mount often carries a uid with no entry).
// It is a var so a test can name an account without one existing.
var recordsLeafOwnerName = func(uid uint32) (string, bool) {
	u, err := user.LookupId(strconv.FormatUint(uint64(uid), 10))
	if err != nil || u.Username == "" {
		return "", false
	}
	return u.Username, true
}

// recordPerm is the mode every record is written with, for the same reason as
// storeDirPerm: owner-only, so a record stays private even in a chain level an
// earlier binary created wider (iss-2609012029343438). Capture writes a new
// record at it and Migrate rewrites an existing one at it, so a rewrite narrows
// a record an earlier binary left group- or world-readable rather than carrying
// that mode forward.
const recordPerm = 0o600

// storeDirFault maps a fault from the canonical directory primitive onto the
// store's own typed refusal, so a caller still gets a *StorePathError and the
// message this store's contract promises. It shapes an error and nothing else:
// the create and the proof both live in fsutil.EnsureRealDir, which is where the
// three copies of that sequence were consolidated (iss-2609091128479544).
func storeDirFault(p string, err error) *StorePathError {
	if errors.Is(err, fsutil.ErrNotRealDir) {
		return &StorePathError{Path: p, Msg: "not a real directory (a symlink or a non-directory occupies it); refusing"}
	}
	return &StorePathError{Path: p, Msg: "cannot create the store directory: " + err.Error()}
}

// localDeclared reports whether the caller has pulled this repo's transcripts
// into the repo itself, and — when a declaration exists but was not honoured —
// why, so an opt-in that silently did nothing is never mistaken for one that was
// never written.
//
// The declaration is home-scoped and line-oriented, following the
// ~/.abcd.noindex/path-entry and ~/.abcd.noindex/trusted-roots idiom rather than inventing one:
// an abcd-owned record under the caller's own home, where an absent or
// unvouched-for file declares nothing. It is a sibling file rather than a
// section of either, for the reason trusted-roots is: each of those records
// exactly one thing and is parsed by its own owner.
//
// It is deliberately NOT a file inside the repo, and deliberately not an
// environment variable. A repo-shipped declaration would let a checkout redirect
// the machine's transcripts into its own working tree, where its own .gitignore
// governs whether they are a commit candidate — the tree asserting where the
// machine's session record is kept. An env var clears the letter of that bar and
// not its spirit: a repo can ship the shell, direnv or task-runner configuration
// that sets it, and the tree asserts it one indirection out. Writing this file
// needs write access to the caller's own home, the authority they already hold
// over everything abcd trusts.
//
// A declaration this process does not own, or one anyone can write, is not the
// caller's word and pulls nothing in.
func localDeclared(repoRoot string) (bool, string) {
	if repoRoot == "" {
		return false, ""
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return false, ""
	}
	// The guard and the match are fsutil.HomeDeclarationNames' — see the note
	// at rules.trustedRootDeclared. Only the WORDING stays here.
	declared, why := fsutil.HomeDeclarationNames(home, LocalRootsRelPath, maxLocalRootsBytes, repoRoot, caseFoldingFS())
	if why != "" {
		return false, ignoredDeclaration(why)
	}
	return declared, ""
}

// caseFoldingFS is the package's view of fsutil.CaseFoldingFS, held as a var
// so a detector can force the case-folding branch of the local-roots match on
// a case-sensitive host (iss-2609090951297149).
var caseFoldingFS = fsutil.CaseFoldingFS

// LocalStoreDeclared reports whether the person has declared repoRoot in
// ~/.abcd.noindex/local-transcript-roots, the one test that decides whether
// the store keeps that checkout's transcripts in its own local tier
// (localDeclared). A reader of that tier asks it before taking a file there
// for a record this store wrote.
func LocalStoreDeclared(repoRoot string) bool {
	declared, _ := localDeclared(repoRoot)
	return declared
}

// ignoredDeclaration renders the one-line reason a present declaration was not
// honoured, naming the file in tilde form so no home path is carried.
func ignoredDeclaration(why string) string {
	return "history: IGNORED " + LocalRootsDisplay + " — " + why + "; transcripts stay in " + abcdhome.Display("transcripts")
}

// migrateLegacy moves a corpus stored under the legacy location into the
// resolved store, and returns the one-line note saying so (empty when there was
// nothing to move).
//
// Move, not read-both and not refuse. Read-both would leave two stores that
// diverge from the first capture onward, and every read path would have to merge
// them forever. Refusing would re-open iss-95 from the other end: a machine that
// HAD installed would stop capturing until someone ran a remedy, which is the
// silent-corpus failure wearing a louder hat.
//
// It moves file by file rather than renaming the directory: that is idempotent
// under a peer doing the same thing concurrently, needs no atomicity cliff, and
// works when the destination is on another filesystem (the per-repo opt-in can
// be). A file it could not move is LEFT where it is and counted, and the
// tombstone — which is what stops the next resolve looking again — is written
// only when nothing was left behind. Nothing is ever deleted except a source
// whose bytes are already at the destination.
func migrateLegacy(home, rootSHA string, dst Resolution) string {
	legacyRepo := filepath.Join(home, filepath.FromSlash(legacyStoreRelPath), rootSHA)
	if _, err := os.Lstat(filepath.Join(legacyRepo, legacyTombstoneName)); err == nil {
		return "" // already migrated; the tombstone is the receipt.
	}
	legacyRecords := filepath.Join(legacyRepo, legacyRecordsDirName)
	legacyStaging := filepath.Join(legacyRepo, stagingDirName)
	if !fsutil.IsRealDir(legacyRecords) && !fsutil.IsRealDir(legacyStaging) {
		return "" // this repo never had a store at the legacy location.
	}

	// Each legacy leaf is judged before it is read, on the same bar the store's
	// own levels are held to: a symlink at the old path points somewhere the
	// caller did not put a corpus, and moving its contents INTO the store would
	// import files nothing here wrote under names the store then trusts.
	var movedRecords, leftRecords, movedStaged, leftStaged int
	complete := true
	if fsutil.IsRealDir(legacyRecords) {
		movedRecords, leftRecords = moveAll(legacyRecords, dst.Records, ".md")
	}
	if fsutil.IsRealDir(legacyStaging) {
		if err := fsutil.EnsureRealDir(dst.Staging, storeDirPerm); err == nil {
			movedStaged, leftStaged = moveAll(legacyStaging, dst.Staging, stagedSuffix)
		} else {
			// The staging leaf could not be opened, so how much is still at the
			// old path is unknown. Unknown is not "nothing": the tombstone is
			// withheld and the next resolve looks again.
			complete = false
		}
	}
	left := leftRecords + leftStaged
	complete = complete && left == 0

	if complete {
		// The tombstone is the loud half of the move: a person who goes looking at
		// the old path finds a pointer, not an unexplained absence.
		body := legacyTombstoneHeader + fsutil.RedactHome(dst.Records) + "\n" +
			"Moved " + time.Now().UTC().Format(time.RFC3339) + " by abcd (iss-95).\n"
		_ = fsutil.WriteFileAtomic(filepath.Join(legacyRepo, legacyTombstoneName), []byte(body), 0o600)
	}
	if movedRecords == 0 && movedStaged == 0 && complete {
		return "" // the legacy dirs existed but were empty: nothing worth saying.
	}
	// Store paths, not checkouts: the note is the one notice of where the corpus
	// went, so both keep RedactHome rather than fsutil.DisplayPath's base name.
	note := fmt.Sprintf("history: moved %d transcript(s) and %d staged file(s) out of %s into %s",
		movedRecords, movedStaged, fsutil.RedactHome(legacyRepo), fsutil.RedactHome(dst.Base))
	if !complete {
		note += fmt.Sprintf("; %d file(s) COULD NOT be moved and are still at the old path", left)
	}
	return note
}

// moveAll moves every regular file with the given suffix from src to dst,
// returning how many moved and how many were left behind. A non-regular entry
// (a planted symlink or FIFO) is never moved into the store — it is left and
// counted, so the tombstone is withheld and the note says so.
func moveAll(src, dst, suffix string) (moved, left int) {
	entries, err := os.ReadDir(src)
	if err != nil {
		return 0, 0
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), suffix) {
			continue
		}
		from := filepath.Join(src, e.Name())
		if fi, err := os.Lstat(from); err != nil || !fi.Mode().IsRegular() {
			left++
			continue
		}
		if err := moveFile(from, filepath.Join(dst, e.Name())); err != nil {
			left++
			continue
		}
		moved++
	}
	return moved, left
}

// moveFile moves one file, tolerating both a peer that already moved it and a
// destination on another filesystem.
//
// A destination that already exists is only accepted when it holds the SAME
// bytes — the record filename carries a nanosecond stamp and the session id, so
// an identical name is the same record a peer already migrated, and removing the
// source is finishing that move. Different bytes under one name is not something
// this may resolve by guessing, so the source stays where it is.
func moveFile(from, to string) error {
	if _, err := os.Lstat(to); err == nil {
		same, err := sameBytes(from, to)
		if err != nil || !same {
			return errors.New("destination exists with different content")
		}
		return os.Remove(from)
	}
	if err := os.Rename(from, to); err == nil {
		narrowMoved(to)
		return nil
	}
	// Cross-device, or a rename the filesystem refused: copy then remove, and
	// never remove the source until the copy is on disk.
	data, err := fsutil.ReadGuarded(from, maxTranscriptBytes)
	if err != nil {
		return err
	}
	if err := fsutil.WriteFileAtomic(to, data, 0o600); err != nil {
		return err
	}
	return os.Remove(from)
}

// narrowMoved sets a file rename carried into the store to 0o600, the mode the
// copy branch of moveFile writes. A rename keeps the inode and so the mode an
// earlier binary gave it, often 0o644. The file is opened O_NOFOLLOW and checked
// regular on its own descriptor, so a link at the destination is never
// followed, and the mode is set with fchmod on that descriptor. It is
// best-effort: the file has already moved, reporting it left behind would be
// false, and it sits inside an owner-only leaf (records, which
// narrowRecordsLeaf closes, or staging, which is created 0o700).
func narrowMoved(path string) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return
	}
	defer f.Close()
	if fi, err := f.Stat(); err == nil && fi.Mode().IsRegular() && fi.Mode().Perm() != 0o600 {
		_ = f.Chmod(0o600)
	}
}

// sameBytes reports whether two files hold identical content.
func sameBytes(a, b string) (bool, error) {
	sa, err := hashFile(a)
	if err != nil {
		return false, err
	}
	sb, err := hashFile(b)
	if err != nil {
		return false, err
	}
	return bytes.Equal(sa, sb), nil
}

func hashFile(p string) ([]byte, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, maxTranscriptBytes)); err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}
