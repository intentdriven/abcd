package runner

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/core/oracle"
)

const (
	codexMachine = `{"roles":{"ruthless-reviewer":{"runner":"codex"}},` +
		`"runner":{"codex":{"profile":"reviewer","model":"openai/gpt-5.1-codex"}}}`
	codexTestVersion = "0.180.0"
)

// codexLeftovers are the entries the test's probe log lists.
var codexLeftovers = []CodexProfileEntry{
	{Path: "auth.json", Type: entryFile}, {Path: "installation_id", Type: entryFile},
	{Path: "models_cache.json", Type: entryFile}, {Path: "tmp/arg0", Type: entryDir},
}

// probeLogFor is a probe log for the test's version, every item passed.
func probeLogFor() CodexProbeLog {
	log := CodexProbeLog{SchemaVersion: 1, Version: codexTestVersion, Platform: "darwin",
		BaselineSHA256: codexBaselineSum(), ProfileEntries: codexLeftovers, Hosts: []string{"chatgpt.com"}}
	for i := 1; i <= codexProbeItems; i++ {
		log.Items = append(log.Items, CodexProbeItem{Item: i, Outcome: OutcomePassed})
	}
	return log
}

func logsOf(t *testing.T, log CodexProbeLog) fstest.MapFS {
	t.Helper()
	data, err := json.Marshal(log)
	if err != nil {
		t.Fatal(err)
	}
	return fstest.MapFS{codexProbeDir + "/" + codexTestVersion + ".json": {Data: data}}
}

func put(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// signedInProfile renders the profile under home and leaves a stand-in sign-in
// in it.
func signedInProfile(t *testing.T, home string) string {
	t.Helper()
	dir, err := renderCodexProfile(home, "reviewer")
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "auth.json"), "{}")
	return dir
}

// fakeCodex is a stand-in codex that records each call it is started with,
// and the folder it records into.
func fakeCodex(t *testing.T) (bin, record string) {
	t.Helper()
	bin, record = filepath.Join(t.TempDir(), "codex"), t.TempDir()
	script := "#!/bin/sh\n" +
		"printf '%s\\n' \"$*\" >> '" + record + "/calls'\n" +
		"if [ \"$1\" = --version ]; then /usr/bin/env > '" + record + "/env-version'; echo 'codex-cli " + codexTestVersion + "'; exit 0; fi\n" +
		"printf '%s\\n' \"$@\" > '" + record + "/argv'\n" +
		"/usr/bin/env > '" + record + "/env'\n" +
		"/bin/cat > '" + record + "/stdin'\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin, record
}

func calls(record string) []string {
	data, _ := os.ReadFile(filepath.Join(record, "calls"))
	return strings.FieldsFunc(string(data), func(r rune) bool { return r == '\n' })
}

// codexRig is a codex adapter on a stand-in computer.
type codexRig struct {
	codex  *CodexCLI
	home   string
	record string
	req    Request
}

func newCodexRig(t *testing.T, machine string) codexRig {
	t.Helper()
	r := roots(t, machine, "")
	c, err := Load(r)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	bin, record := fakeCodex(t)
	l := codexLauncher()
	l.lookPath = func(name string) (string, error) {
		if name == codexBinary {
			return bin, nil
		}
		return exec.LookPath(name)
	}
	none := t.TempDir()
	x := &CodexCLI{config: c, launch: l, computer: codexComputer{
		goos:   "darwin",
		getenv: func(string) string { return "" },
		environ: func() []string {
			return []string{"PATH=/usr/bin:/bin", "LANG=en_GB.UTF-8", "OPENAI_API_KEY=k", "CODEX_API_KEY=k",
				"CODEX_ACCESS_TOKEN=k", "HOME=/nowhere"}
		},
		managed: codexManaged{etc: filepath.Join(none, "etc"), preferences: filepath.Join(none, "prefs"), person: "someone"},
		logs:    logsOf(t, probeLogFor()),
	}}
	dir := t.TempDir()
	req := Request{Role: "ruthless-reviewer", Brief: filepath.Join(dir, "brief.md"), Receipt: filepath.Join(dir, "receipt.json"), Dir: dir,
		SessionID: "run-2612300400000000-lane-1-ruthless-reviewer"}
	return codexRig{codex: x, home: r.Home, record: record, req: req}
}

// refused runs the adapter and returns the failure it ends in.
func (r codexRig) refused(t *testing.T) *Failure {
	t.Helper()
	_, _, err := r.codex.Run(context.Background(), r.req)
	var fl *Failure
	if !errors.As(err, &fl) || !fl.Unstarted {
		t.Fatalf("run = %v, want a failure that started no review", err)
	}
	for _, c := range calls(r.record) {
		if c != "--version" {
			t.Fatalf("codex was started with %q", c)
		}
	}
	return fl
}

func wantAll(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(text, w) {
			t.Errorf("%q lacks %q", text, w)
		}
	}
}

func TestEveryRunnerNameHasAKind(t *testing.T) {
	for _, name := range runnerNames {
		k, ok := runnerKinds[name]
		if !ok || k.build == nil || k.admit == nil || len(k.keys) == 0 {
			t.Errorf("runner %s has no whole entry", name)
			continue
		}
		c := mustLoad(t, "", "")
		if got := c.adapter(RunnerConfig{Name: name}).Name(); got != name {
			t.Errorf("the adapter of %s is %s", name, got)
		}
	}
	if len(runnerKinds) != len(runnerNames) {
		t.Errorf("%d entries for %d names", len(runnerKinds), len(runnerNames))
	}
}

// TestCodexKeysAreTheMachinesAlone: a repository turns nothing on.
func TestCodexKeysAreTheMachinesAlone(t *testing.T) {
	for _, repo := range []string{
		`{"runner":{"codex":{}}}`,
		`{"runner":{"codex":{"model":"openai/x"}}}`,
		`{"runner":{"codex":{"profile":"p"}}}`,
		`{"runner":{"codex":{"repositories":["https://example.com/a/b"]}}}`,
	} {
		_, err := Load(roots(t, "", repo))
		if err == nil {
			t.Errorf("%s: loaded", repo)
			continue
		}
		wantAll(t, err.Error(), runnerKey, abcdhome.Display("config.json"))
	}
	c := mustLoad(t, `{"runner":{"codex":{"profile":"reviewer","model":"openai/gpt-5.1-codex"}}}`,
		`{"roles":{"security-reviewer":{"runner":"codex"}}}`)
	if r := c.RouteFor("security-reviewer"); r.Runner != Host {
		t.Errorf("route = %+v, want the host", r)
	}
	wantAll(t, strings.Join(c.Diagnostics, "\n"), "roles.security-reviewer.runner", abcdhome.Display("config.json"))
}

// TestOnlyTheTwoReviewersAreRoutedToCodex.
func TestOnlyTheTwoReviewersAreRoutedToCodex(t *testing.T) {
	c := mustLoad(t, `{"roles":{"ruthless-reviewer":{"runner":"codex"},"security-reviewer":{"runner":"codex"},`+
		`"implementer":{"runner":"codex"},"scribe":{"runner":"codex"},"drain-judge":{"runner":"codex"}},"runner":{"codex":{}}}`, "")
	for _, role := range codexRoles {
		if r := c.RouteFor(role); r.Runner != Codex {
			t.Errorf("%s: route = %+v, want codex", role, r)
		}
	}
	for _, role := range []string{"implementer", "scribe", "drain-judge"} {
		if r := c.RouteFor(role); r.Runner != Host {
			t.Errorf("%s: route = %+v, want the host", role, r)
		}
		wantAll(t, strings.Join(c.Diagnostics, "\n"), "roles."+role+".runner", abcdhome.Display("config.json"))
		route := []oracle.FlagRoute{{Agent: role, Runner: Codex, Text: role + "=codex"}}
		if role != "drain-judge" {
			if err := c.OverrideCell(route); err == nil {
				t.Errorf("%s: a flag route to codex was taken", role)
			}
		}
	}
	err := c.Override([]oracle.FlagRoute{{Agent: "ruthless-reviewer", Runner: Codex, Model: "openai/other", Text: "x"}})
	if err == nil || !strings.Contains(err.Error(), "runner.codex.model") {
		t.Errorf("a flag's model for codex: %v, want a refusal naming runner.codex.model", err)
	}
	if _, err := Load(roots(t, `{"runner":{"fallback_host":"codex","codex":{}}}`, "")); err == nil ||
		!strings.Contains(err.Error(), "fallback_host") {
		t.Errorf("codex as the fallback host: %v, want a refusal", err)
	}
}

// TestCodexModelNeedsNoProviderBlock is the admission criterion.
func TestCodexModelNeedsNoProviderBlock(t *testing.T) {
	c := mustLoad(t, `{"runner":{"codex":{"model":"openai/gpt-5.1-codex"}}}`, "")
	if rc, _ := c.Runner(Codex); rc.Model != "openai/gpt-5.1-codex" {
		t.Fatalf("model = %q", rc.Model)
	}
	for machine, want := range map[string]string{
		`{"runner":{"codex":{"model":"anthropic/claude-x"}}}`:                                      "openai/",
		`{"runner":{"codex":{"model":"gpt-5.1-codex"}}}`:                                           "openai/",
		`{"runner":{"codex":{"model":"openai/a b"}}}`:                                              "plain",
		`{"oracle":{"denylist":["openai/*"]},"runner":{"codex":{"model":"openai/gpt-5.1-codex"}}}`: "denylist",
		`{"oracle":{"api":{"openai":{"base_url":"https://api.openai.com/v1","models":["gpt-4o"]}}},"runner":{"codex":{"model":"openai/gpt-5.1-codex"}}}`: "gpt-5.1-codex",
		`{"runner":{"codex":{"profile":"../x"}}}`:       "runner.codex.profile",
		`{"runner":{"codex":{"repositories":["a b"]}}}`: "runner.codex.repositories",
		`{"runner":{"codex":{"sandbox":"read-only"}}}`:  "sandbox",
		`{"runner":{"claude":{"profile":"reviewer"}}}`:  "profile",
	} {
		if _, err := Load(roots(t, machine, "")); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want a refusal naming %q", machine, err, want)
		}
	}
}

func TestCodexNamesTheUnsetKey(t *testing.T) {
	for machine, key := range map[string]string{
		`{"roles":{"ruthless-reviewer":{"runner":"codex"}},"runner":{"codex":{"model":"openai/x"}}}`: "runner.codex.profile",
		`{"roles":{"ruthless-reviewer":{"runner":"codex"}},"runner":{"codex":{"profile":"p"}}}`:      "runner.codex.model",
		`{}`: "runner.codex",
	} {
		rig := newCodexRig(t, machine)
		wantAll(t, rig.refused(t).Detail, key, abcdhome.Display("config.json"))
		if len(calls(rig.record)) != 0 {
			t.Errorf("%s: codex was started", key)
		}
	}
}

func TestCodexRunsOnlyOnTheOwnMac(t *testing.T) {
	rig := newCodexRig(t, codexMachine)
	rig.codex.computer.goos = "linux"
	wantAll(t, rig.refused(t).Detail, "your own computer only", "linux")
	rig = newCodexRig(t, codexMachine)
	rig.codex.computer.getenv = func(k string) string { return map[string]string{"CI": "true"}[k] }
	wantAll(t, rig.refused(t).Detail, "your own computer only", "CI")
	if len(calls(rig.record)) != 0 {
		t.Error("codex was started")
	}
}

// TestCodexPassingEveryCheckStillSendsNothing: with every check passed, this
// build asks the version and starts no review, and leaves no launch folder.
func TestCodexPassingEveryCheckStillSendsNothing(t *testing.T) {
	rig := newCodexRig(t, codexMachine)
	signedInProfile(t, rig.home)
	wantAll(t, rig.refused(t).Detail, "does not send a review to codex yet")
	if got := calls(rig.record); !slices.Equal(got, []string{"--version"}) {
		t.Errorf("calls = %q", got)
	}
	left, err := os.ReadDir(abcdhome.Path(rig.home, codexLeaf, codexLaunchesLeaf))
	if err != nil || len(left) != 0 {
		t.Errorf("launch folders left: %v, %v", left, err)
	}
}

// TestCodexLaunchLineAndEnvironment: the line and the environment are exactly
// these, with no flag that skips a permission and no key variable.
func TestCodexLaunchLineAndEnvironment(t *testing.T) {
	bin, record := fakeCodex(t)
	d := t.TempDir()
	parent := []string{"PATH=/usr/bin:/bin", "LANG=en_GB.UTF-8", "LC_CTYPE=UTF-8", "OPENAI_API_KEY=k", "CODEX_API_KEY=k",
		"CODEX_ACCESS_TOKEN=k", "HOME=/nowhere", "TMPDIR=/x"}
	env := codexEnv(parent, "", "/h", "/p", "/s")
	args := codexArgs("/w", "/a", "gpt-x")
	if _, err := startCodex(context.Background(), defaultLauncher(), bin, args, env, d, strings.NewReader("the change"), time.Minute); err != nil {
		t.Fatal(err)
	}
	argv, _ := os.ReadFile(filepath.Join(record, "argv"))
	want := "exec\n--json\n--ephemeral\n--strict-config\n--ignore-rules\n-C\n/w\n-o\n/a\n-m\ngpt-x\n-\n"
	if string(argv) != want {
		t.Errorf("argv = %q, want %q", argv, want)
	}
	stdin, _ := os.ReadFile(filepath.Join(record, "stdin"))
	if string(stdin) != "the change" {
		t.Errorf("stdin = %q", stdin)
	}
	data, _ := os.ReadFile(filepath.Join(record, "env"))
	var got []string
	for _, kv := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		name, _, _ := strings.Cut(kv, "=")
		// A shell sets these three for itself.
		if name != "PWD" && name != "SHLVL" && name != "_" {
			got = append(got, kv)
		}
	}
	slices.Sort(got)
	exact := []string{"CODEX_HOME=/p", "CODEX_SQLITE_HOME=/s", "HOME=/h", "LANG=en_GB.UTF-8", "LC_CTYPE=UTF-8", "PATH=/usr/bin:/bin"}
	if !slices.Equal(got, exact) {
		t.Errorf("env = %q, want %q", got, exact)
	}
}

func TestCodexBaselineIsTheGoldenFile(t *testing.T) {
	golden, err := os.ReadFile(filepath.Join("testdata", "codex_config.golden.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(golden) != string(codexBaseline) {
		t.Fatal("the baseline differs from testdata/codex_config.golden.toml; change both only on purpose, and every probe log with them")
	}
	for _, line := range []string{`cli_auth_credentials_store = "file"`, `forced_login_method = "chatgpt"`,
		`model_reasoning_effort = "high"`, `approval_policy = "never"`, `default_permissions = "abcd_reviewer"`,
		`web_search = "disabled"`, `check_for_update_on_startup = false`, `inherit = "core"`, `ignore_default_excludes = false`,
		`":minimal" = "read"`, `"/private/tmp" = "deny"`, `"/private/var/tmp" = "deny"`, `"." = "read"`,
		"[analytics]\nenabled = false", "[feedback]\nenabled = false", "[skills.bundled]\nenabled = false",
		"[permissions.abcd_reviewer.network]\nenabled = false", "project_doc_fallback_filenames = []",
		"hooks = false", "plugins = false", "shell_snapshot = false", "apps = false", "remote_plugin = false"} {
		if !strings.Contains(string(codexBaseline), line+"\n") {
			t.Errorf("the baseline lacks %q", line)
		}
	}
	for _, never := range []string{"mcp_servers", "approvals_reviewer", "danger", `"write"`} {
		if strings.Contains(string(codexBaseline), never) {
			t.Errorf("the baseline holds %q", never)
		}
	}
}

func TestCodexRefusesAChangedConfig(t *testing.T) {
	home := t.TempDir()
	dir := signedInProfile(t, home)
	lines := strings.SplitAfter(string(codexBaseline), "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		changed := slices.Clone(lines)
		changed[i] = "x" + line[1:]
		put(t, filepath.Join(dir, "config.toml"), strings.Join(changed, ""))
		if err := checkCodexProfile(home, "reviewer", codexTestVersion, codexLeftovers); err == nil ||
			!strings.Contains(err.Error(), "config.toml") {
			t.Errorf("changed line %q: %v", line, err)
		}
	}
	put(t, filepath.Join(dir, "config.toml"), string(codexBaseline)+"model = \"x\"\n")
	if err := checkCodexProfile(home, "reviewer", codexTestVersion, codexLeftovers); err == nil {
		t.Error("an added line passed")
	}
}

func TestCodexProfileHoldsOnlyCodexsOwnFiles(t *testing.T) {
	check := func(home string) error {
		return checkCodexProfile(home, "reviewer", codexTestVersion, codexLeftovers)
	}
	home := t.TempDir()
	dir := signedInProfile(t, home)
	put(t, filepath.Join(dir, "installation_id"), "i")
	put(t, filepath.Join(dir, "models_cache.json"), "{}")
	if err := os.MkdirAll(filepath.Join(dir, "tmp", "arg0", "codex-arg0x"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/nowhere", filepath.Join(dir, "tmp", "arg0", "codex-arg0x", "apply_patch")); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := check(home); err != nil {
			t.Fatalf("the listed leftovers: %v", err)
		}
	}
	for name, plant := range map[string]func(dir string) error{
		"extra.txt":          func(d string) error { return os.WriteFile(filepath.Join(d, "extra.txt"), nil, 0o600) },
		"AGENTS.md":          func(d string) error { return os.WriteFile(filepath.Join(d, "AGENTS.md"), nil, 0o600) },
		"AGENTS.override.md": func(d string) error { return os.WriteFile(filepath.Join(d, "AGENTS.override.md"), nil, 0o600) },
		"other.config.toml":  func(d string) error { return os.WriteFile(filepath.Join(d, "other.config.toml"), nil, 0o600) },
		"hooks.json":         func(d string) error { return os.WriteFile(filepath.Join(d, "hooks.json"), nil, 0o600) },
		"skills":             func(d string) error { return os.Mkdir(filepath.Join(d, "skills"), 0o700) },
		"rules":              func(d string) error { return os.Mkdir(filepath.Join(d, "rules"), 0o700) },
		"plugins":            func(d string) error { return os.Mkdir(filepath.Join(d, "plugins"), 0o700) },
		"tmp/other":          func(d string) error { return os.MkdirAll(filepath.Join(d, "tmp", "other"), 0o700) },
		"installation_id":    func(d string) error { return os.Mkdir(filepath.Join(d, "installation_id"), 0o700) },
		"models_cache.json":  func(d string) error { return os.Symlink("/nowhere", filepath.Join(d, "models_cache.json")) },
		"config.toml": func(d string) error {
			if err := os.Rename(filepath.Join(d, "config.toml"), filepath.Join(d, "..", "kept.toml")); err != nil {
				return err
			}
			return os.Symlink(filepath.Join(d, "..", "kept.toml"), filepath.Join(d, "config.toml"))
		},
	} {
		home := t.TempDir()
		dir := signedInProfile(t, home)
		if err := plant(dir); err != nil {
			t.Fatal(err)
		}
		if err := check(home); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v, want a refusal naming it", name, err)
		}
	}
	home = t.TempDir()
	if err := check(home); err == nil || !strings.Contains(err.Error(), codexProbeCommand) {
		t.Errorf("no profile: %v", err)
	}
	if _, err := renderCodexProfile(home, "reviewer"); err != nil {
		t.Fatal(err)
	}
	if err := check(home); err == nil || !strings.Contains(err.Error(), "CODEX_HOME="+abcdhome.Display(codexLeaf, codexProfilesLeaf, "reviewer")+" codex login") {
		t.Errorf("no sign-in: %v, want the sign-in command", err)
	}
}

func TestCodexRefusesManagedSettings(t *testing.T) {
	for _, planted := range []string{"etc/config.toml", "etc/requirements.toml", "prefs/com.openai.codex.plist",
		"prefs/someone/com.openai.codex.plist"} {
		base := t.TempDir()
		m := codexManaged{etc: filepath.Join(base, "etc"), preferences: filepath.Join(base, "prefs"), person: "someone"}
		put(t, filepath.Join(base, "prefs", "com.apple.other.plist"), "")
		if err := m.check(); err != nil {
			t.Fatalf("nothing managed: %v", err)
		}
		put(t, filepath.Join(base, filepath.FromSlash(planted)), "x")
		if err := m.check(); err == nil || !strings.Contains(err.Error(), filepath.Base(planted)) {
			t.Errorf("%s: %v, want a refusal naming it", planted, err)
		}
	}
}

func TestCodexLaunchFolderIsItsOwnAndEmpty(t *testing.T) {
	home := t.TempDir()
	for planted, in := range map[string]string{"AGENTS.md": "work", "AGENTS.override.md": "work", ".codex/x": "work",
		".agents/x": "work", ".zshrc": "home"} {
		d, done, err := makeCodexDirs(home)
		if err != nil {
			t.Fatal(err)
		}
		if err := d.check(nil); err != nil {
			t.Fatalf("a folder just made: %v", err)
		}
		at := d.work
		if in == "home" {
			at = d.home
		}
		put(t, filepath.Join(at, filepath.FromSlash(planted)), "x")
		name, _, _ := strings.Cut(planted, "/")
		if err := d.check(nil); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v, want a refusal naming it", planted, err)
		}
		done()
		if _, err := os.Lstat(d.root); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("the launch folder is left: %v", err)
		}
	}
	d, done, err := makeCodexDirs(home)
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	if err := d.check([]string{home}); err == nil || !strings.Contains(err.Error(), "shared temporary") {
		t.Errorf("under a shared folder: %v", err)
	}
	put(t, filepath.Join(home, ".git", "HEAD"), "ref: refs/heads/main\n")
	if err := d.check(nil); err == nil || !strings.Contains(err.Error(), "another repository") {
		t.Errorf("inside a repository: %v", err)
	}
}

func TestCodexAdmitsOnlyAPassingProbeLog(t *testing.T) {
	if _, err := admittedCodex(logsOf(t, probeLogFor()), codexTestVersion); err != nil {
		t.Fatalf("a passing log: %v", err)
	}
	for why, change := range map[string]func(*CodexProbeLog){
		"item 3":       func(l *CodexProbeLog) { l.Items[2].Outcome = OutcomeRefused },
		"item 7":       func(l *CodexProbeLog) { l.Items[6].Outcome = OutcomeNotShown },
		"cover":        func(l *CodexProbeLog) { l.Items = l.Items[:9] },
		"once each":    func(l *CodexProbeLog) { l.Items[9].Item = 9 },
		"config.toml":  func(l *CodexProbeLog) { l.BaselineSHA256 = "0" },
		"this version": func(l *CodexProbeLog) { l.Platform = "linux" },
		"list":         func(l *CodexProbeLog) { l.ProfileEntries = []CodexProfileEntry{{Path: "skills", Type: entryDir}} },
	} {
		log := probeLogFor()
		change(&log)
		_, err := admittedCodex(logsOf(t, log), codexTestVersion)
		if err == nil {
			t.Errorf("%s: admitted", why)
			continue
		}
		wantAll(t, err.Error(), why, codexTestVersion, "scripts/probe-codex.sh")
	}
	_, err := admittedCodex(codexProbeLogs, "99.0.0")
	if err == nil {
		t.Fatal("an unprobed version was admitted")
	}
	wantAll(t, err.Error(), "99.0.0", "no probe log", "scripts/probe-codex.sh")
}

func TestCodexWithNoLogStartsNoReview(t *testing.T) {
	rig := newCodexRig(t, codexMachine)
	signedInProfile(t, rig.home)
	rig.codex.computer.logs = fstest.MapFS{}
	wantAll(t, rig.refused(t).Detail, codexTestVersion, "scripts/probe-codex.sh")
}

// TestOneCodexLaunchOnAProfile: a second launch waits the role's run time, then
// is refused naming the live launch and its deadline.
func TestOneCodexLaunchOnAProfile(t *testing.T) {
	rig := newCodexRig(t, codexMachine)
	held, release := make(chan struct{}), make(chan struct{})
	first := make(chan error, 1)
	go func() {
		first <- rig.codex.onProfile(context.Background(), "reviewer", rig.req, time.Hour, time.Hour, func() error {
			close(held)
			<-release
			return nil
		})
	}()
	<-held
	ran := false
	err := rig.codex.onProfile(context.Background(), "reviewer", rig.req, 200*time.Millisecond, time.Hour,
		func() error { ran = true; return nil })
	close(release)
	if ferr := <-first; ferr != nil {
		t.Fatal(ferr)
	}
	if err == nil || ran {
		t.Fatalf("a second launch ran on a live profile: %v", err)
	}
	wantAll(t, err.Error(), "reviewer", "ruthless-reviewer's launch", rig.req.Dir, "deadline is 20", "waited")
}

func TestCodexRefusesACredentialInGitConfig(t *testing.T) {
	const secret = "s3cr3t"
	for key, body := range map[string]string{
		"http.https://example.com/.extraheader": "[http \"https://example.com/\"]\n\textraheader = AUTHORIZATION: basic " + secret + "\n",
		"url.https://":                          "[url \"https://u:" + secret + "@example.com/\"]\n\tinsteadOf = https://example.com/\n",
		"remote.origin.url":                     "[remote \"origin\"]\n\turl = https://u:" + secret + "@example.com/a\n",
		"sendemail.smtppass":                    "[sendemail]\n\tsmtppass = " + secret + "\n",
		"":                                      "[user]\n\tname = x\n",
	} {
		d, done, err := makeCodexDirs(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		f, err := os.OpenFile(filepath.Join(d.work, ".git", "config"), os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.WriteString(body)
		_ = f.Close()
		env := codexEnv([]string{"PATH=/usr/bin:/bin"}, "", d.home, d.scratch, d.state)
		err = checkCodexGit(context.Background(), defaultLauncher(), d.work, env, nil)
		done()
		if key == "" {
			if err != nil {
				t.Errorf("a plain configuration: %v", err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), key) || strings.Contains(err.Error(), secret) {
			t.Errorf("%s: %v, want a refusal naming the setting and not its value", key, err)
		}
	}
}

func TestCodexFoldersAreTheOnesTheGuardHolds(t *testing.T) {
	if p := codexProfileDir("/home/x", "reviewer"); !guard.CodexProfileStorePath(p) {
		t.Errorf("the guard does not hold %s", p)
	}
}
