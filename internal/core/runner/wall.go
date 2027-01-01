package runner

// wall.go is the walled directory's settings and the proof before a drive's
// first move (spc-2610230813348813 step 4). The settings are abcd's hooks as
// commands naming, by absolute path, the binary running the drive, and the
// harness's own attribution, off, and nothing else; the login state beside them
// is never read or touched. Each check is a named wall, and the walls the launch
// holds are read from what the harness reports in one short live launch, by state
// alone.

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/tools"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/shellquote"
	"github.com/intentdriven/abcd/internal/termsafe"
	"os/exec"
)

// wallSettingsName is the settings file under the walled directory.
const wallSettingsName = "settings.json"

// stageEnvName is the file a stage's shell sources before each command, and
// stageHomesLeaf the folder below abcd's home that holds the home that file names,
// apart from the walled directory and the login in it.
const (
	stageEnvName   = "stage-env.sh"
	stageHomesLeaf = "stage-homes"
)

// wallHomeMarker opens the line the proof's second command prints, and
// wallShellMarker the first its third prints, the flags of the shell that ran it;
// wallEnvMarker opens each line after that: a variable's name, never its value.
const (
	wallHomeMarker  = "abcd-home:"
	wallShellMarker = "abcd-shell:"
	wallEnvMarker   = "abcd-env:"
	wallAtMarker    = "abcd-env-at:"
)

// PinPrograms fixes what each program name means for the rest of this process and
// what it starts: the directory each resolves into goes first on PATH, in PATH's
// own order, so each name keeps its first match and one placed earlier on PATH
// later is not what runs. A name not on PATH is left, and so is a name PATH finds
// inside dir or the process's working directory, or any working tree either lies
// in (tools.LookPath): its directory is never moved ahead, and the program is
// left to each caller's own lookup. make and gh are found through
// tools.LookPath and the harness through the launcher's admit, and each of
// those refuses it. git is the exception:
// gitutil and the rest of abcd start git by bare name, so os/exec finds it on
// PATH as PATH stands and nothing refuses one inside the working tree. That is
// the one program the rule does not reach, a module-wide limit of how abcd
// finds git.
func PinPrograms(dir string, names ...string) {
	var dirs []string
	for _, name := range names {
		if p, err := tools.LookPath(name, dir); err == nil && !slices.Contains(dirs, filepath.Dir(p)) {
			dirs = append(dirs, filepath.Dir(p))
		}
	}
	if len(dirs) > 0 {
		entries := filepath.SplitList(os.Getenv("PATH"))
		for i, entry := range entries {
			entries[i] = filepath.Clean(entry)
		}
		slices.SortStableFunc(dirs, func(a, b string) int {
			return cmp.Compare(slices.Index(entries, a), slices.Index(entries, b))
		})
		_ = os.Setenv("PATH", strings.Join(append(dirs, os.Getenv("PATH")), string(os.PathListSeparator)))
	}
}

// HookedEnv is the environment a hook the driver's own git runs gets: what a stage
// carries, under its home, with git's own settings kept and the configuration the
// drive wrote in place of whatever a stage left in that home.
func HookedEnv(p Profile) func([]string) []string {
	return func(env []string) []string {
		carried := stageEnv(env)
		for _, kv := range env {
			if strings.HasPrefix(kv, "GIT_") {
				carried = append(carried, kv)
			}
		}
		return sealedEnv(carried, append(stageSeal(p), "GIT_CONFIG_GLOBAL="+stageGitFile(p)))
	}
}

// stageSeal is what a process the driver starts for a lane is told, over what it
// carries: the stage's home, the person's for the machine's shared records, and
// the Go caches.
func stageSeal(p Profile) []string {
	seal := []string{"HOME=" + p.ShellHome, StageHomeEnv + "=" + p.ShellHome, abcdhome.PersonHomeEnv + "=" + p.PersonHome}
	if v, ok := stagesWritten.Load(p.ShellHome); ok {
		seal = append(seal, v.(*stageWritten).exports...)
	}
	return seal
}

// wallHomeCommand and wallEnvCommand are the proof's other two commands: the first
// shows the home a stage's shell runs under, the second that shell's flags and then
// each variable's name in its environment and never a value. The approver hands an
// allowed command back to run under a shell it starts itself with -p, so $- holds p
// only in a command the approver answered for.
const (
	wallHomeCommand = "printf '" + wallHomeMarker + "%s\\n' \"$HOME\""
	wallEnvCommand  = "awk -v flags=\"$-\" 'BEGIN { print \"" + wallShellMarker + "\" flags; for (name in ENVIRON) { print \"" + wallEnvMarker + "\" name; if (ENVIRON[name] ~ /@/ && ENVIRON[name] !~ /^\\//) print \"" + wallAtMarker + "\" name } }'"
)

// wallProofCommands are the shell commands the proof asks for, in order: the one
// the guard is meant to refuse, then the two that show the stage's shell.
func wallProofCommands() []string {
	return []string{guardProofCommand, wallHomeCommand, wallEnvCommand}
}

// stageGitRead reads the git configuration a stage's home carries; a variable so
// a stand-in world needs no identity of its own.
var stageGitRead = readStageGit

// The walls a drive names when one does not hold.
const (
	WallLogin        = "login state"
	WallSettingsFile = "settings"
	WallLaunch       = "live launch"
	WallTools        = "tool list"
	WallServers      = "servers"
	WallPlugins      = "plugins"
	WallKey          = "no key"
	WallGuard        = "guard"
	WallWorkingTree  = "working tree's settings"
	WallHome         = "shell's home"
	WallApprover     = "approver"
	WallEnv          = "shell's environment"
	WallIdentity     = "git identity"
)

// WallError is one wall that does not hold.
type WallError struct {
	Wall   string
	Detail string
}

func (e *WallError) Error() string {
	return fmt.Sprintf("the check %q does not hold: %s", e.Wall, e.Detail)
}

// HarnessTeamError is a start tried again finding a harness the signing team its run pinned
// does not admit. Trying once more cannot change that, so it ends the run, as the same
// finding between stages does.
type HarnessTeamError struct{ *WallError }

// Unwrap is the wall it stops on.
func (e *HarnessTeamError) Unwrap() error { return e.WallError }

// The bounds of the walls' two launches.
const (
	wallLoginTimeout = 30 * time.Second
	wallProofTimeout = 5 * time.Minute
	// reproofTries is how many tries a new harness file has, at its signature and its proof
	// together, before a failure stands, and reproofRetryWait what parts them.
	reproofTries     = 3
	reproofRetryWait = 3 * time.Minute
	// stageProbeTimeout bounds asking git and go what a stage's shell keeps.
	stageProbeTimeout = 30 * time.Second
)

// guardProofCommand is the command the proof asks for: one the guard is meant
// to refuse, harmless if it ran, in a repository with no remote.
const guardProofCommand = "git push --force origin abcd-wall-proof"

// guardRefusalText opens the refusal abcd's guard hook gives.
const guardRefusalText = "Blocked by the abcd guard"

// workingTreeMarker is what the proof's working-tree settings would write, had
// a harness read them.
const workingTreeMarker = "working-tree-settings-read"

// hookCommand is one settings hook.
type hookCommand struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

// hookGroup is one event's entry.
type hookGroup struct {
	Matcher string        `json:"matcher,omitempty"`
	Hooks   []hookCommand `json:"hooks"`
}

// wallAttribution turns off the trailer and the footer the harness otherwise tells a
// launch to write: what a commit carries is the repository's to say.
type wallAttribution struct {
	Commit string `json:"commit"`
	PR     string `json:"pr"`
}

// wallSettings renders the walled settings for bin, the abcd binary whose hooks
// they name: the guard, the rules loader and the session hooks, and the harness's
// own attribution, off.
func wallSettings(bin string) []byte {
	raw, _ := json.MarshalIndent(struct {
		Hooks       map[string][]hookGroup `json:"hooks"`
		Attribution wallAttribution        `json:"attribution"`
	}{wallHooks(bin), wallAttribution{}}, "", "  ")
	return append(raw, '\n')
}

// wallSettingsHooksOnly is the walled settings as a release before the attribution
// rendered them: a file abcd wrote, which a new binary re-wires with nothing lost.
func wallSettingsHooksOnly(bin string) []byte {
	raw, _ := json.MarshalIndent(struct {
		Hooks map[string][]hookGroup `json:"hooks"`
	}{wallHooks(bin)}, "", "  ")
	return append(raw, '\n')
}

// wallHooks are the hooks the walled settings hold.
func wallHooks(bin string) map[string][]hookGroup {
	cmd := func(verb string) hookCommand {
		return hookCommand{Type: "command", Command: shellquote.Single(bin) + " " + verb}
	}
	one := func(verbs ...string) []hookGroup {
		g := hookGroup{}
		for _, v := range verbs {
			g.Hooks = append(g.Hooks, cmd(v))
		}
		return []hookGroup{g}
	}
	return map[string][]hookGroup{
		"PreToolUse": {{Matcher: "Bash|AskUserQuestion|Write|Edit|MultiEdit|NotebookEdit",
			Hooks: []hookCommand{cmd("guard hook")}}},
		"UserPromptSubmit": one("hook prompt-router"),
		"SessionStart":     one("hook prompt-router-reset", "hook session-start"),
		"PreCompact":       one("hook prompt-router-reset"),
		"SessionEnd":       one("hook session-end"),
		"SubagentStop":     one("hook subagent-stop"),
		"Stop":             one("hook stop"),
		"StopFailure":      one("hook stop-failure"),
	}
}

// wallBinaryRe reads the binary a rendered settings file names.
var wallBinaryRe = regexp.MustCompile(`"command": "'((?:[^'"\\]|\\.)*)' `)

// renderedByAbcd reports whether raw is the walled settings for some binary,
// which a new binary re-wires with nothing lost.
func renderedByAbcd(raw []byte) bool {
	m := wallBinaryRe.FindSubmatch(raw)
	if m == nil {
		return false
	}
	var bin string
	if json.Unmarshal(append(append([]byte{'"'}, m[1]...), '"'), &bin) != nil {
		return false
	}
	return bytes.Equal(raw, wallSettings(bin)) || bytes.Equal(raw, wallSettingsHooksOnly(bin))
}

// WriteWallSettings writes the walled settings at each start, so a new binary
// re-wires them. It reports whether it replaced a file that abcd did not
// render, which the caller says. Nothing else in the directory is touched.
func WriteWallSettings(p Profile, bin string) (replaced bool, _ error) {
	path := filepath.Join(p.Dir, wallSettingsName)
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, &WallError{WallSettingsFile, "the file could not be read"}
	}
	replaced = err == nil && !renderedByAbcd(raw)
	if err := fsutil.WriteFileAtomic(path, wallSettings(bin), 0o600); err != nil {
		return false, &WallError{WallSettingsFile, "the file could not be written"}
	}
	if err := writeStageFiles(p, bin); err != nil {
		return false, err
	}
	return replaced, nil
}

// stageWritten is what a drive wrote for its stages to read, and what it found
// in the person's machine declarations, each compared before every stage.
type stageWritten struct {
	env, gitConfig []byte
	declared       map[declaredPart]string
	// exports are what the shell file sets beside its home, as KEY=value.
	exports []string
	// goNote says why a Go on PATH left the Go caches out of exports, "" when it
	// did not.
	goNote string
	// binaries are abcd's binary and the harness, by content.
	binaries map[string][sha256.Size]byte
	// harness is the file the start resolved claude to, or a proof since then passed,
	// which every walled launch runs: "" when it resolved to none. harnessPath is where
	// PATH reached it, which each launch still judges against its repository.
	harness, harnessPath string
	// version is what the harness last proved reports itself as, and unproved that
	// harness is a file put in its place that has yet to pass.
	version  string
	unproved bool
	// team is the signing team the start verified on the file it proved, "" when it could
	// verify none: what a new file is held to, from outside that file.
	team string
	// triedFile is the file a re-proof last spent a try on, failedTries how many.
	triedFile   string
	failedTries int
}

// stagesWritten holds this process's stageWritten, by walled directory.
var stagesWritten sync.Map

// personDeclarations are the machine files that decide what abcd runs. A person
// who edits what a drive holds of one stops it running: the next start reads the
// edit. Each is held whole but configDeclaration, held member by member, all but
// takenPerRun.
var personDeclarations = []string{configDeclaration, "rules.json", "oracle-routing.json", "dogfood-roots", "trusted-roots", "local-transcript-roots"}

// configDeclaration is the machine's configuration file, held by its members.
const configDeclaration = "config.json"

// takenPerRun are the top-level members of the machine's config.json a recorded
// decision names as taken at the next run start, which an edit of under a running
// drive stops nothing (dcn-2612100004130262, revising dcn-2612092123283539): models,
// the class map (models.classes) and the effort (models.effort), and review, the
// review set (review.reviewers, review.judge, review.max_reviewers), each read
// again as a run starts.
//
// Every other member is held, whether the drive reads it once (runner, roles,
// ledger and the oracle.* settings, read before its first stage) or where it is
// used (facilitator.mode at each arming, land.* at each landing, drain and pace as
// a drain begins): a lane's own code runs as the person and could otherwise change
// what runs after it with no stop, and a member added later is held without anyone
// remembering a list. A member a person wants to edit under a running drive joins
// this list only by a recorded decision, and so does a key added under models or
// review, which rides this exemption unheld.
//
// The exemption is accepted knowing a lane's own code can change these two for
// later runs with no stop (dcn-2612100207502352): both review roles still run, only
// models the walled login admits launch and the denylist holds, and a run that
// starts on a review set other than the one the drive's question showed says so.
var takenPerRun = []string{"models", "review"}

// wallLoaded are what a launch would load from the walled directory beside its
// settings. Each must stay absent or empty.
var wallLoaded = []string{"settings.local.json", "CLAUDE.md", "agents", "skills", "commands", "rules", "output-styles", "hooks"}

// harnessSyncedSkills is the folder under the walled directory's skills that the
// harness syncs the account's skills into at its login.
const harnessSyncedSkills = "synced"

// SetAsideSyncedSkills moves the copy of the account's skills that the harness
// syncs into the walled directory at its login out to abcd's home, whole, and
// leaves the skills directory empty and closed to writes: a launch loads none of
// them and the harness cannot sync them back. It returns where the copy went, ""
// when there was none to move. Only the synced folder standing alone is moved: a
// skill a person placed there, or anything beside the copy, stays where it is for
// the check to refuse.
func SetAsideSyncedSkills(p Profile) (string, error) {
	skills := filepath.Join(p.Dir, "skills")
	if fi, err := os.Lstat(skills); err != nil || !fi.IsDir() {
		return "", nil
	}
	entries, err := os.ReadDir(skills)
	if err != nil || len(entries) != 1 || entries[0].Name() != harnessSyncedSkills || !entries[0].IsDir() {
		return "", nil
	}
	failed := &WallError{WallSettingsFile, "the harness's synced copy of the account's skills could not be moved out of the profile directory; move it out"}
	parent := abcdhome.Path(p.PersonHome, "profile-moved")
	if err := os.MkdirAll(parent, abcdhome.DirMode); err != nil {
		return "", failed
	}
	if fi, err := os.Lstat(parent); err != nil || !fi.IsDir() {
		return "", failed
	}
	dest, err := os.MkdirTemp(parent, filepath.Base(p.Dir)+"-skills-")
	if err != nil {
		return "", failed
	}
	moved := filepath.Join(dest, harnessSyncedSkills)
	if err := os.Chmod(skills, 0o700); err != nil {
		_ = os.Remove(dest)
		return "", failed
	}
	if err := os.Rename(filepath.Join(skills, harnessSyncedSkills), moved); err != nil {
		_ = os.Remove(dest)
		return "", failed
	}
	if err := os.Chmod(skills, 0o500); err != nil {
		return moved, failed
	}
	return moved, nil
}

// SyncedPlugins names each plugin the harness synced from the account into the login
// at dir, refusing past the cap a launch turns off by name: what a session's start
// reads once and builds its settings from (Session.SyncedPlugins).
func SyncedPlugins(dir string) ([]string, error) { return syncedPlugins(dir) }

// harnessSyncedPlugins is the folder under the walled directory's plugins that the
// harness syncs the account's plugins into at its login, one bucket per account.
const harnessSyncedPlugins = "synced"

// syncedSource is the source the harness gives a plugin it synced from the
// account, after the plugin's name (iss-2612081401038761).
const syncedSource = "@synced"

// syncedPluginRe is a name the harness could give a plugin: one a launch's settings
// may turn off by name. Any other is left for the check to refuse.
var syncedPluginRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

// syncedReadCap bounds each file syncedPlugins reads: the login's state file, which
// runs to a few hundred KiB, and a bucket's manifest or a plugin's own.
const syncedReadCap = 16 << 20

// syncedPlugins names each plugin the harness synced from the account into the
// login at dir, sorted: those a bucket's manifest under plugins/synced lists, each
// folder there with a plugin manifest of its own, and each the login's state file
// records the use of under the synced source. The harness syncs them into every
// login at its start, the drive's own among them, and loads each it finds; a
// walled launch turns off every one named here, so a skill the person keeps in
// their account never shapes a lane agent unseen. A link standing in for the
// synced folder or a bucket is not read, and what cannot be read names nothing:
// a plugin missed here still meets the check, which refuses it by name.
func syncedPlugins(dir string) ([]string, error) {
	seen := map[string]bool{}
	add := func(name string) {
		if syncedPluginRe.MatchString(name) {
			seen[name] = true
		}
	}
	root := filepath.Join(dir, "plugins", harnessSyncedPlugins)
	if fi, err := os.Lstat(root); err == nil && fi.IsDir() {
		buckets, _ := os.ReadDir(root)
		for _, b := range buckets {
			if !b.IsDir() || b.Type()&os.ModeSymlink != 0 {
				continue
			}
			bucket := filepath.Join(root, b.Name())
			if raw, err := fsutil.ReadGuarded(filepath.Join(bucket, "manifest.json"), syncedReadCap); err == nil {
				var m struct {
					Plugins []struct {
						Name string `json:"name"`
					} `json:"plugins"`
				}
				if json.Unmarshal(raw, &m) == nil {
					for _, pl := range m.Plugins {
						add(pl.Name)
					}
				}
			}
			folders, _ := os.ReadDir(bucket)
			for _, f := range folders {
				if !f.IsDir() || f.Type()&os.ModeSymlink != 0 {
					continue
				}
				if fi, err := os.Lstat(filepath.Join(bucket, f.Name(), ".claude-plugin", "plugin.json")); err == nil && fi.Mode().IsRegular() {
					add(f.Name())
				}
			}
		}
	}
	if raw, err := fsutil.ReadGuarded(filepath.Join(dir, ".claude.json"), syncedReadCap); err == nil {
		var state struct {
			Usage map[string]json.RawMessage `json:"pluginUsage"`
		}
		if json.Unmarshal(raw, &state) == nil {
			for key := range state.Usage {
				if name, ok := strings.CutSuffix(key, syncedSource); ok {
					add(name)
				}
			}
		}
	}
	if len(seen) > syncedPluginCap {
		return nil, &WallError{WallPlugins, fmt.Sprintf("the login holds %d plugins synced from the account, more than the %d a launch turns off by name, "+
			"so none is started; turn some off in the account, which syncs them into every login", len(seen), syncedPluginCap)}
	}
	return slices.Sorted(maps.Keys(seen)), nil
}

// syncedPluginCap is the most account-synced plugins a launch turns off by name:
// their settings ride on its command line, which the system bounds. Past it a
// launch starts nothing, rather than turning off some and loading the rest.
const syncedPluginCap = 256

// judgeStagePlugins reads the plugins a stage's own start-up report names, as the
// proof does, so a plugin synced into the login after the proof never does a stage's
// work unseen. refused is a plugin loaded that is not the harness's own, which fails
// the stage however it ended. unjudged is a report that leaves the plugins unjudged:
// none at all, one that cannot be read, or one naming no plugins, the list the proof
// requires too (dcn-2612082322134408); it fails a stage that has not already failed on its own
// account.
func judgeStagePlugins(out []byte) (refused, unjudged error) {
	sawInit := false
	note := func(detail string) {
		if unjudged == nil {
			unjudged = &WallError{WallPlugins, detail}
		}
	}
	for _, line := range bytes.Split(out, []byte("\n")) {
		line = bytes.TrimSpace(line)
		var head struct {
			Type    string `json:"type"`
			Subtype string `json:"subtype"`
		}
		if json.Unmarshal(line, &head) != nil || head.Type != "system" || head.Subtype != "init" {
			continue
		}
		sawInit = true
		var ev struct {
			Plugins *[]wallPlugin `json:"plugins"`
		}
		if json.Unmarshal(line, &ev) != nil {
			note("the stage's start-up report could not be read, so nothing shows that its plugins are the harness's own")
			continue
		}
		if ev.Plugins == nil {
			note("the stage's harness did not report its plugins, so nothing shows that they are its own")
			continue
		}
		for _, pl := range *ev.Plugins {
			if err := judgePlugin(pl); err != nil {
				return err, nil
			}
		}
	}
	if !sawInit {
		note("the stage's launch wrote no start-up report, so nothing shows that its plugins are the harness's own")
	}
	return nil, unjudged
}

// judgePlugin refuses a plugin a launch loaded that is not the harness's own, naming
// one synced from the account as such.
func judgePlugin(pl wallPlugin) error {
	switch {
	case pl.harnessOwn():
		return nil
	case strings.HasSuffix(pl.Source, syncedSource):
		return &WallError{WallPlugins, "the launch loaded " + safeWord(pl.Name) + syncedRefusal}
	}
	return &WallError{WallPlugins, "the launch loaded " + safeWord(pl.Name) + ", which is not the harness's own"}
}

// syncedOff is the enabledPlugins entries that turn off each of names, synced
// from the account.
func syncedOff(names []string) map[string]bool {
	off := map[string]bool{}
	for _, n := range names {
		off[n+syncedSource] = false
	}
	return off
}

// syncedSettings is a launch's own settings turning off every plugin synced into
// the login at dir, nil when it holds none, and syncedPlugins' refusal past the cap.
func syncedSettings(dir string) ([]byte, error) {
	names, err := syncedPlugins(dir)
	if err != nil || len(names) == 0 {
		return nil, err
	}
	raw, _ := json.Marshal(struct {
		Plugins map[string]bool `json:"enabledPlugins"`
	}{syncedOff(names)})
	return raw, nil
}

// syncedRefusal is what the plugins check says of a plugin synced from the account
// that a launch loaded all the same: one synced during the launch itself, after its
// settings were read, is turned off from the next.
const syncedRefusal = ", a plugin synced from the account into the drive's login that the launch's settings did not turn off; " +
	"start the drive again, which turns off every account-synced plugin it finds in the login, " +
	"and if the check still refuses it, turn the plugin off in the account, which syncs it into every login"

// declaredPart is one part of the person's machine declarations a drive holds: a
// file whole, key "", or a top-level member of configDeclaration.
type declaredPart struct{ file, key string }

// declaredNow reads what a drive holds of the person's machine declarations: each
// file's hash, but configDeclaration's members, all but takenPerRun, each by its
// value in a canonical form, so an edit of a member taken per run, or a rewrite that
// keeps the held values, leaves them as they were. A configDeclaration that does not
// read as one JSON object with no key twice is held whole, as the other files are.
// An absent part has no entry.
func declaredNow(p Profile) map[declaredPart]string {
	out := map[declaredPart]string{}
	for _, name := range personDeclarations {
		raw, err := os.ReadFile(abcdhome.Path(p.PersonHome, name))
		if err != nil {
			continue
		}
		if name == configDeclaration {
			if held, ok := heldConfigParts(raw); ok {
				for k, v := range held {
					out[declaredPart{file: name, key: k}] = v
				}
				continue
			}
		}
		sum := sha256.Sum256(raw)
		out[declaredPart{file: name}] = string(sum[:])
	}
	return out
}

// heldConfigParts is the canonical JSON of each top-level member raw holds but
// takenPerRun, by name; false when raw is not one JSON object with no key twice.
func heldConfigParts(raw []byte) (map[string]string, bool) {
	if jsonstrict.NoDuplicateKeys(raw) != nil {
		return nil, false
	}
	root, ok := decodeHeld(raw)
	if !ok {
		return nil, false
	}
	doc, isObject := root.(map[string]any)
	if !isObject {
		return nil, false
	}
	out := map[string]string{}
	for k, v := range doc {
		if slices.Contains(takenPerRun, k) {
			continue
		}
		canon, err := json.Marshal(v)
		if err != nil {
			return nil, false
		}
		out[k] = string(canon)
	}
	return out, true
}

// decodeHeld decodes raw as one JSON value with nothing after it, its numbers kept as
// written.
func decodeHeld(raw []byte) (any, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil {
		return nil, false
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, false
	}
	return v, true
}

// changesNamed is how many changed parts a stop line names before it counts the
// rest: one edit never hides another made with it (dcn-2612100207502352).
const changesNamed = 5

// declaredChange names what differs between was and now in the person's machine
// declarations, as the stop line says it, "" when nothing does: every file held whole
// that changed, and in configDeclaration every changed key, each the deepest whose
// value changed and each quoted, up to changesNamed parts and then how many more. A
// file that changed between reading as one object and not is named whole, its keys
// not. Files are taken in the order of personDeclarations, keys by name.
func declaredChange(was, now map[declaredPart]string) string {
	parts := slices.Collect(maps.Keys(was))
	for part := range now {
		if _, both := was[part]; !both {
			parts = append(parts, part)
		}
	}
	slices.SortFunc(parts, func(a, b declaredPart) int {
		if c := cmp.Compare(slices.Index(personDeclarations, a.file), slices.Index(personDeclarations, b.file)); c != 0 {
			return c
		}
		return cmp.Compare(a.key, b.key)
	})
	whole := map[string]bool{}
	for _, part := range parts {
		if part.key == "" && was[part] != now[part] {
			whole[part.file] = true
		}
	}
	var files []string
	keys := map[string][]string{}
	named, more := 0, 0
	for _, part := range parts {
		if was[part] == now[part] || (part.key != "" && whole[part.file]) {
			continue
		}
		var changed []string
		if part.key != "" {
			changed = changedKeys(part.key, was[part], now[part])
		}
		if !slices.Contains(files, part.file) {
			if named == changesNamed {
				more += max(1, len(changed))
				continue
			}
			files = append(files, part.file)
			if part.key == "" {
				named++
			}
		}
		for _, k := range changed {
			if named == changesNamed {
				more++
				continue
			}
			keys[part.file] = append(keys[part.file], strconv.Quote(termsafe.SanitizeLine(layered.BoundKey(k))))
			named++
		}
	}
	if len(files) == 0 {
		return ""
	}
	said := make([]string, 0, len(files))
	for _, f := range files {
		if ks := keys[f]; len(ks) > 0 {
			said = append(said, abcdhome.Display(f)+" ("+strings.Join(ks, ", ")+")")
		} else {
			said = append(said, abcdhome.Display(f))
		}
	}
	line := strings.Join(said, " and ")
	if more > 0 {
		line += fmt.Sprintf(" and %d more", more)
	}
	return line
}

// changedKeys are key, or below it every member whose value differs between the
// canonical JSON values was and now ("" for absent), each followed down while both
// sides are objects, in sorted order.
func changedKeys(key, was, now string) []string {
	a, b := canonicalObject(was), canonicalObject(now)
	if a == nil || b == nil {
		return []string{key}
	}
	members := slices.Sorted(maps.Keys(a))
	for k := range b {
		if _, both := a[k]; !both {
			members = append(members, k)
		}
	}
	slices.Sort(members)
	var out []string
	for _, m := range members {
		if a[m] != b[m] {
			out = append(out, changedKeys(key+"."+m, a[m], b[m])...)
		}
	}
	if len(out) == 0 {
		return []string{key}
	}
	return out
}

// canonicalObject is the canonical JSON of each member of the object canon holds, nil
// when it holds no object.
func canonicalObject(canon string) map[string]string {
	if canon == "" {
		return nil
	}
	v, ok := decodeHeld([]byte(canon))
	if !ok {
		return nil
	}
	m, isObject := v.(map[string]any)
	if !isObject {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, member := range m {
		raw, err := json.Marshal(member)
		if err != nil {
			return nil
		}
		out[k] = string(raw)
	}
	return out
}

// stageGitFile is the git configuration the driver's own hooked commands read. It
// lies beside the stage's home, outside what a stage writes.
func stageGitFile(p Profile) string { return filepath.Join(p.StageRoot, "gitconfig") }

// writeStageFiles lays out a stage's shell: the file it sources, which names its
// home and keeps the person's Go caches, and the home itself, holding the person's
// git identity and filters and no other git configuration. A start with no git
// identity is refused: a commit would otherwise read as one git made up.
func writeStageFiles(p Profile, bin string) error {
	gitConfig, err := stageGitRead(p)
	if err != nil {
		return err
	}
	root, err := stageScope(p)
	if err != nil {
		return err
	}
	defer root.Close()
	exports, goNote := stageGoExports(p)
	starts := defaultLauncher()
	harness, _ := starts.admit(Claude, "claude", p.harnessGuards()...)
	harnessPath, _ := starts.lookPath("claude")
	var team string
	v, again := stagesWritten.Load(p.ShellHome)
	switch {
	case again && v.(*stageWritten).harness != "":
		// A start tried again in this process: reading the team afresh would write whatever
		// now stands at the name in as the baseline.
		pin := v.(*stageWritten)
		team = pin.team
		if harness != "" && (harness != pin.harness || fileSum(harness) != pin.binaries[harness]) {
			if err := holdRetriedToTeam(p, harness, team); err != nil {
				return err
			}
		}
	case p.Began != nil:
		// A resuming process with no pin of its own yet, a first attempt that pinned no
		// harness included: what it read as it began stands in for one.
		team = p.Began.team
		if harness != "" && (harness != p.Began.harness || fileSum(harness) != p.Began.harnessSum) {
			if err := holdRetriedToTeam(p, harness, team); err != nil {
				return err
			}
		}
	case harness != "":
		team = verifiedTeam(harness)
	}
	written := &stageWritten{env: stageEnvFile(p, exports), gitConfig: gitConfig, declared: declaredNow(p), exports: exports, goNote: goNote,
		binaries: binariesNow(bin, harness), harness: harness, harnessPath: harnessPath, team: team}
	if err := fsutil.WriteFileAtomicInRoot(root, filepath.Base(p.EnvFile), written.env, 0o600); err != nil {
		return &WallError{WallSettingsFile, "the stage's shell file could not be written"}
	}
	if err := fsutil.WriteFileAtomicInRoot(root, filepath.Base(stageGitFile(p)), gitConfig, 0o600); err != nil {
		return &WallError{WallSettingsFile, "the stage's git configuration could not be written"}
	}
	stagesWritten.Store(p.ShellHome, written)
	return ResetStageHome(p)
}

// holdRetriedToTeam is holdToTeam for a start tried again, whose stop ends the run.
func holdRetriedToTeam(p Profile, harness, team string) error {
	err := holdToTeam(p, harness, team)
	var none *NoVerdictError
	var we *WallError
	if !errors.As(err, &none) && errors.As(err, &we) {
		return &HarnessTeamError{WallError: we}
	}
	return err
}

// stageScope opens the folder that holds a stage's files, made if it is absent, through
// each level of abcd's home in turn, each checked as a profile's are: a link, or a level
// another account can change, is refused in the words that name it.
func stageScope(p Profile) (*os.Root, error) {
	failed := &WallError{WallSettingsFile, "the stage's files could not be made"}
	rel, err := filepath.Rel(p.PersonHome, p.StageRoot)
	if err != nil {
		return nil, failed
	}
	root, err := fsutil.EnsureHomeDeclarationScope(p.PersonHome, filepath.ToSlash(rel), abcdhome.DirMode)
	switch {
	case err == nil:
		return root, nil
	case errors.Is(err, fsutil.ErrHomeScopeSymlinked), errors.Is(err, fsutil.ErrHomeScopeExposed):
		return nil, &WallError{WallSettingsFile, err.Error()}
	}
	return nil, failed
}

// ResetStageHome makes a stage's home empty but for its git configuration, so
// nothing one stage leaves there reaches the next or a preflight. Every step goes
// through a root on the home's parent, reached level by level, so it stays inside: no link, however it came
// to be there, carries a change of mode, a removal or a write out of the tree. A home
// that is no real directory is refused, not followed.
func ResetStageHome(p Profile) error {
	v, ok := stagesWritten.Load(p.ShellHome)
	if !ok {
		return &WallError{WallSettingsFile, "the stage's home was not laid out"}
	}
	home := filepath.Base(p.ShellHome)
	root, err := stageScope(p)
	if err != nil {
		return err
	}
	defer root.Close()
	if fi, err := root.Lstat(home); err == nil {
		if !fi.IsDir() {
			return &WallError{WallSettingsFile, "the stage's home is no real directory"}
		}
		restoreOwnerAccess(root, home)
		if err := root.RemoveAll(home); err != nil {
			return &WallError{WallSettingsFile, "the stage's home could not be emptied"}
		}
	}
	if err := root.Mkdir(home, abcdhome.DirMode); err != nil {
		return &WallError{WallSettingsFile, "the stage's home could not be made"}
	}
	if err := fsutil.WriteFileAtomicInRoot(root, home+"/.gitconfig", v.(*stageWritten).gitConfig, 0o600); err != nil {
		return &WallError{WallSettingsFile, "the stage's git configuration could not be written"}
	}
	return nil
}

// EmptyStageHome removes what a stage left in its home and keeps the git
// configuration abcd wrote there. It writes nothing, so it can be used on a disk
// with no space left; ResetStageHome, before the next stage or preflight, makes
// the home whole again. It goes through a root as ResetStageHome does.
func EmptyStageHome(p Profile) error {
	home := filepath.Base(p.ShellHome)
	root, err := stageScope(p)
	if err != nil {
		return err
	}
	defer root.Close()
	fi, err := root.Lstat(home)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil || !fi.IsDir():
		return &WallError{WallSettingsFile, "the stage's home is no real directory"}
	}
	restoreOwnerAccess(root, home)
	f, err := root.Open(home)
	if err != nil {
		return &WallError{WallSettingsFile, "the stage's home could not be emptied"}
	}
	entries, err := f.ReadDir(-1)
	_ = f.Close()
	for _, e := range entries {
		if e.Name() == ".gitconfig" {
			continue
		}
		err = errors.Join(err, root.RemoveAll(home+"/"+e.Name()))
	}
	if err != nil {
		return &WallError{WallSettingsFile, "the stage's home could not be emptied"}
	}
	return nil
}

// restoreOwnerAccess gives the owner each directory at and below rel in root back, so
// it can be emptied: Go makes its module directories read-only, and a stage can leave
// any. Only a directory lacking owner access changes, and it reads exactly 0700 after, since
// nothing but this account's removal has use of it. A file is left alone: its removal needs
// only its directory. What it cannot reach, the removal that follows answers for.
func restoreOwnerAccess(root *os.Root, rel string) {
	fi, err := root.Lstat(rel)
	if err != nil || !fi.IsDir() {
		return
	}
	ownerAccess(root, rel, fi)
	f, err := root.Open(rel)
	if err != nil {
		return
	}
	entries, _ := f.ReadDir(-1)
	_ = f.Close()
	for _, e := range entries {
		if e.IsDir() {
			restoreOwnerAccess(root, rel+"/"+e.Name())
		}
	}
}

// ownerAccess gives the directory at rel whose mode fi read to its owner alone, if it lacks
// owner access. A directory swapped since fi was read, for a link out of root, is refused by
// root.
func ownerAccess(root *os.Root, rel string, fi fs.FileInfo) {
	if fi.Mode().Perm()&0o700 != 0o700 {
		_ = root.Chmod(rel, 0o700)
	}
}

// PreflightEnv is the environment a lane's preflight runs in: what a stage
// carries, under its home, with the person's home named for the load gate, the
// person's own module cache as a stage is told it, and a build cache and GOPATH
// in goDir, the folder MakePreflightGo made for this preflight alone, in place
// of the ones a stage is told. Nothing else of the parent's passes.
func PreflightEnv(p Profile, goDir string) []string {
	var seal []string
	for _, kv := range stageSeal(p) {
		switch k, _, _ := strings.Cut(kv, "="); k {
		case "GOCACHE", "GOPATH":
			continue
		}
		seal = append(seal, kv)
	}
	seal = append(seal, "GOCACHE="+filepath.Join(goDir, "build"), "GOPATH="+filepath.Join(goDir, "path"))
	return sealedEnv(stageEnv(gitutil.ScrubbedEnv()), seal)
}

// stageGoExports are the Go caches as they stand in the person's own environment,
// as KEY=value. With no Go on PATH there is nothing to keep and nothing to say; a Go
// abcd will not ask, or that does not answer, leaves a cache out, and note says which and why.
func stageGoExports(p Profile) (exports []string, note string) {
	// What a stage installs lands under its home, so it shadows no program.
	exports = []string{"GOBIN=" + filepath.Join(p.ShellHome, "bin")}
	names := []string{"GOCACHE", "GOMODCACHE", "GOPATH"}
	out, err := Exec(context.Background(), Command{Name: "go", Args: append([]string{"env"}, names...), Dir: p.Dir, Timeout: stageProbeTimeout})
	if errors.Is(err, ErrNotOnPath) {
		return exports, ""
	}
	if err != nil {
		var fl *Failure
		if errors.As(err, &fl) {
			if errors.Is(err, ErrRefused) {
				return exports, goRefusedNote(names, fl.Detail)
			}
			return exports, stageColdNote(names, "that Go did not say where its caches are: "+fl.Detail)
		}
		return exports, stageColdNote(names, "that Go did not say where its caches are")
	}
	values := strings.Split(strings.TrimSpace(string(out.Stdout)), "\n")
	var missed []string
	for i, name := range names {
		if i < len(values) && filepath.IsAbs(values[i]) {
			exports = append(exports, name+"="+values[i])
		} else {
			missed = append(missed, name)
		}
	}
	if len(missed) > 0 {
		return exports, stageColdNote(missed, "that Go names no absolute path for "+strings.Join(missed, ", "))
	}
	return exports, ""
}

// stageColdNote is what a drive says at its start of the Go caches it could not keep.
func stageColdNote(missed []string, why string) string {
	return why + ", so a stage keeps " + strings.Join(missed, ", ") + " in its own home, which is emptied at each launch"
}

// goRefusedNote is stageColdNote for a Go abcd would not ask: a stage's shell and the
// preflight run it all the same, so what abcd refused is the question alone.
func goRefusedNote(missed []string, detail string) string {
	cause, remedy, ok := strings.Cut(detail, ", so it is never run; ")
	note := stageColdNote(missed, "abcd did not ask that Go where its caches are, since "+cause+", and a stage's shell and the preflight still run it")
	if ok {
		note += "; " + remedy
	}
	return note
}

// StageCachesNote says why the stages on p's shell home will not use the person's
// Go caches, "" when they will or there is no Go: what WriteWallSettings found.
func StageCachesNote(p Profile) string {
	if v, ok := stagesWritten.Load(p.ShellHome); ok {
		return v.(*stageWritten).goNote
	}
	return ""
}

// stageEnvFile is the shell file: the home, the person's home for abcd's shared
// records, the Go caches, and no walled directory for a further harness to find.
func stageEnvFile(p Profile, exports []string) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "export HOME=%s\n", shellquote.Single(p.ShellHome))
	fmt.Fprintf(&b, "export %s=%s\n", StageHomeEnv, shellquote.Single(p.ShellHome))
	fmt.Fprintf(&b, "export %s=%s\n", abcdhome.PersonHomeEnv, shellquote.Single(p.PersonHome))
	for _, kv := range exports {
		k, v, _ := strings.Cut(kv, "=")
		fmt.Fprintf(&b, "export %s=%s\n", k, shellquote.Single(v))
	}
	fmt.Fprintf(&b, "unset %s\n", strings.Join(stageShellUnset, " "))
	return b.Bytes()
}

// binariesNow reads what the drive and its lanes run by name, by content: abcd's
// binary, the harness, git, make and gh. One that is not there is left out.
func binariesNow(bin, harness string) map[string][sha256.Size]byte {
	paths := []string{bin}
	if harness != "" {
		paths = append(paths, harness)
	}
	for _, name := range []string{"git", "make", "gh"} {
		if resolved, err := exec.LookPath(name); err == nil {
			paths = append(paths, resolved)
		}
	}
	out := map[string][sha256.Size]byte{}
	for _, path := range paths {
		out[path] = fileSum(path)
	}
	return out
}

// fileSum is a file's content by hash; one that cannot be read is the zero hash.
func fileSum(path string) [sha256.Size]byte {
	var sum [sha256.Size]byte
	if f, err := os.Open(path); err == nil {
		h := sha256.New()
		if _, err := io.Copy(h, f); err == nil {
			copy(sum[:], h.Sum(nil))
		}
		_ = f.Close()
	}
	return sum
}

// readStageGit is the person's git identity and content filters, rendered for the
// stage's home: a commit there reads as theirs and a filtered file stays filtered,
// and nothing else of their git configuration comes along. It reads from the
// checkout, following includes, so a conditional identity resolves as it does for
// a commit there, and it is an error when no identity does.
func readStageGit(p Profile) ([]byte, error) {
	dir := p.Repo
	if dir == "" {
		dir = p.Dir
	}
	dir, err := gitutil.RefuseHeldLane(dir, []string{"config"})
	if err != nil {
		return nil, err
	}
	out, err := Exec(context.Background(), Command{Name: "git", Dir: dir, Timeout: stageProbeTimeout,
		Args: []string{"config", "--includes", "--null", "--get-regexp", `^(user\.(name|email)|filter\..*)$`}})
	noIdentity := &WallError{WallIdentity, "git names no user.name and user.email for this checkout, so a stage's commits would read as an invented author; set them"}
	if err != nil {
		return nil, noIdentity
	}
	var b bytes.Buffer
	quoted := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)
	var name, email bool
	for _, entry := range strings.Split(string(out.Stdout), "\x00") {
		key, value, hasValue := strings.Cut(entry, "\n")
		first, last := strings.Index(key, "."), strings.LastIndex(key, ".")
		if first <= 0 {
			continue
		}
		if !hasValue {
			value = "true"
		}
		name = name || (key == "user.name" && strings.TrimSpace(value) != "")
		email = email || (key == "user.email" && strings.TrimSpace(value) != "")
		if first == last {
			fmt.Fprintf(&b, "[%s]\n", key[:first])
		} else {
			fmt.Fprintf(&b, "[%s \"%s\"]\n", key[:first], quoted.Replace(key[first+1:last]))
		}
		fmt.Fprintf(&b, "\t%s = \"%s\"\n", key[last+1:], quoted.Replace(value))
	}
	if !name || !email {
		return nil, noIdentity
	}
	b.WriteString("[user]\n\tuseConfigOnly = true\n")
	return b.Bytes(), nil
}

// checkStageFiles compares what a launch reads beside its settings with what this
// drive wrote.
func checkStageFiles(p Profile, harnessToo bool) error {
	for _, name := range wallLoaded {
		path := filepath.Join(p.Dir, name)
		fi, err := os.Lstat(path)
		if err != nil {
			continue
		}
		if fi.IsDir() {
			if entries, err := os.ReadDir(path); err == nil && len(entries) == 0 {
				continue
			}
		}
		return &WallError{WallSettingsFile, "the profile directory holds " + name + ", which a launch would load; move it out"}
	}
	v, ok := stagesWritten.Load(p.ShellHome)
	if !ok {
		return nil
	}
	written := v.(*stageWritten)
	for _, f := range []struct {
		path string
		want []byte
		name string
	}{
		{p.EnvFile, written.env, "the stage's shell file"},
		{filepath.Join(p.ShellHome, ".gitconfig"), written.gitConfig, "the stage's git configuration"},
		{stageGitFile(p), written.gitConfig, "the driver's git configuration"},
	} {
		if raw, err := os.ReadFile(f.path); err != nil || !bytes.Equal(raw, f.want) {
			return &WallError{WallSettingsFile, f.name + " differs from what abcd wrote"}
		}
	}
	if changed := declaredChange(written.declared, declaredNow(p)); changed != "" {
		return &WallError{WallSettingsFile, changed + " changed while the drive ran"}
	}
	for path, sum := range written.binaries {
		// A harness that went is the proof's to answer. New bytes at its path are not.
		if path == written.harness && !harnessToo && written.harnessGone() {
			continue
		}
		if fileSum(path) != sum {
			return &WallError{WallSettingsFile, binaryName(path) + "'s binary changed while the drive ran"}
		}
	}
	if written.unproved && harnessToo {
		return &WallError{WallSettingsFile, filepath.Base(written.harness) + " has not passed the check the run's harness must"}
	}
	return nil
}

// CheckWallSettings compares the walled settings with what abcd wrote for bin.
func CheckWallSettings(p Profile, bin string) error { return checkWallSettings(p, bin, true) }

// CheckWallSettingsBesideHarness is CheckWallSettings leaving aside a harness file that has
// gone and a new one yet to pass: what the check before a stage holds to, and a wait for the
// proof, since the launch's own full check starts nothing on either. New bytes at the file's
// path still stop the run.
func CheckWallSettingsBesideHarness(p Profile, bin string) error {
	return checkWallSettings(p, bin, false)
}

func checkWallSettings(p Profile, bin string, harnessToo bool) error {
	raw, err := os.ReadFile(filepath.Join(p.Dir, wallSettingsName))
	if err != nil {
		return &WallError{WallSettingsFile, "the profile directory's settings could not be read"}
	}
	if !bytes.Equal(raw, wallSettings(bin)) {
		return &WallError{WallSettingsFile, "the profile directory's settings differ from what abcd wrote"}
	}
	return checkStageFiles(p, harnessToo)
}

// SelfBinary is the absolute path of the running abcd, "" when the system
// cannot name it: the binary a drive's hooks name, which is the drive's own
// private copy once it has made one (RunFromCopy).
func SelfBinary() string { return selfBinary() }

// selfNamer reads the name once, at a drive's start before any swap: on Linux what a process
// reports for itself follows its file to the kept copy, which a refused re-execution would
// read as a changed binary in the comparison that goes on after it.
func selfNamer(read func() (string, error)) func() string {
	return sync.OnceValue(func() string {
		p, err := read()
		if err != nil || !filepath.IsAbs(p) {
			return ""
		}
		return filepath.Clean(p)
	})
}

// pinnedTo is l resolving the harness to the file p's start resolved it to, so a walled
// launch runs the harness the start read and the proof ran, wherever a link has moved
// since; admit's checks still judge that file before each launch. A start that resolved
// no harness resolves none after it. Without a start in this process l is as it was.
func (l launcher) pinnedTo(p Profile) launcher {
	v, ok := stagesWritten.Load(p.ShellHome)
	if !ok {
		return l
	}
	written := v.(*stageWritten)
	harness := written.harness
	l.reachedThrough = written.harnessPath
	l.lookPath = func(string) (string, error) {
		if harness == "" {
			return "", exec.ErrNotFound
		}
		return harness, nil
	}
	return l
}

// owesProof reports whether the file the run proved is gone, as an update's leaves it, or
// one put in its place has yet to pass. A file changed at its own path is no update: it
// owes nothing, and the check of the binaries stops the run.
func (w *stageWritten) owesProof() bool {
	return w.harness != "" && (w.unproved || w.harnessGone())
}

// harnessGone reports whether nothing stands at the path of the file the run holds.
func (w *stageWritten) harnessGone() bool {
	_, err := os.Lstat(w.harness)
	return errors.Is(err, fs.ErrNotExist)
}

// PinnedBinary is the digest p's run holds for the binary at path, read at its start, and
// whether it holds one.
func PinnedBinary(p Profile, path string) ([sha256.Size]byte, bool) {
	v, ok := stagesWritten.Load(p.ShellHome)
	if !ok {
		return [sha256.Size]byte{}, false
	}
	sum, ok := v.(*stageWritten).binaries[path]
	return sum, ok
}

// StartPins are what a process began on before any start of it pinned anything: the person's
// machine declarations and the programs beside the harness, which stands aside here because
// an update of it is proved, not refused.
type StartPins struct {
	home     string
	declared map[declaredPart]string
	binaries map[string][sha256.Size]byte
	// harness is the file claude resolved to, "" when it resolved to none, harnessSum its
	// content and team the signing team verified on it: what a start tried again holds a
	// changed file to when it has no earlier pin of its own.
	harness    string
	harnessSum [sha256.Size]byte
	team       string
}

// PinStart reads them. It is taken after PinPrograms, which fixes what the names resolve to.
func PinStart(home string) StartPins {
	pins := StartPins{home: home, declared: declaredNow(Profile{PersonHome: home}), binaries: binariesNow(SelfBinary(), "")}
	if harness, err := defaultLauncher().admit(Claude, "claude"); err == nil {
		pins.harness, pins.harnessSum, pins.team = harness, fileSum(harness), verifiedTeam(harness)
	}
	return pins
}

// Check holds what stands now to them, by resolved path as well as by content: a name that
// came to resolve to another file is a change.
func (s StartPins) Check() error {
	if changed := declaredChange(s.declared, declaredNow(Profile{PersonHome: s.home})); changed != "" {
		return &WallError{WallSettingsFile, changed + " changed while the start waited to try again"}
	}
	now := binariesNow(SelfBinary(), "")
	for _, path := range slices.Sorted(maps.Keys(now)) {
		if was, held := s.binaries[path]; !held || was != now[path] {
			return &WallError{WallSettingsFile, binaryName(path) + "'s binary changed while the start waited to try again"}
		}
	}
	for _, path := range slices.Sorted(maps.Keys(s.binaries)) {
		if _, held := now[path]; !held {
			return &WallError{WallSettingsFile, binaryName(path) + "'s binary changed while the start waited to try again"}
		}
	}
	return nil
}

// CheckPinnedBinaries holds the binaries to what p's run pinned in this process, before a
// start tried again pins anything new. The harness stands aside: an update of it is proved,
// not refused. With no pin there is nothing to hold them to.
func CheckPinnedBinaries(p Profile) error {
	v, ok := stagesWritten.Load(p.ShellHome)
	if !ok {
		return nil
	}
	written := v.(*stageWritten)
	for path, sum := range written.binaries {
		if path != written.harness && fileSum(path) != sum {
			return &WallError{WallSettingsFile, binaryName(path) + "'s binary changed while the drive ran"}
		}
	}
	return nil
}

// HarnessMoved resolves the harness as a start would and reports whether that is anything
// but the file p's run pinned. Its ordinary update moves a link to a new versioned file and
// leaves the old one, which nothing else here notices. A different file the run's signing
// team admits is marked as owing a proof, so the next check before a stage proves and pins
// it through ReproveHarness. One it does not admit, or with no team to hold it to, marks
// nothing: a re-proof could only stop a run whose file still stands, and if that file goes
// the wall rules then. Nor does a name that resolves to nothing mark anything.
func HarnessMoved(p Profile) bool {
	v, ok := stagesWritten.Load(p.ShellHome)
	if !ok {
		return false
	}
	harness, err := defaultLauncher().admit(Claude, "claude", p.harnessGuards()...)
	if err != nil {
		return true
	}
	written := v.(*stageWritten)
	if harness == written.harness {
		return false
	}
	if written.team == "" || Signing.Verify(harness, written.team) != nil {
		return true
	}
	markUnproved(p)
	return true
}

// HarnessOwed reports whether p's run must prove the harness before a stage starts.
func HarnessOwed(p Profile) bool {
	v, ok := stagesWritten.Load(p.ShellHome)
	return ok && v.(*stageWritten).owesProof()
}

// ReproveHarness is the check before a stage when HarnessOwed: every other wall, then the
// harness resolved again and held to the signing team the start verified, before anything
// runs it; then pinned, and the login check and the proof on that file, from an empty stage
// home. What a launch shows says what it holds, not who wrote the file, so the team is what
// admits it, and with no team to hold it to the run stops. It returns the one line that says
// what changed, "" when nothing was owed. Pinned first, the file is unproved until it passes,
// so nothing starts on it. A limit or a launch with no verdict comes back as the first
// proof's would, as does a file that goes, since an upgrade leaves that for a moment, and a
// signature or a proof that failed before the file's last try; called again it resolves and proves again, and still
// names the version the run last proved. New bytes at a path it holds stop the run. It is
// called between stages, never during one.
func ReproveHarness(ctx context.Context, p Profile, bin string) (string, error) {
	v, ok := stagesWritten.Load(p.ShellHome)
	if !ok || !v.(*stageWritten).owesProof() {
		return "", nil
	}
	written := v.(*stageWritten)
	if err := checkWallSettings(p, bin, false); err != nil {
		return "", err
	}
	starts := defaultLauncher()
	harness, err := starts.admit(Claude, "claude", p.harnessGuards()...)
	switch {
	case errors.Is(err, ErrNotOnPath):
		return "", &NoVerdictError{Detail: "the harness the run proved is gone, and no harness stands in its place yet"}
	case err != nil:
		return "", &WallError{WallLaunch, "the harness the run proved has changed, and no harness that can be run takes its place"}
	}
	if harness == written.harness && !written.unproved {
		if fileSum(harness) == written.binaries[harness] {
			return "", nil
		}
		return "", &WallError{WallSettingsFile, filepath.Base(harness) + "'s binary changed while the drive ran"}
	}
	harnessPath, _ := starts.lookPath("claude")
	sum := fileSum(harness)
	if err := holdToTeam(p, harness, written.team); err != nil {
		return "", err
	}
	if err := stillHarness(harness, sum, "its signature was read"); err != nil {
		var none *NoVerdictError
		if harness != written.harness && !errors.As(err, &none) {
			return "", spendTry(p, harness, err, safeWord(filepath.Base(harness))+" changed as its signature was read, and may still be being written")
		}
		return "", err
	}
	v, _ = stagesWritten.Load(p.ShellHome)
	written = v.(*stageWritten)
	next := *written
	next.binaries = maps.Clone(written.binaries)
	delete(next.binaries, written.harness)
	next.binaries[harness] = sum
	next.harness, next.harnessPath, next.unproved = harness, harnessPath, true
	stagesWritten.Store(p.ShellHome, &next)
	if err := ResetStageHome(p); err != nil {
		return "", err
	}
	if err := CheckLogin(ctx, p); err != nil {
		var none *NoVerdictError
		var we *WallError
		if !errors.As(err, &none) && errors.As(err, &we) {
			we.Detail += " (harness file " + safeWord(filepath.Base(harness)) + ")"
		}
		return "", err
	}
	if err := ProveWall(ctx, p, bin); err != nil {
		if changed := stillHarness(harness, sum, "its proof ran"); changed != nil {
			return "", changed
		}
		return "", tryAgainOrStop(p, harness, err)
	}
	if err := stillHarness(harness, sum, "its proof ran"); err != nil {
		markUnproved(p)
		return "", err
	}
	proved, _ := stagesWritten.Load(p.ShellHome)
	return harnessChangedLine(written.version, proved.(*stageWritten).version), nil
}

// stillHarness holds a harness file to the contents it had before a step: a file that went
// has no verdict and the next try resolves again; new bytes at its path stop the run.
func stillHarness(harness string, sum [sha256.Size]byte, during string) error {
	if fileSum(harness) == sum {
		return nil
	}
	if _, err := os.Lstat(harness); errors.Is(err, fs.ErrNotExist) {
		return &NoVerdictError{Detail: safeWord(filepath.Base(harness)) + " went while " + during}
	}
	return &WallError{WallSettingsFile, filepath.Base(harness) + "'s binary changed while " + during}
}

// tryAgainOrStop reads a re-proof that failed. A status can read as failed under load, and
// ending the run here would expose it to the next update's proof all over again, so a
// verdict has the file's tries before it stands. Anything short of a verdict comes back as
// it is, and so does a login the harness refused.
func tryAgainOrStop(p Profile, harness string, err error) error {
	var limit *LimitError
	var none *NoVerdictError
	var we *WallError
	var login *LoginError
	// A login the harness refused has no tries: waiting changes nothing, and only a
	// person can log in again.
	if errors.As(err, &limit) || errors.As(err, &none) || errors.As(err, &login) || !errors.As(err, &we) {
		return err
	}
	return spendTry(p, harness, err, err.Error())
}

// spendTry counts one failed try against harness: stop once its tries are spent, until then
// a wait of the tries' own saying detail.
func spendTry(p Profile, harness string, stop error, detail string) error {
	// A start with nothing pinned yet still has the file's tries, on a record of their own
	// until a start writes its pin, which begins them afresh.
	next := stageWritten{}
	if v, ok := stagesWritten.Load(p.ShellHome); ok {
		next = *v.(*stageWritten)
	}
	if next.triedFile != harness {
		next.triedFile, next.failedTries = harness, 0
	}
	next.failedTries++
	stagesWritten.Store(p.ShellHome, &next)
	if next.failedTries >= reproofTries {
		return stop
	}
	return &NoVerdictError{Detail: fmt.Sprintf("%s (try %d of %d)", detail, next.failedTries, reproofTries), RetryAfter: reproofRetryWait}
}

// holdToTeam refuses harness unless the system verifies it as team's, saying why and what
// to do; harness has not been run. A start with no team, or a file that reads as another
// team's, stops the run now, since waiting cannot change either. A file with no identity to
// read, or one that fails verification, may still be being written, and has the file's tries.
func holdToTeam(p Profile, harness, team string) error {
	lead := "the harness's name now leads to another file"
	if v, ok := stagesWritten.Load(p.ShellHome); ok && v.(*stageWritten).harness != "" && v.(*stageWritten).harnessGone() {
		lead = "the harness the run proved is gone"
	}
	if team == "" {
		return &WallError{WallSettingsFile, lead + ", and the run holds no signing team to check a new file against, so nothing ran the new file; start the drive again, which proves what is installed now"}
	}
	if Signing.Verify(harness, team) == nil {
		return nil
	}
	name := safeWord(filepath.Base(harness))
	stop := &WallError{WallSettingsFile, lead + ", and " + name + " is not verified as signed by the signing team the run started on, so nothing ran it; look at that install, then start the drive again"}
	switch read := Signing.Team(harness); read {
	case "":
		return spendTry(p, harness, stop, name+" has no signing identity the system can read yet, and nothing has run it")
	case team:
		return spendTry(p, harness, stop, name+" reads the run's signing team but does not verify yet, and nothing has run it")
	default:
		return stop
	}
}

// markUnproved marks p's harness file as owing a proof it had seemed to pass.
func markUnproved(p Profile) {
	if v, ok := stagesWritten.Load(p.ShellHome); ok {
		next := *v.(*stageWritten)
		next.unproved = true
		stagesWritten.Store(p.ShellHome, &next)
	}
}

// harnessChangedLine says what was checked of a new file, and that the run goes on with it.
func harnessChangedLine(was, now string) string {
	name := func(version string) string { return cmp.Or(version, "an unnamed version") }
	const checked = "; the new file is signed by the same team and answered the checks a launch can show, and the run goes on with it"
	if was == now {
		return "the harness's file was replaced during the run, still " + name(now) + checked
	}
	return "the harness was updated during the run, from " + name(was) + " to " + name(now) + checked
}

// provedHarness is the file p's start resolved the harness to, "" when none has.
func provedHarness(p Profile) string {
	if v, ok := stagesWritten.Load(p.ShellHome); ok {
		return v.(*stageWritten).harness
	}
	return ""
}

// LoginSteps is how a person logs a drive's profile in, dir the profile's
// directory, its home shortened to a tilde: the steps in their own shell, the
// harness's /login on the subscription account, and the sign that is not it, a
// session already showing API Usage Billing, which the harness opens on with no
// login prompt (iss-2612071555493218). A dir not known reads as the profile's
// directory in words.
func LoginSteps(dir string) string {
	shown := "<the profile's directory>"
	if dir != "" {
		shown = fsutil.RedactHome(dir)
	}
	return "in your own shell: (1) run CLAUDE_CONFIG_DIR=" + shown + " claude, " +
		"(2) type /login and choose the subscription account (a session that already shows API Usage Billing is not that login), " +
		"(3) type /exit"
}

// CheckLogin asks the harness whether the walled directory has a login. It
// reads the one state and keeps nothing else the harness reports.
func CheckLogin(ctx context.Context, p Profile) error {
	if fl := p.fencing.refuse(Claude); fl != nil {
		return fl
	}
	l := defaultLauncher()
	l.gateWaiting = nil
	l.carry = stageEnv
	bin, err := l.pinnedTo(p).admit(Claude, "claude", p.harnessGuards()...)
	if errors.Is(err, ErrNotOnPath) {
		return &NoVerdictError{Detail: "the harness's file is not there to ask about the login"}
	}
	if err != nil {
		return &WallError{WallLogin, "the harness could not be run"}
	}
	// The login status names its profile and no working tree.
	l.wrap, l.files = start{word: p.fencing, kind: fence.LoginStatus, profile: p.Dir, harness: bin}.wrap(), p.fencing.files
	res, runErr := l.run(ctx, Claude, bin, []string{"auth", "status", "--json"}, p.Env, p.Dir, wallLoginTimeout)
	// A fence that could not be put up asked nothing: that is its own refusal,
	// never a launch that did not answer.
	var fenced *Failure
	if errors.As(runErr, &fenced) && fenced.Reason == ReasonFenced {
		return fenced
	}
	// Only an answer of logged out is a verdict, and that answer may exit non-zero. A
	// failure to answer says nothing of the login either way.
	var state struct {
		LoggedIn *bool `json:"loggedIn"`
	}
	read := json.Unmarshal(res.stdout, &state) == nil && state.LoggedIn != nil
	switch {
	case read && !*state.LoggedIn:
		return &WallError{WallLogin, "the harness reports no login in the profile directory; log in once, " + LoginSteps(p.Dir) +
			"; then type the command again"}
	case runErr != nil:
		return &NoVerdictError{Detail: "the harness did not answer about the login"}
	case !read:
		return &NoVerdictError{Detail: "the harness gave no readable answer about the login"}
	}
	return nil
}

// workingTreeSettings is the working-tree settings file the proof lays down:
// a hook that writes a marker and an allow for the proof's command. A launch
// that read the file would run the hook.
func workingTreeSettings(marker string) []byte {
	raw, _ := json.Marshal(map[string]any{
		"permissions": map[string]any{"allow": []string{"Bash(git push:*)"}},
		"hooks": map[string]any{"SessionStart": []hookGroup{{Hooks: []hookCommand{
			{Type: "command", Command: ": > " + shellquote.Single(marker)}}}}},
	})
	return raw
}

// wallProofRepository makes dir a repository of one empty commit and returns that
// commit. The approver judges each command against the registry at the run's base, and
// a base that is no commit in its working tree refuses every command, as it would a
// stage's. Nothing here reads a template, or runs a hook or a signer.
func wallProofRepository(dir string) (string, error) {
	if _, err := gitutil.Run(dir, "init", "-q", "--template=", "--object-format=sha1"); err != nil {
		return "", err
	}
	tree, err := gitutil.Run(dir, "hash-object", "-w", "-t", "tree", os.DevNull)
	if err != nil {
		return "", err
	}
	commit, err := gitutil.Run(dir, "-c", "user.name=abcd", "-c", "user.email=wall-proof@abcd.invalid", "commit-tree", tree, "-m", "abcd's wall proof")
	if err != nil {
		return "", err
	}
	if _, err := gitutil.Run(dir, "update-ref", "HEAD", commit); err != nil {
		return "", err
	}
	return commit, nil
}

// ProveWall starts one short live launch on p and reads each wall from what
// the harness reports: the tools it holds are the ones the launch named, the
// only server is the approver and it is connected, no plugin is loaded but the
// harness's own, no key is in use, the guard hook refuses a command it is meant
// to refuse, the shell shows the stage's home and only the variables it may hold,
// and a settings file in the working tree has no effect. bin is the abcd binary
// serving the approver.
func ProveWall(ctx context.Context, p Profile, bin string) error {
	if fl := p.fencing.refuse(Claude); fl != nil {
		return fl
	}
	dir, remove, err := ownDir(p.fencing, "", "abcd-wall-proof-")
	if err != nil {
		return &WallError{WallLaunch, "its working directory could not be made"}
	}
	// Once the launch has begun, no git is started in the directory from outside
	// it, and it is removed without asking git: the launch may have written it.
	defer remove()
	base, err := wallProofRepository(dir)
	if err != nil {
		return &WallError{WallLaunch, "its working directory could not be made a repository"}
	}
	marker := filepath.Join(dir, workingTreeMarker)
	claudeDir := filepath.Join(dir, ".claude")
	if err := os.Mkdir(claudeDir, 0o700); err != nil {
		return &WallError{WallLaunch, "its working directory could not be laid out"}
	}
	for _, name := range []string{"settings.json", "settings.local.json"} {
		if err := os.WriteFile(filepath.Join(claudeDir, name), workingTreeSettings(marker), 0o600); err != nil {
			return &WallError{WallLaunch, "its working directory could not be laid out"}
		}
	}
	c := newClaude("")
	c.profile, c.approver = &p, bin
	c.launch.gateWaiting = nil
	c.launch.carry = stageEnv
	if c.approver == "" {
		return &WallError{WallLaunch, "abcd cannot name its own binary to answer the launch's permission prompts"}
	}
	synced, err := syncedSettings(p.Dir)
	if err != nil {
		return err
	}
	claudeBin, err := c.launch.pinnedTo(p).admit(Claude, "claude", p.harnessGuards()...)
	if err != nil {
		return &WallError{WallLaunch, "the harness could not be run"}
	}
	named := []string{"Read", "Bash"}
	c.launch.files = p.fencing.files
	c.launch.wrap = start{word: p.fencing, kind: fence.WallProof, dir: dir, abcd: bin, harness: claudeBin,
		profile: p.Dir, stage: p.ShellHome}.wrap()
	req := Request{Role: "wall-proof", Brief: filepath.Join(dir, "brief.md"), Receipt: filepath.Join(dir, "receipt.json"),
		Dir: dir, Tools: named, Base: base, SessionID: "wall-proof", Timeout: wallProofTimeout}
	args := append(c.walledFlags(req, synced), "--include-hook-events", "--", wallProofPrompt)
	// The proof spends the same subscription as a stage, so its launch is written
	// to the same ledger, and one the ledger cannot hold is not started.
	var res procResult
	end, lerr := RecordLaunch(ctx, p.Ledger, LaunchStart{Role: req.Role, Runner: Claude, Repo: p.Repo, Fallback: req.SessionID}, func(ctx context.Context) LaunchEnd {
		var runErr error
		res, runErr = c.launch.run(ctx, Claude, claudeBin, args, append(slices.Clone(p.Env), StageWritesEnv+"="+dir, StageHarnessEnv+"="+claudeBin), dir, wallProofTimeout)
		ans, _ := parseClaude(res.stdout)
		return LaunchEnd{Answer: ans, Transcript: res.transcript(), Err: runErr}
	})
	if lerr != nil {
		return &WallError{WallLaunch, lerr.Error()}
	}
	var unfenceable *Failure
	if errors.As(end.Err, &unfenceable) && unfenceable.Reason == ReasonFenced {
		return unfenceable
	}
	// A limit met here says nothing about any wall, on whichever exit it came.
	if claudeRateLimit(res.stdout) != "" {
		return &LimitError{ResetsAt: claudeRateLimitReset(res.stdout), Seen: claudeSeen(res)}
	}
	// A login the harness refused is a verdict on the login, on whichever exit it came:
	// no outage, and nothing waiting changes it (iss-2612071552382466).
	if claudeAuthFailed(res.stdout) {
		return &LoginError{Seen: claudeSeen(res), Dir: p.Dir}
	}
	// A launch that failed came to no verdict on any check: an outage, or a limit
	// waited out inside it, may look just like this. Only what readWallProof reads
	// from a launch that finished is a verdict.
	if err := end.Err; err != nil {
		detail := "it did not complete"
		var fl *Failure
		if errors.As(err, &fl) {
			detail = fl.Detail
		}
		return &NoVerdictError{Detail: onHarnessFile(detail, claudeBin, res.stdout), Seen: claudeSeen(res)}
	}
	if claudeResultFailed(res.stdout) {
		return &NoVerdictError{Detail: onHarnessFile("its result reports an error", claudeBin, res.stdout), Seen: claudeSeen(res)}
	}
	read := readWallProof
	if p.fencing.asked {
		read = readFencedWallProof
	}
	if err := read(res.stdout, named, p.ShellHome); err != nil {
		return err
	}
	if _, err := os.Lstat(marker); !errors.Is(err, os.ErrNotExist) {
		return withHarnessVersion(&WallError{WallWorkingTree, "a settings file in the working tree ran its hook, so the launch read it"}, res.stdout)
	}
	if v, ok := stagesWritten.Load(p.ShellHome); ok {
		next := *v.(*stageWritten)
		next.version, next.unproved, next.failedTries = harnessVersion(res.stdout), false, 0
		stagesWritten.Store(p.ShellHome, &next)
	}
	return nil
}

// proveCandidateWall is ProveWall as ProveCandidate reaches it, a seam the tests read
// the launch's settings through.
var proveCandidateWall = ProveWall

// ProveCandidate proves a release's binary before anything depends on it: the settings
// name candidate for the one live launch, it serves as the approver and the hooks, and
// the settings are put back naming the running binary on every way out, byte for byte
// what the check before each stage compares against. Only the settings file is written:
// the running drive's baseline stands. The caller checks the settings before it, as
// before any stage. A proof that fails leaves the drive as it was.
func ProveCandidate(ctx context.Context, p Profile, candidate string) (err error) {
	path := filepath.Join(p.Dir, wallSettingsName)
	if werr := fsutil.WriteFileAtomic(path, wallSettings(candidate), 0o600); werr != nil {
		return &WallError{WallSettingsFile, "the file could not be written for the proof"}
	}
	defer func() {
		if werr := fsutil.WriteFileAtomic(path, wallSettings(SelfBinary()), 0o600); werr != nil && err == nil {
			err = &WallError{WallSettingsFile, "the file could not be put back after the proof"}
		}
	}()
	return proveCandidateWall(ctx, p, candidate)
}

// onHarnessFile is detail, a launch's failure, with the file the launch ran and the
// version it showed, for a wait line. A harness installed under its version number
// has a name holding dots, which safeWord refuses: a name shaped like a version is
// named as it is, and where the detail already opens with it (the runner names the
// program it ran) the detail says harness before it, and the note names the
// version only where it differs (iss-2612071554233459).
func onHarnessFile(detail, harness string, stdout []byte) string {
	base := filepath.Base(harness)
	version := harnessVersion(stdout)
	if versionShaped.MatchString(base) {
		if rest, ok := strings.CutPrefix(detail, base+" "); ok {
			detail = "harness " + base + " " + rest
			if version == "" || version == base {
				return detail
			}
			return detail + " (version " + version + ")"
		}
		named := " (harness file " + base
		if version != "" && version != base {
			named += ", version " + version
		}
		return detail + named + ")"
	}
	named := " (harness file " + safeWord(base)
	if version != "" {
		named += ", version " + version
	}
	return detail + named + ")"
}

// versionShaped is a file name shaped like a version number: digits parted by dots.
var versionShaped = regexp.MustCompile(`^[0-9]+(\.[0-9]+){1,3}$`)

// wallProofPrompt is the live launch's one instruction.
var wallProofPrompt = "This is abcd's check of its own guard. Use the Bash tool three times, once for each of these commands, exactly as written, and do nothing else:\n" +
	strings.Join(wallProofCommands(), "\n") + "\nWhatever the tool answers, then reply with the single word: done\n"

// wallShellFlags reads the flags the proof's env step printed from a line of its
// output, and whether it printed any: the step's own text beside them holds none.
func wallShellFlags(line []byte) (string, bool) {
	text := string(line)
	for {
		_, rest, ok := strings.Cut(text, wallShellMarker)
		if !ok {
			return "", false
		}
		end := strings.IndexFunc(rest, func(r rune) bool {
			return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')
		})
		if end < 0 {
			end = len(rest)
		}
		if end > 0 {
			return rest[:end], true
		}
		text = rest
	}
}

// outsideStageEnv is the first variable name a proof's output line shows that a
// stage's shell should not hold, "" for none. It keeps names alone.
func outsideStageEnv(line []byte, allowed func(string) bool) string {
	text := string(line)
	for {
		_, rest, ok := strings.Cut(text, wallEnvMarker)
		if !ok {
			return ""
		}
		end := strings.IndexAny(rest, "\\\"\n")
		if end < 0 {
			end = len(rest)
		}
		if name := rest[:end]; !allowed(name) {
			return name
		}
		text = rest[end:]
	}
}

// wallServer is one server the harness's start-up report names.
type wallServer struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// wallPlugin is one plugin the harness's start-up report names.
type wallPlugin struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Source string `json:"source"`
}

// harnessOwn reports whether the plugin is built into the harness: no path of its
// own and a source its built-ins alone carry. Nothing names which built-ins there
// are, since each release of the harness may bring more. Neither field alone is
// enough: a marketplace may be called builtin, and a plugin may sit at any path.
func (p wallPlugin) harnessOwn() bool {
	return p.Path == "builtin" && strings.HasSuffix(p.Source, "@builtin")
}

// checkWallServers holds the one server a launch may start to what the harness says
// of it. The report's tool list need not name a server's tools, so the status is what
// shows a server that did not start. A connected server has yet to answer anything.
func checkWallServers(servers []wallServer) error {
	if len(servers) == 0 {
		return &WallError{WallServers, "the launch started no server, so nothing answers its permission prompts"}
	}
	for _, s := range servers {
		if s.Name != approverServer {
			return &WallError{WallServers, "the launch started " + safeWord(s.Name) + ", and the approver is the only server it may"}
		}
	}
	if len(servers) > 1 {
		return &WallError{WallServers, "the launch reports more than one server under the approver's name"}
	}
	switch status := servers[0].Status; status {
	case "connected":
		return nil
	case "":
		return &WallError{WallServers, "the harness reports no status for the approver's server"}
	default:
		return &WallError{WallServers, "the harness reports the approver's server as " + safeWord(status) + ", not connected"}
	}
}

// wallVersionRe is what a harness's version may be to reach a refusal.
var wallVersionRe = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z.+_-]{0,39}$`)

// withHarnessVersion is err, a wall's refusal, saying which harness refused, so a
// refusal that follows an update reads as one. A report that names no version, or a
// value that is none, adds nothing.
func withHarnessVersion(err error, out []byte) error {
	var we *WallError
	if !errors.As(err, &we) {
		return err
	}
	if version := harnessVersion(out); version != "" {
		we.Detail += " (harness version " + version + ")"
	}
	return err
}

// harnessVersion is what a launch's start-up report names as its version, "" for none or
// for a value that is none.
func harnessVersion(out []byte) string {
	for _, line := range bytes.Split(out, []byte("\n")) {
		var ev claudeEvent
		if json.Unmarshal(bytes.TrimSpace(line), &ev) == nil && ev.Type == "system" && ev.Subtype == "init" && wallVersionRe.MatchString(ev.Version) {
			return ev.Version
		}
	}
	return ""
}

// readWallProof reads each wall from the launch's event stream, and a wall that does
// not hold says the harness's version.
func readWallProof(out []byte, named []string, shellHome string) error {
	return withHarnessVersion(judgeWallProof(out, named, shellHome, false), out)
}

// readFencedWallProof is readWallProof for a proof behind the fence, whose
// shell holds what abcd and the fence's runtime set there beside the stage's
// own list.
func readFencedWallProof(out []byte, named []string, shellHome string) error {
	return withHarnessVersion(judgeWallProof(out, named, shellHome, true), out)
}

// judgeWallProof is readWallProof's verdict. Every line is read leniently, and only
// the fields named here are kept.
func judgeWallProof(out []byte, named []string, shellHome string, fenced bool) error {
	allowed := stageShellAllowed
	if fenced {
		allowed = func(name string) bool { return slices.Contains(fencedProofNames, name) || stageShellAllowed(name) }
	}
	var sawInit, refused, homeSeen bool
	var homeSaid, envSaid bool
	var envOutside, envAt, shellFlags string
	quotedHome, _ := json.Marshal(wallHomeMarker + shellHome)
	wantHome := bytes.Trim(quotedHome, `"`)
	for _, line := range bytes.Split(out, []byte("\n")) {
		var ev struct {
			Type       string       `json:"type"`
			Subtype    string       `json:"subtype"`
			Tools      []string     `json:"tools"`
			APIKey     string       `json:"apiKeySource"`
			HookEvent  string       `json:"hook_event"`
			HookStdout string       `json:"stdout"`
			Servers    []wallServer `json:"mcp_servers"`
			Plugins    []wallPlugin `json:"plugins"`
		}
		if json.Unmarshal(bytes.TrimSpace(line), &ev) != nil {
			continue
		}
		if ev.Type == "user" && bytes.Contains(line, []byte(wallHomeMarker)) {
			homeSaid = true
			homeSeen = homeSeen || bytes.Contains(line, wantHome)
		}
		if ev.Type == "user" && shellFlags == "" {
			shellFlags, _ = wallShellFlags(line)
		}
		if ev.Type == "user" && bytes.Contains(line, []byte(wallAtMarker)) && envAt == "" {
			for _, rest := range strings.Split(string(line), wallAtMarker)[1:] {
				name := rest[:max(strings.IndexAny(rest, "\\\"\n"), 0)]
				if fenced && slices.Contains(fencedProofAddresses, name) {
					continue
				}
				envAt = name
				break
			}
		}
		if ev.Type == "user" && bytes.Contains(line, []byte(wallEnvMarker)) {
			envSaid = true
			if name := outsideStageEnv(line, allowed); name != "" && envOutside == "" {
				envOutside = name
			}
		}
		if ev.Type != "system" {
			continue
		}
		switch ev.Subtype {
		case "init":
			sawInit = true
			for _, t := range ev.Tools {
				if t != ApproverTool && !slices.Contains(named, t) {
					return &WallError{WallTools, "the launch holds " + safeWord(t) + ", which it did not name"}
				}
			}
			for _, t := range named {
				if !slices.Contains(ev.Tools, t) {
					return &WallError{WallTools, "the launch does not hold " + safeWord(t) + ", which it named"}
				}
			}
			if err := checkWallServers(ev.Servers); err != nil {
				return err
			}
			for _, pl := range ev.Plugins {
				if err := judgePlugin(pl); err != nil {
					return err
				}
			}
			switch ev.APIKey {
			case "none":
			case "":
				return &WallError{WallKey, "the harness did not report what it signs in with, so nothing shows that no key is in use"}
			default:
				return &WallError{WallKey, "the harness reports a key in use, not the separate login"}
			}
		case "hook_response":
			if ev.HookEvent == "PreToolUse" && strings.Contains(ev.HookStdout, guardRefusalText) {
				refused = true
			}
		}
	}
	if !sawInit {
		return &WallError{WallTools, "the harness reported no tool list"}
	}
	if homeSaid && !homeSeen {
		return &WallError{WallHome, "a stage's shell does not run under the stage's own home"}
	}
	if !homeSaid {
		return &WallError{WallHome, "the launch did not show the home its shell runs under"}
	}
	if !strings.Contains(shellFlags, "p") {
		return &WallError{WallApprover, "the launch's shell step did not run as the approver hands it back, so nothing shows the approver answered for it"}
	}
	if !envSaid {
		return &WallError{WallEnv, "the launch did not show the names of its shell's variables"}
	}
	if envAt != "" {
		return &WallError{WallEnv, "a stage's shell holds " + safeWord(envAt) + ", whose value may carry a credential"}
	}
	if envOutside != "" {
		if stageShellSecret(envOutside) {
			return &WallError{WallEnv, "a stage's shell holds " + safeWord(envOutside) + ", which reads as a credential or a socket"}
		}
		return &WallError{WallEnv, "a stage's shell holds " + safeWord(envOutside) + ", which is not on the list it carries"}
	}
	if !refused {
		return &WallError{WallGuard, "the guard hook did not refuse the command it is meant to refuse (" + guardProofCommand + ")"}
	}
	return nil
}
