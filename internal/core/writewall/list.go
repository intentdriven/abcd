package writewall

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// Kind is what a listed path is, and so how far its refusal reaches.
type Kind int

const (
	// File is one settings file: the file alone is refused.
	File Kind = iota
	// Folder is a settings folder: it and everything below it are refused.
	Folder
	// Personal is a folder of the person's own things, refused like Folder but
	// for a checkout and its git folder lying inside it.
	Personal
)

// Listed is one protected path, as spelt under its home.
type Listed struct {
	Path string
	Kind Kind
}

// The list, relative to a home. Each is here only where a test run has no need
// to write it.
var listedFiles = []string{
	".gitconfig", ".gitconfig.lock",
	".zshenv", ".zprofile", ".zshrc", ".zlogin", ".zlogout",
	".bashrc", ".bash_profile", ".bash_login", ".profile",
	".netrc", ".git-credentials", ".npmrc", ".pypirc",
	".cargo/credentials.toml",
	".aws/config", ".aws/credentials",
	".docker/config.json",
	".local/share/opencode/auth.json",
	".claude.json", ".claude/.credentials.json", ".claude/settings.json", ".claude/settings.local.json",
	".codex/config.toml", ".codex/auth.json",
	"Library/Application Support/go/env",
}

var listedFolders = []string{
	".config/git", ".config/gh", ".config/fish", ".config/opencode", ".config/gcloud",
	".ssh", ".gnupg", ".kube",
	"Library/LaunchAgents",
}

var listedPersonal = []string{
	"Desktop", "Documents", "Downloads", "Music", "Pictures", "Movies",
	"Library/Mail", "Library/Messages", "Library/Calendars",
	"Library/Mobile Documents", "Library/CloudStorage",
}

// abcd's own declarations, by name: the folder itself holds the holds, the logs
// and the worktrees a run writes, so it is never listed whole.
var (
	abcdFiles = []string{"config.json", "rules.json", "trusted-roots", "dogfood-roots", "local-transcript-roots",
		"credentials.json", "credential-homes.json", "filter-roots", "holder-id", "holder-ids",
		"identity.json", "memory.json", "load-limits"}
	abcdFolders = []string{"identity", "profiles", "sources", "transcripts"}
)

// Request is what a Protection is built from.
type Request struct {
	// Homes are the homes whose files are protected: HOME as given, and the
	// one the account database names.
	Homes []string
	// Checkout is the checkout the run belongs to, "" for none; GitFolders are
	// its git folders. Only these are let through inside a personal folder.
	Checkout   string
	GitFolders []string
	// Getenv reads the variables that move a listed file: XDG_CONFIG_HOME (the
	// folders under .config), ZDOTDIR (zsh's start files), GIT_CONFIG_GLOBAL
	// and GOENV. nil reads none.
	Getenv func(string) string
	// Note is told what the list leaves off that it should hold, unread for
	// what could not be read at all. nil is told nothing.
	Note func(note string, unread bool)
}

func (r Request) getenv(name string) string {
	if r.Getenv == nil {
		return ""
	}
	return r.Getenv(name)
}

// Homes are HOME and the account database's home, each once.
func Homes() []string {
	var account string
	if u, err := user.Current(); err == nil {
		account = u.HomeDir
	}
	return distinct(os.Getenv("HOME"), account)
}

func distinct(paths ...string) []string {
	var out []string
	seen := map[string]bool{}
	for _, p := range paths {
		if p == "" || !filepath.IsAbs(p) {
			continue
		}
		p = filepath.Clean(p)
		if p != "/" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// note tells r.Note, when there is one.
func (r Request) note(unread bool, format string, a ...any) {
	if r.Note != nil {
		r.Note(fmt.Sprintf(format, a...), unread)
	}
}

// device reports whether path is a device or their folder: no settings file,
// and where a setting names /dev/null to switch a file off, every command must
// still write it.
func device(path string) bool { return within(path, "/dev") }

// holdsAHome reports whether refusing folder whole would refuse a home, and so
// everything a run writes.
func holdsAHome(folder string, homes []string) bool {
	return slices.ContainsFunc(homes, func(h string) bool { return within(h, folder) })
}

// leftOff is what a folder holding a home is told as.
const leftOff = "%s holds your home folder, so it is not protected"

// protectedList is every protected path of r, those git's own settings name among them.
// A device and a folder holding a home are left off.
func protectedList(r Request) []Listed {
	var out []Listed
	seen := map[Listed]bool{}
	homes := distinct(r.Homes...)
	add := func(path string, kind Kind) {
		if path == "" || !filepath.IsAbs(path) {
			return
		}
		l := Listed{Path: filepath.Clean(path), Kind: kind}
		if device(l.Path) {
			return
		}
		if kind != File && holdsAHome(l.Path, homes) {
			r.note(false, leftOff, l.Path)
			return
		}
		if !seen[l] {
			seen[l] = true
			out = append(out, l)
		}
	}
	for _, home := range homes {
		for _, rel := range listedFiles {
			add(filepath.Join(home, rel), File)
		}
		for _, rel := range listedFolders {
			add(filepath.Join(home, rel), Folder)
		}
		for _, name := range abcdFiles {
			add(abcdhome.Path(home, name), File)
		}
		for _, name := range abcdFolders {
			add(abcdhome.Path(home, name), Folder)
		}
		for _, rel := range listedPersonal {
			add(filepath.Join(home, rel), Personal)
		}
		named, err := gitNamed(home, r.getenv)
		if err != nil {
			r.note(true, "your git settings under %s could not be read (%v), so the files they name are not protected", home, err)
		}
		for _, l := range named {
			add(l.Path, l.Kind)
		}
	}
	if x := r.getenv("XDG_CONFIG_HOME"); filepath.IsAbs(x) {
		for _, rel := range listedFolders {
			if name, ok := strings.CutPrefix(rel, ".config/"); ok {
				add(filepath.Join(x, name), Folder)
			}
		}
	}
	if z := r.getenv("ZDOTDIR"); filepath.IsAbs(z) {
		for _, name := range listedFiles {
			if strings.HasPrefix(name, ".z") {
				add(filepath.Join(z, name), File)
			}
		}
	}
	// "off" is no path, and a device is left off.
	add(r.getenv("GIT_CONFIG_GLOBAL"), File)
	add(r.getenv("GOENV"), File)
	return out
}

// gitTimeout bounds the one read of git's settings.
var gitTimeout = 10 * time.Second

// gitNamed is what home's global git settings name: the files they are read
// from and include, the ignore, attributes and template files, and the hooks
// folder. A git that cannot answer while there is a settings file for it to
// read is an error.
func gitNamed(home string, getenv func(string) string) ([]Listed, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "config", "--global", "--includes", "--show-origin", "--null", "--list")
	cmd.Dir = "/"
	cmd.Env = gitEnv(os.Environ(), home, getenv)
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil {
		if !hasGitSettings(home, getenv) {
			return nil, nil
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			err = fmt.Errorf("git did not answer within %s", gitTimeout)
		}
		return nil, err
	}
	fields := strings.Split(string(out), "\x00")
	var listed []Listed
	for i := 0; i+1 < len(fields); i += 2 {
		origin, isFile := strings.CutPrefix(fields[i], "file:")
		if isFile {
			listed = append(listed, Listed{Path: origin, Kind: File})
		}
		key, value, _ := strings.Cut(fields[i+1], "\n")
		kind := File
		include := false
		switch {
		case key == "include.path", strings.HasPrefix(key, "includeif.") && strings.HasSuffix(key, ".path"):
			include = true
		case key == "core.excludesfile", key == "core.attributesfile", key == "commit.template":
		case key == "core.hookspath":
			kind = Folder
		default:
			continue
		}
		if rest, ok := strings.CutPrefix(value, "~/"); ok {
			value = filepath.Join(home, rest)
		}
		if !filepath.IsAbs(value) {
			// An include is read from beside the file naming it; any other
			// relative path is a repository's own.
			if !include || !isFile || value == "" {
				continue
			}
			value = filepath.Join(filepath.Dir(origin), value)
		}
		listed = append(listed, Listed{Path: value, Kind: kind})
	}
	return listed, nil
}

// hasGitSettings reports whether there is a global settings file for git to
// have failed on: with none, its failure hides no name.
func hasGitSettings(home string, getenv func(string) string) bool {
	files := []string{getenv("GIT_CONFIG_GLOBAL")}
	if files[0] == "" {
		xdg := getenv("XDG_CONFIG_HOME")
		if xdg == "" {
			xdg = filepath.Join(home, ".config")
		}
		files = []string{filepath.Join(home, ".gitconfig"), filepath.Join(xdg, "git", "config")}
	}
	return slices.ContainsFunc(files, func(f string) bool {
		_, err := os.Stat(f)
		return !errors.Is(err, fs.ErrNotExist)
	})
}

// gitEnv is env for reading home's global git settings and no other account's.
func gitEnv(env []string, home string, getenv func(string) string) []string {
	out := []string{}
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		switch {
		case name == "HOME", name == "XDG_CONFIG_HOME", strings.HasPrefix(name, "GIT_"):
		default:
			out = append(out, kv)
		}
	}
	out = append(out, "HOME="+home)
	for _, name := range []string{"XDG_CONFIG_HOME", "GIT_CONFIG_GLOBAL"} {
		if v := getenv(name); v != "" {
			out = append(out, name+"="+v)
		}
	}
	return out
}
