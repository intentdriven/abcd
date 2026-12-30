package ahoy

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/intentdriven/abcd/internal/abcdrepo"
	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/dogfood"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// Copies is every copy of abcd on this computer as seen from cwd
// (itd-2611251834407931): the sources resolved through the ladders this
// package already keeps, then read by internal/core/copies. Disk only; it runs
// nothing and writes nothing.
func Copies(cwd string) copies.Inventory { return CopiesContext(context.Background(), cwd) }

// CopiesContext is Copies with its own git questions bound to ctx (the
// checkout's top, its common folder and its HEAD): a hook passes its own
// deadline, so a git that hangs there never holds the host. The dogfood
// plan it reads (dogfood.Resolve) asks git with no deadline of its own, as
// every hook already does through the dogfood hook (the hook git baseline
// lists it), and only where the person keeps a dogfood list; binding it is
// that package's change.
func CopiesContext(ctx context.Context, cwd string) copies.Inventory {
	src := copySources(ctx, cwd)
	setPlannedDogfood(&src, absFolder(cwd))
	return copies.Read(src)
}

// TitleCopiesContext is CopiesContext for the session title, which needs the
// build that is running rather than the build a hook standing in cwd should
// run. It names a dogfood build only where the running binary is one, as told
// by where in the store that binary sits (dogfood.BuildOf), so it reads no
// dogfood list and makes none of dogfood.Resolve's git calls.
func TitleCopiesContext(ctx context.Context, cwd string) copies.Inventory {
	src := copySources(ctx, cwd)
	setRunningDogfood(&src)
	return copies.Read(src)
}

// absFolder is cwd as an absolute path, or cwd as given where none can be
// worked out.
func absFolder(cwd string) string {
	abs, err := filepath.Abs(cwd)
	if err != nil {
		return cwd
	}
	return abs
}

// setPlannedDogfood sets the dogfood build the person's list gives a hook
// standing in cwd.
func setPlannedDogfood(src *copies.Sources, cwd string) {
	home, refused := homeScope()
	if refused != "" {
		return
	}
	if plan := dogfood.Resolve(home, cwd); plan.Binary != "" {
		src.DogfoodBuild = plan.Binary
		if plan.Checkout != nil {
			src.DogfoodCommit = plan.Checkout.Commit
		}
	}
}

// setRunningDogfood sets the dogfood build the running binary is, when it is one.
func setRunningDogfood(src *copies.Sources) {
	home, refused := homeScope()
	if refused != "" {
		return
	}
	if _, commit, ok := dogfood.BuildOf(home, src.Executable); ok {
		src.DogfoodBuild, src.DogfoodCommit = src.Executable, commit
	}
}

// copySources resolves where each copy lives: the host's configuration
// folder, the project folders, the plugin root a hook was handed, the running
// binary, the first abcd on PATH, the source checkout's own build and the
// download records that date a binary. The dogfood build is its caller's to
// set (setPlannedDogfood, setRunningDogfood).
func copySources(ctx context.Context, cwd string) copies.Sources {
	abs := absFolder(cwd)
	cur := currentVintage()
	src := copies.Sources{
		ConfigDir:       hostConfigDir(),
		RunningVersion:  core.Version,
		RunningRevision: cur.Revision,
	}
	if exe, err := osExecutable(); err == nil {
		src.Executable = resolvePath(copies.ExecutablePath(exe))
		if startExecutable.path == src.Executable {
			src.ExecutableInfo = startExecutable.info
		}
	}
	// A recorded root's data folder is read only when it passes the rule
	// every reader of that folder keeps.
	src.DataDirOK = func(dir string) bool { return dataDirHazard(dir, abs) == "" }
	// The root a hook is handed names the copy answering. Outside a hook
	// neither variable is set, and the running binary's own place decides.
	for _, v := range []string{os.Getenv("ABCD_PLUGIN_ROOT"), os.Getenv("CLAUDE_PLUGIN_ROOT")} {
		if v == "" {
			continue
		}
		if a, err := filepath.Abs(v); err == nil && pluginRootValid(a) {
			src.AnswerRoot = a
			break
		}
	}
	src.Projects = append(src.Projects, abs)
	// A project copy is declared by its project when the settings for its
	// scope, as committed at HEAD there, enable it (dcn-2612071544547822):
	// asked of git only when such a copy is recorded for this project.
	src.Committed = func(project, rel string) []byte {
		out, err := gitutil.RunLimitedContext(ctx, project, committedSettingsMax, "cat-file", "blob", "HEAD:./"+rel)
		if err != nil || out == "" {
			return nil
		}
		return []byte(out)
	}
	if top, err := gitutil.ToplevelContext(ctx, abs); err == nil && top != "" {
		src.Projects = append(src.Projects, top)
		if common, err := gitutil.CommonDirContext(ctx, top); err == nil && filepath.Base(common) == ".git" {
			src.Projects = append(src.Projects, filepath.Dir(common))
		}
		if abcdrepo.LooksLikeSourceTree(top) {
			src.SourceBuild = filepath.Join(top, filepath.FromSlash(abcdrepo.CheckoutBuildRel))
			if head, err := gitutil.RunLimitedContext(ctx, top, 128, "rev-parse", "HEAD"); err == nil {
				src.SourceCommit = head
			}
		}
	}
	root, _ := resolvePluginRoot()
	for _, e := range scanPathEntries(root) {
		if !e.dangling {
			src.PathBinary = e.path
		}
		break
	}
	if _, refused := homeScope(); refused == "" {
		if p := userCacheAttestationPath(); p != "" {
			if _, ok := readCacheAttestation(); ok {
				src.DownloadRecords = append(src.DownloadRecords, p)
			}
		}
	}
	// The download records of the root a hook was handed: its own record, and
	// the cache its data folder holds, held to the shape every reader of that
	// folder requires.
	if src.AnswerRoot != "" {
		src.DownloadRecords = append(src.DownloadRecords, filepath.Join(src.AnswerRoot, ".binary-meta"))
		if data := pluginDataDir(src.AnswerRoot).dir; data != "" && dataDirHazard(data, abs) == "" {
			src.DownloadRecords = append(src.DownloadRecords, filepath.Join(data, "cache", "binary-meta"))
		}
	}
	return src
}

// committedSettingsMax bounds the committed settings file read for a
// project copy.
const committedSettingsMax = 256 << 10

// startExecutable is the running binary as the process started: its path and
// its identity, so a file an update swaps in at that path later is read as the
// file it is.
var startExecutable = func() (s struct {
	path string
	info os.FileInfo
}) {
	exe, err := os.Executable()
	if err != nil {
		return s
	}
	s.path = resolvePath(copies.ExecutablePath(exe))
	if fi, err := os.Stat(s.path); err == nil {
		s.info = fi
	}
	return s
}()

// hostConfigDir is the host's configuration folder: CLAUDE_CONFIG_DIR when it
// names an absolute folder, else ~/.claude. Copies recorded under any other
// configuration folder are not read.
func hostConfigDir() string {
	if v := os.Getenv("CLAUDE_CONFIG_DIR"); v != "" && filepath.IsAbs(v) {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" || !filepath.IsAbs(home) {
		return ""
	}
	return filepath.Join(home, ".claude")
}

// readHostHelp is the reading of the installed host's `plugin update --help`:
// the host found on PATH and run outside the project, bounded in time and
// output. A variable so no test runs the machine's own host.
var readHostHelp = func(project string) copies.HostHelp {
	guards := HostGuards(project)
	out, err := runner.Exec(context.Background(), runner.Command{
		Name: copies.HostCommand, Args: copies.HelpArgs, Dir: "/", Guards: guards,
		Timeout: 15 * time.Second, MaxStdout: 64 << 10, MaxStderr: 64 << 10,
	})
	if err != nil && len(out.Stdout) == 0 {
		return copies.HostHelp{}
	}
	return copies.ParseHelp(string(out.Stdout))
}

// HostGuards are the folders the host is refused from, for both its help
// probe and the levelling run: the working folder, the checkout it lies in,
// and each folder extra names, with the account's home dropped wherever it
// appears, the working folder included, so a run from home admits a host
// installed under it (~/.local/bin/claude). The home is the account
// database's (gitutil.AccountHome), never $HOME, and is matched by file
// identity, so a planted HOME strips no guard.
func HostGuards(cwd string, extra ...string) []string {
	var home os.FileInfo
	// A root-level home is no home to set aside (fsutil.HomeSpellings): "/"
	// stays a guard.
	if h, err := gitutil.AccountHome(); err == nil && len(fsutil.HomeSpellings(h)) > 0 {
		home, _ = os.Stat(h)
		if root, err := os.Stat("/"); err == nil && home != nil && os.SameFile(home, root) {
			home = nil
		}
	}
	var guards []string
	add := func(g string) {
		if g == "" {
			return
		}
		if home != nil {
			if fi, err := os.Stat(g); err == nil && os.SameFile(fi, home) {
				return
			}
		}
		guards = append(guards, g)
	}
	add(cwd)
	if cwd != "" {
		if top, err := gitutil.Toplevel(cwd); err == nil {
			add(top)
		}
	}
	for _, g := range extra {
		add(g)
	}
	return guards
}

// UseShippedHostHelpForTest puts the shipped help probe back for one test
// and returns the restore. Production never calls it.
func UseShippedHostHelpForTest() (restore func()) {
	prev := readHostHelp
	readHostHelp = shippedReadHostHelp
	return func() { readHostHelp = prev }
}

// shippedReadHostHelp is the probe as shipped, kept for that one use.
var shippedReadHostHelp = readHostHelp

// HostHelp reads what the installed host's own help shows of a scoped plugin
// update command. It runs the host; a caller asks only when a step is owed.
func HostHelp(project string) copies.HostHelp { return readHostHelp(project) }

// SetHostHelpForTest replaces the host's help with h and returns a restore
// func. Production never calls it.
func SetHostHelpForTest(h copies.HostHelp) (restore func()) {
	prev := readHostHelp
	readHostHelp = func(string) copies.HostHelp { return h }
	return func() { readHostHelp = prev }
}

// SetExecutableForTest makes path the running binary the copies are read from,
// and returns the restore: a test that stands a build in for the one answering
// a hook. Production never calls it.
func SetExecutableForTest(path string) (restore func()) {
	prev := osExecutable
	osExecutable = func() (string, error) { return path, nil }
	return func() { osExecutable = prev }
}
