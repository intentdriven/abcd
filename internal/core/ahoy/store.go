package ahoy

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/abcdrepo"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"strings"

	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/shellpath"
	"github.com/intentdriven/abcd/internal/shellquote"
)

// pluginVersion is the version ahoy stamps into config.json["meta"] and
// compares against on upgrade detection. It tracks the build-stamped core.
func pluginVersion() string { return core.Version }

// ---------------------------------------------------------------------------
// git identity helpers
// ---------------------------------------------------------------------------

// originURL returns the trimmed origin remote URL with any credential
// scrubbed out of its userinfo (see scrubRemoteUserinfo), or "" on any failure.
// This is the only reader of the remote URL, so the scrub here is what keeps
// the registry files and the JSON surfaces credential-free.
func originURL(cwd string) string {
	out, err := runGit(cwd, "remote", "get-url", "origin")
	if err != nil {
		return ""
	}
	return scrubRemoteUserinfo(strings.TrimSpace(out))
}

func runGit(cwd string, args ...string) (string, error) {
	cwd, err := gitutil.RefuseHeldLane(cwd, args)
	if err != nil {
		return "", err
	}
	full := append([]string{"-C", cwd}, args...)
	cmd := exec.Command("git", full...)
	// Isolate: an inherited GIT_DIR/GIT_WORK_TREE overrides `-C cwd` and answers
	// for a DIFFERENT repository, so the root-commit SHA and origin URL this feeds
	// into RepoIdentity — which keys the cross-repo ~/.abcd.noindex/history registry and
	// drives install/refounding decisions — would be silently registered against
	// the wrong repo. rev-list/remote do not need global config, so full isolation
	// is safe here.
	cmd.Env = gitutil.IsolatedEnv()
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// deriveIdentity builds the deterministic RepoIdentity for cwd. A git that
// did not answer for the root commit leaves RootSHA "" with the failure kept
// in RootErr, so Detect stays total while its callers can still tell "no root
// commit" from "git failed" (iss-2610051434156079).
func deriveIdentity(cwd string) RepoIdentity {
	sha, err := gitutil.RootCommit(cwd)
	return RepoIdentity{
		Name:    filepath.Base(cwd),
		Github:  originURL(cwd),
		RootSHA: sha,
		rootErr: err,
	}
}

// ---------------------------------------------------------------------------
// plugin root resolution
// ---------------------------------------------------------------------------

// osExecutable is os.Executable, overridable so a test can drive the
// executable-ancestor fallback without re-execing the test binary.
var osExecutable = os.Executable

// resolvePluginRoot resolves the plugin root via ABCD_PLUGIN_ROOT ->
// CLAUDE_PLUGIN_ROOT -> executable-ancestor fallback, validating the expected
// layout for each candidate. Returns ("", false) when every candidate fails.
func resolvePluginRoot() (string, bool) {
	var candidates []string
	if v := os.Getenv("ABCD_PLUGIN_ROOT"); v != "" {
		candidates = append(candidates, v)
	}
	if v := os.Getenv("CLAUDE_PLUGIN_ROOT"); v != "" {
		candidates = append(candidates, v)
	}
	if exe, err := osExecutable(); err == nil {
		// Walk up looking for a directory with the plugin layout. Canonicalise
		// first: os.Executable reports the path abcd was INVOKED through, and
		// `ahoy install` pins a PATH symlink (/usr/local/bin/abcd ->
		// <plugin-root>/abcd), so an unresolved path walks the symlink's
		// ancestors and never reaches the plugin root (iss-170). resolvePath
		// falls back to an absolutised form, then the original path, on error.
		candidates = append(candidates, ancestorCandidates(exe)...)
	}
	// The owned-copy PATH entry (spc-35) is a regular file, so it has no symlink
	// target inside the plugin root for the ancestor walk to follow home — the
	// route the old pinned symlink doubled as. The home-scoped provenance record
	// carries the plugin root the copy was provisioned from, so it stands in as
	// the last candidate, AFTER the env-var and executable-ancestor routes: a
	// live CLAUDE_PLUGIN_ROOT is always preferred, and the recorded root — a
	// commit-stamped cache dir the harness replaces on update, which the hook-side
	// bootstrap re-stamps each time it provisions — is the terminal's fallback
	// (iss-2608210934566230). pluginRootValid still gates it, so a stale recorded
	// root that has been garbage-collected is skipped, not trusted.
	if rec, ok := readPathEntry(); ok && rec.pluginRoot != "" {
		candidates = append(candidates, rec.pluginRoot)
	}
	for _, c := range candidates {
		// Absolutise before validating OR returning. A relative candidate — the
		// shape a `cd abcd-cli && ABCD_PLUGIN_ROOT=.` user produces, and the env
		// var is first in the ladder — otherwise means one file to os.Stat (the
		// anti-dangling guard, resolving against the process CWD) and a different
		// file to os.Symlink (the kernel, resolving the stored string against the
		// LINK's directory). The guard then validates one path and links another,
		// writing a self-referential or dangling PATH entry it later reclassifies
		// as foreign so neither doctor nor uninstall can repair it (gh-334). The
		// sibling routes (executable-ancestor, --bin-dir, banlist scaffold) are
		// already absolutised; this closes the one gap. The exe-ancestor
		// candidates are already absolute, so filepath.Abs is a no-op for them.
		abs, err := filepath.Abs(c)
		if err != nil {
			continue
		}
		if pluginRootValid(abs) {
			return abs, true
		}
	}
	return "", false
}

// ResolvePluginRoot is the exported face of resolvePluginRoot for the front
// doors: the same ladder (ABCD_PLUGIN_ROOT -> CLAUDE_PLUGIN_ROOT ->
// executable-ancestor -> recorded path-entry root), the same layout check, so
// a surface never grows a second notion of where the plugin lives.
func ResolvePluginRoot() (string, bool) { return resolvePluginRoot() }

// ancestorCandidates is the executable-ancestor rung's walk: the canonical
// directory holding path and its ancestors, at most six of them, stopping at the
// filesystem root. resolvePluginRoot and PluginRootContaining both walk it, so
// the depth bound and the canonicalisation are stated once.
// The build scripts/abcd.sh makes in a source checkout's local tier walks nothing:
// the checkout above it has the plugin layout but is no plugin's root, holding
// no plugin binary, so it is placed in no root, as the go run build it stands
// in for never was (iss-2610241240133009).
func ancestorCandidates(path string) []string {
	resolved := resolvePath(path)
	if strings.HasSuffix(filepath.ToSlash(resolved), "/"+abcdrepo.CheckoutBuildRel) {
		return nil
	}
	var dirs []string
	dir := filepath.Dir(resolved)
	for i := 0; i < 6 && dir != "/" && dir != "."; i++ {
		dirs = append(dirs, dir)
		dir = filepath.Dir(dir)
	}
	return dirs
}

// PluginRootContaining reports the plugin root a given path sits inside, by
// walking the path's ancestors for the plugin layout.
//
// It is the executable-ancestor rung of resolvePluginRoot's ladder on its own: a
// front door that needs to know WHICH root served the running binary — as
// distinct from which root this session resolves — asks through the same walk
// and the same layout check, so it never grows a second notion of what a plugin
// root is (iss-2609020113012227). A path inside no plugin root — a PATH copy, a
// `go run` binary — yields false, which a caller reads as "nothing to say"
// rather than as a negative finding.
func PluginRootContaining(path string) (string, bool) {
	for _, dir := range ancestorCandidates(path) {
		if !pluginRootValid(dir) {
			continue
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return "", false
		}
		return abs, true
	}
	return "", false
}

// pluginRootValid sanity-checks a candidate by verifying the expected plugin
// layout (a hooks/ directory).
func pluginRootValid(candidate string) bool {
	return isDir(filepath.Join(candidate, "hooks"))
}

// pluginBinaryPath is the binary a legacy owned PATH symlink points at (and the
// source the owned copy is provisioned from).
func pluginBinaryPath(pluginRoot string) string {
	return filepath.Join(pluginRoot, "abcd")
}

// binName is the name abcd occupies on PATH.
const binName = "abcd"

// userBinDir is the single-user install directory, ~/.local/bin — the location
// uv/pipx/rustup-class tools use, writable without privilege escalation. Empty
// when the home directory cannot be resolved.
func userBinDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".local", "bin")
}

// binTarget is the DEFAULT PATH entry: ~/.local/bin/abcd (iss-171). abcd never
// escalates privileges, so a system-wide directory is reachable only through an
// explicit --bin-dir. Overridable for tests via ABCD_BIN_TARGET; empty when the
// home directory cannot be resolved, which every caller reads as "no target to
// act on" rather than falling back to a privileged path.
func binTarget() string {
	if v := os.Getenv("ABCD_BIN_TARGET"); v != "" {
		return v
	}
	dir := userBinDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, binName)
}

// pathDirs returns the PATH entries in order, dropping empties.
func pathDirs() []string {
	var dirs []string
	for _, d := range filepath.SplitList(os.Getenv("PATH")) {
		if d != "" {
			dirs = append(dirs, d)
		}
	}
	return dirs
}

// dirOnPath reports whether dir is one of the PATH entries, comparing canonical
// forms so /home/alice/.local/bin and a symlinked route to it are the same entry.
func dirOnPath(dir string) bool {
	if dir == "" {
		return false
	}
	want := resolvePath(dir)
	for _, d := range pathDirs() {
		if resolvePath(d) == want {
			return true
		}
	}
	return false
}

// pathEntry is one `abcd` found on PATH, classified.
type pathEntry struct {
	path       string        // the entry as it sits on PATH (unresolved)
	kind       binTargetKind // dev-shim / owned / foreign
	dangling   bool          // ours, but the binary it points at is gone
	superseded bool          // ours, but pinned into a plugin vintage the harness moved past
}

// owned reports whether the entry is one abcd installed (the owned copy, a
// legacy pinned symlink, or the dev shim) rather than a foreign occupant.
func (e pathEntry) owned() bool {
	return e.kind == binTargetOwnedSymlink || e.kind == binTargetDevShim || e.kind == binTargetOwnedCopy
}

// scanPathEntries walks PATH in order and classifies every `abcd` it finds. It
// is the fix-the-detector half of iss-171: abcd is installed if abcd is on PATH,
// wherever it sits, rather than at one blessed location. Symlinks are resolved
// through the same seam as iss-170 (resolvePath -> filepath.EvalSymlinks), so a
// relative or indirect link classifies the same as a direct one.
func scanPathEntries(pluginRoot string) []pathEntry {
	var entries []pathEntry
	seen := map[string]bool{}
	for _, dir := range pathDirs() {
		candidate := filepath.Join(dir, binName)
		if seen[candidate] {
			continue
		}
		seen[candidate] = true
		if _, err := os.Lstat(candidate); err != nil {
			continue
		}
		e := pathEntry{path: candidate, kind: classifyBinTarget(candidate, pluginRoot), dangling: linkIsDangling(candidate)}
		if e.kind == binTargetOwnedSymlink && !e.dangling {
			if dest, err := os.Readlink(candidate); err == nil {
				e.superseded = supersededSiblingDest(candidate, dest, pluginRoot)
			}
		}
		entries = append(entries, e)
	}
	return entries
}

// linkIsDangling reports whether the entry at path resolves to nothing — the
// one question that separates an occupant abcd must not clobber from one that
// cannot be anyone's install.
//
// Stat FOLLOWS the link, so this is asked of EVERY entry, ours or not: a
// foreign dangling `abcd` still occupies the name — it runs nothing, the shell
// skips it — and a check that only looked at our own would report it as nothing
// at all. A stat error other than not-exist is not proof of a dangling link, so
// it reads as healthy rather than manufacturing a gap.
func linkIsDangling(path string) bool {
	present, err := fsutil.Exists(path)
	return err == nil && !present
}

// ownedPathEntry returns the first healthy abcd-owned entry on PATH. That entry
// IS the install: `ahoy install` adopts it in place rather than planting a second
// one, and detection reports it rather than a false symlink.missing.
func ownedPathEntry(pluginRoot string) (pathEntry, bool) {
	for _, e := range scanPathEntries(pluginRoot) {
		if e.owned() && !e.dangling {
			return e, true
		}
	}
	return pathEntry{}, false
}

// danglingPathEntry returns the first abcd-owned entry on PATH whose target has
// gone — a link that runs nothing now and answers whatever reappears at its
// target.
func danglingPathEntry(pluginRoot string) (pathEntry, bool) {
	for _, e := range scanPathEntries(pluginRoot) {
		if e.owned() && e.dangling {
			return e, true
		}
	}
	return pathEntry{}, false
}

// recordedDanglingPathEntry returns the first `abcd` on PATH that is a dangling
// link ~/.abcd.noindex/path-entry names — the one owned shape that needs no plugin root
// to recognise, so it is found when none resolves.
func recordedDanglingPathEntry() (string, bool) {
	for _, dir := range pathDirs() {
		candidate := filepath.Join(dir, binName)
		// Lstat first: recordedDanglingLink reads an ABSENT path as dangling,
		// and a record naming a path nothing occupies is no entry at all.
		if fi, err := os.Lstat(candidate); err != nil || fi.Mode()&os.ModeSymlink == 0 {
			continue
		}
		if recordedDanglingLink(candidate) {
			return candidate, true
		}
	}
	return "", false
}

// effectiveBinTarget is the PATH entry every verb acts on: an existing owned
// install (adopted where it stands), else the default target.
func effectiveBinTarget(pluginRoot string) string {
	// An explicitly set ABCD_BIN_TARGET is an instruction, not a hint, and it
	// wins over adoption (iss-2608261447262355). Adoption is right when the
	// variable is unset — an install that finds an abcd it already owns should
	// update THAT one rather than leave a second copy elsewhere, which is how
	// `ahoy install` stays idempotent across the shapes a real machine presents.
	// But a caller that names a target has asked for a specific file, and the
	// only callers that name one are tests asking for a sandbox. Preferring an
	// owned entry over their ask is how `go test ./...` came to adopt a real
	// PATH entry and rewrite it into a temp dir: the machines that dogfood the
	// installer are exactly the machines with an owned entry to find.
	//
	// Inert in production, where ABCD_BIN_TARGET is unset and this falls through
	// to the adoption path unchanged.
	if os.Getenv("ABCD_BIN_TARGET") != "" {
		return binTarget()
	}
	if e, ok := ownedPathEntry(pluginRoot); ok {
		return e.path
	}
	return binTarget()
}

// sameEntry reports whether two PATH entries name the same file. The DIRECTORY
// is canonicalised and the leaf name compared verbatim: resolving the leaf would
// follow the symlink and compare an entry against the binary it points at, which
// is a different question (and would make an owned entry equal to every other
// link into the same plugin root).
func sameEntry(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if filepath.Base(a) != filepath.Base(b) {
		return false
	}
	return resolvePath(filepath.Dir(a)) == resolvePath(filepath.Dir(b))
}

// shadowingEntry returns the first `abcd` on PATH that precedes target — the
// binary that actually answers when the user types `abcd`, whatever abcd itself
// installed. Writing a correct entry BEHIND an existing one leaves the machine
// running the old binary while every report says the install is clean, which is
// exactly the state a copied pre-iss-171 install (a regular file at
// /usr/local/bin/abcd, foreign because it is not a symlink of ours) produces.
func shadowingEntry(pluginRoot, target string) (pathEntry, bool) {
	if target == "" {
		return pathEntry{}, false
	}
	for _, e := range scanPathEntries(pluginRoot) {
		if sameEntry(e.path, target) {
			return pathEntry{}, false // target is reached first: nothing shadows it
		}
		return e, true
	}
	return pathEntry{}, false
}

// describeEntry names what occupies a PATH entry, in the words a human needs to
// decide what to do about it. It never guesses: an entry abcd does not own is
// described by its shape, not by an assumption about its provenance.
func describeEntry(e pathEntry) string {
	switch {
	case e.kind == binTargetDevShim:
		return "abcd's own dev-mode shim"
	case e.kind == binTargetOwnedCopy:
		return "abcd's own installed copy"
	case e.kind == binTargetOwnedSymlink && e.dangling:
		return "an abcd symlink whose target is gone"
	case e.kind == binTargetOwnedSymlink && e.superseded:
		return "an abcd symlink into a superseded plugin vintage"
	case e.kind == binTargetOwnedSymlink:
		return "an abcd symlink"
	case e.dangling:
		return "a symlink whose target is gone"
	}
	fi, err := os.Lstat(e.path)
	if err == nil && fi.Mode()&os.ModeSymlink != 0 {
		if dest, rerr := os.Readlink(e.path); rerr == nil {
			return "a symlink to " + displayPath(dest) + ", which abcd does not own"
		}
		return "a symlink abcd does not own"
	}
	if err == nil {
		// Say what the file is, so the reader can decide without inspecting it
		// by hand (iss-2609120447482255).
		return foreignOccupant(fi, "a file") + " abcd does not own (" + describeForeignFile(e.path, fi) + ")"
	}
	return "a file abcd does not own"
}

// shadowMessage is the single wording for a shadowed install, shared by the
// detection gap and the install-time note so the two can never drift.
//
// A link whose target is gone gets its own wording: it runs nothing — the
// shell skips an entry it cannot execute — so it neither "is what runs" nor is
// "a binary" of anyone's. What is still true of it is that it answers again the
// moment something reappears at the path it points to.
func shadowMessage(e pathEntry, target string) string {
	if e.dangling {
		return displayPath(e.path) + " (" + describeEntry(e) + ") comes before " +
			displayPath(target) + " on PATH. It runs nothing — the shell skips a link whose target is gone — " +
			"but whatever reappears at the path it points to would run instead of " + displayPath(target) + ". Remove it."
	}
	return displayPath(e.path) + " (" + describeEntry(e) + ") comes before " +
		displayPath(target) + " on PATH, so it is what runs when you type `abcd`. " +
		"Remove or rename it, or install ahead of it with `abcd ahoy install --bin-dir <dir>`. " +
		"abcd never clobbers a binary it does not own."
}

// pathReachMessage is the single wording for an install directory that is not on
// PATH, shared by the detection gap and the install-time note.
func pathReachMessage(dir string) string {
	return displayPath(dir) + " is not on PATH, so `abcd` cannot be run by name. " +
		"Add this line to your shell settings: " + exportPathLine(dir)
}

// dirWritable reports whether a file can actually be created in dir. It probes
// rather than reading the mode bits, so an ACL or a read-only mount answers
// honestly. A directory abcd cannot write to is refused, never escalated.
func dirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".abcd-write-probe-*")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	return true
}

// exportPathLine renders the one-line PATH fix for dir, in the form a user can
// paste: the line the shell-settings offer adds, without its marker
// (shellpath.ExportLine), so the printed fix and the added line never differ.
func exportPathLine(dir string) string {
	return shellpath.ExportLine(userHome(), dir)
}

// ---------------------------------------------------------------------------
// dev-mode shim (abcd ahoy install --dev)
// ---------------------------------------------------------------------------

// devShimMarker is the identifying first-comment line of the dev shim. Detection
// recognises the shim by this marker (never mistaking it for a foreign occupant),
// and uninstall removes only a file that carries it.
const devShimMarker = "# abcd-dev-shim"

// renderDevShim returns the POSIX-sh track-latest shim body. On every call it
// rebuilds abcd from sourceRepo's tip into freshBin and execs it; a failed build
// fails loudly and NEVER execs a stale binary (loud-staging). The absolute paths
// live only inside this installed file (outside any repo), never in a committed
// artefact.
func renderDevShim(sourceRepo, freshBin string) string {
	return "#!/bin/sh\n" +
		devShimMarker + " (managed by `abcd ahoy install --dev`)\n" +
		"# Rebuilds abcd from the source tip on every call, then execs the fresh\n" +
		"# binary. A broken build fails loudly and never execs a stale binary.\n" +
		"# Do not edit; run `abcd ahoy install` to pin a built binary instead.\n" +
		"ABCD_DEV_REPO=" + shellquote.Single(sourceRepo) + "\n" +
		"ABCD_DEV_BIN=" + shellquote.Single(freshBin) + "\n" +
		"if ! go build -C \"$ABCD_DEV_REPO\" -o \"$ABCD_DEV_BIN\" ./cmd/abcd; then\n" +
		"\tprintf 'abcd dev shim: build failed in %s — refusing to run a stale binary\\n' \"$ABCD_DEV_REPO\" >&2\n" +
		"\texit 1\n" +
		"fi\n" +
		"exec \"$ABCD_DEV_BIN\" \"$@\"\n"
}

// devShimPrefix is the exact opening of a shim renderDevShim produced: the
// shebang followed immediately by the marker line. Recognition requires this
// prefix — not a substring match anywhere in the file — so a foreign file that
// merely mentions the marker in its body is never mistaken for ours.
var devShimPrefix = []byte("#!/bin/sh\n" + devShimMarker)

// isDevShimFile reports whether path is a regular file we wrote as the dev shim.
// Uses the same guarded read as the rest of ahoy, so a symlink leaf or an
// oversized/irregular file reads as "not our shim" rather than being followed.
func isDevShimFile(path string) bool {
	data, err := fsutil.ReadGuarded(path, maxAhoyFileBytes)
	if err != nil {
		return false
	}
	return bytes.HasPrefix(data, devShimPrefix)
}

// IsDevShim reports whether path is the track-latest dev shim.
func IsDevShim(path string) bool { return isDevShimFile(path) }

// binTargetKind classifies what currently occupies the PATH target.
type binTargetKind int

const (
	binTargetAbsent       binTargetKind = iota // nothing there
	binTargetOwnedSymlink                      // our LEGACY symlink -> the pinned binary (pre-spc-35)
	binTargetDevShim                           // our dev-mode rebuild-then-exec shim
	binTargetOwnedCopy                         // our regular-file copy, vouched for by path-entry (spc-35)
	binTargetForeign                           // something else; never clobber it
)

// classifyBinTarget inspects the PATH target and reports whether it is absent,
// our owned pinned symlink, our dev shim, or a foreign occupant.
func classifyBinTarget(target, pluginRoot string) binTargetKind {
	fi, err := os.Lstat(target)
	if err != nil {
		if os.IsNotExist(err) {
			return binTargetAbsent
		}
		return binTargetForeign // present but unstattable: treat as foreign, never clobber
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		dest, err := os.Readlink(target)
		if err != nil {
			return binTargetForeign
		}
		if resolveSymlinkDest(target, dest) == resolvePath(pluginBinaryPath(pluginRoot)) {
			return binTargetOwnedSymlink
		}
		if strandedSiblingDest(target, dest, pluginRoot) {
			return binTargetOwnedSymlink
		}
		if supersededSiblingDest(target, dest, pluginRoot) {
			return binTargetOwnedSymlink
		}
		if recordedDanglingLink(target) {
			return binTargetOwnedSymlink
		}
		return binTargetForeign
	}
	if isDevShimFile(target) {
		return binTargetDevShim
	}
	// A regular file is ours only when the data dir's path-entry names this
	// very entry AND the bytes still hash to the recorded value (spc-35):
	// ownership is recorded provenance, never content-guessing.
	if isOwnedCopyFile(target) {
		return binTargetOwnedCopy
	}
	return binTargetForeign
}

// strandedSiblingDest reports whether a symlink's destination is the binary of
// a sibling plugin root that no longer exists — the entry every plugin update
// strands (iss-345): the harness provisions each update into a fresh cache dir
// and deletes the old one, so the pinned link points at <old-cache-dir>/abcd
// while the current root is <new-cache-dir>. Ownership extends to exactly that
// shape and no further: the leaf must be the binary name, the destination must
// be GONE (a live link into another root is somebody's working install, never
// adopted), and the dead root must share the current root's parent directory.
// The destination itself cannot be resolved (it no longer exists, so
// EvalSymlinks fails), so its grandparent — which survives the update — is
// resolved and compared against the parent of the RESOLVED current root; a
// plugin root that is itself a symlink out of its own parent therefore never
// matches, which fails toward foreign, the refusing side. In a source
// checkout the "parent" is the directory holding the checkout, so the sibling
// scope is every sibling project dir — wider than the plugin cache, still the
// developer's own tree, and still gated on the destination being gone.
func strandedSiblingDest(symlinkPath, dest, pluginRoot string) bool {
	dest, ok := siblingRootBinary(symlinkPath, dest, pluginRoot)
	if !ok {
		return false
	}
	present, err := fsutil.Exists(dest)
	return err == nil && !present
}

// recordedDanglingLink reports whether the symlink at target resolves to
// nothing AND ~/.abcd.noindex/path-entry names this very entry (iss-2609100506263330).
// The sibling rules above recognise the stranded link only while the plugin
// root it pointed into still shares a parent with the current one; once that
// no longer holds, the link abcd wrote and recorded would otherwise read as
// foreign, and the repair its own record entitles it to would never be offered.
//
// The record is read exactly as the hook shims read it — through
// readPathEntry's fsutil.ReadDeclaration, so a record another uid owns or that
// group or other can write vouches for nothing — and it claims the link only
// while the link is DANGLING: a recorded link that resolves to a live binary
// somewhere else was retargeted by something other than abcd, and stays
// foreign. A dangling link runs nothing and the shims' `command -v` never
// yields it, so claiming it widens no execution path; it lets `ahoy install`
// repair it and `ahoy uninstall` remove it with its record.
func recordedDanglingLink(target string) bool {
	return linkIsDangling(target) && pathEntryNames(target)
}

// supersededSiblingDest is the live twin of strandedSiblingDest
// (iss-2609161805447092): the destination is the binary of a sibling plugin
// root that STILL EXISTS — the harness kept the old cache directory — while the
// current root is a newer vintage. The pin answers an older release than the
// plugin holds, and it is abcd's own pin: `ahoy install` wrote it, into abcd's
// own cache. Ownership extends to exactly that shape: the leaf is the binary
// name, the sibling shares the current root's parent, the destination is
// present, it is not the current root's own binary, and the current root is a
// harness-unpacked cache directory rather than a git checkout. That last gate
// is the discriminator the stranded case gets from danglingness: beside a
// SOURCE checkout the parent is the developer's projects directory, and a live
// link into a sibling checkout's build is somebody's chosen working install,
// which stays foreign.
func supersededSiblingDest(symlinkPath, dest, pluginRoot string) bool {
	dest, ok := siblingRootBinary(symlinkPath, dest, pluginRoot)
	if !ok {
		return false
	}
	if present, err := fsutil.Exists(dest); err != nil || !present {
		return false
	}
	if resolvePath(dest) == resolvePath(pluginBinaryPath(pluginRoot)) {
		return false
	}
	return !isDir(filepath.Join(pluginRoot, ".git"))
}

// siblingRootBinary resolves a symlink destination and reports whether it names
// the abcd binary at the root of a SIBLING of the current plugin root — one
// sharing the current root's parent directory. It is the scope both the
// stranded and the superseded predicates share; each adds its own gate on the
// destination's presence. The destination itself may not exist (the stranded
// case), so its grandparent — which survives a plugin update — is resolved and
// compared against the parent of the RESOLVED current root; a plugin root that
// is itself a symlink out of its own parent therefore never matches, which
// fails toward foreign, the refusing side.
func siblingRootBinary(symlinkPath, dest, pluginRoot string) (string, bool) {
	if pluginRoot == "" {
		return "", false
	}
	if !filepath.IsAbs(dest) {
		dest = filepath.Join(filepath.Dir(symlinkPath), dest)
	}
	if filepath.Base(dest) != binName {
		return "", false
	}
	oldRoot := filepath.Dir(dest)
	if resolvePath(filepath.Dir(oldRoot)) != filepath.Dir(resolvePath(pluginRoot)) {
		return "", false
	}
	return dest, true
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// ---------------------------------------------------------------------------
// ~/.abcd.noindex/history store
// ---------------------------------------------------------------------------

// historyRelPath is the registry's directory relative to the caller's home.
var historyRelPath = abcdhome.Rel("history")

// historyRoot returns ~/.abcd.noindex/history. HOME is respected so tests can redirect.
//
// It is the registry's single chokepoint for the rule every reader and writer
// of ~/.abcd.noindex applies (fsutil.HomeScopeLink): a symlinked ~/.abcd.noindex, or a
// symlinked ~/.abcd.noindex/history, is refused with a *fsutil.HomeScopeLinkError
// naming the link, so no caller reads a registry through the link or creates
// one wherever it points (iss-2609281129171021). Every caller refuses on the
// error; stepHistory reports it and writes nothing.
func historyRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if err := fsutil.HomeScopeLink(home, historyRelPath+"/index.json"); err != nil {
		return "", err
	}
	return filepath.Join(home, filepath.FromSlash(historyRelPath)), nil
}

// historyDir opens ~/.abcd.noindex/history as an *os.Root through
// fsutil.OpenHomeScope, after historyDirIn's link check, so the registry's files are
// read and written relative to the descriptor of the directory that was judged
// and never through a link swapped in after the judgement
// (iss-2609281310017733). create makes each missing level first
// (fsutil.EnsureHomeScope), one real directory at a time, where os.MkdirAll
// would follow a link. home itself reached through a link (/home -> /usr/home)
// is the machine's layout and is opened, never judged; ~/.abcd.noindex and
// ~/.abcd.noindex/history are. An absent registry without create is os.ErrNotExist.
func historyDir(create bool) (*os.Root, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return historyDirIn(home, create)
}

// historyDirIn is historyDir under home, for a reader that names the home
// itself: RegistryLabels reads the registry under the machine home the
// worktree store's lanes come from. It applies historyRoot's link refusal to
// home before opening anything.
func historyDirIn(home string, create bool) (*os.Root, error) {
	if err := fsutil.HomeScopeLink(home, historyRelPath+"/index.json"); err != nil {
		return nil, err
	}
	if create {
		return fsutil.EnsureHomeScope(home, historyRelPath, abcdhome.DirMode)
	}
	return fsutil.OpenHomeScope(home, historyRelPath)
}

// historyIndex is the ~/.abcd.noindex/history/index.json registry.
type historyIndex struct {
	Schema      int           `json:"schema"`
	Description string        `json:"description"`
	Repos       []historyRepo `json:"repos"`
}

// historyRepo is one registry entry keyed on the immutable root_commit.
type historyRepo struct {
	RootCommit   string `json:"root_commit"`
	Name         string `json:"name"`
	Github       string `json:"github"`
	Path         string `json:"path"`
	Status       string `json:"status"`
	Supersedes   string `json:"supersedes,omitempty"`
	SupersededBy string `json:"superseded_by,omitempty"`
}

const historyIndexDescription = "abcd history/lifeboat registry. Keyed on each repo's root-commit SHA (immutable under rename, GitHub-handle change, or remote move). Names, GitHub URLs, and paths are mutable labels held in each repo's entry and refreshed by ahoy."

// loadHistoryIndex reads ~/.abcd.noindex/history/index.json and scrubs any credential
// out of every entry on the way in. Returns (nil,nil) when the store is not
// bootstrapped yet.
//
// The scrub is HERE, at the single load, and not only at the derivation site:
// scrubRemoteUserinfo cleans what a new registration writes, but a credential
// that reached the store before it existed is already at rest, and the only
// thing that ever rewrites the index is a load-modify-write through this
// function. Scrubbing as it reads therefore means any rewrite drops the
// credential — including from an entry the writer had no other reason to touch
// — and no renderer can print one it merely read. The at-rest file is inspected
// by readHistoryIndexFile, which is the detector's job, not a writer's.
func loadHistoryIndex() (*historyIndex, error) {
	return scrubHistoryIndex(readHistoryIndexFile())
}

// loadHistoryIndexUnder is loadHistoryIndex under home rather than the
// process's own: the same link refusal, guarded read and scrub.
func loadHistoryIndexUnder(home string) (*historyIndex, error) {
	return scrubHistoryIndex(readHistoryIndexFileOpened(historyDirIn(home, false)))
}

// loadHistoryIndexIn is loadHistoryIndex through dir, ~/.abcd.noindex/history as the
// caller's walk opened it: the read under the history lock goes through the
// directory whose lock is held, never through a second walk that a same-uid
// swap of the directory could send elsewhere (iss-2609290300313698's pattern).
func loadHistoryIndexIn(dir *os.Root) (*historyIndex, error) {
	return scrubHistoryIndex(readHistoryIndexIn(dir))
}

// scrubHistoryIndex is the load's scrub, applied to one read of the index.
func scrubHistoryIndex(idx *historyIndex, err error) (*historyIndex, error) {
	if err != nil || idx == nil {
		return nil, err
	}
	for i := range idx.Repos {
		idx.Repos[i].Github = scrubRemoteUserinfo(idx.Repos[i].Github)
	}
	return idx, nil
}

// readHistoryIndexFile reads the index exactly as it is on disk, credentials
// included. Only the detector wants this: everything else goes through
// loadHistoryIndex, which scrubs.
func readHistoryIndexFile() (*historyIndex, error) {
	return readHistoryIndexFileOpened(historyDir(false))
}

// readHistoryIndexFileOpened reads the index through dir, the history
// directory a caller opened; a directory that is absent is no index and no
// error.
func readHistoryIndexFileOpened(dir *os.Root, err error) (*historyIndex, error) {
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer dir.Close()
	return readHistoryIndexIn(dir)
}

// readHistoryIndexIn reads index.json inside dir exactly as it is on disk; an
// absent index is nil and no error.
func readHistoryIndexIn(dir *os.Root) (*historyIndex, error) {
	data, err := fsutil.ReadGuardedInRoot(dir, "index.json", maxAhoyFileBytes)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var idx historyIndex
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, err
	}
	return &idx, nil
}

// metaGithub returns the github field of a per-repo meta.json, or "" when the
// file is absent, unreadable, or holds no such string.
func metaGithub(path string) string {
	data, err := fsutil.ReadGuarded(path, maxAhoyFileBytes)
	if err != nil {
		return ""
	}
	var meta map[string]any
	if err := json.Unmarshal(data, &meta); err != nil {
		return ""
	}
	g, _ := meta["github"].(string)
	return g
}

// scrubMetaCredential rewrites a per-repo meta.json whose github field carries
// userinfo, in place, preserving every other field. It reports whether it wrote.
//
// meta.json needs its own heal because — unlike index.json, which every
// registration rewrites through loadHistoryIndex — it is written once when the
// repo first registers and never revisited, so a credential in it outlives every
// later install on its own.
func scrubMetaCredential(path string) bool {
	g := metaGithub(path)
	clean := scrubRemoteUserinfo(g)
	if g == "" || clean == g {
		return false
	}
	data, err := fsutil.ReadGuarded(path, maxAhoyFileBytes)
	if err != nil {
		return false
	}
	var meta map[string]any
	if err := json.Unmarshal(data, &meta); err != nil {
		return false
	}
	meta["github"] = clean
	return writeJSON(path, meta) == nil
}

// indexHasRoot reports whether idx registers rootSHA.
func indexHasRoot(idx *historyIndex, rootSHA string) bool {
	if idx == nil || rootSHA == "" {
		return false
	}
	for _, r := range idx.Repos {
		if r.RootCommit == rootSHA {
			return true
		}
	}
	return false
}

// indexEntry returns the entry for rootSHA, or nil.
func indexEntry(idx *historyIndex, rootSHA string) *historyRepo {
	if idx == nil {
		return nil
	}
	for i := range idx.Repos {
		if idx.Repos[i].RootCommit == rootSHA {
			return &idx.Repos[i]
		}
	}
	return nil
}

// findRefoundingCandidate returns an entry with a matching name (or non-empty
// matching github) but a different root_commit, or nil.
func findRefoundingCandidate(idx *historyIndex, id RepoIdentity) *historyRepo {
	if idx == nil {
		return nil
	}
	for i := range idx.Repos {
		e := &idx.Repos[i]
		if e.RootCommit == id.RootSHA {
			continue
		}
		nameMatch := e.Name == id.Name
		githubMatch := id.Github != "" && e.Github != "" && e.Github == id.Github
		if nameMatch || githubMatch {
			return e
		}
	}
	return nil
}

// historyLockFilename is the ~/.abcd.noindex/history lock file guarding the index.json
// load-modify-write. It sits beside index.json.
const historyLockFilename = ".index.lock"

// historyLockTimeout bounds acquisition of the history-index lock. A var (not
// const) so a test can shorten it to exercise contention without a multi-second
// wait, mirroring capture's lockTimeout.
var historyLockTimeout = 5 * time.Second

// afterHistoryReloadHook, when non-nil, fires inside withHistoryLock immediately
// after the lock is acquired and before fn runs (fn re-loads the index under the
// lock and writes it). It is a test-only seam (nil in production) used to force
// the iss-101 lost-update interleaving deterministically: the goroutine that grabs
// the lock pauses here, holding it, while another registration is admitted.
var afterHistoryReloadHook func()

// beforeHistoryIndexCreateHook, when non-nil, fires in bootstrapHistory just
// before the atomic link that publishes index.json. Test-only seam (nil in
// production) to force the iss-101 bootstrap check-then-act interleaving
// deterministically.
var beforeHistoryIndexCreateHook func()

// withHistoryLock runs fn while holding the exclusive ~/.abcd.noindex/history lock, so a
// registerRepo load-modify-write of index.json serializes across concurrent
// `abcd ahoy install` runs from different worktrees (iss-101). It routes through
// the shared fsutil.WithFileLock primitive; the lock file lives beside
// index.json. The lock is NEVER held across an interactive prompt — callers do
// any prompting before acquiring it and re-check the answer-relevant state inside
// fn after re-loading.
func withHistoryLock(fn func(dir *os.Root) error) error {
	dir, err := historyDir(true)
	if err != nil {
		return err
	}
	defer dir.Close()
	return fsutil.WithFileLockIn(dir, historyLockFilename, historyLockTimeout, func() error {
		if afterHistoryReloadHook != nil {
			afterHistoryReloadHook()
		}
		return fn(dir)
	})
}

// bootstrapHistory creates ~/.abcd.noindex/history/ + index.json when absent. Idempotent.
// The seed is published atomically (iss-101): a fully-formed temp file is written,
// synced, and os.Link'd into place. The link is the single-winner publish — it
// fails EEXIST if index.json already exists, so under two concurrent bootstraps
// exactly one wins and every other observes the existing file and reports no
// write. Because the file only ever appears complete (the link, never a bare
// create followed by a separate content write), a reader that races the bootstrap
// sees either no file yet or the finished index — never a 0-byte one that would
// make a concurrent loadHistoryIndex parse-fail and drop its own registration.
func bootstrapHistory() (bool, error) {
	dir, err := historyDir(true)
	if err != nil {
		return false, err
	}
	defer dir.Close()
	// Fast path: already seeded (the common idempotent re-run).
	if _, err := dir.Stat("index.json"); err == nil {
		return false, nil
	}
	idx := historyIndex{Schema: 1, Description: historyIndexDescription, Repos: []historyRepo{}}
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return false, err
	}
	data = append(data, '\n')

	// Write a complete temp file first, then link it into place as the atomic,
	// single-winner publish. The temp is always cleaned up.
	tmp, tmpName, err := createHistoryTemp(dir)
	if err != nil {
		return false, err
	}
	defer dir.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return false, err
	}
	if err := tmp.Chmod(abcdhome.FileMode); err != nil {
		tmp.Close()
		return false, err
	}
	if err := fsutil.Flush(tmp); err != nil {
		tmp.Close()
		return false, err
	}
	if err := tmp.Close(); err != nil {
		return false, err
	}

	if beforeHistoryIndexCreateHook != nil {
		beforeHistoryIndexCreateHook()
	}
	if err := dir.Link(tmpName, "index.json"); err != nil {
		if os.IsExist(err) {
			return false, nil // already seeded (or won by a concurrent run)
		}
		return false, err
	}
	return true, nil
}

// createHistoryTemp creates bootstrapHistory's temp file exclusively inside
// dir under an unpredictable name (the ".index-*.tmp" shape os.CreateTemp
// gave it), returning the file and its name.
func createHistoryTemp(dir *os.Root) (*os.File, string, error) {
	var buf [8]byte
	for range 100 {
		if _, err := rand.Read(buf[:]); err != nil {
			return nil, "", err
		}
		name := ".index-" + hex.EncodeToString(buf[:]) + ".tmp"
		f, err := dir.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			return f, name, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, "", err
		}
	}
	return nil, "", errors.New("could not create a temp file in the history registry")
}

// writeHistoryIndexIn persists idx through dir, the ~/.abcd.noindex/history whose lock
// the caller holds. It must be called from inside withHistoryLock
// (registerRepo), with the directory withHistoryLock hands it, so a re-loaded
// index is not clobbered by a concurrent writer and is written where its lock
// is (iss-2609290300313698's pattern).
func writeHistoryIndexIn(dir *os.Root, idx *historyIndex) error {
	data, err := marshalJSON(*idx)
	if err != nil {
		return err
	}
	// Written abcdhome.FileMode, not the mode it had: an index an earlier
	// version wrote 0o644 is narrowed to the account at its next write
	// (iss-2610032205304585).
	return fsutil.WriteFileAtomicInRoot(dir, "index.json", data, abcdhome.FileMode)
}

// ---------------------------------------------------------------------------
// repo config.json
// ---------------------------------------------------------------------------

// maxAhoyFileBytes caps ahoy's marker/config/index reads. Markers (CLAUDE.md /
// AGENTS.md), config.json, and the history index are small text/JSON; 1 MiB is
// far above any real one, so the cap never rejects a legitimate file while it
// bounds a FIFO or multi-GB file planted at a cwd-influenced path (iss-97).
const maxAhoyFileBytes = 1 << 20

// configPath is the repo-scope .abcd/config.json path.
func configPath(cwd string) string {
	return filepath.Join(cwd, ".abcd", "config.json")
}

// configRelPath and rulesRelPath are the repo-.abcd writers' os.Root-relative,
// slash-separated targets. They are the containment counterparts of the
// filepath.Join(cwd, …) forms: a write resolved through an os.Root opened at the
// repo cannot follow a committed `.abcd` ancestor symlink outside the tree
// (GHSA-xrf8-4432-gw2f), the same idiom the banlist scaffold already uses.
const (
	configRelPath = ".abcd/config.json"
	rulesRelPath  = ".abcd/rules.json"
)

// readConfig reads .abcd/config.json into a generic map. Returns (nil,nil) when
// absent, and an error on malformed JSON or a guarded-read refusal (a non-regular
// leaf such as a FIFO, or a file past the size cap). Callers treat any error as
// unusable config and fail safe.
func readConfig(cwd string) (map[string]any, error) {
	data, err := fsutil.ReadGuarded(configPath(cwd), maxAhoyFileBytes)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// subMap returns cfg[name] as a map, or an empty map.
func subMap(cfg map[string]any, name string) map[string]any {
	if cfg == nil {
		return map[string]any{}
	}
	if v, ok := cfg[name].(map[string]any); ok {
		return v
	}
	return map[string]any{}
}

// writeJSON marshals v deterministically (map keys sorted) with a trailing
// newline via the atomic writer. It guards the LEAF only, so it is reserved for
// the ~/.abcd.noindex/history writers, whose paths are the user's own home and never
// influenced by committed repo content.
func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return fsutil.WriteFileAtomicPreserveMode(path, data)
}

// marshalJSON renders v the way writeJSON persists it: deterministic, trailing
// newline. Split out so the contained writer can share the exact bytes.
func marshalJSON(v any) ([]byte, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// writeRepoJSON persists v to a repo-.abcd path (slash-separated, relative to
// cwd) THROUGH an os.Root opened at cwd, so a committed `.abcd` ancestor symlink
// cannot land the write outside the working tree (GHSA-xrf8-4432-gw2f). It is the
// contained counterpart of writeJSON and the only writer the config/rules paths
// use.
func writeRepoJSON(cwd, rel string, v any) error {
	data, err := marshalJSON(v)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(cwd)
	if err != nil {
		return err
	}
	defer root.Close()
	return fsutil.WriteFileAtomicPreserveModeInRoot(root, rel, data)
}

// createRepoJSON creates v at a repo-.abcd path only when nothing is there,
// through an os.Root opened at cwd like writeRepoJSON. It reports wrote=false
// with no error when the path already exists: a file that appeared after
// detection is kept, not replaced. The exclusive create resolves every
// component through the Root, so a symlinked `.abcd` ancestor escaping the
// tree is refused rather than followed (GHSA-xrf8-4432-gw2f). The new file's
// mode is pinned to 0644, the mode the atomic writer gives it, whatever the
// umask.
func createRepoJSON(cwd, rel string, v any) (wrote bool, err error) {
	data, err := marshalJSON(v)
	if err != nil {
		return false, err
	}
	return createRepoFile(cwd, rel, data)
}

// createRepoFile is createRepoJSON for bytes already rendered: the same
// contained, exclusive create, the same 0644 pin, and the same wrote=false with
// no error when the path already exists.
func createRepoFile(cwd, rel string, data []byte) (wrote bool, err error) {
	root, err := os.OpenRoot(cwd)
	if err != nil {
		return false, err
	}
	defer root.Close()
	if dir := path.Dir(rel); dir != "." {
		if err := root.MkdirAll(dir, 0o755); err != nil {
			return false, err
		}
	}
	if err := fsutil.CreateExclusiveIn(root, rel, data, 0o644); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return false, nil
		}
		return false, err
	}
	if err := root.Chmod(rel, 0o644); err != nil {
		return true, err
	}
	return true, nil
}

// writeConfig persists a config map deterministically, contained under cwd.
func writeConfig(cwd string, cfg map[string]any) error {
	return writeRepoJSON(cwd, configRelPath, cfg)
}

// ---------------------------------------------------------------------------
// hook manifest verification (verify-only)
// ---------------------------------------------------------------------------

// requiredHookCommand is the substring each event's command must contain. These
// are the Go hook subcommands (`abcd hook prompt-router` / `prompt-router-reset`)
// as wired through hooks/hooks.json — the loader is a Go subcommand, not a
// script. The manifest's command runs a script under hooks/, which holds the
// invocation, so the search reads through to that script (hookCommandText).
var requiredHookCommand = map[string]string{
	"UserPromptSubmit": "hook prompt-router",
	"SessionStart":     "hook prompt-router-reset",
	"PreCompact":       "hook prompt-router-reset",
}

// verifyHookManifest returns "" when hooks/hooks.json under pluginRoot is
// structurally sound, else a one-line reason. Read-only; never mutates.
func verifyHookManifest(pluginRoot string) string {
	path := filepath.Join(pluginRoot, "hooks", "hooks.json")
	// Keep the symlink pre-check: it yields a DISTINCT reason that ReadGuarded's
	// O_NOFOLLOW would otherwise collapse into a raw ELOOP -> "read failed".
	if fi, err := os.Lstat(path); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return "leaf is a symlink (refusing to follow)"
	}
	// ReadGuarded validates regular-file + size cap on the SAME descriptor it
	// reads, closing the Lstat->ReadFile swap window (iss-109). Map its sentinels
	// back to the existing reason strings, unchanged.
	data, err := fsutil.ReadGuarded(path, 256*1024)
	if err != nil {
		switch {
		case errors.Is(err, fsutil.ErrNotRegular):
			return "not a regular file"
		case errors.Is(err, fsutil.ErrTooBig):
			return "file size exceeds 256KB cap"
		case os.IsNotExist(err):
			return "file absent"
		default:
			return "read failed"
		}
	}
	hooks, reason := decodeHookEvents(data)
	if reason != "" {
		return reason
	}
	for _, event := range []string{"UserPromptSubmit", "SessionStart", "PreCompact"} {
		entries, ok := hooks[event].([]any)
		if !ok || len(entries) == 0 {
			return "missing or empty `hooks." + event + "` array"
		}
		if !eventHasCommand(pluginRoot, entries, requiredHookCommand[event]) {
			return "`hooks." + event + "` does not reference " + requiredHookCommand[event]
		}
	}
	return ""
}

// decodeHookEvents decodes a hook manifest's `hooks` object, returning the
// per-event entries or a one-line reason. It is the single decoder for the
// manifest: verifyHookManifest checks the prompt-router events with it, and the
// guard-health check reads the PreToolUse event with it, so the two can never
// disagree about what a well-formed manifest is.
func decodeHookEvents(data []byte) (map[string]any, string) {
	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, "JSON parse failed"
	}
	hooks, ok := parsed["hooks"].(map[string]any)
	if !ok {
		return nil, "missing or non-object `hooks` key"
	}
	return hooks, ""
}

// readHookEvents reads and decodes the plugin's hook manifest, returning the
// per-event entries. A manifest that cannot be read or decoded yields ok=false —
// the caller reports "not installed", which is the honest answer when nothing can
// be proven about the wiring.
func readHookEvents(pluginRoot string) (map[string]any, bool) {
	data, err := fsutil.ReadGuarded(filepath.Join(pluginRoot, "hooks", "hooks.json"), 256*1024)
	if err != nil {
		return nil, false
	}
	hooks, reason := decodeHookEvents(data)
	return hooks, reason == ""
}

// eventHasCommand reports whether any nested command contains substring, read
// through hookCommandText so a command that runs a script under the plugin's
// hooks/ directory is judged by what that script runs.
func eventHasCommand(pluginRoot string, entries []any, substring string) bool {
	for _, entry := range entries {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		inner, ok := m["hooks"].([]any)
		if !ok {
			continue
		}
		for _, h := range inner {
			hm, ok := h.(map[string]any)
			if !ok {
				continue
			}
			if cmd, ok := hm["command"].(string); ok && strings.Contains(hookCommandText(pluginRoot, cmd), substring) {
				return true
			}
		}
	}
	return false
}

// hookScriptRe matches a reference to a script in the plugin's own hooks/
// directory, in either `$CLAUDE_PLUGIN_ROOT/…` or `${CLAUDE_PLUGIN_ROOT}/…`
// form. The manifest keeps each hook's command to one short line that runs such
// a script, because the host prints the whole command in front of a hook's
// message whenever the hook blocks or warns (iss-2610041345196368).
var hookScriptRe = regexp.MustCompile(`\$\{?CLAUDE_PLUGIN_ROOT\}?/hooks/([A-Za-z0-9._-]+\.sh)`)

// hookCommandText returns cmd followed by the text of every hooks/ script it
// runs, each read through the same guarded read as the manifest, so a check for
// what a hook invokes reads the script that does the invoking. A script that
// cannot be read adds nothing: the check then fails on the command alone, which
// is the honest answer when the wiring cannot be proven.
func hookCommandText(pluginRoot, cmd string) string {
	text := cmd
	for _, m := range hookScriptRe.FindAllStringSubmatch(cmd, -1) {
		data, err := fsutil.ReadGuarded(filepath.Join(pluginRoot, "hooks", m[1]), 256*1024)
		if err != nil {
			continue
		}
		text += "\n" + string(data)
	}
	return text
}
