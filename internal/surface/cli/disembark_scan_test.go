package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The addresses a fixture record carries: non-reserved on purpose, so the scan
// refuses them.
const (
	scanFixtureAddr  = "10.11.12.13" // abcd-lint:allow
	scanFixtureOther = "10.11.12.14" // abcd-lint:allow
)

func scanFixtureRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	t.Setenv("HOME", t.TempDir())
	repo := t.TempDir()
	for rel, content := range files {
		full := filepath.Join(repo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitCmd(t, repo, "init", "-q")
	gitCmd(t, repo, "add", "-A")
	gitCommit(t, repo, "commit", "-q", "-m", "root")
	return repo
}

// The refusal names every match by the source file, line and kind, and never
// the matched text; plan says the same before anything is packed.
func TestDisembarkRefusalNamesEveryMatch(t *testing.T) {
	const adr = ".abcd/development/decisions/adrs/0001-a.md"
	const dcn = ".abcd/work/decisions/dcn-2609150000000001-b.md"
	repo := scanFixtureRepo(t, map[string]string{
		adr: "# 1. A\n\nThe host is " + scanFixtureAddr + ".\n",
		dcn: "# B\n\n\n\nAnd " + scanFixtureOther + " too.\n",
	})
	dest := filepath.Join(t.TempDir(), "lifeboat")

	_, err := runCLIErr(t, "disembark", "pack", repo, dest)
	if err == nil {
		t.Fatal("pack accepted a tree with two addresses")
	}
	plan := string(runCLI(t, "disembark", "plan", repo))
	for name, got := range map[string]string{"pack": err.Error(), "plan": plan} {
		for _, want := range []string{adr + ":3 (net:ipv4)", dcn + ":5 (net:ipv4)"} {
			if !strings.Contains(got, want) {
				t.Errorf("%s does not name %q:\n%s", name, want, got)
			}
		}
		if strings.Contains(got, scanFixtureAddr) || strings.Contains(got, scanFixtureOther) {
			t.Errorf("%s prints the matched text:\n%s", name, got)
		}
	}
	if !strings.Contains(plan, "pack would refuse") {
		t.Errorf("plan does not say the pack would refuse:\n%s", plan)
	}
	if _, statErr := os.Lstat(dest); statErr == nil {
		t.Error("a refused pack wrote its destination")
	}

	var m struct {
		SecretScan struct {
			Ran     bool `json:"ran"`
			Total   int  `json:"total"`
			Matches []struct {
				Path string `json:"path"`
				Line int    `json:"line"`
				Kind string `json:"kind"`
			} `json:"matches"`
		} `json:"secret_scan"`
	}
	out := runCLI(t, "disembark", "plan", repo, "--json")
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("plan --json: %v", err)
	}
	if !m.SecretScan.Ran || m.SecretScan.Total != 2 || len(m.SecretScan.Matches) != 2 {
		t.Errorf("secret_scan = %+v, want two matches", m.SecretScan)
	}
}

// A long list is cut and the total is still given.
func TestDisembarkRefusalCapsTheList(t *testing.T) {
	var b strings.Builder
	b.WriteString("# 1. A\n\n")
	for i := range 60 {
		fmt.Fprintf(&b, "host %d is %s\n", i, scanFixtureAddr)
	}
	repo := scanFixtureRepo(t, map[string]string{".abcd/development/decisions/adrs/0001-a.md": b.String()})
	_, err := runCLIErr(t, "disembark", "pack", repo, filepath.Join(t.TempDir(), "lifeboat"))
	if err == nil {
		t.Fatal("pack accepted the tree")
	}
	msg := err.Error()
	if !strings.Contains(msg, "60 hard-fail") || !strings.Contains(msg, "and 10 more") {
		t.Errorf("total or cut not stated:\n%s", msg)
	}
	if n := strings.Count(msg, "(net:ipv4)"); n != 50 {
		t.Errorf("listed %d matches, want 50", n)
	}
}

// A clean tree's plan says that it scanned.
func TestDisembarkPlanSaysItScanned(t *testing.T) {
	repo := scanFixtureRepo(t, map[string]string{".abcd/development/decisions/adrs/0001-a.md": "# 1. A\n\nNothing here.\n"})
	plan := string(runCLI(t, "disembark", "plan", repo))
	if !strings.Contains(plan, "secret scan: nothing the pack would refuse") {
		t.Errorf("plan does not say it scanned:\n%s", plan)
	}
}

// A file named after what it holds does not print it through its path.
func TestDisembarkRefusalMasksTheMatchInAPath(t *testing.T) {
	repo := scanFixtureRepo(t, map[string]string{
		".abcd/development/decisions/adrs/0001-" + scanFixtureAddr + ".md": "# 1. A\n\nThe host is " + scanFixtureAddr + ".\n",
	})
	_, err := runCLIErr(t, "disembark", "pack", repo, filepath.Join(t.TempDir(), "lifeboat"))
	if err == nil {
		t.Fatal("pack accepted the tree")
	}
	msg := err.Error()
	if strings.Contains(msg, scanFixtureAddr) {
		t.Errorf("the matched text is printed through the path:\n%s", msg)
	}
	if !strings.Contains(msg, "adrs/0001-***.md:3 (net:ipv4)") {
		t.Errorf("the match is not named:\n%s", msg)
	}
}

// A match the pack composed from a local branch says what the person can do,
// and doing it packs.
func TestDisembarkRefusalSaysWhatToDoAboutABranchName(t *testing.T) {
	repo := scanFixtureRepo(t, map[string]string{"README.md": "# x\n"})
	const account = "zqfixtureacct"
	home := filepath.Join(t.TempDir(), account)
	if err := os.Mkdir(home, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	gitCmd(t, repo, "branch", "-M", "main")
	gitCmd(t, repo, "checkout", "-q", "-b", "wip-"+account)
	gitCommit(t, repo, "commit", "-q", "--allow-empty", "-m", "more")
	gitCmd(t, repo, "checkout", "-q", "main")

	_, err := runCLIErr(t, "disembark", "pack", repo, filepath.Join(t.TempDir(), "lifeboat"))
	if err == nil {
		t.Fatal("pack accepted a branch naming the account")
	}
	msg := err.Error()
	for _, want := range []string{"graveyard/archaeology.json:", "rename or delete the branch", "fresh clone"} {
		if !strings.Contains(msg, want) {
			t.Errorf("refusal does not say %q:\n%s", want, msg)
		}
	}
	if strings.Contains(msg, account) {
		t.Errorf("the matched text is printed:\n%s", msg)
	}
	clone := filepath.Join(t.TempDir(), "clone")
	gitCmd(t, repo, "clone", "-q", repo, clone)
	runCLI(t, "disembark", "pack", clone, filepath.Join(t.TempDir(), "lifeboat"))
}

// A name that holds what the scan refuses is a match, whatever the file says, and
// the plan says what to do as the refusal does.
func TestDisembarkScansPlannedFileNames(t *testing.T) {
	repo := scanFixtureRepo(t, map[string]string{
		".abcd/development/decisions/adrs/0001-" + scanFixtureAddr + ".md": "# 1. A\n\nNothing here.\n",
	})
	_, err := runCLIErr(t, "disembark", "pack", repo, filepath.Join(t.TempDir(), "lifeboat"))
	if err == nil {
		t.Fatal("pack accepted a file name holding an address")
	}
	plan := string(runCLI(t, "disembark", "plan", repo))
	for name, got := range map[string]string{"pack": err.Error(), "plan": plan} {
		if !strings.Contains(got, "adrs/0001-***.md (net:ipv4, in the file's name)") || !strings.Contains(got, "rename the file") {
			t.Errorf("%s does not name the match and the way out:\n%s", name, got)
		}
	}
	if strings.Contains(err.Error(), scanFixtureAddr) {
		t.Errorf("the refusal prints the word:\n%s", err)
	}
	var m struct {
		SecretScan struct {
			Advice string `json:"advice"`
		} `json:"secret_scan"`
	}
	if jerr := json.Unmarshal(runCLI(t, "disembark", "plan", repo, "--json"), &m); jerr != nil {
		t.Fatal(jerr)
	}
	if !strings.Contains(m.SecretScan.Advice, "rename the file") || !strings.Contains(err.Error(), m.SecretScan.Advice) {
		t.Errorf("plan --json advice differs from the refusal: %q", m.SecretScan.Advice)
	}
}

// Text matched only past the listed matches is masked in a listed path too.
// The issue's copy sorts before everything the pack composes, so its own matches
// fill the list and every match of the other text comes after it. The underscore
// keeps the scan from matching the text in the name itself.
func TestDisembarkRefusalMasksEveryMatchInAPath(t *testing.T) {
	var b strings.Builder
	for i := range 60 {
		fmt.Fprintf(&b, "host %d is %s\n", i, scanFixtureAddr)
	}
	repo := scanFixtureRepo(t, map[string]string{
		".abcd/work/issues/open/iss-1-a_" + scanFixtureOther + ".md": b.String(),
		".abcd/development/decisions/adrs/0002-b.md":                 "# B\n\n" + scanFixtureOther + "\n",
	})
	_, err := runCLIErr(t, "disembark", "pack", repo, filepath.Join(t.TempDir(), "lifeboat"))
	if err == nil {
		t.Fatal("pack accepted the tree")
	}
	if strings.Contains(err.Error(), scanFixtureOther) {
		t.Errorf("a later match is printed through a listed path:\n%s", err)
	}
}

// The plan and the refusal show no matched text in any path: not where one match
// begins another, and not in the file list or the omissions.
func TestDisembarkPlanMasksEveryPath(t *testing.T) {
	const short, long = "10.11.12.1", "10.11.12.13" // abcd-lint:allow
	repo := scanFixtureRepo(t, map[string]string{
		".abcd/development/decisions/adrs/0001-" + short + ".md": "# 1. A\n",
		".abcd/development/decisions/adrs/0002-" + long + ".md":  "# 2. B\n",
	})
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode-0 file is still readable")
	}
	unread := filepath.Join(repo, ".abcd", "development", "decisions", "adrs", "0003-"+long+".md")
	if err := os.WriteFile(unread, []byte("# 3. C\n"), 0); err != nil {
		t.Fatal(err)
	}
	_, err := runCLIErr(t, "disembark", "pack", repo, filepath.Join(t.TempDir(), "lifeboat"))
	if err == nil {
		t.Fatal("pack accepted file names holding addresses")
	}
	plan := string(runCLI(t, "disembark", "plan", repo))
	if !strings.Contains(plan, "record(s) omitted") {
		t.Fatalf("the fixture omits nothing:\n%s", plan)
	}
	for name, got := range map[string]string{
		"pack":        err.Error(),
		"plan":        plan,
		"plan --json": string(runCLI(t, "disembark", "plan", repo, "--json")),
	} {
		if strings.Contains(got, short) || strings.Contains(got, "***3") {
			t.Errorf("%s shows matched text:\n%s", name, got)
		}
	}
}

// The repository's folder name is part of what the plan prints.
func TestDisembarkPlanMasksTheFolderName(t *testing.T) {
	made := scanFixtureRepo(t, map[string]string{".abcd/development/decisions/adrs/0001-a.md": "# 1. A\n"})
	repo := filepath.Join(filepath.Dir(made), scanFixtureAddr)
	if err := os.Rename(made, repo); err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]string{
		"plan":        string(runCLI(t, "disembark", "plan", repo)),
		"plan --json": string(runCLI(t, "disembark", "plan", repo, "--json")),
	} {
		if strings.Contains(got, scanFixtureAddr) {
			t.Errorf("%s shows the folder's name:\n%s", name, got)
		}
		// The name is masked, so the advice says which name it is, where it
		// stands and what to do.
		for _, want := range []string{"_provenance.json", "source name", "the checkout's folder name",
			"rename the folder, or pack from a clone under another name"} {
			if !strings.Contains(got, want) {
				t.Errorf("%s does not say %q:\n%s", name, want, got)
			}
		}
	}
}

// An omitted file's name is masked as it is written, also where JSON would
// write one of its characters another way.
func TestDisembarkPlanMasksAnOmittedName(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode-0 file is still readable")
	}
	repo := scanFixtureRepo(t, map[string]string{
		".abcd/config/pii.json":                      `{"patterns": {"zz_custom": {"regex": "zq&[a-z]+", "severity": "hard_fail"}}}`,
		".abcd/development/decisions/adrs/0001-a.md": "# 1. A\n",
	})
	unread := filepath.Join(repo, ".abcd", "development", "decisions", "adrs", "0002-zq&marmot.md")
	if err := os.WriteFile(unread, []byte("# 2. B\n"), 0); err != nil {
		t.Fatal(err)
	}
	plan := string(runCLI(t, "disembark", "plan", repo))
	if !strings.Contains(plan, "record(s) omitted") {
		t.Fatalf("the fixture omits nothing:\n%s", plan)
	}
	for name, got := range map[string]string{"plan": plan, "plan --json": string(runCLI(t, "disembark", "plan", repo, "--json"))} {
		if strings.Contains(got, "marmot") {
			t.Errorf("%s shows the omitted name:\n%s", name, got)
		}
	}
}
