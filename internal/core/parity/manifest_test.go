package parity

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// fixtureHooks wires two events, one of them with the matcher `Bash|Write`,
// each through a shim that runs the plugin's binary, so the resolver also
// yields the shims and the binary as entries of origin hook-command.
const fixtureHooks = `{"hooks": {
	"SessionStart": [{"hooks": [{"type": "command", "command": "sh \"${CLAUDE_PLUGIN_ROOT}/hooks/session-start.sh\""}]}],
	"PreToolUse": [{"matcher": "Bash|Write", "hooks": [{"type": "command", "command": "sh \"${CLAUDE_PLUGIN_ROOT}/hooks/pre-tool-use.sh\""}]}]
}}`

// writeFixturePlugin writes a plugin tree of two commands (one nested), one
// agent, one skill and the given hooks.json, and returns its root.
func writeFixturePlugin(t *testing.T, hooks string) string {
	t.Helper()
	root := t.TempDir()
	for rel, body := range map[string]string{
		".claude-plugin/plugin.json":  `{"name": "abcd"}`,
		"commands/intent.md":          "# intent\n",
		"commands/ns/nested.md":       "# nested\n",
		"agents/ruthless-reviewer.md": "# agent\n",
		"skills/tidy/SKILL.md":        "# skill\n",
		"hooks/hooks.json":            hooks,
		"hooks/session-start.sh":      "\"${CLAUDE_PLUGIN_ROOT}/abcd\" hook prompt-router-reset\n",
		"hooks/pre-tool-use.sh":       "\"${CLAUDE_PLUGIN_ROOT}/abcd\" guard hook\n",
	} {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func derive(t *testing.T, root string) Manifest {
	t.Helper()
	m, err := deriveManifest(launch.NewDirTree(root))
	if err != nil {
		t.Fatalf("derive the parity manifest: %v", err)
	}
	return m
}

func ids(m Manifest) []string {
	out := make([]string, 0, len(m.Entries))
	for _, e := range m.Entries {
		out = append(out, e.ID)
	}
	return out
}

// fixedIDs are the entries every manifest holds whatever the plugin files say:
// the reference shim's four controls and the guard-health check.
var fixedIDs = []string{
	"health:guard",
	"hook-control:failed-guard-loud",
	"hook-control:killed-guard-holds",
	"hook-control:old-home-stop",
	"hook-control:path-binary-refused",
}

// TestParityManifestFixtureTree: over a fixture plugin of two commands (one
// nested), one agent, one skill and a hooks.json of two events, one with the
// matcher `Bash|Write`, the manifest holds exactly those eight ids beside the
// four hook-control ids and health:guard, sorted, and none of the shims or the
// binary the hook commands run.
func TestParityManifestFixtureTree(t *testing.T) {
	root := writeFixturePlugin(t, fixtureHooks)
	m := derive(t, root)
	want := append([]string{
		"agent:ruthless-reviewer",
		"command:intent",
		"command:ns:nested",
		"hook:PreToolUse",
		"hook:PreToolUse:Bash",
		"hook:PreToolUse:Write",
		"hook:SessionStart",
		"skill:tidy",
	}, fixedIDs...)
	sort.Strings(want)
	if got := ids(m); !slices.Equal(got, want) {
		t.Errorf("manifest ids:\n got  %v\n want %v", got, want)
	}
	assertNoHookCommandEntry(t, root, m)
}

// assertNoHookCommandEntry fails on any entry that is the reference host's
// wiring rather than an entry: a shim or the binary a hook command runs, as the
// resolver reads them from root (origin hook-command). It also fails when root
// declares none, so the check cannot pass vacuously.
func assertNoHookCommandEntry(t *testing.T, root string, m Manifest) {
	t.Helper()
	surface, err := launch.ResolveInstallSurface(launch.NewDirTree(root))
	if err != nil {
		t.Fatal(err)
	}
	wiring := map[string]bool{}
	for _, s := range surface.Entries {
		if s.Origin == launch.OriginHookCommand {
			wiring[s.Path] = true
		}
	}
	if !wiring["abcd"] {
		t.Fatalf("the tree declares no hook command running the binary: %+v", surface.Entries)
	}
	for _, e := range m.Entries {
		name := e.ID[strings.Index(e.ID, ":")+1:]
		if wiring[e.Source] || (e.Kind == KindHook && wiring[name]) {
			t.Errorf("entry %+v is a hook command's target, not an entry", e)
		}
	}
}

// TestParityManifestThisTree: over this repository's plugin files, the
// manifest's count of each kind equals what the reference host loads, counted
// here without the resolver: the command pages under commands/, the agent pages
// directly under agents/, the skills under skills/, the events hooks/hooks.json
// wires and the tokens of their matchers, plus the four controls and the
// health entry.
func TestParityManifestThisTree(t *testing.T) {
	root, err := fsutil.ModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	m := derive(t, root)

	want := map[Kind]int{KindHookControl: 4, KindHealth: 1}
	_ = filepath.WalkDir(filepath.Join(root, "commands"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() && strings.HasSuffix(p, ".md") {
			want[KindCommand]++
		}
		return nil
	})
	agents, _ := filepath.Glob(filepath.Join(root, "agents", "*.md"))
	want[KindAgent] = len(agents)
	skills, _ := filepath.Glob(filepath.Join(root, "skills", "*", "SKILL.md"))
	want[KindSkill] = len(skills)

	raw, err := os.ReadFile(filepath.Join(root, "hooks", "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, groups := range doc.Hooks {
		want[KindHook]++
		tokens := map[string]bool{}
		for _, g := range groups {
			for _, tok := range strings.Split(g.Matcher, "|") {
				if tok = strings.TrimSpace(tok); tok != "" {
					tokens[tok] = true
				}
			}
		}
		want[KindHook] += len(tokens)
	}
	if want[KindCommand] == 0 || want[KindAgent] == 0 || want[KindHook] == 0 {
		t.Fatalf("this tree's plugin files were not found under %s: %v", root, want)
	}

	got := map[Kind]int{}
	for _, e := range m.Entries {
		got[e.Kind]++
	}
	for _, k := range []Kind{KindCommand, KindAgent, KindSkill, KindHook, KindHookControl, KindHealth} {
		if got[k] != want[k] {
			t.Errorf("%s entries: %d, want %d", k, got[k], want[k])
		}
	}
	if len(m.Entries) != sum(want) {
		t.Errorf("manifest holds %d entries, want %d", len(m.Entries), sum(want))
	}
	assertNoHookCommandEntry(t, root, m)
}

func sum(counts map[Kind]int) int {
	n := 0
	for _, c := range counts {
		n += c
	}
	return n
}

// missingOracles returns each control whose oracle test is not declared by any
// Go test file under root.
func missingOracles(t *testing.T, root string, controls []Control) []string {
	t.Helper()
	declared := map[string]bool{}
	decl := regexp.MustCompile(`(?m)^func (Test\w+)\(`)
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); p != root && (strings.HasPrefix(name, ".") || name == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		body, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range decl.FindAllStringSubmatch(string(body), -1) {
			declared[m[1]] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, c := range controls {
		if !declared[c.Oracle] {
			out = append(out, c.Name+" ("+c.Oracle+")")
		}
	}
	return out
}

// TestParityManifestControlOracles: each hook-control entry names the
// reference shim test that is its oracle, and every named oracle is a test in
// this source tree; a list naming a test that does not exist is caught, naming
// it, so the check is shown able to fail.
func TestParityManifestControlOracles(t *testing.T) {
	root, err := fsutil.ModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	controls := shimControls()
	if len(controls) != 4 {
		t.Fatalf("shimControls() = %d entries, want the reference shim's four", len(controls))
	}
	if missing := missingOracles(t, root, controls); len(missing) > 0 {
		t.Errorf("hook-control oracles no longer in the source tree: %v", missing)
	}
	m := derive(t, writeFixturePlugin(t, fixtureHooks))
	for _, c := range controls {
		i := slices.IndexFunc(m.Entries, func(e Entry) bool { return e.ID == "hook-control:"+c.Name })
		if i < 0 || m.Entries[i].Oracle != c.Oracle {
			t.Errorf("hook-control:%s does not carry its oracle %s in the manifest", c.Name, c.Oracle)
		}
	}

	ghost := append(slices.Clone(controls), Control{Name: "ghost", Oracle: "TestNoSuchShimOracleExists"})
	missing := missingOracles(t, root, ghost)
	if len(missing) != 1 || !strings.Contains(missing[0], "TestNoSuchShimOracleExists") {
		t.Errorf("a list naming a missing oracle must be caught naming it, got %v", missing)
	}
}

// TestParityManifestClasses: the entries classed control are exactly the
// PreToolUse event, each of its matcher tokens, UserPromptSubmit, the
// hook-control entries and health:guard; every other entry is a convenience;
// and a token added to PreToolUse's matcher is a control the moment it
// appears.
func TestParityManifestClasses(t *testing.T) {
	widened := strings.Replace(fixtureHooks, `"Bash|Write"`, `"Bash|Write|Read"`, 1)
	widened = strings.Replace(widened, `"SessionStart"`,
		`"UserPromptSubmit": [{"hooks": [{"type": "command", "command": "true"}]}], "SessionStart"`, 1)
	m := derive(t, writeFixturePlugin(t, widened))

	wantControl := append([]string{
		"hook:PreToolUse",
		"hook:PreToolUse:Bash",
		"hook:PreToolUse:Read",
		"hook:PreToolUse:Write",
		"hook:UserPromptSubmit",
	}, fixedIDs...)
	sort.Strings(wantControl)
	var control []string
	for _, e := range m.Entries {
		switch e.Class {
		case ClassControl:
			control = append(control, e.ID)
		case ClassConvenience:
		default:
			t.Errorf("entry %s carries class %q, neither control nor convenience", e.ID, e.Class)
		}
	}
	if !slices.Equal(control, wantControl) {
		t.Errorf("control entries:\n got  %v\n want %v", control, wantControl)
	}
}

// TestParityManifestEncodesByteIdentically: two derivations over the same tree
// encode to the same bytes, and so does a third under a changed TZ and HOME,
// since the manifest reads no clock and no environment.
func TestParityManifestEncodesByteIdentically(t *testing.T) {
	root := writeFixturePlugin(t, fixtureHooks)
	encode := func() []byte {
		t.Helper()
		b, err := derive(t, root).Encode()
		if err != nil {
			t.Fatalf("encode: %v", err)
		}
		return b
	}
	first, second := encode(), encode()
	if len(first) == 0 || !bytes.Equal(first, second) {
		t.Fatalf("two derivations differ or are empty:\n%s\n---\n%s", first, second)
	}
	t.Setenv("TZ", "Pacific/Kiritimati")
	t.Setenv("HOME", t.TempDir())
	if third := encode(); !bytes.Equal(first, third) {
		t.Errorf("a derivation under another TZ and HOME differs:\n%s\n---\n%s", first, third)
	}
	var back Manifest
	if err := json.Unmarshal(first, &back); err != nil || len(back.Entries) != len(derive(t, root).Entries) {
		t.Errorf("the encoding does not read back as the manifest: %v", err)
	}
}
