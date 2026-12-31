package fence

// A launch of a lane gets a git directory of its own, so that it writes nothing
// in the main checkout's (spc-2610161751056096 "Bringing a launch's commits
// back"). It lies in the run's folder:
//
//	git/<name>/.git   the git directory the launch works in
//	git/<name>/state  abcd's own record of it, on no launch's list
//
// and, once the launch has ended, out/, in/ and hold-*/ beside them
// (bringback.go). The folder around .git is therefore a working tree to git's
// discovery, so no git of abcd's is ever started in it or below it, but for a
// holding repository, which git finds before it looks further up.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// forLane is the lane a launch's git directory is made for. Every path is
// absolute.
type forLane struct {
	// RunFolder is the run's folder in the fence folder, as Launch.Folder.
	RunFolder string
	// Checkout and MainCheckout are as Launch has them.
	Checkout, MainCheckout string
	// Worktree is the lane's linked worktree, and Branch the branch it is on.
	Worktree, Branch string

	// at, which only a test sets, is called at each point of the way. An error
	// from it stops there and leaves everything as a death would.
	at func(point string) error
}

// The stages a launch's git directory passes, as its state file records them.
const (
	// stageMade: the directory is whole, and the worktree may name it.
	stageMade = "made"
	// stageMoving: the commit is in the main store and the branch is about to
	// move to it.
	stageMoving = "moving"
	// stageMoved: the branch has moved, and the lane's index is still the old
	// one.
	stageMoved = "moved"
	// stageRemoving: nothing is left to do but to remove the folder.
	stageRemoving = "removing"
)

// laneState is the state file.
type laneState struct {
	Version  int    `json:"version"`
	Checkout string `json:"checkout"`
	Main     string `json:"main"`
	Worktree string `json:"worktree"`
	Branch   string `json:"branch"`
	// Name is the worktree's name in a git directory's worktrees/.
	Name string `json:"name"`
	// Pointer is the worktree's .git file as it was, byte for byte.
	Pointer string `json:"pointer"`
	// Recorded is the branch's commit when the directory was made.
	Recorded string `json:"recorded"`
	Format   string `json:"format"`
	Stage    string `json:"stage"`
	// Tip is the commit brought back, once it is in the main store.
	Tip string `json:"tip,omitempty"`
}

const (
	stateName = "state"
	gitName   = ".git"
	// laneBranches is where a lane's branch lies, and the one namespace a
	// lane's policy lets it write.
	laneBranches = "build/"
	// gitAnswerCap bounds one answer of git's. An answer past it is refused,
	// never cut.
	gitAnswerCap = 64 << 20
)

// hostGitLimit is how long one git of abcd's outside the fence may run: the
// fenced command's own limit, long enough for a large repository on a slow
// disk. Only a test changes it.
var hostGitLimit = 10 * time.Minute

// hostGit runs one git of abcd's outside the fence, in dir: with no setting of
// the machine or the person, no hook, and every object read as stored. It and
// what it starts are ended at hostGitLimit.
func hostGit(ctx context.Context, dir, stdin string, args ...string) (string, error) {
	bounded, cancel := context.WithTimeout(ctx, hostGitLimit)
	defer cancel()
	out, err := gitutil.RunCappedBytesAsStoredGroupContext(bounded, dir, stdin, gitAnswerCap, args...)
	return strings.TrimRight(string(out), "\n"), err
}

// makeGitDir makes the git directory of the next launch in l's lane and points
// the worktree's .git file at it, and answers with the folder that holds it.
// Nothing in the main checkout is written. No launch uses it yet; step 11 of
// spc-2610161751056096 calls it.
func makeGitDir(ctx context.Context, l forLane) (string, error) {
	fail := func(err error) (string, error) {
		return "", fmt.Errorf("fence: no git directory of its own for the lane on %q: %w", l.Branch, err)
	}
	common := filepath.Join(l.MainCheckout, gitName)
	if fi, err := os.Lstat(common); err != nil || !fi.IsDir() {
		return fail(errors.New("the main checkout has no git directory of its own"))
	}
	if !strings.HasPrefix(l.Branch, laneBranches) {
		return fail(errors.New("a lane's branch begins with " + laneBranches))
	}
	format, settings, err := repositorySettings(ctx, l.MainCheckout)
	if err != nil {
		return fail(err)
	}
	ref := "refs/heads/" + l.Branch
	if _, err := hostGit(ctx, l.MainCheckout, "", "check-ref-format", ref); err != nil {
		return fail(errors.New("the branch's name is not one git takes"))
	}
	// A second directory would leave an earlier launch's commits with no way
	// back once the branch had moved on.
	earlier, err := unfinished(l)
	if err != nil {
		return fail(err)
	}
	if len(earlier) > 0 {
		return fail(fmt.Errorf("an earlier launch in this lane is not finished with %s, whose commits are brought back first",
			strings.Join(earlier, ", ")))
	}
	pointer, name, err := lanePointer(l.Worktree, common)
	if err != nil {
		return fail(err)
	}
	sparse, err := laneIsSparse(ctx, l.MainCheckout, name)
	if err != nil {
		return fail(err)
	}
	if sparse {
		// Bringing the commits back asks git which paths the patterns hold.
		ok, version, err := gitutil.GitAtLeastContext(ctx, 2, 41)
		if err != nil {
			return fail(err)
		}
		if !ok {
			return fail(fmt.Errorf("the lane is a sparse checkout, which wants git 2.41 or later, and this git is %q", version))
		}
	}
	recorded, err := hostGit(ctx, l.MainCheckout, "", "--git-dir="+common, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return fail(err)
	}

	if err := fsutil.EnsureRealDirAll(l.RunFolder, "git", abcdhome.DirMode); err != nil {
		return fail(err)
	}
	id, err := randomName()
	if err != nil {
		return fail(err)
	}
	folder := filepath.Join(l.RunFolder, "git", id)
	if err := os.Mkdir(folder, abcdhome.DirMode); err != nil {
		return fail(err)
	}
	s := laneState{Version: 1, Checkout: l.Checkout, Main: l.MainCheckout, Worktree: l.Worktree, Branch: l.Branch,
		Name: name, Pointer: pointer, Recorded: recorded, Format: format, Stage: stageMade}
	// Until the worktree names the folder nothing depends on it, so a failure
	// removes it.
	if err := fillGitDir(ctx, folder, s, settings); err != nil {
		_ = os.RemoveAll(folder)
		return fail(err)
	}
	if err := writeState(folder, s); err != nil {
		_ = os.RemoveAll(folder)
		return fail(err)
	}
	if err := reached(l.at, "made"); err != nil {
		return "", err
	}
	if err := writePointer(l.Worktree, launchPointer(folder, name)); err != nil {
		return fail(err)
	}
	if err := reached(l.at, "pointed"); err != nil {
		return "", err
	}
	return folder, nil
}

// unfinished lists the folders of l's lane, in any run of the repository,
// whose commits or index are still to be brought back. One that is only waiting
// to be removed is not among them. A state file that cannot be read may be the
// lane's, so it is an error that names its folder.
func unfinished(l forLane) ([]string, error) {
	root := filepath.Dir(l.RunFolder)
	none := func(err error) bool { return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) }
	runs, err := os.ReadDir(root)
	if err != nil && !none(err) {
		return nil, err
	}
	var found []string
	for _, run := range runs {
		all := filepath.Join(root, run.Name(), "git")
		entries, err := os.ReadDir(all)
		if err != nil && !none(err) {
			return nil, err
		}
		for _, e := range entries {
			folder := filepath.Join(all, e.Name())
			s, err := readState(folder)
			switch {
			case none(err):
				continue
			case err != nil:
				return nil, fmt.Errorf("%s: %w", folder, err)
			}
			if s.Stage != stageRemoving && (s.Worktree == l.Worktree || s.Main == l.MainCheckout && s.Branch == l.Branch) {
				found = append(found, folder)
			}
		}
	}
	return found, nil
}

// laneIsSparse asks the settings of the lane's own folder in the main git
// directory.
func laneIsSparse(ctx context.Context, main, name string) (bool, error) {
	out, err := hostGit(ctx, main, "", "--git-dir="+filepath.Join(main, gitName, "worktrees", name),
		"config", "--type=bool", "--default=false", "--get", "core.sparseCheckout")
	return out == "true", err
}

func reached(at func(string) error, point string) error {
	if at == nil {
		return nil
	}
	return at(point)
}

// launchPointer is the .git file of a worktree whose launch works in folder.
func launchPointer(folder, name string) string {
	return "gitdir: " + filepath.Join(folder, gitName, "worktrees", name) + "\n"
}

// writePointer puts body where the worktree's .git file is, following no link.
func writePointer(worktree, body string) error {
	root, err := fsutil.OpenRealDir(worktree)
	if err != nil {
		return err
	}
	defer root.Close()
	switch fi, err := root.Lstat(gitName); {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return err
	case fi.IsDir():
		return errors.New("the worktree's .git is a folder, where the lane's .git file was")
	case !fi.Mode().IsRegular():
		if err := root.Remove(gitName); err != nil {
			return err
		}
	}
	return fsutil.WriteFileAtomicInRoot(root, gitName, []byte(body), 0o644)
}

// lanePointer reads the worktree's .git file and says which of the main git
// directory's worktrees it names.
func lanePointer(worktree, common string) (body, name string, err error) {
	raw, err := fsutil.ReadGuarded(filepath.Join(worktree, gitName), 1<<20)
	if err != nil {
		return "", "", fmt.Errorf("the worktree's .git file cannot be read: %w", err)
	}
	at, ok := strings.CutPrefix(strings.TrimRight(string(raw), "\r\n"), "gitdir: ")
	if ok && !filepath.IsAbs(at) {
		at = filepath.Join(worktree, at)
	}
	if ok {
		a, aerr := os.Stat(filepath.Dir(at))
		b, berr := os.Stat(filepath.Join(common, "worktrees"))
		ok = aerr == nil && berr == nil && os.SameFile(a, b)
	}
	if !ok {
		return "", "", errors.New("the worktree's .git file does not name a worktree of the main checkout; " +
			"the commits of an earlier launch there are brought back first")
	}
	return string(raw), filepath.Base(at), nil
}

// repositorySettings reads the main git directory's own config file, as git
// reads a repository's format: that file and nothing it includes. It answers
// with the object format and the settings git would not take from an included
// file, and refuses an extension abcd does not know.
func repositorySettings(ctx context.Context, main string) (format string, settings [][2]string, err error) {
	config := filepath.Join(main, gitName, "config")
	out, err := hostGit(ctx, main, "", "config", "--file", config, "--list", "-z")
	if err != nil {
		return "", nil, err
	}
	version, format := "0", "sha1"
	for _, entry := range strings.Split(out, "\x00") {
		key, value, valued := strings.Cut(entry, "\n")
		if key == "core.repositoryformatversion" {
			version = value
		}
		if key == "core.bare" && (!valued || value == "true") {
			return "", nil, errors.New("the main checkout's repository is bare")
		}
		ext, is := strings.CutPrefix(key, "extensions.")
		if !is {
			continue
		}
		if !valued {
			value = "true"
		}
		known := false
		switch ext {
		case "objectformat":
			known, format = value == "sha1" || value == "sha256", value
		case "refstorage":
			// The refs are copied into a packed-refs file, which no other
			// storage reads.
			known = value == "files"
		case "worktreeconfig", "preciousobjects", "noop", "noop-v1":
			known = true
		}
		if !known {
			return "", nil, fmt.Errorf("the repository uses the git extension %q (%q), which abcd does not know", ext, value)
		}
		settings = append(settings, [2]string{key, value})
	}
	return format, append([][2]string{{"core.repositoryformatversion", version}, {"core.bare", "false"}}, settings...), nil
}

// fillGitDir makes folder's git directory from the main one: its settings, a
// snapshot of its refs, an object store that reads the main one, and the lane's
// own folder.
func fillGitDir(ctx context.Context, folder string, s laneState, settings [][2]string) error {
	common, dir := filepath.Join(s.Main, gitName), filepath.Join(folder, gitName)
	for _, d := range []string{"", "info", "objects/info", "objects/pack", "refs/heads/build", "refs/tags", "logs/refs/heads/build", "worktrees"} {
		if err := os.MkdirAll(filepath.Join(dir, d), abcdhome.DirMode); err != nil {
			return err
		}
	}

	config := filepath.Join(dir, "config")
	for _, kv := range append([][2]string{{"include.path", filepath.Join(common, "config")}}, settings...) {
		if _, err := hostGit(ctx, s.Main, "", "config", "--file", config, kv[0], kv[1]); err != nil {
			return err
		}
	}

	refs, err := hostGit(ctx, s.Main, "", "--git-dir="+common, "for-each-ref", "--format=%(objectname) %(refname)")
	if err != nil {
		return err
	}
	var packed strings.Builder
	for _, line := range strings.Split(refs, "\n") {
		_, ref, ok := strings.Cut(line, " ")
		// These belong to the worktree that made them, which here is the main one.
		if !ok || strings.HasPrefix(ref, "refs/bisect/") || strings.HasPrefix(ref, "refs/worktree/") || strings.HasPrefix(ref, "refs/rewritten/") {
			continue
		}
		packed.WriteString(line + "\n")
	}
	for name, body := range map[string]string{
		"packed-refs":             packed.String(),
		"objects/info/alternates": filepath.Join(common, "objects") + "\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			return err
		}
	}

	for _, name := range []string{"HEAD", "shallow"} {
		if err := copyIfFile(filepath.Join(common, name), filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	info, err := os.ReadDir(filepath.Join(common, "info"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, e := range info {
		if err := copyIfFile(filepath.Join(common, "info", e.Name()), filepath.Join(dir, "info", e.Name())); err != nil {
			return err
		}
	}

	own := filepath.Join(dir, "worktrees", s.Name)
	if err := copyTree(filepath.Join(common, "worktrees", s.Name), own); err != nil {
		return err
	}
	for name, body := range map[string]string{"commondir": "../..\n", "gitdir": filepath.Join(s.Worktree, gitName) + "\n"} {
		if err := os.WriteFile(filepath.Join(own, name), []byte(body), 0o600); err != nil {
			return err
		}
	}
	return nil
}

// copyIfFile copies the main git directory's file from, where there is one.
// The main checkout is the person's own, so a link there is followed.
func copyIfFile(from, to string) error {
	fi, err := os.Stat(from)
	if errors.Is(err, fs.ErrNotExist) || err == nil && !fi.Mode().IsRegular() {
		return nil
	}
	if err != nil {
		return err
	}
	body, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, body, 0o600)
}

// copyTree copies the folder from, which holds files and folders only.
func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, p)
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.MkdirAll(filepath.Join(to, rel), abcdhome.DirMode)
		case d.Type().IsRegular():
			return copyIfFile(p, filepath.Join(to, rel))
		}
		return fmt.Errorf("the lane's folder in the main git directory holds %q, which is no file or folder", rel)
	})
}

func writeState(folder string, s laneState) error {
	body, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(filepath.Join(folder, stateName), body, 0o600)
}

// readState reads folder's state file and holds it to the shape abcd writes.
func readState(folder string) (laneState, error) {
	var s laneState
	body, err := fsutil.ReadGuarded(filepath.Join(folder, stateName), 1<<20)
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(body, &s); err != nil {
		return s, fmt.Errorf("the state file does not parse: %w", err)
	}
	sound := s.Version == 1 && filepath.IsAbs(s.Checkout) && filepath.IsAbs(s.Main) && filepath.IsAbs(s.Worktree) &&
		strings.HasPrefix(s.Branch, laneBranches) && filepath.IsLocal(s.Name) && filepath.Base(s.Name) == s.Name &&
		gitutil.IsFullSHA(s.Recorded) && (s.Tip == "" || gitutil.IsFullSHA(s.Tip)) && (s.Format == "sha1" || s.Format == "sha256")
	switch s.Stage {
	case stageMade, stageRemoving:
	case stageMoving, stageMoved:
		sound = sound && s.Tip != ""
	default:
		sound = false
	}
	if !sound {
		return s, errors.New("the state file is not one abcd wrote")
	}
	return s, nil
}

// randomName is eight characters no launch can tell beforehand.
func randomName() (string, error) {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
