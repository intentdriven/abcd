package writewall

// What a forge's runner puts around a step that runs tests
// (iss-2612241040255608), which the person's own computer does not: macOS's
// wall over the list, and on Linux a wall that refuses each home whole but for
// the folders the step writes. Linux's wall is Landlock, which only grants, so
// what stays writable is named and everything else in a home is not.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
)

// RunnerEnv is the forge's own variable for the kind of machine a job runs on,
// and HostedRunner its value on one thrown away when the job ends.
const (
	RunnerEnv    = "RUNNER_ENVIRONMENT"
	HostedRunner = "github-hosted"
)

// RunnerWall is one system's wall on a runner.
type RunnerWall struct {
	// Name is the mechanism, as the proof says it.
	Name string
	// Wall raises it, nil where a runner of this system has none.
	Wall Wall
	// WholeHomes is true where each home is refused whole but for what the
	// step writes, rather than by the list.
	WholeHomes bool
}

// ForRunner is this system's.
func ForRunner() RunnerWall {
	switch runtime.GOOS {
	case "darwin":
		return RunnerWall{Name: "sandbox-exec", Wall: Here()}
	case "linux":
		return RunnerWall{Name: "Landlock", Wall: landlockWall(), WholeHomes: true}
	}
	return RunnerWall{}
}

// Protection is what w refuses for r: the list, or every home that is there but
// for writable.
func (w RunnerWall) Protection(r Request, writable []string) Protection {
	if !w.WholeHomes {
		return Protect(r)
	}
	var p Protection
	for _, home := range HomesThere(r.Homes) {
		end, _ := follow(home)
		p.Personal = append(p.Personal, end)
	}
	for _, w := range writable {
		end, _ := follow(w)
		p.Open = append(p.Open, end)
	}
	return p
}

// HomesThere are the homes of homes that are folders now. A step's stand-in
// home is not one, and nothing is tried or refused below it.
func HomesThere(homes []string) []string {
	return slices.DeleteFunc(distinct(homes...), func(h string) bool {
		info, err := os.Stat(h)
		return err != nil || !info.IsDir()
	})
}

// The variables that name what a runner's step writes: folders, and the files
// the forge reads a step's outputs and summary from. Go's folders are asked of
// go itself; its settings file is no folder of its work and is not among them.
var (
	runnerFolderVars = []string{"GITHUB_WORKSPACE", "RUNNER_TEMP", "TMPDIR", "GOTMPDIR", "XDG_CACHE_HOME"}
	runnerFileVars   = []string{"GITHUB_ENV", "GITHUB_OUTPUT", "GITHUB_PATH", "GITHUB_STATE", "GITHUB_STEP_SUMMARY"}
	runnerGoFolders  = []string{"GOCACHE", "GOMODCACHE", "GOPATH"}
)

// RunnerWritable are what a runner's step writes, which stays writable inside a
// home: the checkout and its git folders, what the variables above name, and
// Go's folders. A value that is no absolute path names nothing.
func RunnerWritable(getenv func(string) string, goFolders map[string]string, checkout string, gitFolders []string) (folders, files []string) {
	folders = append([]string{checkout}, gitFolders...)
	for _, name := range runnerFolderVars {
		folders = append(folders, getenv(name))
	}
	for _, name := range runnerGoFolders {
		folders = append(folders, filepath.SplitList(goFolders[name])...)
	}
	for _, name := range runnerFileVars {
		files = append(files, getenv(name))
	}
	folders, files = distinct(folders...), distinct(files...)
	slices.Sort(folders)
	slices.Sort(files)
	return folders, files
}

// grants are the entries a rule is added for under p, found by walking root:
// every folder and plain file outside each home of p.Personal, taken one entry
// at a time on the way to a home, and each of p.Open. A link gets no rule of
// its own, since the rule would be on where it leads. A folder of p.Open that
// is or holds a home is refused, as is a p that names no home.
func grants(root string, p Protection) (folders, files []string, err error) {
	if len(p.Personal) == 0 {
		return nil, nil, errors.New("no home folder is there to protect")
	}
	add := func(path string, mode fs.FileMode) {
		switch {
		case mode.IsDir():
			folders = append(folders, path)
		case mode.IsRegular():
			files = append(files, path)
		}
	}
	var walk func(dir string) error
	walk = func(dir string) error {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return fmt.Errorf("%s, on the way to a home folder, could not be listed: %w", dir, err)
		}
		for _, e := range entries {
			path := filepath.Join(dir, e.Name())
			switch {
			case slices.Contains(p.Personal, path):
			case holdsAHome(path, p.Personal):
				if e.IsDir() {
					if err := walk(path); err != nil {
						return err
					}
				}
			default:
				add(path, e.Type())
			}
		}
		return nil
	}
	if err := walk(root); err != nil {
		return nil, nil, err
	}
	for _, path := range p.Open {
		if holdsAHome(path, p.Personal) {
			return nil, nil, fmt.Errorf("%s is written by this run and is, or holds, a home folder, so no home would be protected", path)
		}
		info, err := os.Stat(path)
		if notThere(err) {
			continue
		}
		if err != nil {
			return nil, nil, fmt.Errorf("%s, which this run writes, cannot be looked at: %w", path, err)
		}
		add(path, info.Mode().Type())
	}
	slices.Sort(folders)
	slices.Sort(files)
	return slices.Compact(folders), slices.Compact(files), nil
}

// landlockMinABI is the oldest Landlock the wall is raised with: the first that
// can refuse the cutting short of a file.
const landlockMinABI = 3

// landlockABI is why the kernel's answer for Landlock's version raises no wall,
// nil where it does.
func landlockABI(abi int, errno syscall.Errno) error {
	switch {
	case errno == syscall.ENOSYS:
		return &CannotError{Reason: "this kernel has no Landlock"}
	case errno == syscall.EOPNOTSUPP:
		return &CannotError{Reason: "Landlock is turned off in this kernel"}
	case errno != 0:
		return &CannotError{Reason: "the kernel could not be asked for its Landlock version: " + errno.Error()}
	case abi < landlockMinABI:
		return &CannotError{Reason: fmt.Sprintf("this kernel's Landlock is version %d, and the wall needs %d or newer", abi, landlockMinABI)}
	}
	return nil
}

// What access(2) is asked for: writing, and searching a folder.
const (
	accessWrite  = 2
	accessSearch = 1
)

// refusedByLandlock reports whether err is Landlock's refusal of a write at
// asked. Landlock answers as a file's own mode does, and access(2) does not ask
// Landlock, so it counts only where ordinary permissions would have let the
// write through.
func refusedByLandlock(asked string, err error) bool {
	if !errors.Is(err, syscall.EACCES) {
		return false
	}
	info, statErr := os.Stat(asked)
	if statErr != nil {
		return false
	}
	mode := uint32(accessWrite)
	if info.IsDir() {
		mode |= accessSearch
	}
	return syscall.Access(asked, mode) == nil
}

// wholeList is the list to try where each home is refused whole: what of list
// lies below a home of homes and outside writable, then each home itself, so
// that there is a try to make whatever is there. left names what was dropped.
func wholeList(list []Listed, homes, writable []string) (out []Listed, left []string) {
	homes = bothSpellings(homes)
	written := bothSpellings(writable)
	inside := func(path string, folders []string) bool {
		return slices.ContainsFunc(folders, func(f string) bool { return within(path, f) })
	}
	for _, l := range list {
		end, _ := follow(l.Path)
		switch {
		case inside(end, written):
			left = append(left, l.Path+": it lies in a folder this run writes")
		case !inside(l.Path, homes):
			left = append(left, l.Path+": it lies outside every home, which this wall leaves as it is")
		default:
			out = append(out, l)
		}
	}
	for _, home := range HomesThere(homes) {
		out = append(out, Listed{Path: home, Kind: Folder})
	}
	return out, left
}
