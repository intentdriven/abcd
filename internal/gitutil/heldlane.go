package gitutil

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// heldlane.go is the look this package takes before it starts git in a
// folder. While a fenced launch runs, the .git file of its worktree names a
// git directory of the launch's own, in the fence folder of abcd's home. The
// agent writes there, so a git started in the worktree from outside the fence
// would read settings the agent wrote and run the programs they name
// (dcn-2612160516257338). So where the .git file governing a folder names a
// launch's git directory, no git is started for that folder, and no file of
// that directory is read. abcd inside the fence goes on, known by the variable
// its launch sets. A run's folder in the fence folder is named for the
// repository's root commit, which tells it from a launch's temporary folder
// and the folders of checks that lie beside it: a repository a test makes in
// there is nobody's lane.
//
// The look reads the .git entries from the folder up, and starts nothing. It
// answers with the folder it judged, its links resolved, and git is started
// there: a link turned elsewhere after the look then moves no git.

// ErrLaneHeld is this package's answer for a folder in a lane a fenced launch
// holds. A caller says so, and reads the branch from the main checkout, whose
// own record of its worktrees names it.
var ErrLaneHeld = errors.New("this folder is in a lane a fenced launch holds, so abcd starts no git there until the launch ends")

// ErrGitFileUnread is this package's answer for a folder whose .git file
// cannot be read: it may name a launch's folder, so no git is started.
var ErrGitFileUnread = errors.New("the .git file that says which repository this folder belongs to cannot be read, " +
	"so abcd cannot tell whether a fenced launch holds it and starts no git there")

// FenceGitDirEnv names the git directory of the launch abcd runs inside. A
// launch sets it for what it starts; outside the fence it is unset.
const FenceGitDirEnv = "ABCD_FENCE_GIT_DIR"

// FenceFolder is the folder of abcd's home every launch's folder lies under.
const FenceFolder = "fence"

// gitFileCap is git's own bound on a .git file.
const gitFileCap = 1 << 20

// HeldLane is nil where abcd may start git in dir ("" is the working
// directory): ErrLaneHeld where dir is at or below the top of a worktree a
// fenced launch holds and this process is not that launch's, and
// ErrGitFileUnread where that cannot be told. It is for a caller that says
// what it finds; one that starts git takes RefuseHeldLane.
//
// at is the folder judged, dir with its links resolved ("" for ""): a caller
// that then starts a program there starts it in at, never in dir.
//
// The walk goes past a nearer repository to the filesystem root: whatever lies
// below a held lane's top is the agent's to write, a planted repository
// included. A .git entry that is there and cannot be read refuses wherever it
// lies. A folder that cannot be asked for one is passed over above a nearer
// repository, as git never asks it.
func HeldLane(dir string) (at string, err error) {
	real := physicalDir(dir)
	if dir != "" {
		at = real
	}
	nearer := false
	for d := real; ; d = filepath.Dir(d) {
		target, entry, err := gitPointer(d)
		switch {
		case err != nil && (entry || !nearer):
			return at, fmt.Errorf("%w (%w)", ErrGitFileUnread, pathless(err))
		case err == nil && target != "" && inFence(target) && !launchedWith(target):
			return at, ErrLaneHeld
		}
		nearer = nearer || entry
		if filepath.Dir(d) == d {
			return at, nil
		}
	}
}

// RefuseHeldLane is HeldLane for the git command args would run in dir, its
// refusal a NotRunError naming the subcommand. The folders judged are the one
// git starts in, each -C of the command's own applied, the repository and the
// working tree a --git-dir or --work-tree before the subcommand names, and
// each worktree a `git worktree remove`, `move` or `repair` is given, since
// git goes through that worktree's .git file. Every runner of this package
// takes it before it starts anything; a package that builds its own git
// command, or starts a program that runs git for it, takes it too
// (TestEveryPlaceThatStartsGitOutsideThePackageIsListed).
//
// at is dir with its links resolved, and git is started there. The folders
// args names are judged as they resolve now and handed to git as written, and
// a lane's path given any other way, as the remote of a fetch or a clone, is
// not judged.
func RefuseHeldLane(dir string, args []string) (at string, err error) {
	refuse := func(err error) error { return &NotRunError{Verb: gitVerb(args), Err: err} }
	at, err = HeldLane(dir)
	if err != nil {
		return at, refuse(err)
	}
	sub := subcommandIndex(args)
	global, rest := args, []string(nil)
	if sub >= 0 {
		global, rest = args[:sub], args[sub:]
	}
	// The rest is read from the folder git starts in, which has been judged.
	dir = at
	var dirs, named []string
	for i := 0; i < len(global); i++ {
		option, value, joined := strings.Cut(global[i], "=")
		if !joined && TakesGlobalValue(option) && i+1 < len(global) {
			i++
			value = global[i]
		}
		switch {
		case option == "-C" && !joined:
			dir = under(dir, value)
			dirs = append(dirs, dir)
		case option == "--git-dir" || option == "--work-tree":
			named = append(named, value)
		}
	}
	for _, p := range named {
		// A launch's git directory has no .git entry above it to find.
		if p = under(dir, p); inFence(p) && !launchedWith(p) {
			return at, refuse(ErrLaneHeld)
		}
		dirs = append(dirs, p)
	}
	if len(rest) > 1 && rest[0] == "worktree" && (rest[1] == "remove" || rest[1] == "move" || rest[1] == "repair") {
		operands := false
		for _, a := range rest[2:] {
			switch {
			case !operands && a == "--":
				operands = true
			case operands || !strings.HasPrefix(a, "-"):
				dirs = append(dirs, under(dir, a))
			}
		}
	}
	for _, d := range dirs {
		if _, err := HeldLane(d); err != nil {
			return at, refuse(err)
		}
	}
	return at, nil
}

// under is p as git reads it from dir. The two are joined as written: cleaned,
// a ".." after a link would name another folder than the one git reaches.
func under(dir, p string) string {
	switch {
	case p == "":
		return dir
	case filepath.IsAbs(p) || dir == "":
		return p
	}
	return dir + string(filepath.Separator) + p
}

// physicalDir is the folder git stands in once it has changed to dir, its
// links resolved, or the place dir would have when it is not there.
func physicalDir(dir string) string {
	if !filepath.IsAbs(dir) {
		if wd, err := os.Getwd(); err == nil {
			dir = under(wd, dir)
		}
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil && filepath.IsAbs(real) {
		return real
	}
	return fsutil.RealExistingPath(dir)
}

// gitPointer is the place the .git entry of dir sends git to, when it is a
// file or a link: "" for a .git folder, for no entry (entry false), and for a
// file that names none, which git refuses itself. An error is an entry that
// cannot be read, or a folder that cannot be asked for one (entry false).
func gitPointer(dir string) (target string, entry bool, err error) {
	name := filepath.Join(dir, ".git")
	fi, err := os.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	file := name
	if fi.Mode()&os.ModeSymlink != 0 {
		if file, err = filepath.EvalSymlinks(name); errors.Is(err, fs.ErrNotExist) {
			return "", true, nil
		}
		if err == nil {
			fi, err = os.Stat(file)
		}
		if err != nil {
			return "", true, err
		}
		if fi.IsDir() {
			return file, true, nil
		}
	}
	if fi.IsDir() {
		return "", true, nil
	}
	text, err := fsutil.ReadGuarded(file, gitFileCap)
	if err != nil {
		return "", true, err
	}
	// git reads the rest of the file as one path, up to a NUL.
	path, ok := strings.CutPrefix(strings.TrimRight(string(text), "\r\n"), "gitdir: ")
	path, _, _ = strings.Cut(path, "\x00")
	if !ok || path == "" {
		return "", true, nil
	}
	return under(dir, path), true, nil
}

// inFence reports whether p lies in a launch's own folder, below the fence
// folder of abcd's home. A p that spells such a folder under any home counts,
// so a process whose own home was moved or cannot be told still knows a held
// lane.
func inFence(p string) bool {
	real := physicalDir(p)
	if spellsLaunch(filepath.Clean(p)) || spellsLaunch(real) {
		return true
	}
	home, err := abcdhome.MachineHome()
	if err != nil || home == "" {
		return false
	}
	rest, in := fsutil.RelWithin(physicalDir(abcdhome.Path(home, FenceFolder)), real, fsutil.CaseFoldingFS())
	return in && launchBelow(rest)
}

// spellsLaunch reports whether p has the fence folder's two last components
// next to each other in it and a launch's folder below them. A launch's
// temporary folder can hold a home of its own, so each such place is asked.
func spellsLaunch(p string) bool {
	sep := string(filepath.Separator)
	folder := strings.ToLower(sep + abcdhome.Rel(FenceFolder) + sep)
	_, rest, found := strings.Cut(strings.ToLower(p)+sep, folder)
	for found {
		if launchBelow(rest) {
			return true
		}
		_, rest, found = strings.Cut(sep+rest, folder)
	}
	return false
}

// rootCommitPart is what a file cut short leaves of a root commit's name.
var rootCommitPart = regexp.MustCompile(`^[0-9a-f]{0,64}$`)

// launchBelow reports whether rest, a path below the fence folder, is in a
// launch's folder: its first component is a root commit's full object name,
// which a launch's temporary folder and the folders of checks never are
// (internal/core/fence). A rest that ends before that name is whole was cut
// short there, and counts.
func launchBelow(rest string) bool {
	rest = strings.TrimSuffix(strings.ToLower(filepath.Clean(rest)), string(filepath.Separator))
	if rest == "." || rest == "" {
		return true
	}
	root, _, more := strings.Cut(rest, string(filepath.Separator))
	return IsFullSHA(root) || !more && rootCommitPart.MatchString(root)
}

// launchedWith reports whether this process runs inside the launch whose
// folder target is: FenceGitDirEnv names target, or the git directory that
// holds it as one worktree's own folder, worktrees/<name>.
func launchedWith(target string) bool {
	mine := os.Getenv(FenceGitDirEnv)
	if !filepath.IsAbs(mine) {
		return false
	}
	fold := fsutil.CaseFoldingFS()
	mine = fsutil.FoldPath(physicalDir(mine), fold)
	real := fsutil.FoldPath(physicalDir(target), fold)
	return mine == real || mine == filepath.Dir(filepath.Dir(real)) && filepath.Base(filepath.Dir(real)) == "worktrees"
}

// laneRefused reports whether err is the look's refusal.
func laneRefused(err error) bool {
	return errors.Is(err, ErrLaneHeld) || errors.Is(err, ErrGitFileUnread)
}

// laneCause is a refusal of RefuseHeldLane less the git command it names, for
// a message whose reader asked for no git.
func laneCause(err error) error {
	var nr *NotRunError
	if errors.As(err, &nr) {
		return nr.Err
	}
	return err
}

// pathless is err without the path a file error carries.
func pathless(err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err
	}
	return err
}
