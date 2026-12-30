package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/spendlimit"
)

// suggestedModel is a model's name in the words of a question.
var suggestedModel = regexp.MustCompile(`gemini-[a-z0-9.-]*[a-z0-9]`)

// The setup's question names a model as an example, so the rate table built into
// abcd has a price for it.
func TestEveryModelTheSetupSuggestsHasAPrice(t *testing.T) {
	table, err := spendlimit.ShippedRates()
	if err != nil {
		t.Fatal(err)
	}
	priced := map[string]bool{}
	for _, r := range table.Rates {
		priced[r.Model] = true
	}
	var suggested []string
	for _, q := range typedModelQuestion().Questions {
		for _, b := range q.Material {
			suggested = append(suggested, suggestedModel.FindAllString(b.Text, -1)...)
		}
		suggested = append(suggested, suggestedModel.FindAllString(q.Ask+" "+q.Typed, -1)...)
	}
	if len(suggested) == 0 {
		t.Fatal("the question suggests no model")
	}
	for _, model := range suggested {
		if !priced[model] {
			t.Errorf("the question suggests %s, which the rate table has no price for", model)
		}
	}
}

// writeRateTable puts body where a tree keeps its rate table.
func writeRateTable(t *testing.T, root, body string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rateTableRel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

const madeUpRates = `{"schema_version":1,"pages":{"pricing":"https://cloud.google.com/p","gemini-9-fixed":"https://docs.cloud.google.com/9"},"entries":[
{"model":"gemini-9-fixed","kind":"fixed","prices":{"input":"1","cached_input":"1","output":"1"},"input_window":1000000,"largest_output":60000,
"by_location":{"several":false},"thinking":false,"read":{"pricing":"2026-12-02","gemini-9-fixed":"2026-12-01"}}]}`

// ratesRead is a rate table of two fixed versions, every page read days before
// today.
func ratesRead(days int) string {
	read := time.Now().UTC().AddDate(0, 0, -days).Format(time.DateOnly)
	entry := func(model string) string {
		return fmt.Sprintf(`{"model":%q,"kind":"fixed","prices":{"input":"1","cached_input":"1","output":"1"},"input_window":1000000,`+
			`"largest_output":60000,"by_location":{"several":false},"thinking":false,"read":{"pricing":%q,%q:%q}}`, model, read, model, read)
	}
	return `{"schema_version":1,"pages":{"pricing":"https://cloud.google.com/p","gemini-9-fixed":"https://docs.cloud.google.com/9",` +
		`"gemini-8-fixed":"https://docs.cloud.google.com/8"},"entries":[` + entry("gemini-9-fixed") + "," + entry("gemini-8-fixed") + `]}`
}

// The cut itself refuses on the rate table, with no preview run first: every entry
// too near its last day is named, whether or not a payload is rendered, the practice
// run says the same words, and the tree is left as it was.
func TestAReleaseRefusesOnTheRateTableAndLeavesTheTreeAsItWas(t *testing.T) {
	for _, tc := range []struct {
		name, table string
		says        []string
	}{
		{"stale", ratesRead(100), []string{"gemini-9-fixed", "gemini-8-fixed", "at most 76 days before", "commands/launch.md"}},
		{"not a table", "{", []string{"rate-table: could not be read"}},
	} {
		for _, renders := range []bool{false, true} {
			name := fmt.Sprintf("%s, rendering a payload %v", tc.name, renders)
			repo := shipReadyRepo
			if renders {
				repo = shipRenderableRepo
			}
			r := repo(t)
			r.Write(rateTableRel, tc.table)
			r.Commit("a rate table")
			args := []string{"launch", "ship", "--changelog-json", composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")}
			dest := filepath.Join(t.TempDir(), "payload")
			if renders {
				args = append(args, "--payload-dir", dest)
			}
			before := treeHashes(t, r.Root())
			var said []string
			for _, practice := range []bool{false, true} {
				if practice {
					args = append(args, "--dry-run")
				}
				out, err := shipIn(t, r, args...)
				if err == nil || exitCodeOf(err) != 2 {
					t.Fatalf("%s, practice %v: %v, want exit 2\n%s", name, practice, err, out)
				}
				for _, want := range append(tc.says, "abcd launch ship: ", "nothing was written") {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("%s, practice %v: the refusal does not say %q:\n%v", name, practice, want, err)
					}
				}
				said = append(said, err.Error())
				for _, p := range hashDiff(before, treeHashes(t, r.Root())) {
					// git's own folder is not the tree: a read of the state may
					// refresh its index.
					if !strings.HasPrefix(p, filepath.Join(r.Root(), ".git")+string(filepath.Separator)) {
						t.Errorf("%s, practice %v: a refused cut changed %s", name, practice, p)
					}
				}
				if _, err := os.Lstat(dest); err == nil {
					t.Errorf("%s, practice %v: a refused cut staged a payload", name, practice)
				}
			}
			if said[0] != said[1] {
				t.Errorf("%s: the practice run says other words:\n%s\n%s", name, said[0], said[1])
			}
		}
	}
}

// A table read within its days refuses nothing, and neither does a tree that holds
// none, as a managed repository does.
func TestAReleaseGoesPastFreshPricesAndATreeWithNone(t *testing.T) {
	for name, table := range map[string]string{"fresh": ratesRead(70), "no table": ""} {
		r := shipReadyRepo(t)
		if table != "" {
			r.Write(rateTableRel, table)
			r.Commit("a rate table")
		}
		out, err := shipIn(t, r, "launch", "ship", "--changelog-json", composedPayload(t, t.TempDir(), "v0.4.1", "itd-73"))
		if err != nil {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
		if cut := readFileString(t, filepath.Join(r.Root(), "CHANGELOG.md")); !strings.Contains(cut, "## [0.4.1] - ") {
			t.Errorf("%s: the cut was not written:\n%s", name, cut)
		}
	}
}

// A release already cut and not yet tagged keeps its own refusal, which comes first.
func TestAReleaseInFlightKeepsItsOwnRefusalOverStalePrices(t *testing.T) {
	r := shipReadyRepo(t)
	r.Write("CHANGELOG.md", "# Changelog\n\n## [Unreleased]\n\n## [0.4.1] - 2026-07-20\n\n### Added\n\n- the cut that landed.\n\n"+
		"## [0.4.0] - 2026-07-01\n\n### Added\n\n- the base.\n")
	r.Write(rateTableRel, ratesRead(100))
	r.Commit("a cut that landed, over prices gone stale since")
	out, err := shipIn(t, r, "launch", "ship", "--changelog-json", composedPayload(t, t.TempDir(), "v0.4.2", "itd-73"))
	if exitCodeOf(err) != 1 || !strings.Contains(string(out), "release-in-flight") {
		t.Fatalf("%v, want the cut's own refusal, exit 1\n%s", err, out)
	}
}

// A composer on a provider is paid for its answer, so a cut that stale prices refuse
// is refused before it is called.
func TestStalePricesRefuseTheCutBeforeAProviderIsPaid(t *testing.T) {
	srcRoot := repoRootFromTest(t)
	r := shipReadyRepo(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ABCD_PLUGIN_ROOT", srcRoot)
	t.Chdir(r.Root())
	composed, err := os.ReadFile(composedPayload(t, t.TempDir(), "v0.4.1", "itd-73"))
	if err != nil {
		t.Fatal(err)
	}
	p := newChatFake(t, "local-model", func(string) string { return string(composed) })
	pointMachine(t, home, p.srv.URL, false, "", "release-changelog-composer")
	r.Write(rateTableRel, ratesRead(100))
	r.Commit("a stale rate table")
	before := treeHashes(t, r.Root())
	_, _, err = runCLISplit(t, "launch", "ship", "--json")
	if err == nil || exitCodeOf(err) != 2 || !strings.Contains(err.Error(), "gemini-9-fixed") {
		t.Errorf("%v, want the stale table's refusal, exit 2", err)
	}
	if n := p.calls.Load(); n != 0 {
		t.Errorf("the provider was called %d time(s) for a cut that is refused", n)
	}
	for _, f := range hashDiff(before, treeHashes(t, r.Root())) {
		if !strings.HasPrefix(f, filepath.Join(r.Root(), ".git")+string(filepath.Separator)) {
			t.Errorf("a refused cut changed %s", f)
		}
	}
}

func TestTheReleaseCheckReadsTheTreesOwnRateTable(t *testing.T) {
	now := time.Date(2026, 12, 20, 23, 0, 0, 0, time.UTC)
	root := t.TempDir()
	if pre := rateTablePreflight(root, now); pre != nil {
		t.Fatalf("a tree with no table handed over %+v", pre)
	}
	// Neither does one where a file stands in the place of a folder above it.
	blocked := t.TempDir()
	if err := os.WriteFile(filepath.Join(blocked, "internal"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if pre := rateTablePreflight(blocked, now); pre != nil {
		t.Errorf("a tree whose internal is a file handed over %+v", pre)
	}
	writeRateTable(t, root, madeUpRates)
	pre := rateTablePreflight(root, now)
	if pre == nil || pre.Unreadable != "" || len(pre.Entries) != 1 || !pre.Day.Equal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("measured %+v", pre)
	}
	// The tree's table and not this binary's, by the oldest page it rests on.
	if e := pre.Entries[0]; e.Model != "gemini-9-fixed" || e.Preview || e.Days != 90 || e.Read.Format(time.DateOnly) != "2026-12-01" {
		t.Errorf("entry = %+v", e)
	}
	for name, body := range map[string]string{
		"not JSON":       "{",
		"not a table":    `{"schema_version":1}`,
		"an alias in it": strings.ReplaceAll(madeUpRates, "gemini-9-fixed", "gemini-flash-latest"),
	} {
		writeRateTable(t, root, body)
		if pre := rateTablePreflight(root, now); pre == nil || pre.Unreadable == "" || strings.Contains(pre.Unreadable, root) {
			t.Errorf("%s: measured %+v, want it unreadable with no local path", name, pre)
		}
	}
}
