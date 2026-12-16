package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/gittest"
)

// labCheckout is a one-commit repository under a temp HOME, with the process
// standing in it, so the lab store the verb creates is the test's own. It is
// not abcd's own repository unless asAbcd says so.
func labCheckout(t *testing.T) (home, repo string) {
	t.Helper()
	// The home's last segment is the account name the secret screen looks
	// for; a bare temporary folder's ("001") is also how abcd numbers a review
	// request's items, so the home is given a name that occurs nowhere else.
	home = filepath.Join(t.TempDir(), "xq9zhome")
	if err := os.Mkdir(home, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("ABCD_PLUGIN_ROOT", "")
	t.Setenv("CLAUDE_PLUGIN_ROOT", "")
	repo = filepath.Join(home, "repo")
	gitInitAt(t, repo)
	writeRel(t, repo, "README.md", "root\n")
	gitCmd(t, repo, "add", "-A")
	gitCommit(t, repo, "commit", "-q", "-m", "root")
	t.Chdir(repo)
	return home, repo
}

func runLab(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(args, &out, &errb)
	return code, out.String(), errb.String()
}

// asAbcd makes the checkout stand in for abcd's own repository, whose labs the
// dual-binary gate holds.
func asAbcd(t *testing.T, repo string) {
	t.Helper()
	t.Cleanup(lab.SetAbcdRootCommitForTest(gittest.RootCommit(t, repo)))
}

// The verb is wired: every sub-verb executes from the CLI, a gate refusal exits
// 1 with its artefact rendered, and no output carries the home path.
func TestLabVerbRunsEverySubverbFromTheCLI(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	home, repo := labCheckout(t)
	asAbcd(t, repo)

	code, out, errOut := runLab(t, "lab", "--json", "mint", "does", "the", "procedure", "transfer?")
	if code != 0 {
		t.Fatalf("lab mint exit %d: %s%s", code, out, errOut)
	}
	var m struct {
		ID       string `json:"id"`
		Question string `json:"question"`
		Home     string `json:"home"`
	}
	if err := json.Unmarshal([]byte(out), &m); err != nil || m.Question != "does the procedure transfer?" || !strings.HasPrefix(m.Home, abcdhome.Display("lab/")) {
		t.Fatalf("mint JSON = %s (%v)", out, err)
	}

	code, out, _ = runLab(t, "lab")
	if code != 0 || !strings.Contains(out, "\n  1 lab\n") || !strings.Contains(out, "No probe yet") || !strings.Contains(out, "Run abcd lab --list") {
		t.Errorf("bare lab (exit %d):\n%s", code, out)
	}
	code, out, _ = runLab(t, "lab", "--list")
	if code != 0 || !strings.Contains(out, m.ID+" · 0 probes") || !strings.Contains(out, "does the procedure transfer?") ||
		!strings.Contains(out, "Store · "+abcdhome.Display("lab/")) {
		t.Errorf("lab --list (exit %d):\n%s", code, out)
	}

	code, out, _ = runLab(t, "lab", "preflight", m.ID)
	if code != 1 || !strings.Contains(out, "preflight "+m.ID+": HALTED") || !strings.Contains(out, "FAIL  binary.work") ||
		!strings.Contains(out, "recorded as F-1") {
		t.Errorf("preflight on a lab with no work binary (exit %d):\n%s", code, out)
	}
	code, _, errOut = runLab(t, "lab", "record", m.ID, "p1")
	if code != 1 || !strings.Contains(errOut, "halted") {
		t.Errorf("record on a halted lab: exit %d, stderr %q", code, errOut)
	}
	code, out, _ = runLab(t, "lab", "sweep", m.ID)
	if code != 0 || !strings.Contains(out, "PASSED") {
		t.Errorf("sweep (exit %d):\n%s", code, out)
	}
	code, out, _ = runLab(t, "lab", "harvest", m.ID)
	if code != 0 || !strings.Contains(out, "written "+abcdhome.Display("lab/")) || !strings.Contains(out, "halted by its preflight") {
		t.Errorf("harvest (exit %d):\n%s", code, out)
	}

	for _, args := range [][]string{{"lab"}, {"lab", "--list"}, {"lab", "--json"}, {"lab", "--json", "preflight", m.ID}, {"lab", "--json", "harvest", m.ID}} {
		_, out, errOut := runLab(t, args...)
		if strings.Contains(out+errOut, home) {
			t.Errorf("%v leaked the home path:\n%s%s", args, out, errOut)
		}
	}
	if got := gitCmd(t, repo, "status", "--porcelain", "--ignored"); got != "" {
		t.Errorf("the lab verbs wrote into the repository: %q", got)
	}
}

// A lab of a repository that is not abcd's own passes its preflight, the
// dual-binary group shown not applicable in the text and the JSON alike, and
// mint's next steps never ask for a bin/abcd it cannot build.
func TestLabPreflightShowsTheDualBinaryGroupNotApplicableOutsideAbcd(t *testing.T) {
	_, _ = labCheckout(t)
	code, out, errOut := runLab(t, "lab", "mint", "does", "the", "control", "panel", "load?")
	if code != 0 || strings.Contains(out, "bin/abcd") {
		t.Fatalf("lab mint (exit %d) names bin/abcd outside abcd's own repository:\n%s%s", code, out, errOut)
	}
	id := strings.Fields(out)[1] // "minted <lab-id> at pin <sha>"
	code, out, _ = runLab(t, "lab", "preflight", id)
	if code != 0 || !strings.Contains(out, ": PASSED") || !strings.Contains(out, "n/a   binary.work") ||
		!strings.Contains(out, "not applicable: this repository is not abcd's own") {
		t.Errorf("preflight outside abcd (exit %d):\n%s", code, out)
	}
	code, out, _ = runLab(t, "lab", "--json", "preflight", id)
	var res struct {
		Passed bool `json:"passed"`
		Checks []struct {
			ID            string `json:"id"`
			OK            bool   `json:"ok"`
			NotApplicable bool   `json:"not_applicable"`
		} `json:"checks"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || !res.Passed {
		t.Fatalf("preflight --json (exit %d): %s", code, out)
	}
	for _, c := range res.Checks {
		if strings.HasPrefix(c.ID, "binary.") != c.NotApplicable || !c.OK {
			t.Errorf("check %+v: want the binary checks, and only they, passing as not applicable", c)
		}
	}
}

// An experiment's lab refuses every verb that would record or run something in
// it, exit 2 with what to do instead, and is still listed; the verbs' own text
// says so, and that its binary checks do not apply.
func TestAnExperimentsLabIsReadAndNotWorkedFromTheCLI(t *testing.T) {
	_, repo := labCheckout(t)
	asAbcd(t, repo)
	m, err := lab.MintExperiment(repo, "how do two models compare?", "")
	if err != nil {
		t.Fatal(err)
	}
	if code, out, errOut := runLab(t, "lab", "preflight", m.ID); code != 0 || !strings.Contains(out, "n/a") {
		t.Fatalf("preflight exit %d: %s%s; want its binary checks not applicable", code, out, errOut)
	}
	decl := filepath.Join(t.TempDir(), "matrix.json")
	if err := os.WriteFile(decl, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	const run = "mx-261023012949-ffff"
	for _, args := range [][]string{{"record", m.ID, "p1"}, {"matrix", m.ID, decl}, {"matrix", m.ID, decl, "--approve", strings.Repeat("0", 64)},
		{"matrix", "rerun", m.ID, run}, {"matrix", "launch", m.ID, run}} {
		code, _, errOut := runLab(t, append([]string{"lab"}, args...)...)
		if code != 2 || !strings.Contains(errOut, "an experiment minted") || !strings.Contains(errOut, "abcd lab mint --pin "+m.Pin) {
			t.Errorf("lab %s: exit %d, %s; want 2, whose lab it is and what to do", strings.Join(args, " "), code, errOut)
		}
	}
	if code, out, _ := runLab(t, "lab", "--list"); code != 0 || !strings.Contains(out, m.ID) {
		t.Errorf("lab --list exit %d lacks the experiment's lab:\n%s", code, out)
	}
	for _, verb := range []string{"preflight", "record", "matrix"} {
		if _, out, errOut := runLab(t, "explain", "lab", verb); !strings.Contains(strings.Join(strings.Fields(out), " "), "an experiment minted") {
			t.Errorf("explain lab %s does not say how an experiment's lab differs:\n%s%s", verb, out, errOut)
		}
	}
}

func TestLabVerbRefusesARequestItCannotServe(t *testing.T) {
	_, _ = labCheckout(t)
	for _, args := range [][]string{
		{"lab", "preflight", "../../etc"},
		{"lab", "sweep", "lab-260925101112-abcdef0"},
		{"lab", "mint", "  "},
		{"lab", "mint", "q?", "--pin", "no-such-rev"},
	} {
		if code, _, errOut := runLab(t, args...); code != 2 {
			t.Errorf("%v: exit %d (%s), want 2", args, code, errOut)
		}
	}
	t.Chdir(t.TempDir())
	if code, _, errOut := runLab(t, "lab"); code != 2 || !strings.Contains(errOut, "not inside a git repository") {
		t.Errorf("lab outside a checkout: exit %d, %q", code, errOut)
	}
}

// The harvest's agreement report reaches the CLI (itd-2609221009495079
// criterion 2): a lab holding decision-adapter shadow pairs prints the
// agreement per type and the research note's line, naming the lab home and the
// count, in the text and in --json, with no home path in either.
func TestLabHarvestPrintsTheShadowAgreement(t *testing.T) {
	home, repo := labCheckout(t)
	code, out, errOut := runLab(t, "lab", "--json", "mint", "does", "the", "adapter", "agree?")
	if code != 0 {
		t.Fatalf("lab mint exit %d: %s%s", code, out, errOut)
	}
	var m struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatal(err)
	}
	p := 0.9
	for _, adapter := range []string{"no", "yes"} {
		if _, _, err := lab.RecordPair(repo, lab.Pair{Type: "eligibility-residual", Kind: "choose", StateSHA256: strings.Repeat("d", 64),
			Host: "no", Adapter: adapter, Probability: &p, Target: "openrouter/typesafe/jev-1.13"}); err != nil {
			t.Fatal(err)
		}
	}
	code, out, _ = runLab(t, "lab", "harvest", m.ID)
	if code != 0 || !strings.Contains(out, "agreement eligibility-residual: 1/2 compared agree (50%), 0 skipped") ||
		!strings.Contains(out, "2 pairs (2 compared)") || !strings.Contains(out, m.ID) ||
		!strings.Contains(out, "by the adapter's probability (agreed/compared): 0.00-0.50: 0/0, 0.50-0.70: 0/0, 0.70-0.90: 0/0, 0.90-1.00: 1/2") {
		t.Fatalf("harvest (exit %d):\n%s", code, out)
	}
	code, out, _ = runLab(t, "lab", "--json", "harvest", m.ID)
	var res struct {
		Agreement struct {
			Pairs int    `json:"pairs"`
			Note  string `json:"note"`
		} `json:"agreement"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res.Agreement.Pairs != 2 || !strings.Contains(res.Agreement.Note, m.ID) {
		t.Fatalf("harvest --json (exit %d):\n%s", code, out)
	}
	if strings.Contains(out, home) {
		t.Fatalf("harvest --json leaked the home path:\n%s", out)
	}
}

// A type whose pairs were all skipped has nothing compared, so the harvest
// prints its agreement as n/a, as harvest.md does, never as 0%.
func TestLabHarvestPrintsNAForATypeWithNothingCompared(t *testing.T) {
	_, repo := labCheckout(t)
	code, out, errOut := runLab(t, "lab", "--json", "mint", "does", "the", "adapter", "agree?")
	if code != 0 {
		t.Fatalf("lab mint exit %d: %s%s", code, out, errOut)
	}
	var m struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatal(err)
	}
	if _, _, err := lab.RecordPair(repo, lab.Pair{Type: "remedy-read", Kind: "choose", StateSHA256: strings.Repeat("e", 64),
		Host: "no", Target: "openrouter/typesafe/jev-1.13", Skipped: lab.SkippedWindow}); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runLab(t, "lab", "harvest", m.ID)
	if code != 0 || !strings.Contains(out, "agreement remedy-read: 0/0 compared agree (n/a), 1 skipped") {
		t.Fatalf("harvest (exit %d):\n%s", code, out)
	}
}
