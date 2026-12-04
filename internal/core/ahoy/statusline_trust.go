package ahoy

// The trust a status-line binary must earn before the harness is pointed at it
// (iss-2610050556383525, risks 1 and 6). The status line is the one thing in
// the harness's user settings that calls abcd, and it runs on every refresh in
// every session, so the binary it names is held to the bar the plugin's hook
// shims hold a PATH abcd to before they run one (hooks/*.sh, the PATH rung): a
// regular file owned by the caller and writable by neither its group nor
// others, reached only through directories owned by the caller or root and
// writable by neither their group nor others, whether or not they carry the
// sticky bit — every directory from the one holding the entry, and from the
// one holding each link on the way and the binary, up to the filesystem root,
// through at most four links — outside the working tree a project controls,
// and recorded in ~/.abcd.noindex/path-entry by the documented install. Both
// read the path one part at a time from the root, so a folder link on the way
// brings in the directories above the link as well as those above its target.
// One difference is deliberate: this check admits a group write bit when the
// group's sole member is the owner (fsutil.CallersAloneOrPrivateGroup), the
// private-group ruling home-scoped declarations follow, while the shims, which
// cannot read a group's members portably from sh, refuse every group write
// bit, so a binary they run is one this check admits too. On macOS both also
// read each directory's and the binary's access-control list and refuse an
// allow entry that lets anyone but the owner write (aclWriteGrant); on Linux a
// POSIX ACL's mask shows as the group bits, and fsutil does not take a group
// as the owner's alone where one is set. One check is added that a hook never
// needs: a binary inside the plugin cache's VERSIONED
// directory (<harness-home>/plugins/cache/
// <marketplace>/abcd/<version>/abcd) is refused, because the next plugin
// update deletes that directory and leaves the line dangling in every
// repository.
//
// It is read-only and cheap — a few dozen stats, on macOS one /bin/ls per
// directory and the binary, and the one bounded path-entry read — so
// detection, the session-start notice and the wiring step can all ask it.

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/tools"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// statusLineEntryTrust reports whether path may be the binary the harness's
// status line runs and, when it may not, why, in words a person can act on.
// The reason never carries the home path. Checks run cheapest and most
// specific first, so the reason given is the one that names the real problem:
// a binary in the versioned cache is "in the versioned directory", not merely
// "not recorded".
func statusLineEntryTrust(path string) (ok bool, reason string) {
	if path == "" || !filepath.IsAbs(path) {
		return false, "it is not an absolute path, and the harness runs the status line without your shell's PATH"
	}
	if inVersionedPluginCache(path) {
		return false, versionedCacheReason
	}
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return false, "it does not exist"
		}
		return false, "it could not be examined (" + errText(err) + ")"
	}
	// The recorded entry may be a link to the binary (an owned symlink is one
	// of the install shapes statusLineEntry admits), and what the line runs is
	// the end of its chain: every binary check below judges the target, and the
	// directory checks judge every directory the entry is reached through —
	// the one holding each link on the way and the binary, and every directory
	// above those up to the root (iss-2610050844241683).
	reach, reason := statusLineChain(path)
	if reason != "" {
		return false, reason
	}
	fi := reach.fi
	if !fi.Mode().IsRegular() {
		return false, "it is not a regular file"
	}
	if reason := reach.dirRefusal(); reason != "" {
		return false, reason
	}
	if fi.Mode().Perm()&0o002 != 0 {
		return false, "the binary itself is world-writable"
	}
	if err := fsutil.CallersAloneOrPrivateGroup(reach.target, fi); err != nil {
		if errors.Is(err, fsutil.ErrDeclarationWritable) {
			return false, "it is writable by your group, so another account could replace it"
		}
		return false, "it is not owned by you"
	}
	switch entry, granted, err := aclWriteGrant(reach.target); {
	case err != nil:
		return false, "the binary's access-control list could not be read (" + errText(err) + ")"
	case granted:
		return false, "the binary itself lets another account write to it through its access-control list, so that account could replace it" + aclRemedy(entry)
	}
	recordShown := abcdhome.Display("path-entry")
	if userPathEntryPath() == "" {
		_, refused := homeScope()
		return false, recordShown + " is not read (" + refused + ")"
	}
	rec, recorded := readPathEntry()
	if !recorded {
		return false, recordShown + " records no abcd install (it is absent, incomplete, or not yours alone)"
	}
	if !sameEntry(rec.path, path) {
		return false, recordShown + " does not record it as the abcd installed here"
	}
	return true, ""
}

// statusLineReach is what statusLineChain found on the way from the entry to
// the file the status line runs.
type statusLineReach struct {
	// target is the file the line runs, by its real path, and fi its Lstat.
	target string
	fi     os.FileInfo
	// held is the real directory of each hop — the one holding the entry, each
	// link on the way and the target — in that order, each once.
	held []string
	// dirs is every real directory the walk to each hop's directory passed
	// through, "/" first, each once: the directories above every hop, and, for
	// a directory link on the way, those above the link and above its target.
	dirs []string
}

// statusLineChain walks the links from path to the file the status line would
// run, one hop at a time with os.Lstat and os.Readlink, and returns what it
// found. Each hop's directory is resolved by tools.Walk, which reads the path
// one component at a time from the root with os.Lstat, follows a directory
// link by reading it and walking its target the same way, and records every
// real directory it stands in; so a hop is judged where it really sits, and
// no component is followed without being read first. A relative link target
// is joined to its link's directory as text and never cleaned, so a ".." in it
// is read from where the walk really stands, as the system reads it. A hop into
// the plugin cache's versioned directory refuses, since the chain dies with it,
// and so does a chain of more than maxStatusLineLinks links. The reason is ""
// when the walk completes.
func statusLineChain(path string) (reach statusLineReach, reason string) {
	cur := path
	for links := 0; ; links++ {
		if inVersionedPluginCache(cur) {
			return reach, versionedCacheReason
		}
		cut := strings.LastIndexByte(cur, filepath.Separator)
		parent, base := cur[:cut], cur[cut+1:]
		if base == "" || base == "." || base == ".." {
			return reach, "it is not a regular file"
		}
		if parent == "" {
			parent = string(filepath.Separator)
		}
		route, err := tools.Walk(parent)
		if err != nil {
			return reach, "its directory could not be resolved (" + errText(err) + ")"
		}
		if route.Missing {
			return reach, "its directory could not be resolved"
		}
		dir := route.Real
		for _, d := range route.Dirs {
			if !slices.Contains(reach.dirs, d) {
				reach.dirs = append(reach.dirs, d)
			}
		}
		if !slices.Contains(reach.held, dir) {
			reach.held = append(reach.held, dir)
		}
		cur = filepath.Join(dir, base)
		if inVersionedPluginCache(cur) {
			return reach, versionedCacheReason
		}
		lfi, err := os.Lstat(cur)
		if err != nil {
			return reach, "it could not be resolved (" + errText(err) + ")"
		}
		if lfi.Mode()&os.ModeSymlink == 0 {
			reach.target, reach.fi = cur, lfi
			return reach, ""
		}
		if links == maxStatusLineLinks {
			return reach, "it is reached through more than " + strconv.Itoa(maxStatusLineLinks) + " links; point the status line at the binary or at one link to it"
		}
		dest, err := os.Readlink(cur)
		if err != nil {
			return reach, "it could not be resolved (" + errText(err) + ")"
		}
		if dest == "" {
			return reach, "it could not be resolved (a link on its way is empty)"
		}
		if !filepath.IsAbs(dest) {
			dest = dir + string(filepath.Separator) + dest
		}
		cur = dest
	}
}

// dirRefusal judges every directory the walk found and returns why the first
// that fails does, or "". The hops' own directories are judged first, in the
// order the chain met them, so a refusal the hop's directory earns is the one
// named; then every directory above them, from the root down.
func (r statusLineReach) dirRefusal() string {
	tree := workingTree()
	for _, dir := range r.held {
		if reason := statusLineDirRefusal(dir, true, tree); reason != "" {
			return reason
		}
	}
	for _, dir := range r.dirs {
		if slices.Contains(r.held, dir) {
			continue
		}
		if reason := statusLineDirRefusal(dir, false, tree); reason != "" {
			return reason
		}
	}
	return ""
}

// statusLineDirRefusal judges one directory the entry is reached through, by
// the standard the binary itself meets — no other write bit, and no group
// write bit unless the group's sole member is its owner — owned by the caller
// or by root (fsutil.CallersOrRootsAloneOrPrivateGroup), and outside the
// working tree, and returns why it fails, remedy included, or "". held says the
// directory holds a hop, which the reason calls "its directory"; any other is
// named by its path.
//
// The directory is read with os.Lstat: the walk found it a real directory, and
// one that is anything else now changed after the walk and is refused.
//
// A directory every account can write is refused whether or not it carries
// the sticky bit. The sticky bit stops another account renaming or removing an
// entry it does not own, but the standard here is the one the ahoy page states
// for every directory on the way, writable by neither its group nor every
// account, and it names no exception; so a binary under /tmp, /private/tmp or
// any other sticky shared directory is not run by the status line.
func statusLineDirRefusal(dir string, held bool, tree string) string {
	if aboveWalkCeiling(dir) {
		return ""
	}
	shown := termsafe.Sanitize(displayPath(dir))
	subject := "its directory"
	if !held {
		subject = shown + ", a directory on its way,"
	}
	if tree != "" && under(tree, dir) {
		if held {
			return "it lives inside the working tree, so the project could replace it"
		}
		return "it is reached through " + shown + ", inside the working tree, so the project could replace what it runs"
	}
	dfi, err := os.Lstat(dir)
	if err != nil {
		return subject + " could not be examined (" + errText(err) + ")" + dirRemedy
	}
	if !dfi.IsDir() {
		return subject + " changed while it was examined; run the check again"
	}
	switch err := fsutil.CallersOrRootsAloneOrPrivateGroup(dir, dfi); {
	case err == nil:
		return statusLineDirACLRefusal(dir, subject)
	case !errors.Is(err, fsutil.ErrDeclarationWritable):
		return subject + " is owned by another account, so that account could replace the binary" + dirRemedy
	case dfi.Mode().Perm()&0o002 != 0 && dfi.Mode()&os.ModeSticky != 0:
		return subject + " is world-writable (the sticky bit does not admit it), and the status line runs a binary only through directories no other account can write" + dirRemedy
	case dfi.Mode().Perm()&0o002 != 0:
		return subject + " is world-writable, so any account could replace the binary" + dirRemedy
	default:
		return subject + " is writable by its group, so another account could replace the binary" + dirRemedy
	}
}

// dirRemedy ends every directory refusal: the documented install puts abcd in
// a directory that passes.
const dirRemedy = "; install abcd to ~/.local/bin with `abcd ahoy install`, or, if the directory is yours, `chmod go-w` it"

// statusLineDirACLRefusal is statusLineDirRefusal's reading of the
// access-control list of a directory whose owner and mode bits passed: why it
// fails, or "".
func statusLineDirACLRefusal(dir, subject string) string {
	switch entry, granted, err := aclWriteGrant(dir); {
	case err != nil:
		return subject + " could not be examined (" + errText(err) + ")" + dirRemedy
	case granted:
		return subject + " lets another account write to it through its access-control list, so that account could replace the binary" + aclRemedy(entry)
	}
	return ""
}

// aclRemedy ends a refusal for an access-control list whose entry number
// entry grants the write: `chmod -a#` removes that entry alone, and
// `chmod -N` clears the whole list, the deny entries macOS puts on a home
// folder with it.
func aclRemedy(entry int) string {
	n := strconv.Itoa(entry)
	return "; install abcd to ~/.local/bin with `abcd ahoy install`, or, if it is yours, remove that entry with `chmod -a# " + n + "`, or clear its whole list with `chmod -N`"
}

// statusLineWalkCeilings are directories the trust check takes as judged,
// each with every directory above it. There are none in production, so every
// directory up to and including the filesystem root is judged. Only
// StatusLineTrustBelowTempForTest sets them.
var statusLineWalkCeilings []string

// aboveWalkCeiling reports whether dir is one of statusLineWalkCeilings or a
// directory above one.
func aboveWalkCeiling(dir string) bool {
	for _, c := range statusLineWalkCeilings {
		if under(dir, c) {
			return true
		}
	}
	return false
}

// StatusLineTrustBelowTempForTest has the status-line trust check take the
// folders a test builds its trees in, and every directory above each, as
// judged, and returns a restore func. Those are the host's temporary folder,
// where os.MkdirTemp makes its folders, and GOTMPDIR when it is set, where
// t.TempDir makes its own. A test cannot choose the modes the host gave them
// and the directories above them: /tmp on Linux is writable by every account,
// with the sticky bit, which the check refuses. Every directory a test makes
// inside them is still judged. Production never calls it.
func StatusLineTrustBelowTempForTest() (restore func()) {
	prev := statusLineWalkCeilings
	statusLineWalkCeilings = testTempFolders()
	return func() { statusLineWalkCeilings = prev }
}

// testTempFolders are the folders a test builds its trees in, resolved: the
// host's temporary folder, where os.MkdirTemp makes its folders, and GOTMPDIR
// when it is set, where t.TempDir makes its own.
func testTempFolders() []string {
	folders := []string{resolvePath(os.TempDir())}
	if d := os.Getenv("GOTMPDIR"); d != "" {
		if a, err := filepath.Abs(d); err == nil {
			d = a
		}
		folders = append(folders, resolvePath(d))
	}
	return folders
}

// versionedCacheReason is the refusal for a binary the next plugin update
// deletes.
const versionedCacheReason = "it lives in the plugin cache's versioned directory, which the next plugin update deletes"

// inVersionedPluginCache reports whether p sits inside the harness's plugin
// cache at or below a version directory: …/plugins/cache/<marketplace>/
// <plugin>/<version>/…. The match is on path components, so it holds for any
// harness home ($CLAUDE_CONFIG_DIR included) and never for a name that merely
// contains the words.
func inVersionedPluginCache(p string) bool {
	parts := strings.Split(filepath.Clean(p), string(filepath.Separator))
	for i := 0; i+1 < len(parts); i++ {
		if parts[i] == "plugins" && parts[i+1] == "cache" {
			// marketplace, plugin, version, then at least the binary itself.
			return len(parts)-(i+2) >= 4
		}
	}
	return false
}

// workingTree is the working tree the caller stands in, resolved, or "" when
// there is none a directory could be inside: the nearest checkout at or above
// the working directory, found by its .git marker without running git. A
// working directory in no checkout has no tree to be inside, and a checkout
// that IS the home folder (a dotfiles repository) is not a project that could
// plant a binary in ~/.local/bin — so neither refuses the documented install.
func workingTree() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	tree := gitutil.RepoShapedRoot(cwd)
	if tree == "" {
		return ""
	}
	if home := userHome(); home != "" && resolvePath(tree) == resolvePath(home) {
		return ""
	}
	return resolvePath(tree)
}

// maxStatusLineLinks bounds the links a status-line entry may be reached
// through. Neither install shape abcd writes is a chain (a copy, or one link to
// the pinned plugin binary), and a package manager adds one more at most
// (~/.local/bin/abcd to /opt/homebrew/bin/abcd to its cellar), so four leaves
// room for every honest shape while keeping the walk short.
const maxStatusLineLinks = 4
