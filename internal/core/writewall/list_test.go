package writewall

// What the list covers, held to the record's own account of abcd's home, and
// what it follows. Every home here is a stand-in under the test's own temporary
// folder; nothing is written but below it.

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// leftOutOfTheList is each name the record gives abcd's home that the list
// leaves writable, with why.
var leftOutOfTheList = map[string]string{
	// The load gate's holds and state, which a gated run and the gates it starts
	// inside itself write.
	"load-wait.json":              "the load gate's hold",
	"load-wait-race.json":         "the race gate's hold, taken inside a preflight's stages",
	"load-wait-narrow.json":       "the narrow gate's hold",
	"load-wait-narrow-carry.json": "the narrow waits' carried budgets",
	"whole-runs":                  "the markers of queued and running preflights",
	"load-memory-admit.json":      "the gates' memory admission",
	"go-cache-trim.json":          "when the build cache was last trimmed, asked for by the gate",
	"go-cache-trim.d":             "the folder a trim runs from",
	".load-wait.lock":             "the lock the gates' holds are taken under",
	"load-memory-admit.lock":      "the lock of the gates' memory admission",
	"go-cache-trim.lock":          "the lock of a trim of the build cache",
	// What a run works in or downloads.
	// An embargo store below it is listed by itself (embargoStores).
	"worktrees":           "the worktrees a run works in",
	"preflight-checkouts": "the checkouts a drive's preflight runs in",
	"tests":               "the folder the preflight's test stages run from",
	"stage-homes":         "the home a walled stage runs with",
	"profile-moved":       "what a walled run moves aside",
	// What a launch kept inside a fence may write of its own: its git folder,
	// caches and temporary folders.
	"fence": "the folders of fenced launches",
	// A name the brief spells to say that abcd keeps no such folder.
	"archive": "the lifeboat archive abcd does not keep",
	// The state of an autonomous run.
	"runs":           "a run's log and claims",
	"run-checkouts":  "where a run's driver worked",
	"handbacks":      "a drive's hand-back notes",
	"agents":         "the ledger of agents abcd starts",
	"matrix":         "a matrix run's clones",
	"matrix-handoff": "a matrix run's briefs and receipts",
	"scheduled-runs": "the scheduled verdicts",
	// State the hooks, the sessions and the dashboard write as they run.
	"occupancy":        "one marker a running session",
	"sessions":         "the session-name register",
	"rules-state":      "what each session was told",
	"fill":             "each session's context fill",
	"dashboard":        "the running dashboard and the devices that opened it",
	"facilitator-mode": "a kept reading of a repository's own setting",
	"after-update":     "what this computer was shown after an update",
	// abcd's records of its own work. A test can damage these.
	"history": "the registry of repositories",
	"voyage":  "disembark's log",
	// The records of approved matrix runs below it are refused by their own
	// rule (Lab).
	"lab":           "lab evidence and the work of a lab",
	"notes":         "the notes of reclaimed worktrees",
	"ideas":         "private ideate verdicts",
	"findings":      "the findings lists",
	"review-sheets": "the review fact sheets",
	"inbox":         "reports filed back",
	"interviews":    "the answers of a setup run",
	"spotcheck":     "the spot-check mark",
	"dry-runs":      "dry-run receipts",
	// A copy of a landed change's receipt, which nothing reads back as an
	// instruction.
	"landing-reports": "the copies of landed receipts",
	// The secrets check fetches into it from inside a preflight, and checks what
	// it holds against its pinned sum before each use.
	"gate-tools": "the scanner a gated run downloads",
	// abcd lays these itself, from any command, on a home that lacks them.
	".gitignore":     "abcd's own ignore file",
	"gitignore-laid": "the marker of that lay",
}

// notNames is each word the user-scope paragraph spells as code that names
// nothing below abcd's home: a setting's key or value, a sub-verb, a name in
// the code. A new one is added here, a new name to the list or to
// leftOutOfTheList.
var notNames = strings.Fields(`
	HOME RootsFor layered.MachineRoots writewall.AccountHome set_at * list prune
	stray-minutes extreme-load wait-load --everywhere
	consistency drain.bundle_max facilitator.mode false interview.list land
	ledger.retention_count ledger.retention_days load.go_cache_limit_gib
	load.memory_floor_linux load.memory_floor_macos load.narrow_runs
	load.preflights load.race_runs match matrix.cost_per_copy matrix.spend_cap
	models.classes models.effort oracle oracle.bundled_context_providers
	oracle.bundles
	oracle.connected_review oracle.review oracle.rp pace protect protect.off question
	reservation.fork_origin reservation.github_username reservation.max_live
	review.judge review.max_reviewers review.reviewers roles runner
	runner.<name> runner.fallback_host runner.local_servers runner.sandbox statusline
	sweep.automatic worktrees.quiet_days
`)

// userScopeNames are the first names of what the configuration chapter's
// user-scope paragraph spells as code, less what is plainly no name below the
// folder (a command line, a link, a path of the repository) and notNames.
func userScopeNames(t *testing.T) []string {
	t.Helper()
	text := between(t, "05-internals/03-configuration.md",
		"**User scope, `"+abcdhome.Display()+"/`**", "**Never the design record.**")
	var names []string
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(text, -1) {
		word := m[1]
		switch {
		case len(strings.Fields(word)) > 1, strings.HasPrefix(word, "/"), strings.HasPrefix(word, "~/"),
			strings.HasPrefix(word, "../"), strings.HasPrefix(word, ".abcd/"), strings.HasPrefix(word, "internal/"):
		case slices.Contains(notNames, word):
			seen[word] = true
		default:
			first, _, _ := strings.Cut(word, "/")
			names = append(names, first)
		}
	}
	// A word left here after the paragraph drops it could pass a later file.
	for _, word := range notNames {
		if !seen[word] {
			t.Errorf("notNames holds %s, which the paragraph does not spell", word)
		}
	}
	return names
}

// between is the text of a record page from start to end.
func between(t *testing.T, rel, start, end string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", ".abcd", "development", "brief", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	_, rest, found := strings.Cut(string(raw), start)
	if !found {
		t.Fatalf("%s has no %q", rel, start)
	}
	text, _, found := strings.Cut(rest, end)
	if !found {
		t.Fatalf("%s has no %q after %q", rel, end, start)
	}
	return text
}

// spelledBelowHome are the first names the brief's chapters spell below abcd's
// home folder, wherever in them.
func spelledBelowHome(t *testing.T) []string {
	t.Helper()
	spelled := regexp.MustCompile(regexp.QuoteMeta(abcdhome.Display()+"/") + `([A-Za-z0-9._-]+)`)
	var names []string
	brief := filepath.Join("..", "..", "..", ".abcd", "development", "brief")
	err := filepath.WalkDir(brief, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		raw, err := os.ReadFile(path)
		for _, m := range spelled.FindAllStringSubmatch(string(raw), -1) {
			// A sentence's full stop is no part of the name.
			names = append(names, strings.TrimRight(m[1], "."))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// TestEveryNameTheBriefGivesAbcdsHomeIsListedOrLeftOut: the brief lists what
// abcd's home holds in two lists, the configuration chapter's user-scope
// paragraph and the tree the ahoy chapter draws, names apart the files abcd
// reads as the caller's own word, and spells further names below the folder in
// its chapters. Each is put on the list or named above with why it is not, so
// the list cannot fall behind in silence.
func TestEveryNameTheBriefGivesAbcdsHomeIsListedOrLeftOut(t *testing.T) {
	trusted := between(t, "05-internals/03-configuration.md",
		"**A symlinked `"+abcdhome.Display()+"` hosts nothing abcd trusts.**", "is refused when")
	_, trusted, found := strings.Cut(trusted, "—")
	if !found {
		t.Fatal("the paragraph's list of files was not found")
	}
	var named []string
	for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(trusted, -1) {
		named = append(named, m[1])
	}
	if len(named) < 20 {
		t.Fatalf("read only %d names from the paragraph: %q", len(named), named)
	}
	for _, name := range named {
		first, _, _ := strings.Cut(name, "/")
		if _, out := leftOutOfTheList[first]; !out && !listedName(first) {
			t.Errorf("abcd reads %s as the caller's own word, and the list neither protects it nor names why not", name)
		}
	}

	tree := between(t, "04-surfaces/01-ahoy.md", "USER SCOPE — one per machine", "<anywhere>/<repo>/")
	entry := regexp.MustCompile(`(?m)^  (\S+)`)
	entries := entry.FindAllStringSubmatch(tree, -1)
	if len(entries) < 50 {
		t.Fatalf("read only %d entries from the inventory", len(entries))
	}
	for _, m := range entries {
		first, _, _ := strings.Cut(strings.TrimSuffix(m[1], ","), "/")
		if _, out := leftOutOfTheList[first]; !out && !listedName(first) {
			t.Errorf("abcd's home holds %s, and the list neither protects it nor names why not", first)
		}
	}
	inventory := userScopeNames(t)
	if len(inventory) < 60 {
		t.Fatalf("read only %d names from the user-scope paragraph: %q", len(inventory), inventory)
	}
	for _, name := range inventory {
		if _, out := leftOutOfTheList[name]; !out && !listedName(name) {
			t.Errorf("the user-scope paragraph names %s, and the list neither protects it nor names why not", name)
		}
	}
	below := spelledBelowHome(t)
	if len(below) < 40 {
		t.Fatalf("read only %d names below the folder: %q", len(below), below)
	}
	for _, name := range below {
		if _, out := leftOutOfTheList[name]; !out && !listedName(name) {
			t.Errorf("the brief spells %s below abcd's home, and the list neither protects it nor names why not", name)
		}
	}
	for name := range leftOutOfTheList {
		if listedName(name) {
			t.Errorf("%s is named as left out and is on the list", name)
		}
	}
}

func listedName(name string) bool {
	return slices.Contains(abcdFiles, name) || slices.Contains(abcdFolders, name)
}

// TestAnAccountWithNoKnownHomeIsNotRecordedAsProven: HOME may be another
// folder than the account's own, as on a drive's stage, and nothing then says
// which settings are the person's. So it is told, and no proof records the run.
func TestAnAccountWithNoKnownHomeIsNotRecordedAsProven(t *testing.T) {
	home := standIn(t)
	t.Setenv("HOME", home)
	put(t, filepath.Join(home, ".gitconfig"), "keep")
	other := standIn(t)
	accountIs(t, other, nil)
	if homes, err := Homes(); err != nil || !slices.Equal(homes, []string{home, other}) {
		t.Errorf("homes %q, %v, want both", homes, err)
	}
	refuseEveryTry(t)
	for name, answer := range map[string]error{
		"the database cannot be read": errors.New("no entry"),
		"it names no home":            nil,
	} {
		t.Run(name, func(t *testing.T) {
			accountIs(t, "", answer)
			homes, err := Homes()
			if err == nil || !slices.Equal(homes, []string{home}) {
				t.Errorf("homes %q, %v, want HOME alone and why", homes, err)
			}
			record := filepath.Join(filepath.Dir(home), "record")
			var out bytes.Buffer
			code := ProofRun{Request: Request{Homes: homes, HomesErr: err}, Wall: seatbelt{}, Record: record, Head: "abc", Out: &out}.Run()
			if code != int(NotProved) || Recorded(record, "abc") != "" {
				t.Errorf("exit %d, recorded %q:\n%s", code, Recorded(record, "abc"), out.String())
			}
			if !strings.Contains(out.String(), "the account database names no home for this account, so only") {
				t.Errorf("the run does not say why:\n%s", out.String())
			}
		})
	}
}

// listedByKind is the list of r as the paths of each kind.
func listedByKind(r Request) (files, folders []string) {
	for _, l := range protectedList(r) {
		switch l.Kind {
		case File:
			files = append(files, l.Path)
		case Folder:
			folders = append(folders, l.Path)
		}
	}
	return files, folders
}

// TestTheListHoldsWhatThePersonChoseAndWhatAbcdRuns: each of these says how
// abcd behaves for the person, or what it trusts or runs.
func TestTheListHoldsWhatThePersonChoseAndWhatAbcdRuns(t *testing.T) {
	home := standIn(t)
	files, folders := listedByKind(Request{Homes: []string{home}})
	own := func(name string) string { return abcdhome.Path(home, name) }
	for _, name := range []string{"oracle-routing.json", "statusline.json", "shared-folder.json", "needs.json",
		"path-entry", "cache-attestation", "release-mark", "release-held", "tools.json", "shell-path.json",
		"stop.json", "stop-log.jsonl"} {
		wantAll(t, "files", files, own(name))
	}
	for _, name := range []string{"memory", "backups", "away", "away-sentinels", "guard-allow", "dogfood",
		"session-bin", "session-conventions", "run", "drive-stops", "spend", "codex"} {
		wantAll(t, "folders", folders, own(name))
	}
}

// TestTheListFollowsEveryVariableThatMovesAListedPath: a tool told by a
// variable to keep its settings elsewhere keeps them protected there.
func TestTheListFollowsEveryVariableThatMovesAListedPath(t *testing.T) {
	home := standIn(t)
	moved := filepath.Join(filepath.Dir(home), "moved")
	at := func(leaf ...string) string { return filepath.Join(append([]string{moved}, leaf...)...) }
	env := map[string]string{
		"XDG_DATA_HOME":               at("data"),
		"CLAUDE_CONFIG_DIR":           at("claude"),
		"CODEX_HOME":                  at("codex"),
		"CARGO_HOME":                  at("cargo"),
		"DOCKER_CONFIG":               at("docker"),
		"GH_CONFIG_DIR":               at("gh"),
		"GNUPGHOME":                   at("gnupg"),
		"CLOUDSDK_CONFIG":             at("gcloud"),
		"AWS_CONFIG_FILE":             at("aws-config"),
		"AWS_SHARED_CREDENTIALS_FILE": at("aws-credentials"),
		"NETRC":                       at("netrc"),
		"NPM_CONFIG_USERCONFIG":       at("npmrc"),
		"npm_config_userconfig":       at("npmrc-lower"),
		"KUBECONFIG":                  at("kube-one") + string(filepath.ListSeparator) + at("kube-two") + string(filepath.ListSeparator) + "relative",
	}
	files, folders := listedByKind(Request{Homes: []string{home}, Getenv: vars(env)})
	wantAll(t, "files", files, at("data", "opencode", "auth.json"),
		at("claude", ".claude.json"), at("claude", ".credentials.json"), at("claude", "settings.json"), at("claude", "settings.local.json"),
		at("codex", "config.toml"), at("codex", "auth.json"), at("cargo", "credentials.toml"), at("docker", "config.json"),
		at("aws-config"), at("aws-credentials"), at("netrc"), at("npmrc"), at("npmrc-lower"), at("kube-one"), at("kube-two"))
	wantAll(t, "folders", folders, at("gh"), at("gnupg"), at("gcloud"))
	for _, path := range slices.Concat(files, folders) {
		if !filepath.IsAbs(path) || strings.HasSuffix(path, "relative") {
			t.Errorf("a relative value was listed: %s", path)
		}
	}
}

// TestTheListHoldsWhatEachToolReads: for each tool the list names something
// of, and each abcd starts, what holds its settings, sign-in, start-up code or
// instructions below a home, under every name it still reads.
func TestTheListHoldsWhatEachToolReads(t *testing.T) {
	home := standIn(t)
	files, folders := listedByKind(Request{Homes: []string{home}})
	under := func(rels ...string) (out []string) {
		for _, rel := range rels {
			out = append(out, filepath.Join(home, filepath.FromSlash(rel)))
		}
		return out
	}
	wantAll(t, "files", files, under(".opencode/opencode.json", ".opencode/opencode.jsonc",
		".cargo/credentials", ".cargo/env", ".cargo/env.fish",
		".zshenv.zwc", ".zprofile.zwc", ".zshrc.zwc", ".zlogin.zwc", ".zlogout.zwc", ".zcompdump", ".zcompdump.zwc",
		".inputrc", ".bash_completion", ".curlrc", ".config/curlrc", ".claude.json.backup", ".docker/daemon.json",
		".pip/pip.conf", ".config/pip/pip.conf", "Library/Application Support/pip/pip.conf",
		".config/.bunfig.toml", ".gradle/gradle.properties", ".gradle/init.gradle", ".gradle/init.gradle.kts",
		".mavenrc", ".m2/settings.xml", ".m2/settings-security.xml", ".m2/toolchains.xml", ".m2/extensions.xml",
		".huskyrc", ".direnvrc", ".ideavimrc", ".boto", "Library/Application Support/go/telemetry/mode")...)
	wantAll(t, "folders", folders, under(".opencode", ".agents", ".local/share/opencode", ".local/state/opencode",
		".cache/opencode", ".config/anthropic", ".config/direnv", ".local/share/direnv", ".config/pnpm",
		"Library/Preferences/pnpm", ".config/husky", ".aws", ".docker/cli-plugins", ".docker/contexts", ".gradle/init.d",
		".local/share/gh", ".local/share/bash-completion", ".local/share/fish/vendor_conf.d",
		".local/share/fish/vendor_functions.d", ".local/share/fish/vendor_completions.d",
		".local/share/fish/generated_completions", ".zsh_sessions", ".bash_sessions", ".node_modules", ".node_libraries",
		"Library/Application Support/Code/User", "Library/Application Support/Code - Insiders/User",
		"Library/Application Support/JetBrains")...)
}

// TestTheListFollowsEachToolsVariables: each variable that moves what a tool
// reads, or names one more place it reads.
func TestTheListFollowsEachToolsVariables(t *testing.T) {
	home := standIn(t)
	moved := filepath.Join(filepath.Dir(home), "moved")
	at := func(leaf ...string) string { return filepath.Join(append([]string{moved}, leaf...)...) }
	// Each variable with what it must add, a folder where it ends in a slash.
	for name, want := range map[string][]string{
		"XDG_CONFIG_HOME":                  {"anthropic/", "direnv/", "pnpm/", "husky/", "curlrc", ".bunfig.toml", "pip/pip.conf"},
		"XDG_DATA_HOME":                    {"opencode/", "gh/", "direnv/", "bash-completion/", "fish/vendor_conf.d/", "pip/pip.conf"},
		"XDG_STATE_HOME":                   {"opencode/"},
		"XDG_CACHE_HOME":                   {"opencode/"},
		"ZDOTDIR":                          {".zshrc", ".zshrc.zwc", ".zcompdump", ".zsh_sessions/"},
		"CLAUDE_CONFIG_DIR":                {".claude.json", ".claude.json.backup"},
		"CARGO_HOME":                       {"credentials", "env", "env.fish"},
		"DOCKER_CONFIG":                    {"daemon.json", "cli-plugins/", "contexts/"},
		"CURL_HOME":                        {".curlrc"},
		"GRADLE_USER_HOME":                 {"gradle.properties", "init.gradle", "init.gradle.kts", "init.d/"},
		"NPM_CONFIG_PREFIX":                {"etc/npmrc"},
		"npm_config_prefix":                {"etc/npmrc"},
		"OPENCODE_TEST_HOME":               {".opencode/", ".config/opencode/"},
		"VSCODE_APPDATA":                   {"Code/User/", "Code - Insiders/User/"},
		"OPENCODE_CONFIG":                  {""},
		"OPENCODE_CONFIG_DIR":              {"/"},
		"OPENCODE_DB":                      {""},
		"OPENCODE_MODELS_PATH":             {""},
		"OPENCODE_TUI_CONFIG":              {""},
		"OPENCODE_PLUGIN_META_FILE":        {""},
		"OPENCODE_TEST_MANAGED_CONFIG_DIR": {"/"},
		"CLAUDE_ENV_FILE":                  {""},
		"CLAUDE_CODE_PLUGIN_CACHE_DIR":     {"/"},
		"CLAUDE_CODE_PLUGIN_SEED_DIR":      {"/"},
		"CLAUDE_CODE_PLUGIN_DIRS":          {"/"},
		"CLAUDE_CODE_CLIENT_CERT":          {""},
		"CLAUDE_CODE_CLIENT_KEY":           {""},
		"ANTHROPIC_CONFIG_DIR":             {"/"},
		"ANTHROPIC_IDENTITY_TOKEN_FILE":    {""},
		"CODEX_SQLITE_HOME":                {"/"},
		"DOCKER_CERT_PATH":                 {"/"},
		"AWS_DATA_PATH":                    {"/"},
		"AWS_LOGIN_CACHE_DIRECTORY":        {"/"},
		"BOTO_CONFIG":                      {""},
		"NPM_CONFIG_GLOBALCONFIG":          {""},
		"npm_config_globalconfig":          {""},
		"PNPM_CONFIG_HOME":                 {"/"},
		"BASH_ENV":                         {""},
		"ENV":                              {""},
		"INPUTRC":                          {""},
		"BASH_COMPLETION_USER_FILE":        {""},
		"BASH_COMPLETION_USER_DIR":         {"/"},
		"RIPGREP_CONFIG_PATH":              {""},
		"DIRENV_CONFIG":                    {"/"},
		"LEFTHOOK_CONFIG":                  {""},
		"PIP_CONFIG_FILE":                  {""},
		"GIT_TEMPLATE_DIR":                 {"/"},
		"VSCODE_EXTENSIONS":                {"/"},
		"VSCODE_PORTABLE":                  {"/"},
		"IDEA_PROPERTIES":                  {""},
		"IDEA_VM_OPTIONS":                  {""},
	} {
		files, folders := listedByKind(Request{Homes: []string{home}, Getenv: vars(map[string]string{name: moved})})
		for _, leaf := range want {
			if rel, folder := strings.CutSuffix(leaf, "/"); folder {
				if !slices.Contains(folders, at(rel)) {
					t.Errorf("%s: the folder %s is not listed", name, at(rel))
				}
			} else if !slices.Contains(files, at(rel)) {
				t.Errorf("%s: the file %s is not listed", name, at(rel))
			}
		}
	}
	// Each entry of a list, and a relative one followed nowhere.
	two := at("one") + string(filepath.ListSeparator) + "relative" + string(filepath.ListSeparator) + at("two")
	for _, name := range []string{"CLAUDE_CODE_PLUGIN_SEED_DIR", "CLAUDE_CODE_PLUGIN_DIRS", "AWS_DATA_PATH"} {
		_, folders := listedByKind(Request{Homes: []string{home}, Getenv: vars(map[string]string{name: two})})
		wantAll(t, name+" folders", folders, at("one"), at("two"))
		if slices.ContainsFunc(folders, func(f string) bool { return strings.HasSuffix(f, "relative") }) {
			t.Errorf("%s: a relative entry was listed: %q", name, folders)
		}
	}
}

// TestAVariableNamingAFolderTheRunWorksInLeavesItWritableAndSaid: a plugin,
// settings or code folder a variable names may be the checkout itself.
func TestAVariableNamingAFolderTheRunWorksInLeavesItWritableAndSaid(t *testing.T) {
	home := standIn(t)
	checkout := filepath.Join(filepath.Dir(home), "work", "repo")
	mkdir(t, checkout)
	for _, name := range []string{"CLAUDE_CODE_PLUGIN_DIRS", "OPENCODE_CONFIG_DIR", "GIT_TEMPLATE_DIR", "CODEX_HOME"} {
		plugin := filepath.Join(checkout, "plugin")
		_, folders, notes, unread := listedWith(Request{Homes: []string{home}, Checkout: checkout,
			Getenv: vars(map[string]string{name: plugin})})
		if slices.Contains(folders, plugin) {
			t.Errorf("%s: a folder in the checkout is refused", name)
		}
		if unread || !strings.Contains(notes, plugin+" lies inside, or holds, the checkout") {
			t.Errorf("%s: unread %v, said %q", name, unread, notes)
		}
	}
}

// TestTheListHoldsEachEmbargoStore: the worktree store stays writable, and an
// embargo store below it holds what git keeps no second copy of, so each one
// that is there is listed, under whatever key, and nothing beside it is.
func TestTheListHoldsEachEmbargoStore(t *testing.T) {
	home := standIn(t)
	worktrees := abcdhome.Path(home, "worktrees")
	at := func(leaf ...string) string { return filepath.Join(append([]string{worktrees}, leaf...)...) }
	mkdir(t, at("one", "embargo"))
	mkdir(t, at("two", "embargo"))
	mkdir(t, at("two", "lane"))
	mkdir(t, at("three", "lane"))
	put(t, at("a-file"), "")
	r := Request{Homes: []string{home}, Note: func(n string, _ bool) { t.Errorf("told %q", n) }}
	_, folders := listedByKind(r)
	wantAll(t, "folders", folders, at("one", "embargo"), at("two", "embargo"))
	for _, l := range protectedList(r) {
		if within(l.Path, worktrees) && filepath.Base(l.Path) != "embargo" {
			t.Errorf("listed beside a store: %s", l.Path)
		}
	}
	// Neither folder above a store may be moved from under its rule.
	wantAll(t, "anchors", Protect(r).Anchors, worktrees, at("one"), at("two"))
}

// TestAWorktreeStoreThatCannotBeListedIsSaid: which embargo stores are there
// cannot be told then, and whoever builds the list is told.
func TestAWorktreeStoreThatCannotBeListedIsSaid(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root lists a folder whatever its mode")
	}
	home := standIn(t)
	worktrees := abcdhome.Path(home, "worktrees")
	mkdir(t, worktrees)
	if err := os.Chmod(worktrees, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(worktrees, 0o700) })
	var said []string
	listedByKind(Request{Homes: []string{home}, Note: func(n string, unread bool) {
		if unread {
			said = append(said, n)
		}
	}})
	if len(said) != 1 || !strings.Contains(said[0], "embargo") {
		t.Errorf("told %q, want one note of the embargo stores", said)
	}
}

// TestTheListReadsWhatAConditionalFileNames: git reads such a file only where
// its condition holds, and what it names there is protected all the same.
func TestTheListReadsWhatAConditionalFileNames(t *testing.T) {
	home := standIn(t)
	put(t, filepath.Join(home, ".gitconfig"), "[includeIf \"gitdir:/nowhere/\"]\n\tpath = work/first\n")
	put(t, filepath.Join(home, "work", "first"), "[core]\n\thooksPath = ~/work-hooks\n\texcludesfile = ~/work-ignore\n"+
		"[include]\n\tpath = beside\n[includeIf \"onbranch:none\"]\n\tpath = ~/second\n")
	put(t, filepath.Join(home, "work", "beside"), "[commit]\n\ttemplate = ~/work-template\n")
	// Includes itself under a condition: each file is read once.
	put(t, filepath.Join(home, "second"), "[core]\n\tattributesfile = ~/deep-attributes\n[includeIf \"gitdir:/x/\"]\n\tpath = ~/second\n")
	files, folders := listedByKind(Request{Homes: []string{home}, Note: func(n string, _ bool) { t.Errorf("told %q", n) }})
	wantAll(t, "files", files, filepath.Join(home, "work", "first"), filepath.Join(home, "work-ignore"),
		filepath.Join(home, "work", "beside"), filepath.Join(home, "work-template"),
		filepath.Join(home, "second"), filepath.Join(home, "deep-attributes"))
	wantAll(t, "folders", folders, filepath.Join(home, "work-hooks"))
}

// TestAConditionalFileThatCannotBeReadIsSaid: the list is shorter then, and
// whoever builds it is told.
func TestAConditionalFileThatCannotBeReadIsSaid(t *testing.T) {
	home := standIn(t)
	put(t, filepath.Join(home, ".gitconfig"), "[includeIf \"gitdir:/nowhere/\"]\n\tpath = broken\n[core]\n\texcludesfile = ~/kept\n")
	put(t, filepath.Join(home, "broken"), "[core\n")
	var said []string
	files, _ := listedByKind(Request{Homes: []string{home}, Note: func(n string, unread bool) {
		if unread {
			said = append(said, n)
		}
	}})
	if len(said) != 1 {
		t.Errorf("told %q, want one note", said)
	}
	wantAll(t, "files", files, filepath.Join(home, "broken"), filepath.Join(home, "kept"))
}

// TestTheCommandPageNamesEveryVariableTheListFollows: a person who moves a
// tool's files reads on the page whether the list goes with them.
func TestTheCommandPageNamesEveryVariableTheListFollows(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "commands", "implement.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, said, found := strings.Cut(string(raw), "\nA variable in the run's environment")
	if !found {
		t.Fatal("the page has no paragraph on the variables")
	}
	said, _, _ = strings.Cut(said, "\n\n")
	names := []string{"ZDOTDIR", "CLAUDE_CONFIG_DIR", "CODEX_HOME", "GIT_CONFIG_SYSTEM"}
	for _, x := range xdgFolders {
		names = append(names, x.variable)
	}
	for _, m := range movedBy {
		// The page says once that npm's are read in lower case too.
		names = append(names, strings.ToUpper(m.variable))
	}
	for _, name := range names {
		if !strings.Contains(said, "`"+name+"`") {
			t.Errorf("the page does not name %s", name)
		}
	}
}

// TestTheCommandPageGivesTheListNameByName: a person reads what is protected on
// the page alone, so it holds each of the list's names, and no other.
func TestTheCommandPageGivesTheListNameByName(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "commands", "implement.md"))
	if err != nil {
		t.Fatal(err)
	}
	for start, want := range map[string][]string{
		"\n- Files: ": listedFiles,
		"\n- Folders, with everything below them: ":                   listedFolders,
		"\n- Folders refused whole but for one the run works in: ":    unlessWorkedIn,
		"\n- Your own folders, with everything below them: ":          listedPersonal,
		"\n- Files in abcd's own folder, `" + abcdhome.Rel() + "/`: ": abcdFiles,
		"\n- Folders in it: ": abcdFolders,
	} {
		_, rest, found := strings.Cut(string(raw), start)
		if !found {
			t.Errorf("the page has no line %q", strings.TrimSpace(start))
			continue
		}
		// An item runs to the next one, or to the blank line after the last.
		rest, _, _ = strings.Cut(rest, "\n\n")
		rest, _, _ = strings.Cut(rest, "\n- ")
		var given []string
		for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(rest, -1) {
			given = append(given, m[1])
		}
		wantSorted := slices.Sorted(slices.Values(want))
		slices.Sort(given)
		if !slices.Equal(given, wantSorted) {
			t.Errorf("%s the page gives\n%q\nand the list holds\n%q", strings.TrimSpace(start), given, wantSorted)
		}
	}
}
