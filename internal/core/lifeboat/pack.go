package lifeboat

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// beforeSwap and afterAsideJudged are test seams, nil outside tests: the first
// is called before the swap, so a test can land a file after the first look at
// the destination; the second with the old lifeboat moved aside and read, so a
// test can land one there too late to be named.
var (
	beforeSwap       func()
	afterAsideJudged func(aside string)
)

// SecretScan inspects the fully-planned bytes and returns a non-nil error if any
// file carries a hard-fail secret, or the scanner is unavailable. Pack refuses
// to write when it returns an error: a secret in a source file is a bug to fix
// at source, never something to redact into the artefact. It is injected so the
// lifeboat core stays free of the scanner adapter.
type SecretScan func(files []PlannedFile) error

// PackResult reports what a pack wrote.
type PackResult struct {
	Dest           string     `json:"dest"`
	SourceName     string     `json:"source_name"`
	ManifestSHA256 string     `json:"manifest_sha256"`
	FilesWritten   int        `json:"files_written"`
	BytesWritten   int        `json:"bytes_written"`
	Omissions      []Omission `json:"omissions,omitempty"`
	VoyageAppended bool       `json:"voyage_appended"`
	VoyageNote     string     `json:"voyage_note,omitempty"`
	// Removed names what a replacing pack removed that packing does not write,
	// relative to the lifeboat; a folder ends in a slash.
	Removed []string `json:"removed,omitempty"`
	// KeptAside is where the old lifeboat still is when something in it arrived,
	// changed or could not be removed while it was replaced; empty otherwise.
	KeptAside string `json:"kept_aside,omitempty"`
	// LeftAside names the folders beside the destination that earlier packs moved
	// aside and left there.
	LeftAside []string `json:"left_aside,omitempty"`
	// LeftAsideUnseen says why LeftAside may be short of what stands there.
	LeftAsideUnseen string `json:"left_aside_unseen,omitempty"`
}

// Render is the human-readable pack summary.
func (r PackResult) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "packed lifeboat for %s\n", sanitize(r.SourceName))
	fmt.Fprintf(&b, "  dest:  %s\n", sanitize(r.Dest))
	fmt.Fprintf(&b, "  files: %d (%d bytes)\n", r.FilesWritten, r.BytesWritten)
	fmt.Fprintf(&b, "  manifest sha256: %s\n", r.ManifestSHA256)
	if r.VoyageAppended {
		b.WriteString("  voyage: recorded\n")
	} else {
		note := r.VoyageNote
		if note == "" {
			note = "not recorded"
		}
		fmt.Fprintf(&b, "  voyage: %s\n", sanitize(note))
	}
	if len(r.Omissions) > 0 {
		fmt.Fprintf(&b, "  %d record(s) omitted:\n", len(r.Omissions))
		for _, o := range r.Omissions {
			fmt.Fprintf(&b, "    - %s (%s)\n", sanitize(o.Path), sanitize(o.Reason))
		}
	}
	if len(r.Removed) > 0 {
		b.WriteString("  removed, as asked:\n")
		for _, p := range r.Removed {
			fmt.Fprintf(&b, "    - %s\n", sanitize(p))
		}
	}
	if len(r.LeftAside) > 0 {
		b.WriteString("  beside it, moved aside by an earlier pack and not touched:\n")
		for _, p := range r.LeftAside {
			fmt.Fprintf(&b, "    - %s\n", sanitize(p))
		}
	}
	if r.LeftAsideUnseen != "" {
		fmt.Fprintf(&b, "  %s\n", sanitize(r.LeftAsideUnseen))
	}
	if r.KeptAside != "" {
		fmt.Fprintf(&b, "  the old folder is kept: something in it arrived, changed or could not be removed\n    %s\n", sanitize(r.KeptAside))
	}
	return b.String()
}

// Pack plans a lifeboat for repoRoot and writes it to dest. It never writes to
// the source (Plan reads read-only). dest must pass the destination safety gate.
// Planned bytes are secret-scanned before any write; a hard-fail refuses the
// whole pack. Files are written into a staging directory and renamed into place,
// so a crash leaves staging, never a half-lifeboat, and _provenance.json is
// written last — it is the commit marker and the gate key for a later re-pack.
//
// Over an earlier lifeboat that holds what packing does not write, Pack changes
// nothing and returns a LaterWorkError naming it; PackReplacing is the call that
// removes it. Where nothing stands at dest and a folder an earlier pack moved
// aside stands beside it, Pack returns a MovedAsideError; PackReplacing packs
// anew and names the folder, which neither call touches.
func Pack(repoRoot, dest string, scan SecretScan, opts ...ProbeOption) (PackResult, error) {
	return pack(repoRoot, dest, scan, false, opts...)
}

// PackReplacing is Pack for a caller who asked for the earlier lifeboat's later
// work to be removed: it replaces it and names what it removed. Every other
// refusal of Pack stands.
func PackReplacing(repoRoot, dest string, scan SecretScan, opts ...ProbeOption) (PackResult, error) {
	return pack(repoRoot, dest, scan, true, opts...)
}

func pack(repoRoot, dest string, scan SecretScan, replace bool, opts ...ProbeOption) (PackResult, error) {
	if scan == nil {
		// Fail closed: the secret scan is mandatory, not optional.
		return PackResult{}, errors.New("pack: a secret scan is required")
	}
	repoAbs, err := filepath.Abs(repoRoot)
	if err != nil {
		return PackResult{}, err
	}
	destAbs, err := filepath.Abs(dest)
	if err != nil {
		return PackResult{}, err
	}
	if err := destinationGate(destAbs, repoAbs); err != nil {
		return PackResult{}, err
	}

	// A pack stopped while replacing a lifeboat leaves it under another name.
	// A parent that may be written and not listed still takes a pack.
	aside, err := movedAside(destAbs)
	unseen := ""
	if errors.Is(err, fs.ErrPermission) {
		unseen = asideUnseen
	} else if err != nil {
		return PackResult{}, fmt.Errorf("pack: cannot look for a folder an earlier pack moved aside: %w", err)
	}
	if len(aside) > 0 && !replace {
		exists, err := fsutil.Exists(destAbs)
		if err != nil {
			return PackResult{}, fmt.Errorf("pack: cannot inspect destination: %w", err)
		}
		if !exists {
			endings := make([]string, len(aside))
			for i, p := range aside {
				endings[i] = filepath.Base(p)[len(filepath.Base(destAbs)):]
			}
			return PackResult{}, fmt.Errorf("pack: %w", &MovedAsideError{Endings: endings})
		}
	}

	lb, err := Plan(repoAbs, opts...)
	if err != nil {
		return PackResult{}, err
	}

	// Defence in depth beyond safeLeaf and os.Root: every planned path must be a
	// clean, relative, control-char-free multi-segment path before it is written.
	for _, f := range lb.Files {
		if !validRelPath(f.Path) {
			return PackResult{}, fmt.Errorf("pack: refusing unsafe planned path %q", f.Path)
		}
	}

	// Secret-scan the planned bytes BEFORE any write. Refuse — never redact.
	if err := scan(lb.Files); err != nil {
		return PackResult{}, fmt.Errorf("pack: %w", err)
	}

	// Judge an earlier lifeboat before anything is written; the swap judges it
	// again, once it is out of the way, for what arrives in between.
	if exists, err := fsutil.Exists(destAbs); err != nil {
		return PackResult{}, fmt.Errorf("pack: cannot inspect destination: %w", err)
	} else if exists {
		if _, err := judgeReplaced(destAbs, lb.Files, replace); err != nil {
			return PackResult{}, fmt.Errorf("pack: %w", err)
		}
	}

	written, bytesW, swapped, err := writeLifeboat(destAbs, lb, replace)
	if err != nil {
		return PackResult{}, fmt.Errorf("pack: %w", err)
	}

	// Looked for again: a folder may have been moved aside while this pack
	// planned. The one this pack kept is reported on its own.
	if now, err := movedAside(destAbs); err != nil {
		unseen = asideUnseen
	} else {
		aside = slices.DeleteFunc(now, func(p string) bool { return p == swapped.keptAside })
	}
	for i := range aside {
		aside[i] = fsutil.RedactHome(aside[i])
	}

	res := PackResult{
		Dest:           fsutil.RedactHome(destAbs),
		SourceName:     lb.Coverage.Repo.Name,
		ManifestSHA256: ManifestSHA256(lb.Files),
		FilesWritten:   written,
		BytesWritten:   bytesW,
		Omissions:      lb.Omissions,
		Removed:        swapped.removed,
		KeptAside:      fsutil.RedactHome(swapped.keptAside),
		LeftAside:      aside,
	}
	res.LeftAsideUnseen = unseen
	// The voyage ledger is operator-local logging: a failure to append does not
	// unmake the packed lifeboat (its _provenance.json is authoritative), so it
	// is reported, not fatal.
	res.VoyageAppended, res.VoyageNote = appendVoyage(lb, destAbs, res.ManifestSHA256, written, bytesW)
	return res, nil
}

// destinationGate is the rule that stops a pack from destroying real work. It
// refuses unless dest is absent, an empty real directory, or an existing
// directory carrying a parseable _provenance.json (an abcd-produced lifeboat) —
// never a directory abcd did not produce. It also refuses a symlinked dest, one
// inside a .git directory, and any dest that overlaps the source tree (equal to,
// an ancestor of, or inside it), which would otherwise mutate the source. It
// fails closed on any stat error it cannot interpret as "absent".
func destinationGate(dest, source string) error {
	// Every existing level from the checkout the destination sits in down to it
	// is proved real, so a committed link above the leaf cannot carry the write
	// elsewhere (iss-2609261232464351); outside every checkout the path is the
	// operator's own, and the resolved-path checks below still apply to it.
	if err := proveOperand("pack: destination", dest); err != nil {
		return err
	}
	if fi, err := os.Lstat(dest); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("pack: destination %s is a symlink; refusing", filepath.Base(dest))
		}
	} else if !notPresent(err) {
		return fmt.Errorf("pack: cannot inspect destination: %w", err)
	}

	// The .git and source-overlap checks run on symlink-RESOLVED paths, not the
	// lexical ones: a destination reached through a symlinked parent (e.g. a link
	// pointing into the source) resolves into the tree it would otherwise appear
	// to sit outside of. Resolving the deepest existing prefix (dest may not exist
	// yet) and the source closes that bypass without refusing ordinary symlinked
	// ancestors like macOS's /tmp -> /private/tmp.
	destReal := fsutil.RealExistingPath(dest)
	sourceReal := fsutil.RealExistingPath(source)

	for _, seg := range strings.Split(filepath.ToSlash(destReal), "/") {
		if seg == ".git" {
			return errors.New("pack: destination is inside a .git directory; refusing")
		}
	}

	if pathOverlaps(destReal, sourceReal) {
		return errors.New("pack: destination overlaps the source repository; a lifeboat is written out-of-tree")
	}

	exists, err := fsutil.Exists(dest)
	if err != nil {
		return fmt.Errorf("pack: cannot inspect destination: %w", err)
	}
	if !exists {
		return nil // absent — Pack will create it
	}
	if !fsutil.IsRealDir(dest) {
		return errors.New("pack: destination exists and is not a real directory; refusing")
	}
	hasEntries, err := fsutil.DirHasEntries(dest)
	if err != nil {
		return fmt.Errorf("pack: cannot inspect destination: %w", err)
	}
	if !hasEntries {
		return nil // empty real directory
	}
	if !isAbcdLifeboat(dest) {
		return fmt.Errorf("pack: destination is not empty and carries no parseable %s; refusing to overwrite a directory abcd did not produce", ProvenanceName)
	}
	return nil
}

// pathOverlaps reports whether a and b are the same directory or one contains
// the other. Either way a lifeboat write would touch the source tree.
//
// On a case-folding filesystem (macOS, Windows by default) the comparison is
// case-insensitive: otherwise a destination like ".../REPO/lifeboat" computes as
// an out-of-tree sibling of source ".../repo" and slips this gate, even though
// the two resolve to the SAME directory on disk — and the pack then writes into
// the source tree. Erring toward "overlaps" on these platforms is the safe
// direction for a destructive-write gate.
//
// The comparison itself lives in fsutil — the one canonical home, shared with
// the launch payload-destination gate — and this is its lifeboat-side spelling.
func pathOverlaps(a, b string) bool {
	return fsutil.PathsOverlap(a, b, caseFoldingFS())
}

// caseFoldingFS reports whether the platform's default filesystem folds case.
// macOS (APFS/HFS+ default) and Windows do; abcd assumes this default rather than
// probing each volume, and the only cost of a false assumption is a stricter
// guard.
//
// It is a package var, not a function, so a test can prove the folding branch of
// a fail-closed guard on a host whose own filesystem does not fold.
var caseFoldingFS = fsutil.CaseFoldingFS

// notPresent reports whether err means the path does not exist (ENOENT or a
// non-directory component along the way). ENOTDIR — a prefix component of dest is
// a regular file — means dest cannot exist, so it is "absent" too; treating it as
// an uninterpretable stat error made destinationGate refuse a perfectly writable
// destination whose parent happened to shadow a file.
func notPresent(err error) bool {
	return errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}

// isAbcdLifeboat reports whether dir holds a parseable _provenance.json — the
// only signal that lets a pack overwrite an existing directory.
func isAbcdLifeboat(dir string) bool {
	// Guarded read: the destination directory is attacker-influenced (a pack may
	// target any path), so a symlinked _provenance.json must not be followed and a
	// device/endless file must not be read unbounded — the old os.ReadFile checked
	// the size only AFTER reading it all. The 1 MiB cap bounds the read itself.
	data, err := fsutil.ReadGuarded(filepath.Join(dir, ProvenanceName), 1<<20)
	if err != nil {
		return false
	}
	var prov Provenance
	if err := json.Unmarshal(data, &prov); err != nil {
		return false
	}
	return prov.SchemaVersion >= 1 && prov.ManifestSHA256 != ""
}

// validRelPath reports whether p is a safe destination path to write. It is the
// canonical fsutil guard: os.Root enforces containment too; this refuses early
// with a legible message.
func validRelPath(p string) bool { return fsutil.ValidRelPath(p) }

// writeLifeboat writes every planned file into a fresh staging directory beside
// dest (so the final rename stays on one filesystem), then swaps staging into
// place. Writes are contained to the staging root via os.Root, so no crafted
// path or symlink can escape it. _provenance.json is written last. On any error
// the staging directory is removed, leaving no half-lifeboat.
func writeLifeboat(dest string, lb Lifeboat, replace bool) (filesWritten, bytesWritten int, swapped swapResult, err error) {
	parent := filepath.Dir(dest)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return 0, 0, swapResult{}, err
	}
	staging, err := os.MkdirTemp(parent, ".abcd-lifeboat-staging-*")
	if err != nil {
		return 0, 0, swapResult{}, err
	}
	committed := false
	defer func() {
		if !committed {
			os.RemoveAll(staging)
		}
	}()

	root, err := os.OpenRoot(staging)
	if err != nil {
		return 0, 0, swapResult{}, err
	}
	defer root.Close()

	writeOne := func(f PlannedFile) error {
		if dir := path.Dir(f.Path); dir != "." {
			if err := root.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
		// Exclusive-create via the syscall constant: staging is fresh and Plan
		// dedupes destinations, so a collision here is a bug, not something to
		// overwrite. This is a bulk staging write — many contained files, then one
		// directory rename in swapIntoPlace — deliberately NOT the single-file
		// temp+rename that fsutil.WriteFileAtomic provides (that would leave a
		// partial dest on a crash, which staging-then-rename exists to prevent).
		// The syscall exclusive flag keeps the guard while signalling this is not a
		// hand-rolled single-file atomic write, per the fsutil canonical rule.
		fh, err := root.OpenFile(f.Path, os.O_CREATE|os.O_WRONLY|syscall.O_EXCL, 0o644)
		if err != nil {
			return err
		}
		_, werr := fh.Write(f.Content)
		cerr := fh.Close()
		if werr != nil {
			return werr
		}
		if cerr != nil {
			return cerr
		}
		filesWritten++
		bytesWritten += len(f.Content)
		return nil
	}

	var provenance *PlannedFile
	for i := range lb.Files {
		if lb.Files[i].Path == ProvenanceName {
			provenance = &lb.Files[i]
			continue
		}
		if err := writeOne(lb.Files[i]); err != nil {
			return 0, 0, swapResult{}, err
		}
	}
	if provenance != nil {
		if err := writeOne(*provenance); err != nil {
			return 0, 0, swapResult{}, err
		}
	}

	swapped, err = swapIntoPlace(staging, dest, lb.Files, replace)
	if err != nil {
		return 0, 0, swapResult{}, err
	}
	committed = true
	return filesWritten, bytesWritten, swapped, nil
}

// swapResult is what a swap over an earlier lifeboat removed and left behind.
type swapResult struct {
	removed   []string // what was removed that packing does not write
	keptAside string   // the old folder, when it could not be emptied
}

// swapIntoPlace renames the complete staging directory onto dest. If dest is
// absent (the common case) it is a single rename. If dest exists (a prior
// lifeboat the gate approved), the prior is first renamed ASIDE to a sibling
// backup and judged again there, where nothing reaches it by dest's name: what
// arrived since the first look refuses the pack unless replace says otherwise.
// Only then is staging renamed in, and only what was read in the backup is
// removed. So a rename ERROR (not just a crash) and a refusal restore the prior
// lifeboat, and what arrives after the read stays in the backup, which is
// reported. staging is always complete before this runs, so no step can leave a
// half-written lifeboat.
func swapIntoPlace(staging, dest string, planned []PlannedFile, replace bool) (swapResult, error) {
	if beforeSwap != nil {
		beforeSwap()
	}
	exists, err := fsutil.Exists(dest)
	if err != nil {
		return swapResult{}, err
	}
	if !exists {
		return swapResult{}, os.Rename(staging, dest)
	}
	// The backup name borrows staging's unique suffix so it cannot collide.
	backup := dest + asideMark + filepath.Base(staging)
	if err := os.Rename(dest, backup); err != nil {
		return swapResult{}, err
	}
	// restore puts the prior lifeboat back; the caller's deferred cleanup removes
	// staging. A prior that cannot be put back is named, never left unsaid.
	restore := func(cause error) (swapResult, error) {
		if err := os.Rename(backup, dest); err != nil {
			// By role and ending: a refusal withholds what the caller typed.
			return swapResult{}, fmt.Errorf("%w; the folder that stood at <dest> is kept beside it, its name ending in %s; to put it back, rename it to <dest> once nothing stands there", cause, strings.TrimPrefix(backup, dest))
		}
		return swapResult{}, cause
	}
	held, err := judgeReplaced(backup, planned, replace)
	if err != nil {
		return restore(err)
	}
	if afterAsideJudged != nil {
		afterAsideJudged(backup)
	}
	if err := os.Rename(staging, dest); err != nil {
		return restore(err)
	}
	deleted, gone := removeStanding(backup, held)
	res := swapResult{removed: held.removedNames(deleted, planned)}
	if !gone {
		res.keptAside = backup
	}
	return res, nil
}
