package writewall

// The places that depend on the computer, each looked up as the list is built:
// where git keeps its system settings and what they name, the abcd a path-entry
// record names, and the folder of each installed plugin. A lookup that fails is
// said, as any other part of the list that cannot be read is.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/copies"
)

// maxRecord bounds a record read to find a place.
const maxRecord = 1 << 20

// readRecord is the plain file at path, a link to one followed; nothing, with
// no error, where there is none.
func readRecord(path string) ([]byte, error) {
	info, err := os.Stat(path)
	switch {
	case notThere(err):
		return nil, nil
	case err != nil:
		return nil, errors.New(reason(err))
	case !info.Mode().IsRegular() || info.Size() > maxRecord:
		return nil, errors.New("it is no file of a size abcd reads")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New(reason(err))
	}
	return raw, nil
}

// pathEntryCopies are the programs home's path-entry record names, one to each
// path= line: what the hooks take for the abcd installed on PATH.
func pathEntryCopies(home string) ([]string, error) {
	raw, err := readRecord(join(home, abcdhome.Rel("path-entry")))
	var out []string
	for line := range strings.SplitSeq(string(raw), "\n") {
		if path, ok := strings.CutPrefix(line, "path="); ok && filepath.IsAbs(path) {
			out = append(out, path)
		}
	}
	return out, err
}

// pluginRecordVersion is the one shape of the host's record read here, as in
// internal/core/copies.
const pluginRecordVersion = 2

// pluginFolders are the folders the host's record under configDir names as
// installed plugins, each the version that is run.
func pluginFolders(configDir string) ([]string, error) {
	raw, err := readRecord(join(configDir, copies.HostRecordRel))
	if raw == nil {
		return nil, err
	}
	var record struct {
		Version int `json:"version"`
		Plugins map[string][]struct {
			InstallPath string `json:"installPath"`
		} `json:"plugins"`
	}
	if json.Unmarshal(raw, &record) != nil || record.Version != pluginRecordVersion || record.Plugins == nil {
		return nil, errors.New("it is not in a shape abcd reads")
	}
	var out []string
	for _, entries := range record.Plugins {
		for _, e := range entries {
			if filepath.IsAbs(e.InstallPath) {
				out = append(out, e.InstallPath)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// meets reports whether path lies inside one of folders, or holds one, each as
// it resolves.
func meets(path string, folders []string) bool {
	end, _ := follow(path)
	return slices.ContainsFunc(folders, func(f string) bool {
		if !filepath.IsAbs(f) {
			return false
		}
		at, _ := follow(f)
		return within(end, at) || within(at, end)
	})
}

// systemSettings asks where the git on PATH keeps its system settings file; a
// test stands in its own.
var systemSettings = askGitForSystemSettings

// gitUsage is git's exit status for a command line it does not take.
const gitUsage = 129

func askGitForSystemSettings(ctx context.Context, env []string) (string, error) {
	out, err := settingsGit(ctx, env, "var", "GIT_CONFIG_SYSTEM")
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == gitUsage {
		// A git older than 2.42 has no such variable. Asked to edit the file,
		// it hands the path to the editor, here one that only prints it, and
		// makes no file.
		out, err = settingsGit(ctx, append(slices.Clone(env), "GIT_EDITOR=echo"), "config", "--system", "--edit")
	}
	path := strings.TrimSuffix(string(out), "\n")
	if err == nil && !filepath.IsAbs(path) {
		err = errors.New("what it gave is no absolute path")
	}
	if err != nil {
		return "", fmt.Errorf("git did not say where its system settings file is: %w", err)
	}
	return path, nil
}

// systemNamed is git's system settings file, the one GIT_CONFIG_SYSTEM names as
// well, and what either names, each only where this account can write it or
// put it there: one that belongs to another, as root's does, needs no rule.
func systemNamed(ctx context.Context, env []string, home string, getenv func(string) string) ([]Listed, error) {
	file, failed := systemSettings(ctx, env)
	var listed []Listed
	var there []string
	for _, f := range []string{file, getenv("GIT_CONFIG_SYSTEM")} {
		if !filepath.IsAbs(f) || device(f) {
			continue
		}
		listed = append(listed, Listed{Path: f, Kind: File})
		if _, err := os.Stat(f); !notThere(err) {
			there = append(there, f)
		}
	}
	named, err := walkSettings(ctx, env, home, there)
	if failed == nil && err != nil {
		failed = fmt.Errorf("git's system settings: %w", err)
	}
	return slices.DeleteFunc(append(listed, named...), func(l Listed) bool { return !writable(l.Path) }), failed
}

// writable reports whether this account can write at path, or put something in
// its place, going by the owner and mode of what is there and of the nearest
// folder above it. access(2) is not asked: inside a wall it may answer for the
// wall, and the proof builds its list there.
func writable(path string) bool {
	uid := os.Geteuid()
	if uid == 0 {
		return true
	}
	groups, _ := os.Getgroups()
	groups = append(groups, os.Getegid())
	may := func(info fs.FileInfo) bool {
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			return true
		}
		mode := info.Mode().Perm()
		return int(st.Uid) == uid || mode&0o002 != 0 || mode&0o020 != 0 && slices.Contains(groups, int(st.Gid))
	}
	if info, err := os.Stat(path); err == nil && may(info) {
		return true
	}
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		if info, err := os.Stat(dir); err == nil {
			return may(info)
		}
		if dir == filepath.Dir(dir) {
			return true
		}
	}
}
