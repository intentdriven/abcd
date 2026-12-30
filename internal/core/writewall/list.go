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
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/embargo/storepath"
	"github.com/intentdriven/abcd/internal/core/runstop"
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
	// Lab is a lab store. Labs are worked in, so below it only the records of
	// approved matrix runs are refused, with the making and moving of the
	// folders on the way to them, in a lab that is there and in one made later.
	Lab
)

// Listed is one protected path, as spelt under its home. It is put together
// with join and tidy, which leave a `..` for follow to walk.
type Listed struct {
	Path string
	Kind Kind
}

// tidy is path without its empty and `.` names.
func tidy(path string) string {
	sep := string(filepath.Separator)
	out := strings.Join(names(path), sep)
	if filepath.IsAbs(path) {
		return sep + out
	}
	return out
}

// join is parts as one path, tidied; an empty part adds nothing.
func join(parts ...string) string {
	parts = slices.DeleteFunc(parts, func(p string) bool { return p == "" })
	return tidy(strings.Join(parts, string(filepath.Separator)))
}

// folderOf is path up to its last name.
func folderOf(path string) string {
	return path[:strings.LastIndex(path, string(filepath.Separator))+1]
}

// hostDir is where the host keeps its settings. The folder is refused whole
// (unlessWorkedIn): the host is not under the wall, only the gate's command is.
// The names below it are listed as well, and stay refused where a run works in
// the folder.
const hostDir = ".claude/"

// The list, relative to a home. Each is here only where a test run has no need
// to write it. A tool is given what holds its settings, its sign-in, what it
// runs as it starts and what it takes as instructions; what a build or the tool
// fills as it works is left writable.
var listedFiles = []string{
	".gitconfig", ".gitconfig.lock",
	// The shell guard's own start-up files (internal/core/guard), which a test
	// holds these to.
	".zshenv", ".zprofile", ".zshrc", ".zlogin", ".zlogout",
	".bashrc", ".bash_profile", ".bash_login", ".bash_logout", ".bash_aliases", ".profile",
	// zsh reads a compiled file in place of an older one it was made from, and
	// sources what compinit keeps.
	".zshenv.zwc", ".zprofile.zwc", ".zshrc.zwc", ".zlogin.zwc", ".zlogout.zwc", ".zcompdump", ".zcompdump.zwc",
	// readline's bindings, bash-completion's start-up file and curl's settings.
	".inputrc", ".bash_completion", ".curlrc", ".config/curlrc",
	".netrc", ".git-credentials", ".npmrc", ".pypirc",
	// pip's settings, which may name the index it installs from.
	".pip/pip.conf", ".config/pip/pip.conf", ".local/share/pip/pip.conf", "Library/Application Support/pip/pip.conf",
	// cargo's sign-in under either name, and its env files, which a shell's
	// start-up file reads in.
	".cargo/credentials.toml", ".cargo/credentials", ".cargo/env", ".cargo/env.fish",
	".aws/config", ".aws/credentials",
	".docker/config.json", ".docker/daemon.json",
	".local/share/opencode/auth.json", ".opencode/opencode.json", ".opencode/opencode.jsonc",
	".claude.json", ".claude.json.backup", hostDir + ".credentials.json", hostDir + "settings.json", hostDir + "settings.local.json",
	// Its instructions, and its records of what it installed.
	hostDir + "CLAUDE.md", hostDir + copies.HostRecordRel, hostDir + "plugins/known_marketplaces.json",
	// The name abcd's own folder had before: anything there stops every abcd
	// hook (abcdhome.Check).
	strings.TrimSuffix(abcdhome.Rel(), ".noindex"),
	".codex/config.toml", ".codex/auth.json",
	"Library/Application Support/go/env", "Library/Application Support/go/telemetry/mode",
	// The other files the shell guard protects by name (internal/core/guard),
	// which a test holds these to.
	".envrc", ".gitmodules", ".mcp.json", ".ripgreprc", "pyrightconfig.json", ".devcontainer.json",
	".yarnrc", ".yarnrc.yml", ".pnp.cjs", ".pnp.loader.mjs", ".pnpmfile.cjs", "bunfig.toml", ".bunfig.toml",
	".bazelrc", ".bazelversion", ".bazeliskrc", "gradle-wrapper.properties", "maven-wrapper.properties",
	".pre-commit-config.yaml", "lefthook.yml", "lefthook.yaml", ".lefthook.yml", ".lefthook.yaml",
	// Cargo's settings, whose folder is its cache too.
	".cargo/config.toml", ".cargo/config",
	// The home's own settings for bun, gradle, maven, husky, direnv, the IDEs'
	// vim plugin and gsutil.
	".config/.bunfig.toml", ".gradle/gradle.properties", ".gradle/init.gradle", ".gradle/init.gradle.kts",
	".mavenrc", ".m2/settings.xml", ".m2/settings-security.xml", ".m2/toolchains.xml", ".m2/extensions.xml",
	".huskyrc", ".direnvrc", ".ideavimrc", ".boto",
	// Instructions a tool reads from a folder above the one it works in.
	"CLAUDE.md", "CLAUDE.local.md", "AGENTS.md",
}

var listedFolders = []string{
	".config/git", ".config/gh", ".config/fish", ".config/opencode", ".config/gcloud",
	".config/anthropic", ".config/direnv", ".config/pnpm", ".config/husky",
	".ssh", ".gnupg", ".kube", ".aws",
	"Library/LaunchAgents", "Library/Keychains",
	hostDir + "agents", hostDir + "commands", hostDir + "skills", hostDir + "hooks",
	hostDir + "output-styles", hostDir + "rules",
	// What shells source beyond their named files, and what Apple's Terminal
	// restores a session from.
	".local/share/bash-completion", ".local/share/fish/vendor_conf.d", ".local/share/fish/vendor_functions.d",
	".local/share/fish/vendor_completions.d", ".local/share/fish/generated_completions",
	".zsh_sessions", ".bash_sessions",
	// Code and state that gh, docker, gradle and node run or go by, and what
	// direnv has been told to trust.
	".local/share/gh", ".docker/cli-plugins", ".docker/contexts", ".gradle/init.d",
	".node_modules", ".node_libraries", ".local/share/direnv",
	// pnpm's settings and sign-in, and those of the editors.
	"Library/Preferences/pnpm", "Library/Application Support/JetBrains",
	"Library/Application Support/Code/User", "Library/Application Support/Code - Insiders/User",
}

// unlessWorkedIn are folders below a home that are refused whole, but for one
// the run works in, or that holds what it works in: those of the agent tools,
// with what each keeps, remembers and installs; the git folder of a home kept
// in git; and the folders of editors and build tools whose names the shell
// guard protects.
var unlessWorkedIn = []string{".claude", ".codex", ".agents",
	".opencode", ".local/share/opencode", ".local/state/opencode", ".cache/opencode",
	".git", ".vscode", ".idea", ".husky", ".devcontainer", ".mvn"}

// xdgFolders are the variables that move a folder of a home, each with that
// folder's usual place there: a listed name below the usual place is protected
// below what the variable names as well.
var xdgFolders = []struct{ variable, usual string }{
	{"XDG_CONFIG_HOME", ".config/"},
	{"XDG_DATA_HOME", ".local/share/"},
	{"XDG_STATE_HOME", ".local/state/"},
	{"XDG_CACHE_HOME", ".cache/"},
}

// labStore is the lab store's name below abcd's home, and labRecordsDir where a
// lab, two folders down, records the matrix runs the person approved
// (guard.LabMatrixStorePath, which a test holds these to).
const (
	labStore      = "lab"
	labRecordsDir = "state/matrix"
)

var listedPersonal = []string{
	"Desktop", "Documents", "Downloads", "Music", "Pictures", "Movies",
	"Library/Mail", "Library/Messages", "Library/Calendars",
	"Library/Mobile Documents", "Library/CloudStorage",
}

// The listed part of abcd's own folder, by name. The folder itself holds the
// holds, the logs and the worktrees a run writes, so it is never listed whole,
// and what is not named here stays writable, but for the embargo stores among
// the worktrees (embargoStores) and each lab's records of approved runs
// (labRecords).
// TestEveryNameTheBriefGivesAbcdsHomeIsListedOrLeftOut holds to one side or
// the other each name the brief spells below the folder, and each name in its
// two lists of what the folder holds.
var (
	abcdFiles = []string{
		// Settings and choices.
		"config.json", "rules.json", "oracle-routing.json", "statusline.json", "load-limits",
		"shared-folder.json", "needs.json", "memory.json", "identity.json",
		// What abcd trusts, and whose it is.
		"trusted-roots", "dogfood-roots", "local-transcript-roots", "filter-roots",
		"holder-id", "holder-ids", credential.StoreFileName, credential.IndexFileName,
		// What abcd runs or removes, and what it goes by to do so.
		"path-entry", "cache-attestation", "release-mark", "release-held", "tools.json", "shell-path.json",
		// The person's run stop, and their account of each one.
		"stop.json", "stop-log.jsonl",
	}
	abcdFolders = []string{"identity", "profiles", "sources", "transcripts", "memory", "backups",
		"away", "away-sentinels", "guard-allow", "dogfood", "session-bin", "session-conventions",
		// The copies of abcd a drive runs from with the record of running drives,
		// the runs a drive stopped on, and the ledger of what was spent.
		"run", "drive-stops", "spend",
		// The Codex reviewer's profiles, holding the person's sign-in, and its
		// launch folders.
		"codex"}
)

// embargoStores are the embargo stores under home that are there now, one
// below each key of the worktree store that has one. The worktree store stays
// writable, since a run works in it; no run writes in a store, and what a store
// holds, private advisory records, git keeps no second copy of. A store that is
// not there yet is not among them. An error comes with the stores that were
// found.
func embargoStores(home string) ([]string, error) {
	worktrees := join(home, abcdhome.Rel("worktrees"))
	keys, err := os.ReadDir(worktrees)
	if notThere(err) {
		return nil, nil
	}
	var out []string
	for _, key := range keys {
		store := join(worktrees, key.Name(), storepath.Name)
		// One that cannot be looked at is listed, so that the proof says so.
		if _, look := os.Lstat(store); !notThere(look) {
			out = append(out, store)
		}
	}
	return out, err
}

// movedBy is a variable that moves a listed path, or names one more place a
// tool reads as it starts. What it names is protected as well as the usual
// place: each of below under the folder it names, or, with no below, the value
// itself, every path of it where the value is a list. A workedIn folder that
// meets the run's checkout or git folder is left writable, as one looked up is.
var movedBy = []struct {
	variable string
	kind     Kind
	below    []string
	list     bool
	workedIn bool
}{
	{variable: "GIT_CONFIG_GLOBAL", kind: File},
	{variable: "GIT_TEMPLATE_DIR", kind: Folder, workedIn: true},
	{variable: "GOENV", kind: File},
	// The rest of the host's folder moves with it (hostDir).
	{variable: "CLAUDE_CONFIG_DIR", kind: File, below: []string{".claude.json", ".claude.json.backup"}},
	{variable: "CLAUDE_ENV_FILE", kind: File},
	{variable: "CLAUDE_CODE_PLUGIN_CACHE_DIR", kind: Folder, workedIn: true},
	{variable: "CLAUDE_CODE_PLUGIN_SEED_DIR", kind: Folder, list: true, workedIn: true},
	{variable: "CLAUDE_CODE_PLUGIN_DIRS", kind: Folder, list: true, workedIn: true},
	{variable: "CLAUDE_CODE_CLIENT_CERT", kind: File},
	{variable: "CLAUDE_CODE_CLIENT_KEY", kind: File},
	{variable: "ANTHROPIC_CONFIG_DIR", kind: Folder},
	{variable: "ANTHROPIC_IDENTITY_TOKEN_FILE", kind: File},
	{variable: "CODEX_HOME", kind: File, below: []string{"config.toml", "auth.json"}},
	{variable: "CODEX_SQLITE_HOME", kind: Folder, workedIn: true},
	{variable: "OPENCODE_CONFIG", kind: File},
	{variable: "OPENCODE_CONFIG_DIR", kind: Folder, workedIn: true},
	{variable: "OPENCODE_DB", kind: File},
	{variable: "OPENCODE_MODELS_PATH", kind: File},
	{variable: "OPENCODE_TUI_CONFIG", kind: File},
	{variable: "OPENCODE_PLUGIN_META_FILE", kind: File},
	{variable: "OPENCODE_TEST_HOME", kind: Folder, below: []string{".opencode", ".config/opencode"}, workedIn: true},
	{variable: "OPENCODE_TEST_MANAGED_CONFIG_DIR", kind: Folder, workedIn: true},
	{variable: "CARGO_HOME", kind: File, below: []string{"credentials.toml", "credentials", "config.toml", "config", "env", "env.fish"}},
	{variable: "DOCKER_CONFIG", kind: File, below: []string{"config.json", "daemon.json"}},
	{variable: "DOCKER_CONFIG", kind: Folder, below: []string{"cli-plugins", "contexts"}},
	{variable: "DOCKER_CERT_PATH", kind: Folder, workedIn: true},
	{variable: "GH_CONFIG_DIR", kind: Folder},
	{variable: "GNUPGHOME", kind: Folder},
	{variable: "CLOUDSDK_CONFIG", kind: Folder},
	{variable: "BOTO_CONFIG", kind: File},
	{variable: "AWS_CONFIG_FILE", kind: File},
	{variable: "AWS_SHARED_CREDENTIALS_FILE", kind: File},
	{variable: "AWS_DATA_PATH", kind: Folder, list: true, workedIn: true},
	{variable: "AWS_LOGIN_CACHE_DIRECTORY", kind: Folder},
	{variable: "NETRC", kind: File},
	{variable: "CURL_HOME", kind: File, below: []string{".curlrc"}},
	{variable: "NPM_CONFIG_USERCONFIG", kind: File},
	{variable: "npm_config_userconfig", kind: File},
	{variable: "NPM_CONFIG_GLOBALCONFIG", kind: File},
	{variable: "npm_config_globalconfig", kind: File},
	{variable: "NPM_CONFIG_PREFIX", kind: File, below: []string{"etc/npmrc"}},
	{variable: "npm_config_prefix", kind: File, below: []string{"etc/npmrc"}},
	{variable: "PNPM_CONFIG_HOME", kind: Folder, workedIn: true},
	{variable: "KUBECONFIG", kind: File, list: true},
	{variable: "BASH_ENV", kind: File},
	{variable: "ENV", kind: File},
	{variable: "INPUTRC", kind: File},
	{variable: "BASH_COMPLETION_USER_FILE", kind: File},
	{variable: "BASH_COMPLETION_USER_DIR", kind: Folder, workedIn: true},
	{variable: "RIPGREP_CONFIG_PATH", kind: File},
	{variable: "DIRENV_CONFIG", kind: Folder},
	{variable: "GRADLE_USER_HOME", kind: File, below: []string{"gradle.properties", "init.gradle", "init.gradle.kts"}},
	{variable: "GRADLE_USER_HOME", kind: Folder, below: []string{"init.d"}},
	{variable: "LEFTHOOK_CONFIG", kind: File},
	{variable: "PIP_CONFIG_FILE", kind: File},
	{variable: "VSCODE_APPDATA", kind: Folder, below: []string{"Code/User", "Code - Insiders/User"}},
	{variable: "VSCODE_EXTENSIONS", kind: Folder, workedIn: true},
	{variable: "VSCODE_PORTABLE", kind: Folder, workedIn: true},
	{variable: "IDEA_PROPERTIES", kind: File},
	{variable: "IDEA_VM_OPTIONS", kind: File},
}

// Request is what a Protection is built from.
type Request struct {
	// Homes are the homes whose files are protected: HOME as given, and the
	// one the account database names.
	Homes []string
	// HomesErr is why the account database named no home, nil where it did.
	// Homes then lack the account's own wherever HOME is another folder, so the
	// list is told as one that could not be read whole.
	HomesErr error
	// Checkout is the checkout the run belongs to, "" for none; GitFolders are
	// its git folders. These and Also are what is let through inside a personal
	// folder.
	Checkout   string
	GitFolders []string
	// Also are further folders let through the same way: the checkout the
	// command is told to work in, where that is another, and its git folders.
	Also []string
	// Getenv reads the variables that move a listed path: those of xdgFolders,
	// ZDOTDIR (the names beginning .z), those of movedBy, and
	// GIT_CONFIG_SYSTEM. nil reads none.
	Getenv func(string) string
	// Note is told what the list leaves off that it should hold, unread for
	// what could not be read at all. nil is told nothing.
	Note func(note string, unread bool)
	// met is given each path left off for meeting a checkout the run works
	// in, in place of a note; the proof names them as not tried.
	met func(path string)
}

func (r Request) getenv(name string) string {
	if r.Getenv == nil {
		return ""
	}
	return r.Getenv(name)
}

// Homes are HOME and the account database's home (AccountHome), each once. An
// error says the database names none, and HOME is then all there is.
func Homes() ([]string, error) {
	account, err := AccountHome()
	if err == nil && !filepath.IsAbs(account) {
		err = errors.New("what it gives is no absolute path")
	}
	return distinct(os.Getenv("HOME"), account), err
}

func distinct(paths ...string) []string {
	var out []string
	seen := map[string]bool{}
	for _, p := range paths {
		if p == "" || !filepath.IsAbs(p) {
			continue
		}
		p = tidy(p)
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

// labRecords are the folders of approved matrix runs that are there now. The
// rule on the lab store refuses them and any made later; they are listed one by
// one so that the proof tries them. An error comes with the ones that were
// found.
func labRecords(home string) ([]string, error) {
	labs := []string{join(home, abcdhome.Rel(labStore))}
	var failed error
	// A lab is two folders down: its repository's, then its own.
	for range 2 {
		var below []string
		for _, dir := range labs {
			entries, err := os.ReadDir(dir)
			if err != nil && !notThere(err) {
				failed = err
			}
			for _, e := range entries {
				if e.IsDir() {
					below = append(below, join(dir, e.Name()))
				}
			}
		}
		labs = below
	}
	var out []string
	for _, lab := range labs {
		records := join(lab, labRecordsDir)
		if _, err := os.Lstat(records); !notThere(err) {
			out = append(out, records)
		}
	}
	return out, failed
}

// stopFolders are the folders outside abcd's own that a run stop is read from
// (runstop.ReadPinned): the person's and this account's in the shared folder
// the setting under home names, and in the platform's. A name there that is no
// folder holds no stop and is left out. An error is a setting that could not be
// read, and comes with the platform's.
func stopFolders(home string) ([]string, error) {
	uids := []int{os.Getuid()}
	shared := []string{runstop.WellKnownFolder()}
	setting, chosen, err := runstop.ReadSetting(home)
	if chosen {
		uids = append(uids, setting.PersonUID)
		shared = append(shared, setting.Folder)
	}
	var out []string
	for _, folder := range distinct(shared...) {
		for _, uid := range uids {
			dir := join(folder, runstop.StopDirName+"-"+strconv.Itoa(uid))
			if info, look := os.Lstat(dir); look != nil || info.IsDir() {
				out = append(out, dir)
			}
		}
	}
	return out, err
}

// leftOff is what a folder holding a home, or leading to one that does, is told
// as.
const leftOff = "%s is, or leads to, a folder holding your home folder, so it is not protected"

// protectedList is every protected path of r, those git's own settings name among them.
// A device and a folder holding a home are left off.
func protectedList(r Request) []Listed {
	var out []Listed
	seen := map[Listed]bool{}
	homes := distinct(r.Homes...)
	if r.HomesErr != nil {
		r.note(true, "the account database names no home for this account, so only the home HOME names is protected, not your own where that is another folder (%v)", r.HomesErr)
	}
	add := func(path string, kind Kind) {
		if path == "" || !filepath.IsAbs(path) {
			return
		}
		l := Listed{Path: tidy(path), Kind: kind}
		// A `..` leaves the spelling no guide to where the path is.
		at := l.Path
		if slices.Contains(names(at), "..") {
			at, _ = follow(at)
		}
		if device(at) {
			return
		}
		if kind != File && holdsAHome(at, homes) {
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
			add(join(home, rel), File)
		}
		for _, rel := range listedFolders {
			add(join(home, rel), Folder)
		}
		for _, name := range abcdFiles {
			add(join(home, abcdhome.Rel(name)), File)
		}
		for _, name := range abcdFolders {
			add(join(home, abcdhome.Rel(name)), Folder)
		}
		stores, err := embargoStores(home)
		if err != nil {
			r.note(true, "the worktree store under %s could not be listed (%s), so not every embargo store in it is protected", home, reason(err))
		}
		for _, store := range stores {
			add(store, Folder)
		}
		add(join(home, abcdhome.Rel(labStore)), Lab)
		records, err := labRecords(home)
		if err != nil {
			r.note(true, "the lab store under %s could not be listed whole (%s), so the write proof does not try every record of an approved run", home, reason(err))
		}
		for _, dir := range records {
			add(dir, Folder)
		}
		stops, err := stopFolders(home)
		if err != nil {
			r.note(true, "the shared-folder setting under %s could not be read (%v), so a run stop in the folder it names is not protected", home, err)
		}
		for _, dir := range stops {
			add(dir, Folder)
		}
		for _, rel := range listedPersonal {
			add(join(home, rel), Personal)
		}
		named, err := gitNamed(home, r.getenv)
		if err != nil {
			r.note(true, "your git settings under %s could not be read whole (%v), so not every file they name is protected", home, err)
		}
		for _, l := range named {
			add(l.Path, l.Kind)
		}
	}
	// What a record names, and each of unlessWorkedIn, is listed unless it meets
	// a checkout the run works in, or its git folder: refusing that would refuse
	// what the run writes.
	checkouts := slices.Concat([]string{r.Checkout}, r.GitFolders, r.Also)
	looked := func(path string, kind Kind) {
		if meets(path, checkouts) {
			if r.met != nil {
				r.met(path)
			} else {
				r.note(false, "%s lies inside, or holds, the checkout this run works in, so it is not protected", path)
			}
			return
		}
		add(path, kind)
	}
	var hostDirs []string
	for _, home := range homes {
		programs, err := pathEntryCopies(home)
		if err != nil {
			r.note(true, "abcd's path-entry record under %s could not be read (%v), so the abcd it names is not protected", home, err)
		}
		for _, p := range programs {
			looked(p, File)
		}
		hostDirs = append(hostDirs, join(home, hostDir))
		for _, name := range unlessWorkedIn {
			// One that is not there, in a home the run works in, is nothing
			// to tell of.
			dir := join(home, name)
			if _, err := os.Lstat(dir); notThere(err) && meets(dir, checkouts) {
				continue
			}
			looked(dir, Folder)
		}
	}
	// Codex's folder moved by its variable is refused whole as well.
	if c := r.getenv("CODEX_HOME"); filepath.IsAbs(c) {
		looked(c, Folder)
	}
	// The host's folder moved by its variable holds what the one under a home
	// does.
	if c := r.getenv("CLAUDE_CONFIG_DIR"); filepath.IsAbs(c) {
		for _, rel := range listedFiles {
			if name, ok := strings.CutPrefix(rel, hostDir); ok {
				add(join(c, name), File)
			}
		}
		for _, rel := range listedFolders {
			if name, ok := strings.CutPrefix(rel, hostDir); ok {
				add(join(c, name), Folder)
			}
		}
		hostDirs = append(hostDirs, tidy(c))
		looked(c, Folder)
	}
	for _, dir := range hostDirs {
		folders, err := pluginFolders(dir)
		if err != nil {
			r.note(true, "the record of installed plugins under %s could not be read (%v), so no plugin folder it names is protected", dir, err)
		}
		for _, f := range folders {
			looked(f, Folder)
		}
	}
	for _, x := range xdgFolders {
		base := r.getenv(x.variable)
		if !filepath.IsAbs(base) {
			continue
		}
		for _, moved := range []struct {
			names []string
			add   func(string, Kind)
			kind  Kind
		}{{listedFiles, add, File}, {listedFolders, add, Folder}, {unlessWorkedIn, looked, Folder}} {
			for _, rel := range moved.names {
				if name, ok := strings.CutPrefix(rel, x.usual); ok {
					moved.add(join(base, name), moved.kind)
				}
			}
		}
	}
	if z := r.getenv("ZDOTDIR"); filepath.IsAbs(z) {
		for _, moved := range []struct {
			names []string
			kind  Kind
		}{{listedFiles, File}, {listedFolders, Folder}} {
			for _, name := range moved.names {
				if strings.HasPrefix(name, ".z") {
					add(join(z, name), moved.kind)
				}
			}
		}
	}
	// "off" is no path, a relative one is not followed and a device is left off.
	for _, m := range movedBy {
		value := r.getenv(m.variable)
		values := []string{value}
		if m.list {
			values = filepath.SplitList(value)
		}
		list := add
		if m.workedIn {
			list = looked
		}
		for _, v := range values {
			if !filepath.IsAbs(v) {
				continue
			}
			if m.below == nil {
				list(v, m.kind)
			}
			for _, rel := range m.below {
				list(join(v, rel), m.kind)
			}
		}
	}
	return out
}

// gitTimeout bounds the reads of one home's git settings, together.
var gitTimeout = 10 * time.Second

// maxConditional bounds the files read because a setting names them under a
// condition.
const maxConditional = 64

// The two forms git's manual gives a path value beside a leading ~: under the
// mark the setting counts only while its path is there, and a value beginning
// with the prefix lies below the folder git is installed in.
const (
	optionalMark  = ":(optional)"
	runtimePrefix = "%(prefix)/"
)

// userHome is the home of the account name, where git reads a value beginning
// ~name; a test stands in its own.
var userHome = func(name string) (string, error) {
	u, err := user.Lookup(name)
	if err != nil {
		return "", err
	}
	return u.HomeDir, nil
}

// gitNamed is what home's global and system git settings name: the files they
// are read from and include, the ignore, attributes, commit template, signers
// and revocation files, and the hooks and template folders.
//
// Each global file is read by name, since git asked for its global settings
// lists one of the two alone where both are there. A file that cannot be read
// is an error, returned with what was listed from the others.
func gitNamed(home string, getenv func(string) string) ([]Listed, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	env := gitEnv(os.Environ(), home, getenv)
	listed, failed := walkSettings(ctx, env, home, globalSettings(home, getenv))
	system, err := systemNamed(ctx, env, home, getenv)
	if failed == nil {
		failed = err
	}
	return append(listed, system...), failed
}

// walkSettings reads each of files and what it includes. git reads a file
// included under a condition only where the condition holds, which it does not
// here, so each such file is read on its own, and what it names is listed as if
// it did. An error comes with what was listed from the others.
func walkSettings(ctx context.Context, env []string, home string, files []string) ([]Listed, error) {
	var listed []Listed
	var failed error
	fail := func(err error) {
		if failed == nil {
			failed = err
		}
	}
	given := len(files)
	read := map[string]bool{}
	conditionals := 0
	for i := 0; i < len(files); i++ {
		file := tidy(files[i])
		// The same file by two spellings of its folder, from which its relative
		// includes are read, is read once.
		folder, _ := follow(folderOf(file))
		same := join(folder, filepath.Base(file))
		if read[same] {
			continue
		}
		if i >= given {
			// One that is not there names nothing, and only a plain file is read.
			if info, err := os.Stat(file); err != nil {
				if !errors.Is(err, fs.ErrNotExist) {
					fail(err)
				}
				continue
			} else if !info.Mode().IsRegular() {
				continue
			}
			if conditionals == maxConditional {
				fail(fmt.Errorf("they include more than %d files under a condition", maxConditional))
				break
			}
			conditionals++
		}
		read[same] = true
		more, under, err := gitSettings(ctx, env, home, file)
		if err != nil {
			fail(fmt.Errorf("%s: %w", file, err))
		}
		listed, files = append(listed, more...), append(files, under...)
	}
	return listed, failed
}

// globalSettings are the global settings files git reads for home that are
// there: the one GIT_CONFIG_GLOBAL names, or else .gitconfig and git/config in
// the XDG folder, both of which git uses.
func globalSettings(home string, getenv func(string) string) []string {
	files := []string{getenv("GIT_CONFIG_GLOBAL")}
	if files[0] == "" {
		xdg := getenv("XDG_CONFIG_HOME")
		if xdg == "" {
			xdg = join(home, ".config")
		}
		files = []string{join(home, ".gitconfig"), join(xdg, "git", "config")}
	}
	return slices.DeleteFunc(files, func(f string) bool {
		if !filepath.IsAbs(f) {
			return true
		}
		_, err := os.Stat(f)
		return errors.Is(err, fs.ErrNotExist)
	})
}

// gitSettings reads the settings file: what it and its includes name, and the
// files they include under a condition. An error may come with what the rest of
// the file names.
func gitSettings(ctx context.Context, env []string, home, file string) (listed []Listed, conditional []string, unknown error) {
	git := func(args ...string) ([]byte, error) { return settingsGit(ctx, env, args...) }
	// expand is value as git reads it. Only git knows where it is installed, so
	// it is asked about a value below that folder.
	expand := func(value string) (string, error) {
		if !strings.HasPrefix(value, runtimePrefix) {
			return expandHome(value, home)
		}
		out, err := git("-c", "abcd.path="+value, "config", "--null", "--type=path", "--get", "abcd.path")
		if err != nil {
			return "", fmt.Errorf("a value begins %s, and git did not say where that is: %w", runtimePrefix, err)
		}
		return strings.TrimSuffix(string(out), "\x00"), nil
	}
	out, err := git("config", "--file", file, "--includes", "--show-origin", "--null", "--list")
	if err != nil {
		return nil, nil, err
	}
	fields := strings.Split(string(out), "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		origin, isFile := strings.CutPrefix(fields[i], "file:")
		if isFile {
			listed = append(listed, Listed{Path: origin, Kind: File})
		}
		key, value, _ := strings.Cut(fields[i+1], "\n")
		kind := File
		include, onCondition := false, false
		switch {
		case key == "include.path":
			include = true
		case strings.HasPrefix(key, "includeif.") && strings.HasSuffix(key, ".path"):
			include, onCondition = true, true
		case key == "core.excludesfile", key == "core.attributesfile", key == "commit.template",
			key == "gpg.ssh.allowedsignersfile", key == "gpg.ssh.revocationfile":
		case key == "core.hookspath", key == "init.templatedir":
			kind = Folder
		default:
			continue
		}
		if !include {
			// What a marked value names is listed there or not, since git uses
			// it once it is there. git reads the mark in no include.
			value = strings.TrimPrefix(value, optionalMark)
		}
		value, err := expand(value)
		if err != nil {
			unknown = err
			continue
		}
		if !filepath.IsAbs(value) {
			// An include is read from beside the file naming it; any other
			// relative path is a repository's own.
			if !include || !isFile || value == "" {
				continue
			}
			value = join(folderOf(origin), value)
		}
		listed = append(listed, Listed{Path: value, Kind: kind})
		if onCondition {
			conditional = append(conditional, value)
		}
	}
	return listed, conditional, unknown
}

// settingsGit asks git about its settings, from the filesystem root.
func settingsGit(ctx context.Context, env []string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = "/"
	cmd.Env = env
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		err = fmt.Errorf("git did not answer within %s", gitTimeout)
	}
	return out, err
}

// expandHome is value with a leading ~ read as git reads it: home, or with a
// name after it, that account's home.
func expandHome(value, home string) (string, error) {
	rest, tilde := strings.CutPrefix(value, "~")
	if !tilde {
		return value, nil
	}
	name, below, _ := strings.Cut(rest, "/")
	if name != "" {
		other, err := userHome(name)
		if err != nil {
			return "", fmt.Errorf("a value begins ~%s, and that account's home is not known", name)
		}
		home = other
	}
	return join(home, below), nil
}

// gitEnv is env for reading home's git settings and no other account's global ones.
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
