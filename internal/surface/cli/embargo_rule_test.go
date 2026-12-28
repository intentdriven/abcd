package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/embargo"
	"github.com/intentdriven/abcd/internal/core/embargo/storepath"
	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/spf13/cobra"
)

// embargo_rule_test.go — every output of the embargo's commands says whose the
// steps on an outsider's report are, once: judged on what the commands print,
// for each when it succeeds, refuses and fails.

// ruleTimes is how often one run's output carries the rule, on the terminal or
// across the --json documents of its stdout.
func ruleTimes(t *testing.T, asJSON bool, stdout, stderr string) int {
	t.Helper()
	folded := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	if !asJSON {
		return strings.Count(folded(stdout+"\n"+stderr), embargoOutsiderRule)
	}
	n := strings.Count(folded(stderr), embargoOutsiderRule)
	dec := json.NewDecoder(strings.NewReader(stdout))
	for dec.More() {
		var doc map[string]any
		if err := dec.Decode(&doc); err != nil {
			t.Fatalf("stdout is not JSON documents: %v\n%s", err, stdout)
		}
		if said, ok := doc[outsiderRuleKey]; ok {
			if said != embargoOutsiderRule {
				t.Errorf("%s holds %q", outsiderRuleKey, said)
			}
			n++
		}
	}
	return n
}

// storeFolder is where the fixture repository's embargo store stands.
func storeFolder(t *testing.T, root string) string {
	t.Helper()
	loc, err := storepath.Locate(os.Getenv("HOME"), root)
	if err != nil {
		t.Fatal(err)
	}
	return loc.Path
}

// TestOnlyTheEmbargoCommandsCarryItsRule: the tree of commands alone says which
// carry the rule. Every command is called with a flag it has not got,
// which runs nothing: under `abcd embargo` the refusal carries the rule, and
// anywhere else it is, key for key, the envelope it always was. A result of a
// command outside takes nothing on either.
func TestOnlyTheEmbargoCommandsCarryItsRule(t *testing.T) {
	embargoSurfaceRepo(t)
	paths := [][]string{}
	var walk func(c *cobra.Command, at []string)
	walk = func(c *cobra.Command, at []string) {
		paths = append(paths, at)
		for _, sub := range c.Commands() {
			walk(sub, append(slices.Clone(at), sub.Name()))
		}
	}
	walk(NewRootCommand(), []string{})
	under := 0
	for _, path := range paths {
		embargoes := len(path) > 0 && path[0] == "embargo"
		if embargoes {
			under++
		}
		for _, asJSON := range []bool{false, true} {
			call := append(slices.Clone(path), "--no-such-flag")
			if asJSON {
				call = append([]string{"--json"}, call...)
			}
			var so, se bytes.Buffer
			run(call, strings.NewReader(""), &so, &se)
			want := 0
			if embargoes {
				want = 1
			}
			if n := ruleTimes(t, asJSON, so.String(), se.String()); n != want {
				t.Errorf("%v: the rule stands %d times, want %d\n%s%s", call, n, want, so.String(), se.String())
			}
			if asJSON && !embargoes && so.Len() > 0 {
				for _, key := range jsonKeys(t, so.String()) {
					if !slices.Contains([]string{"abcd", "error", "exit_code", "code", "hint", "next"}, key) {
						t.Errorf("%v: the envelope outside embargo holds %q", call, key)
					}
				}
			}
		}
	}
	if under < 8 {
		t.Fatalf("only %d commands found under embargo", under)
	}
	for _, args := range [][]string{{"mode"}, {"mode", "--json"}, {"rules"}, {"rules", "--json"},
		{"explain", "embargo", "close"}, {"explain", "embargo", "close", "--json"}} {
		var so, se bytes.Buffer
		code := run(args, strings.NewReader(""), &so, &se)
		if code != 0 || strings.Contains(so.String()+se.String(), outsiderRuleKey) || ruleTimes(t, false, so.String(), se.String()) != 0 {
			t.Errorf("%v: exit %d\n%s%s", args, code, so.String(), se.String())
		}
	}
}

// lostWrite is a stdout whose first write fails.
type lostWrite struct {
	bytes.Buffer
	lost bool
}

func (w *lostWrite) Write(p []byte) (int, error) {
	if !w.lost {
		w.lost = true
		return 0, errors.New("the stream is gone")
	}
	return w.Buffer.Write(p)
}

func TestEveryEmbargoOutputSaysWhoseAnOutsidersReportIs(t *testing.T) {
	r := embargoSurfaceRepo(t)
	held := map[string]map[string]bool{}
	note := func(kind string, args []string) {
		verb := ""
		if len(args) > 1 && !strings.HasPrefix(args[1], "-") {
			verb = args[1]
		}
		if held[verb] == nil {
			held[verb] = map[string]bool{}
		}
		held[verb][kind] = true
	}
	runBoth := func(kind string, wantExit int, stdin string, args ...string) {
		t.Helper()
		note(kind, args)
		for _, asJSON := range []bool{false, true} {
			call := slices.Clone(args)
			if asJSON {
				call = append(call, "--json")
			}
			code, out, errs := runEmbargo(t, stdin, call...)
			if code != wantExit {
				t.Errorf("%v: exit %d, want %d\nstdout: %s\nstderr: %s", call, code, wantExit, out, errs)
				continue
			}
			if n := ruleTimes(t, asJSON, out, errs); n != 1 {
				t.Errorf("%v (%s): the rule stands %d times\nstdout: %s\nstderr: %s", call, kind, n, out, errs)
			}
		}
	}
	result := func(stdin string, args ...string) { t.Helper(); runBoth("result", 0, stdin, args...) }
	refusal := func(exit int, stdin string, args ...string) { t.Helper(); runBoth("refusal", exit, stdin, args...) }
	// lost is a failure every sub-verb can meet: the run gets as far as its
	// --json document and that cannot be written.
	lost := func(stdin string, args ...string) {
		t.Helper()
		note("failure", args)
		call := append(slices.Clone(args), "--json")
		if code, so, se := runEmbargo(t, stdin, call...); code != 0 {
			t.Errorf("%v: exit %d before its document is lost\n%s%s", call, code, so, se)
		}
		out := &lostWrite{}
		var se bytes.Buffer
		code := run(call, strings.NewReader(stdin), out, &se)
		if code != 1 || !out.lost {
			t.Errorf("%v: exit %d, document lost %v\n%s%s", call, code, out.lost, out.String(), se.String())
		}
		if n := ruleTimes(t, true, out.String(), se.String()); n != 1 {
			t.Errorf("%v (failure): the rule stands %d times\nstdout: %s\nstderr: %s", call, n, out.String(), se.String())
		}
	}

	// Refusals before there is a store.
	refusal(2, "", "embargo", "triage", surfaceGHSA, "vulnerability", "--by", "Alice")
	refusal(2, "", "embargo", "publish")
	refusal(2, "", "embargo", "close", surfaceGHSA)

	seedEmbargo(t)
	result("", "embargo", "intake")
	lost("", "embargo", "intake")
	result("", "embargo", "triage", surfaceGHSA, "vulnerability", "--by", "Alice", "--dry-run")
	result("", "embargo", "triage", surfaceGHSA, "vulnerability", "--by", "Alice")
	r.Write("parser.go", "package parser\n")
	r.Commit("fix: tighten the parser")
	result("", "embargo", "fixed", surfaceGHSA, r.Git("rev-parse", "HEAD")[:12])

	bare := filepath.Join(t.TempDir(), "origin.git")
	initBare(t, bare)
	r.Git("config", "remote.origin.url", bare)
	t.Cleanup(embargo.SwapOriginRepoForTest(func(string) (string, error) { return "example/example", nil }))
	r.Git("tag", "v0.1.0")
	r.Git("push", "-q", "origin", "refs/tags/v0.1.0")

	result("", "embargo")
	result("", "embargo", "--list")
	result("", "embargo", "publish")
	result("fix: tighten the parser\n", "embargo", "check", "--file", "-")

	refusal(2, "", "embargo", "queue")
	if err := os.MkdirAll(filepath.Join(r.Root(), filepath.FromSlash(mode.TierRelPath)), 0o700); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := runEmbargo(t, "", "mode", "autonomous", "--until", "09:00"); code != 0 {
		t.Fatalf("mode autonomous: exit %d, %s%s", code, out, errs)
	} else if ruleTimes(t, false, out, errs) != 0 {
		t.Errorf("a command outside the embargo carries its rule: %s%s", out, errs)
	}
	// A queue the away record cannot take, on the terminal and in --json.
	away, err := autonomy.StoreAt(os.Getenv("HOME"), r.Git("rev-list", "--max-parents=0", "HEAD"))
	if err != nil {
		t.Fatal(err)
	}
	shut := func(perm os.FileMode) {
		t.Helper()
		if err := os.Chmod(away.Dir(), perm); err != nil {
			t.Fatal(err)
		}
	}
	shut(0o500)
	t.Cleanup(func() { shut(0o700) })
	runBoth("failure", 1, "", "embargo", "queue")
	shut(0o700)
	result("", "embargo", "queue")
	lost("", "embargo")
	lost("", "embargo", "queue")
	lost("", "embargo", "publish")
	lost("", "embargo", "fixed", surfaceGHSA, r.Git("rev-parse", "HEAD")[:12])
	lost("", "embargo", "triage", surfaceGHSA, "vulnerability", "--by", "Alice", "--dry-run")
	lost("fix: tighten the parser\n", "embargo", "check", "--file", "-")

	// A second verdict that drafts a closing text, then what close shows.
	result("", "embargo", "triage", surfaceGHSA, "not-a-vulnerability", "--by", "Alice", "--reason", "the behaviour is documented")
	result("", "embargo", "close", surfaceGHSA)
	lost("", "embargo", "close", surfaceGHSA)

	// Each sub-verb's own refusals, a finding and a usage error among them.
	refusal(2, "", "embargo", "intake", "extra")
	refusal(2, "", "embargo", "fixed", "iss-1", "0000000")
	refusal(2, "", "embargo", "check", "--range", "nonsense")
	refusal(2, "fixes "+surfaceGHSA+"\n", "embargo", "check", "--file", "-")
	refusal(2, "", "embargo", "close", surfaceGHSA, "--no-such-flag")
	refusal(2, "", "embargo", "publish", "--release", "v1")
	refusal(2, "", "embargo", "unknown")
	if err := os.Chmod(storeFolder(t, r.Root()), 0o755); err != nil {
		t.Fatal(err)
	}
	refusal(2, "", "embargo")
	if err := os.Chmod(storeFolder(t, r.Root()), 0o700); err != nil {
		t.Fatal(err)
	}

	// A flag that asks for no help, and help asked beside a flag there is not,
	// run or refuse like any other call.
	refusal(2, "", "embargo", "publish", "--help=false", "--release", "v1")
	refusal(2, "", "embargo", "--help", "--no-such-flag")

	// Help is no output of a run.
	var so, se bytes.Buffer
	if code := run([]string{"embargo", "publish", "--help"}, strings.NewReader(""), &so, &se); code != 0 || ruleTimes(t, false, so.String(), se.String()) != 0 {
		t.Errorf("help: exit %d\n%s%s", code, so.String(), se.String())
	}

	// A sub-verb added to the embargo is held here too.
	verbs := []string{""}
	for _, c := range NewRootCommand().Commands() {
		if c.Name() != "embargo" {
			continue
		}
		for _, sub := range c.Commands() {
			verbs = append(verbs, sub.Name())
		}
	}
	if len(verbs) < 2 {
		t.Fatal("no sub-verb of embargo was found")
	}
	for _, verb := range verbs {
		for _, kind := range []string{"result", "refusal", "failure"} {
			if !held[verb][kind] {
				t.Errorf("abcd embargo %s has no %s case here: add one, so what it prints is held to carry the rule", verb, kind)
			}
		}
	}
}

// TestAStopForAnOldHomeFolderCarriesTheEmbargoRule: the stop returns before any
// command runs, and an embargo command's still says the rule.
func TestAStopForAnOldHomeFolderCarriesTheEmbargoRule(t *testing.T) {
	stoppedHome(t, false)
	for _, asJSON := range []bool{false, true} {
		args := []string{"embargo"}
		if asJSON {
			args = append(args, "--json")
		}
		code, out, errs := runEmbargo(t, "", args...)
		if n := ruleTimes(t, asJSON, out, errs); code != 1 || n != 1 {
			t.Errorf("%v: exit %d, the rule stands %d times\nstdout: %s\nstderr: %s", args, code, n, out, errs)
		}
	}
}

// The closing line of the embargo's commands gives the person the steps on a
// report from outside, so it also names the one close the page grants a
// session on auto for such a report.
func TestTheOutsiderLineNamesTheOneCloseAutoMakes(t *testing.T) {
	page, err := os.ReadFile(filepath.Join(repoRootFromTest(t), "commands", "embargo.md"))
	if err != nil {
		t.Fatal(err)
	}
	grant := "A report from outside the project is closed this way only on a verdict the person recorded."
	if !strings.Contains(strings.Join(strings.Fields(string(page)), " "), grant) {
		t.Fatalf("commands/embargo.md no longer holds the grant %q, so the line's exception needs another look", grant)
	}
	for _, words := range []string{"on auto", "may close", "judged not a vulnerability"} {
		if !strings.Contains(embargoOutsiderRule, words) {
			t.Errorf("the line does not say %q: %s", words, embargoOutsiderRule)
		}
	}
}
