package cli

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/findings"
	"github.com/intentdriven/abcd/internal/core/issueschema"
)

// The ledger a capture verb addresses is the CHECKOUT's ledger, wherever in the
// checkout the caller happens to stand. These are iss-2609090951291524's
// detectors: the front doors handed the working directory to the core as the
// repo root, verbatim, so a verb run from a subdirectory read an empty ledger
// and a write minted a second one under that subdirectory — silently in both
// directions, and out of reach of every gate that reads the real ledger.

// captureLedgerFixture builds a git working tree with a seeded ledger and a
// package-shaped subdirectory two levels down, and returns both plus the ids it
// seeded. HOME is redirected so nothing consults the developer's own home.
//
// The seeded checkout is the same for every test that asks for n records, so
// the first one built of each n is kept and every later one is a copy of it
// (fixture_template_test.go): seeding it ran capture n times, a few dozen git
// processes.
func captureLedgerFixture(t *testing.T, n int) (repo, sub string, ids []string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	repo = t.TempDir()
	if !templateGit() {
		return seedCaptureLedger(t, repo, n)
	}
	key := "capture-ledger-" + strconv.Itoa(n)
	fixtureTemplates.mu.Lock()
	tpl, kept := fixtureTemplates.byKey[key]
	fixtureTemplates.mu.Unlock()
	if !kept {
		repo, sub, ids = seedCaptureLedger(t, repo, n)
		// Only the checkout is kept: the seeding leaves nothing in the home
		// but what gittest.Env lays there, which each copy's Env lays again.
		// A seeding that wrote more keeps no template, and the next test
		// seeds its own.
		if onlyGittestHome(t, home) {
			fixtureTemplate(t, key, func(dir string) {
				copyFixture(t, repo, filepath.Join(dir, "repo"))
				if err := os.WriteFile(filepath.Join(dir, "ids"), []byte(strings.Join(ids, "\n")), 0o644); err != nil {
					t.Fatal(err)
				}
			})
		}
		return repo, sub, ids
	}
	copyCheckout(t, filepath.Join(tpl, "repo"), repo)
	raw, err := os.ReadFile(filepath.Join(tpl, "ids"))
	if err != nil {
		t.Fatal(err)
	}
	if n > 0 {
		ids = strings.Split(string(raw), "\n")
	}
	repo = realPath(t, repo)
	sub = filepath.Join(repo, "internal", "core")
	t.Chdir(repo)
	return repo, sub, ids
}

// seedCaptureLedger lays captureLedgerFixture's checkout out at repo with git
// and n captures.
func seedCaptureLedger(t *testing.T, repo string, n int) (_, sub string, ids []string) {
	t.Helper()
	gitInitAt(t, repo)
	// One empty root commit, so the tree is a checkout with a history rather than
	// an unborn branch. A read-only verb that walks history (`capture mentions`)
	// cannot be asked which ledger it addressed in a repository that has no
	// commit to walk; the commit is deliberately empty, so it adds no evidence of
	// its own and every other case in this file sees exactly the tree it saw
	// before.
	gitCommitAt(t, repo, "fixture: the checkout's first commit")
	repo = realPath(t, repo)
	sub = filepath.Join(repo, "internal", "core")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(repo)
	for i := 0; i < n; i++ {
		var res struct {
			ID string `json:"id"`
		}
		out := runCLI(t, "capture", "a seeded observation number "+string(rune('a'+i))+" for the root ledger", "--json")
		if err := json.Unmarshal(out, &res); err != nil {
			t.Fatalf("seed capture %d: not JSON: %v\n%s", i, err, out)
		}
		ids = append(ids, res.ID)
	}
	return repo, sub, ids
}

// openCount reads the bare board's open count from wherever the process stands.
func openCount(t *testing.T) int {
	t.Helper()
	var board struct {
		OpenCount int `json:"open_count"`
	}
	out := runCLI(t, "capture", "--json")
	if err := json.Unmarshal(out, &board); err != nil {
		t.Fatalf("capture --json: not JSON: %v\n%s", err, out)
	}
	return board.OpenCount
}

// noStrayLedger fails when a ledger skeleton exists anywhere under dir.
func noStrayLedger(t *testing.T, verb, dir string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, ".abcd")); err == nil {
		t.Errorf("`capture %s` minted a second ledger at %s/.abcd — a record filed there is invisible to every gate that reads the checkout's ledger", verb, dir)
	}
}

// TestCaptureStatusFromSubdirectoryReadsTheCheckoutLedger is the headline
// reproduction, asserted on a real record count rather than on a bare
// non-error: the same tree, read from two directories, must report one ledger.
func TestCaptureStatusFromSubdirectoryReadsTheCheckoutLedger(t *testing.T) {
	repo, sub, ids := captureLedgerFixture(t, 3)

	fromRoot := openCount(t)
	if fromRoot != len(ids) {
		t.Fatalf("from the checkout root the board reports open %d, want %d (the fixture is wrong, not the subject)", fromRoot, len(ids))
	}
	t.Chdir(sub)
	fromSub := openCount(t)
	if fromSub != fromRoot {
		t.Fatalf("`capture` reports open %d from %s and open %d from the checkout root: the verb addressed a ledger that is not the checkout's",
			fromSub, strings.TrimPrefix(sub, repo+string(filepath.Separator)), fromRoot)
	}
}

// TestCaptureWriteFromSubdirectoryLandsInTheCheckoutLedger is the write half:
// the record must appear in the checkout's ledger, and no second ledger may
// appear under the subdirectory the caller happened to stand in.
func TestCaptureWriteFromSubdirectoryLandsInTheCheckoutLedger(t *testing.T) {
	repo, sub, ids := captureLedgerFixture(t, 2)

	t.Chdir(sub)
	var res struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	out := runCLI(t, "capture", "an observation filed from a package directory", "--json")
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("capture --json: not JSON: %v\n%s", err, out)
	}
	landed := filepath.Join(repo, filepath.FromSlash(res.Path))
	if _, err := os.Stat(landed); err != nil {
		t.Errorf("the record %s reported at %q is not in the checkout ledger: %v", res.ID, res.Path, err)
	}
	noStrayLedger(t, "<text>", sub)
	if n := len(ids) + 1; openCount(t) != n {
		t.Errorf("after a capture from the subdirectory the board reports open %d, want %d", openCount(t), n)
	}
}

// captureVerbCase is one registered capture verb plus the assertion that proves
// the ledger it addressed was the checkout's.
type captureVerbCase struct {
	// setup, where set, readies the checkout before the verb runs.
	setup func(t *testing.T, repo string)
	args  func(ids []string, item string) []string
	check func(t *testing.T, repo string, ids []string, item string, out []byte, err error)
}

// TestEveryCaptureVerbAddressesTheCheckoutLedger table-drives the whole verb
// surface, and DERIVES the roster from the command tree rather than from a
// hand-kept list: a verb added to `capture` with no case here fails this test
// rather than slipping past it.
func TestEveryCaptureVerbAddressesTheCheckoutLedger(t *testing.T) {
	cases := map[string]captureVerbCase{
		// The bare form: the read-only board, which must count the checkout's
		// records and not the subdirectory's absence of any.
		"": {
			args: func([]string, string) []string { return []string{"capture", "--json"} },
			check: func(t *testing.T, _ string, ids []string, _ string, out []byte, err error) {
				if err != nil {
					t.Fatalf("capture: %v\n%s", err, out)
				}
				var board struct {
					OpenCount   int `json:"open_count"`
					Outstanding struct {
						Undispositioned []struct {
							ID string `json:"id"`
						} `json:"undispositioned"`
					} `json:"reading_outstanding"`
				}
				if jerr := json.Unmarshal(out, &board); jerr != nil {
					t.Fatalf("capture --json: not JSON: %v\n%s", jerr, out)
				}
				if board.OpenCount != len(ids) {
					t.Errorf("the board reports open %d from the subdirectory, want the checkout's %d", board.OpenCount, len(ids))
				}
				// The board's other half reads the ledger through its own path,
				// so it is asserted separately: one resolved root, both halves.
				if len(board.Outstanding.Undispositioned) != 1 {
					t.Errorf("the board's outstanding-readings roster names %d item(s) from the subdirectory, want the checkout's 1",
						len(board.Outstanding.Undispositioned))
				}
			},
		},
		"list": {
			args: func([]string, string) []string { return []string{"capture", "list", "--open", "--json"} },
			check: func(t *testing.T, _ string, ids []string, _ string, out []byte, err error) {
				if err != nil {
					t.Fatalf("capture list: %v\n%s", err, out)
				}
				var res struct {
					Issues []struct {
						ID string `json:"id"`
					} `json:"issues"`
				}
				if jerr := json.Unmarshal(out, &res); jerr != nil {
					t.Fatalf("capture list --json: not JSON: %v\n%s", jerr, out)
				}
				if len(res.Issues) != len(ids) {
					t.Errorf("list returns %d open issue(s) from the subdirectory, want the checkout's %d", len(res.Issues), len(ids))
				}
			},
		},
		// The advisory listing reads TWO things — the ledger and the history — and
		// both must be the checkout's. The open count is what proves the ledger
		// half from a subdirectory; the ref it reports proves it found a history
		// at all rather than degrading to an empty, reassuring answer.
		"mentions": {
			args: func([]string, string) []string { return []string{"capture", "mentions", "--json"} },
			check: func(t *testing.T, _ string, ids []string, _ string, out []byte, err error) {
				if err != nil {
					t.Fatalf("capture mentions: %v\n%s", err, out)
				}
				var res struct {
					Ref         string `json:"ref"`
					OpenRecords int    `json:"open_records"`
				}
				if jerr := json.Unmarshal(out, &res); jerr != nil {
					t.Fatalf("capture mentions --json: not JSON: %v\n%s", jerr, out)
				}
				if res.OpenRecords != len(ids) {
					t.Errorf("mentions reports %d open record(s) from the subdirectory, want the checkout's %d",
						res.OpenRecords, len(ids))
				}
				if res.Ref == "" {
					t.Errorf("mentions names no ref: it walked no history and said so nowhere")
				}
			},
		},
		"resolve": {
			args: func(ids []string, _ string) []string {
				return []string{"capture", "resolve", ids[0], "closed by the same change",
					"--impact", "internal", "--grounds", "pursued: the trail must stay in one ledger", "--json"}
			},
			check: func(t *testing.T, repo string, ids []string, _ string, out []byte, err error) {
				if err != nil {
					t.Fatalf("capture resolve %s from the subdirectory: %v\n%s", ids[0], err, out)
				}
				assertRecordIn(t, repo, "resolved", ids[0])
			},
		},
		"wontfix": {
			args: func(ids []string, _ string) []string {
				return []string{"capture", "wontfix", ids[1], "the behaviour is intended", "--json"}
			},
			check: func(t *testing.T, repo string, ids []string, _ string, out []byte, err error) {
				if err != nil {
					t.Fatalf("capture wontfix %s from the subdirectory: %v\n%s", ids[1], err, out)
				}
				assertRecordIn(t, repo, "wontfix", ids[1])
			},
		},
		"link": {
			args: func(ids []string, _ string) []string {
				return []string{"capture", "link", ids[2], "--blocked-by", ids[0], "--json"}
			},
			check: func(t *testing.T, repo string, ids []string, _ string, out []byte, err error) {
				if err != nil {
					t.Fatalf("capture link %s from the subdirectory: %v\n%s", ids[2], err, out)
				}
				body := recordBody(t, repo, "open", ids[2])
				if !strings.Contains(body, "blocked_by: ["+ids[0]+"]") {
					t.Errorf("link from the subdirectory left the checkout's record %s without the edge:\n%s", ids[2], body)
				}
			},
		},
		"promote": {
			args: func(ids []string, _ string) []string {
				return []string{"capture", "promote", ids[2], "--grounds", "pursued: this observation is worth an intent of its own", "--json"}
			},
			check: func(t *testing.T, repo string, ids []string, _ string, out []byte, err error) {
				if err != nil {
					t.Fatalf("capture promote %s from the subdirectory: %v\n%s", ids[2], err, out)
				}
				body := recordBody(t, repo, "open", ids[2])
				if !strings.Contains(body, "related_intents") {
					t.Errorf("promote from the subdirectory left the checkout's record %s unstamped:\n%s", ids[2], body)
				}
			},
		},
		"migrate": {
			args: func(_ []string, _ string) []string {
				return []string{"capture", "migrate", "--json"}
			},
			check: func(t *testing.T, repo string, ids []string, _ string, out []byte, err error) {
				if err != nil {
					t.Fatalf("capture migrate from the subdirectory: %v\n%s", err, out)
				}
				var res struct {
					Scanned int `json:"scanned"`
				}
				if jerr := json.Unmarshal(out, &res); jerr != nil {
					t.Fatalf("capture migrate --json: not JSON: %v\n%s", jerr, out)
				}
				// The report reads the checkout's ledger: every record the fixture
				// filed there is scanned, where a subdirectory ledger holds none.
				if res.Scanned < len(ids) {
					t.Errorf("migrate from the subdirectory scanned %d record(s); the checkout's ledger holds at least %d", res.Scanned, len(ids))
				}
			},
		},
		"defer": {
			// The seeded records are minor, so the checkout's ledger answers with
			// the grade refusal; a subdirectory ledger would not know the id at all.
			args: func(ids []string, _ string) []string {
				return []string{"capture", "defer", ids[0], "--after", "v0.1.0", "--reason", "carried past this cut", "--json"}
			},
			check: func(t *testing.T, _ string, ids []string, _ string, out []byte, err error) {
				if err == nil || !strings.Contains(string(out)+err.Error(), "only a major or critical record") {
					t.Fatalf("capture defer %s from the subdirectory did not read the checkout's record: %v\n%s", ids[0], err, out)
				}
			},
		},
		// The remedy lands on the checkout's record; a subdirectory ledger would
		// not know the id at all.
		"remedy": {
			args: func(ids []string, _ string) []string {
				return []string{"capture", "remedy", ids[0], "make the map before the first write", "--json"}
			},
			check: func(t *testing.T, repo string, ids []string, _ string, out []byte, err error) {
				if err != nil {
					t.Fatalf("capture remedy %s from the subdirectory: %v\n%s", ids[0], err, out)
				}
				assertRecordIn(t, repo, "open", ids[0])
			},
		},
		// The address is judged against the checkout's origin, and lands on the
		// checkout's record.
		"reported": {
			setup: func(t *testing.T, repo string) {
				runGitT(t, repo, "remote", "add", "origin", "https://github.com/o/r.git")
			},
			args: func(ids []string, _ string) []string {
				return []string{"capture", "reported", ids[0], "https://github.com/o/r/issues/1", "--json"}
			},
			check: func(t *testing.T, repo string, ids []string, _ string, out []byte, err error) {
				if err != nil {
					t.Fatalf("capture reported %s from the subdirectory: %v\n%s", ids[0], err, out)
				}
				if body := recordBody(t, repo, "open", ids[0]); !strings.Contains(body, "https://github.com/o/r/issues/1") {
					t.Errorf("reported from the subdirectory left the checkout's record %s without the address:\n%s", ids[0], body)
				}
			},
		},
		// The fixture's item is a detection, so the checkout's ledger answers with
		// the position refusal; a subdirectory ledger would not know the item.
		"admit": {
			args: func(_ []string, item string) []string {
				return []string{"capture", "admit", item, "--grounds", "the configuration engages the frame it widens", "--json"}
			},
			check: func(t *testing.T, _ string, _ []string, item string, out []byte, err error) {
				if err == nil || !strings.Contains(string(out)+err.Error(), "is a detection item") {
					t.Fatalf("capture admit %s from the subdirectory did not read the checkout's item: %v\n%s", item, err, out)
				}
			},
		},
		// The reframe verb resolves its occasion in the checkout's ledger before
		// it reads git: the seeded item is found there and refused only because no
		// commit holds it yet, which a ledger resolved anywhere else could not say.
		"reframe": {
			args: func(_ []string, item string) []string {
				return []string{"capture", "reframe", "--occasioned-by", item, "--grounds",
					"the reading sent the researcher back to the frame", "--open", "--json"}
			},
			check: func(t *testing.T, _ string, _ []string, item string, out []byte, err error) {
				if err == nil || !strings.Contains(string(out)+err.Error(), item+" is not committed") {
					t.Fatalf("capture reframe --occasioned-by %s from the subdirectory did not resolve the checkout's item: %v\n%s", item, err, out)
				}
			},
		},
		"surprise": {
			args: func(_ []string, item string) []string {
				return []string{"capture", "surprise", "--occasioned-by", item, "the tension ran the other way from the one expected", "--json"}
			},
			check: func(t *testing.T, repo string, _ []string, item string, out []byte, err error) {
				if err != nil {
					t.Fatalf("capture surprise from the subdirectory: %v\n%s", err, out)
				}
				var res struct {
					Path string `json:"path"`
				}
				if jerr := json.Unmarshal(out, &res); jerr != nil {
					t.Fatalf("capture surprise --json: not JSON: %v\n%s", jerr, out)
				}
				if _, serr := os.Stat(filepath.Join(repo, filepath.FromSlash(res.Path))); serr != nil {
					t.Errorf("the surprise reported at %q is not in the checkout ledger: %v", res.Path, serr)
				}
			},
		},
		// The list itself is under abcd's home; the verb reaches the ledger to
		// answer a --captured claim, which the checkout's open record must
		// hold from the subdirectory.
		"owed": {
			args: func([]string, string) []string { return []string{"capture", "owed", "--json"} },
			check: func(t *testing.T, repo string, ids []string, _ string, out []byte, err error) {
				if err != nil {
					t.Fatalf("capture owed from the subdirectory: %v\n%s", err, out)
				}
				t.Setenv("HOME", t.TempDir())
				gitCommitAt(t, repo, "root")
				h := plantEntry(t, repo, findings.KindUntested, "a finding the checkout's record captures")
				if out, err := runCLIErr(t, "capture", "owed", h, "--captured", ids[0], "--json"); err != nil {
					t.Fatalf("capture owed --captured %s from the subdirectory did not read the checkout's record: %v\n%s", ids[0], err, out)
				}
			},
		},
		"disposition": {
			args: func(_ []string, item string) []string {
				return []string{"capture", "disposition", item, "--state", "accepted",
					"--grounds", "the tension is real and worth acting on", "--json"}
			},
			check: func(t *testing.T, repo string, _ []string, item string, out []byte, err error) {
				if err != nil {
					t.Fatalf("capture disposition %s from the subdirectory: %v\n%s", item, err, out)
				}
				var res struct {
					Path string `json:"path"`
				}
				if jerr := json.Unmarshal(out, &res); jerr != nil {
					t.Fatalf("capture disposition --json: not JSON: %v\n%s", jerr, out)
				}
				if _, serr := os.Stat(filepath.Join(repo, filepath.FromSlash(res.Path))); serr != nil {
					t.Errorf("the disposition reported at %q is not in the checkout ledger: %v", res.Path, serr)
				}
			},
		},
	}

	// The roster is the command tree's own. A verb registered under `capture`
	// with no case above is a verb nothing proves resolves the checkout root.
	for _, sub := range captureSubcommandNames(t) {
		if _, ok := cases[sub]; !ok {
			t.Fatalf("`capture %s` is registered but has no ledger-identity case in this table: "+
				"every verb that reaches the ledger must be proven to address the CHECKOUT's ledger from a subdirectory", sub)
		}
	}

	names := make([]string, 0, len(cases))
	for name := range cases {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		tc := cases[name]
		label := name
		if label == "" {
			label = "(bare)"
		}
		t.Run(label, func(t *testing.T) {
			repo, sub, ids := captureLedgerFixture(t, 3)
			item := seedReadingItem(t, repo)
			if tc.setup != nil {
				tc.setup(t, repo)
			}
			t.Chdir(sub)
			out, err := runCLIErr(t, tc.args(ids, item)...)
			tc.check(t, repo, ids, item, out, err)
			noStrayLedger(t, name, sub)
		})
	}
}

// captureSubcommandNames reads the registered `capture` sub-verbs off the
// command tree, so the table above is checked against the code rather than
// against a list somebody has to remember to update.
func captureSubcommandNames(t *testing.T) []string {
	t.Helper()
	for _, c := range NewRootCommand().Commands() {
		if c.Name() != "capture" {
			continue
		}
		var out []string
		for _, sub := range c.Commands() {
			if sub.Name() == "help" || sub.Hidden {
				continue
			}
			out = append(out, sub.Name())
		}
		return out
	}
	t.Fatal("no `capture` command is registered on the root")
	return nil
}

// seedReadingItem ingests one detection run into the checkout's ledger and
// returns the minted item id, so the disposition verb has a real record to
// answer rather than an id that would be unknown from either directory.
func seedReadingItem(t *testing.T, repo string) string {
	t.Helper()
	body := map[string]string{}
	for _, f := range issueschema.ReadingBodyFields["detection"] {
		body[f] = "text for " + f
	}
	res, err := capture.IngestReading(capture.IngestReadingRequest{
		RepoRoot: repo,
		Run:      "rdg-2609090000000001",
		Manifest: "sha256:" + strings.Repeat("a", 64),
		Position: "detection",
		Regime:   issueschema.ReadingRegime("detection"),
		Items:    []capture.ReadingItem{{Pattern: "a stated constraint", Body: body}},
	})
	if err != nil {
		t.Fatalf("seed reading item: %v", err)
	}
	commitReadingRun(t, repo, res.Run)
	return res.Records[0].ID
}

// assertRecordIn fails unless the record for id sits in the named status folder
// of the CHECKOUT's ledger.
func assertRecordIn(t *testing.T, repo, status, id string) {
	t.Helper()
	dir := filepath.Join(repo, filepath.FromSlash(capture.LedgerRelPath), status)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), id+"-") {
			return
		}
	}
	t.Errorf("%s is not in the checkout ledger's %s/ after the transition (the verb moved a record in some other ledger)", id, status)
}

// recordBody returns the bytes of one record in the checkout's ledger.
func recordBody(t *testing.T, repo, status, id string) string {
	t.Helper()
	dir := filepath.Join(repo, filepath.FromSlash(capture.LedgerRelPath), status)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), id+"-") {
			b, rerr := os.ReadFile(filepath.Join(dir, e.Name()))
			if rerr != nil {
				t.Fatalf("read %s: %v", e.Name(), rerr)
			}
			return string(b)
		}
	}
	t.Fatalf("%s is not in the checkout ledger's %s/", id, status)
	return ""
}

// TestCaptureOutsideAnyRepositoryRefuses pins the no-repository ruling: with no
// checkout anywhere above, a capture verb REFUSES and writes nothing. Minting a
// ledger in whatever directory the caller stood in is the failure this whole
// record is about, one directory further out — the records would be committed
// by nothing and read by nothing.
func TestCaptureOutsideAnyRepositoryRefuses(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	plain := realPath(t, t.TempDir())
	t.Chdir(plain)

	for _, args := range [][]string{
		{"capture", "an observation filed outside any repository"},
		{"capture"},
		{"capture", "list", "--open"},
	} {
		out, err := runCLIErr(t, args...)
		if err == nil {
			t.Errorf("`abcd %s` outside a repository succeeded; it must refuse:\n%s", strings.Join(args, " "), out)
			continue
		}
		if !strings.Contains(err.Error(), "repository") {
			t.Errorf("`abcd %s` refused without naming the repository as the reason: %v", strings.Join(args, " "), err)
		}
	}
	if _, err := os.Stat(filepath.Join(plain, ".abcd")); err == nil {
		t.Errorf("a refused capture still minted a ledger at %s/.abcd — the refusal must write nothing", plain)
	}
}

// TestCaptureRefusesARepoShapedTreeGitWillNotAnswerFor pins the third state a
// repo root can be in. A directory carrying a .git that git will not answer for
// is repo-SHAPED, and the marker walk behind the core's discovery would hand it
// back as a root without checking either its shape or its owner
// (iss-2609090947359464). Resolving the front doors must not make that walk
// live: the verb refuses here, and says which of the two refusals it is.
func TestCaptureRefusesARepoShapedTreeGitWillNotAnswerFor(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	planted := realPath(t, t.TempDir())
	if err := os.Mkdir(filepath.Join(planted, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(planted)

	out, err := runCLIErr(t, "capture", "an observation beneath a planted marker")
	if err == nil {
		t.Fatalf("a repo-shaped tree git will not answer for was accepted as a root:\n%s", out)
	}
	if !strings.Contains(err.Error(), "git could not name the repository root") {
		t.Errorf("the refusal does not say that git could not answer: %v", err)
	}
	if _, serr := os.Stat(filepath.Join(planted, filepath.FromSlash(capture.LedgerRelPath))); serr == nil {
		t.Errorf("the refusal still minted a ledger under the planted marker")
	}
}

// TestCaptureFromTheCheckoutRootIsUnchanged is the anti-vacuity control: the
// resolution must be invisible where the caller already stood at the root.
// A fix that refused everywhere, or that resolved to some other tree, would
// pass the detectors above and fail here.
func TestCaptureFromTheCheckoutRootIsUnchanged(t *testing.T) {
	repo, _, ids := captureLedgerFixture(t, 2)

	if got := openCount(t); got != len(ids) {
		t.Fatalf("from the checkout root the board reports open %d, want %d", got, len(ids))
	}
	var res struct {
		Path string `json:"path"`
	}
	out := runCLI(t, "capture", "an observation filed from the checkout root", "--json")
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("capture --json: not JSON: %v\n%s", err, out)
	}
	if !strings.HasPrefix(res.Path, capture.LedgerRelPath) {
		t.Errorf("the record path %q is not repo-relative to the ledger", res.Path)
	}
	if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(res.Path))); err != nil {
		t.Errorf("the record reported at %q is not where it says: %v", res.Path, err)
	}
	if got := openCount(t); got != len(ids)+1 {
		t.Errorf("after one more capture the board reports open %d, want %d", got, len(ids)+1)
	}
}

// TestCaptureReportsAStrayLedgerBelowTheCheckoutRoot: a ledger this defect
// already minted under a subdirectory holds records nobody will ever see again,
// because every verb now correctly addresses the checkout's. The resolution
// therefore SAYS the stray store is there, on stderr, rather than stepping over
// it in silence. It reports; it moves nothing.
func TestCaptureReportsAStrayLedgerBelowTheCheckoutRoot(t *testing.T) {
	repo, sub, _ := captureLedgerFixture(t, 1)
	stray := filepath.Join(sub, filepath.FromSlash(capture.LedgerRelPath), "open")
	if err := os.MkdirAll(stray, 0o755); err != nil {
		t.Fatal(err)
	}
	orphan := filepath.Join(stray, "iss-2609090000000001-an-orphaned-record.md")
	if err := os.WriteFile(orphan, []byte("---\nid: \"iss-2609090000000001\"\n---\n\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Chdir(sub)
	out, err := runCLIErr(t, "capture")
	if err != nil {
		t.Fatalf("capture: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), filepath.Join("internal", "core", ".abcd")) {
		t.Errorf("the bare board did not report the stray ledger under %s:\n%s",
			strings.TrimPrefix(sub, repo+string(filepath.Separator)), out)
	}
	if _, err := os.Stat(orphan); err != nil {
		t.Errorf("the report moved or removed the orphaned record: %v", err)
	}
}

// TestCaptureRequestsNeverCarryTheRawWorkingDirectory is the static half, and
// the one that covers a verb this package has not grown yet: EVERY
// capture.*Request built in this package must take its RepoRoot from the
// resolved checkout root, never from the caller's working directory. It reads
// the call sites out of the source, so an eighth front door written the old way
// fails here rather than shipping.
func TestCaptureRequestsNeverCarryTheRawWorkingDirectory(t *testing.T) {
	const resolved = "repoRoot" // the one spelling: captureLedgerRoot's answer.

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("parse the surface package: %v", err)
	}
	var offenders []string
	seen := 0
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				lit, ok := n.(*ast.CompositeLit)
				if !ok {
					return true
				}
				sel, ok := lit.Type.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				pkgIdent, ok := sel.X.(*ast.Ident)
				if !ok || pkgIdent.Name != "capture" || !strings.HasSuffix(sel.Sel.Name, "Request") {
					return true
				}
				seen++
				for _, elt := range lit.Elts {
					kv, ok := elt.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					key, ok := kv.Key.(*ast.Ident)
					if !ok || key.Name != "RepoRoot" {
						continue
					}
					value, ok := kv.Value.(*ast.Ident)
					if ok && value.Name == resolved {
						continue
					}
					pos := fset.Position(kv.Pos())
					offenders = append(offenders, fmt.Sprintf("%s:%d: capture.%s{RepoRoot: %s}",
						filepath.Base(pos.Filename), pos.Line, sel.Sel.Name, exprText(kv.Value)))
				}
				return true
			})
		}
	}
	if seen == 0 {
		t.Fatal("no capture.*Request literal found in the surface package: this detector is inspecting the wrong tree")
	}
	if len(offenders) > 0 {
		sort.Strings(offenders)
		t.Fatalf("%d capture request(s) take a repo root that is not the resolved checkout root (%q):\n  %s\n"+
			"every capture front door resolves the checkout root first — see captureLedgerRoot",
			len(offenders), resolved, strings.Join(offenders, "\n  "))
	}
}

// exprText renders an expression for a diagnostic, so the failure above names
// what the call site actually wrote.
func exprText(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.SelectorExpr:
		return exprText(v.X) + "." + v.Sel.Name
	case *ast.CallExpr:
		return exprText(v.Fun) + "(…)"
	default:
		return "<expression>"
	}
}
