package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/core/lint"
)

// decide_ruletexts_test.go: what `abcd decide` asks of a decision where the
// repository arms record-lint's ruling_texts rule (iss-2612251255369938): the
// texts it changes on who may do an act, or that there are none.

const (
	ruleTextPath = "docs/who-may.md"
	openRuleIss  = "iss-2612111025302103"
)

// ruleRepo is gapRepo holding one text a decision can change and an open and a
// resolved issue, all committed on the default branch. config is the lint
// configuration, "" for none.
func ruleRepo(t *testing.T, config string) string {
	t.Helper()
	root := gapRepo(t)
	write := func(rel, body string) {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(ruleTextPath, "The person approves the act.\n")
	write("docs/other.md", "Another page.\n")
	write(".abcd/work/issues/open/"+openRuleIss+"-reword.md", "---\nid: \""+openRuleIss+"\"\n---\n\nReword `docs/who-may.md`. Not docs/other.md.bak, nor x/docs/other.md.\n")
	write(".abcd/work/issues/resolved/iss-7-done.md", "---\nid: \"iss-7\"\n---\n\nDone.\n")
	if config != "" {
		write(".abcd/record-lint.json", config)
	}
	gitCmd(t, root, "add", "-A")
	gitCommit(t, root, "commit", "-q", "-m", "texts")
	return root
}

const ruleArmed = `{"rules": {"ruling_texts": {"enabled": true, "severity": "blocker", "since": "2026-01-01"}}}`

func editText(t *testing.T, root string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(ruleTextPath)), []byte("The facilitator approves the act.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func recordedFile(t *testing.T, root, rel string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// refusedNothing runs a recording that must be refused with exit 2 under code,
// naming each of says, and leave the folder as it was. It returns the message.
func refusedNothing(t *testing.T, root, code string, says []string, args ...string) string {
	t.Helper()
	before := folderState(t, root)
	exit, env, out := codedRefusal(t, args...)
	if exit != 2 || env.Code != code {
		t.Errorf("abcd %s: exit %d code %q, want 2 and %s:\n%s", strings.Join(args, " "), exit, env.Code, code, out)
	}
	for _, s := range says {
		if !strings.Contains(env.Error, s) {
			t.Errorf("abcd %s: the refusal does not name %q:\n%s", strings.Join(args, " "), s, out)
		}
	}
	if !sameFolder(before, folderState(t, root)) {
		t.Errorf("abcd %s: a refused recording wrote to the folder", strings.Join(args, " "))
	}
	return env.Error
}

// lintRuling is the ruling_texts findings over root today.
func lintRuling(t *testing.T, root string) []lint.Finding {
	t.Helper()
	cfg, err := lint.ParseConfig([]byte(ruleArmed))
	if err != nil {
		t.Fatal(err)
	}
	all, err := lint.LintAt(cfg, root, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func TestDecideAsksForTheDeclarationWhereArmed(t *testing.T) {
	root := ruleRepo(t, ruleArmed)
	refusedNothing(t, root, "usage/missing-required-flag", []string{"--rule-text <path>", "--no-rule-text"},
		"decide", "The facilitator may approve the act")

	d := decideJSON(t, "The parser stays as it is", "--no-rule-text")
	if !strings.Contains(recordedFile(t, root, d.Path), "\nrule_texts: none\n") {
		t.Errorf("the record does not say there are none:\n%s", recordedFile(t, root, d.Path))
	}
	if got := lintRuling(t, root); len(got) != 0 {
		t.Errorf("the recorded declaration is reported: %+v", got)
	}
	text := string(runCLI(t, "decide", "The cache stays as it is", "--no-rule-text"))
	if !strings.Contains(text, "rule texts: none") {
		t.Errorf("the text render does not say there are none:\n%s", text)
	}
}

// A named text the change under way leaves alone needs an open issue; an edited
// one, uncommitted or committed on the branch, needs none.
func TestDecideNamedTextsNeedAnIssueUnlessEdited(t *testing.T) {
	root := ruleRepo(t, ruleArmed)
	record := []string{"decide", "The facilitator may approve the act", "--rule-text", ruleTextPath}
	refusedNothing(t, root, "usage/missing-required-flag", []string{"--rule-issue <iss-N>", "abcd capture"}, record...)
	for _, bad := range []string{"iss-7", "iss-99", "seven"} {
		refusedNothing(t, root, "usage/invalid-flag-value", []string{"--rule-issue"}, append(record, "--rule-issue", bad)...)
	}

	d := decideJSON(t, "The facilitator may approve the act", "--rule-text", ruleTextPath, "--rule-issue", openRuleIss)
	body := recordedFile(t, root, d.Path)
	for _, want := range []string{"\nrule_texts: [\"" + ruleTextPath + "\"]\n", "\nrule_issue: " + openRuleIss + "\n"} {
		if !strings.Contains(body, want) {
			t.Errorf("the record lacks %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "rule_texts_edited") {
		t.Errorf("an unedited text is marked edited:\n%s", body)
	}

	editText(t, root)
	edited := func(label, text string) {
		d := decideJSON(t, text, "--rule-text", ruleTextPath)
		if body := recordedFile(t, root, d.Path); !strings.Contains(body, "\nrule_texts_edited: true\n") || strings.Contains(body, "rule_issue") {
			t.Errorf("%s: want the edited mark and no issue:\n%s", label, body)
		}
	}
	edited("uncommitted", "The facilitator may approve a second act")
	// Every named text must be edited, not only one.
	refusedNothing(t, root, "usage/missing-required-flag", []string{"--rule-issue"},
		"decide", "The facilitator may approve a third act", "--rule-text", ruleTextPath, "--rule-text", "docs/other.md")

	gitCmd(t, root, "checkout", "-q", "-b", "reword")
	gitCmd(t, root, "add", ruleTextPath)
	gitCommit(t, root, "commit", "-q", "-m", "reword")
	edited("committed on the branch", "The facilitator may approve a fourth act")

	if got := lintRuling(t, root); len(got) != 0 {
		t.Errorf("the recorded declarations are reported: %+v", got)
	}
}

// Where the rule is not armed, or starts later, the verb records as it did and
// still takes a declaration.
func TestDecideAsksNothingWhereNotArmed(t *testing.T) {
	for name, config := range map[string]string{
		"no configuration": "",
		"other rules":      `{"rules": {}}`,
		"disabled":         strings.Replace(ruleArmed, "true", "false", 1),
		"starts later":     strings.Replace(ruleArmed, "2026-01-01", "2999-01-01", 1),
	} {
		t.Run(name, func(t *testing.T) {
			root := ruleRepo(t, config)
			d := decideJSON(t, "The parser stays as it is")
			if body := recordedFile(t, root, d.Path); strings.Contains(body, "rule_") {
				t.Errorf("an undeclared decision carries a declaration:\n%s", body)
			}
			d = decideJSON(t, "The facilitator may approve the act", "--rule-text", ruleTextPath)
			if body := recordedFile(t, root, d.Path); !strings.Contains(body, "\nrule_texts: [") {
				t.Errorf("a given declaration is not recorded:\n%s", body)
			}
		})
	}
}

// A configuration that cannot be read does not stop the recording; the verb
// says the lint will judge it.
func TestDecideRecordsOverAnUnreadableLintConfiguration(t *testing.T) {
	ruleRepo(t, "{not json")
	out := string(runCLI(t, "decide", "The parser stays as it is"))
	if !strings.Contains(out, "decision recorded") || !strings.Contains(out, ".abcd/record-lint.json") {
		t.Errorf("want the decision recorded and the configuration named:\n%s", out)
	}
}

func TestDecideRuleTextFlagsThatContradict(t *testing.T) {
	root := ruleRepo(t, "")
	for _, c := range []struct {
		code string
		args []string
	}{
		{"usage/flag-conflict", []string{"decide", "A decision here", "--no-rule-text", "--rule-text", ruleTextPath}},
		{"usage/flag-conflict", []string{"decide", "A decision here", "--no-rule-text", "--rule-issue", openRuleIss}},
		{"usage/missing-required-flag", []string{"decide", "A decision here", "--rule-issue", openRuleIss}},
		{"usage/invalid-flag-value", []string{"decide", "A decision here", "--rule-text", "../outside.md"}},
		{"usage/flag-conflict", []string{"decide", "--adr", "A title", "--no-rule-text"}},
		{"usage/flag-conflict", []string{"decide", "--list", "--rule-text", ruleTextPath}},
		{"usage/missing-argument", []string{"decide", "--no-rule-text"}},
	} {
		refusedNothing(t, root, c.code, nil, c.args...)
	}
}

// The named issue lists every text left as it was, and each refusal names the
// texts it is about.
func TestDecideRuleIssueListsEveryUneditedText(t *testing.T) {
	root := ruleRepo(t, ruleArmed)
	both := []string{"decide", "The facilitator may approve the act", "--rule-text", ruleTextPath, "--rule-text", "docs/other.md"}
	msg := refusedNothing(t, root, "usage/invalid-flag-value", []string{"does not list docs/other.md,"},
		append(both, "--rule-issue", openRuleIss)...)
	if strings.Contains(msg, ruleTextPath) {
		t.Errorf("a listed text is named as missing: %s", msg)
	}
	refusedNothing(t, root, "usage/missing-required-flag", []string{ruleTextPath, "docs/other.md"}, both...)

	editText(t, root)
	msg = refusedNothing(t, root, "usage/missing-required-flag", []string{"docs/other.md"}, both...)
	if strings.Contains(msg, ruleTextPath) {
		t.Errorf("an edited text is named as unedited: %s", msg)
	}
}

// A named text is one file, of the tree or of the branch point. A path that is
// not in the working directory is said by its argument's position, as every
// refusal says one.
func TestDecideRefusesARuleTextThatIsNoFile(t *testing.T) {
	root := ruleRepo(t, ruleArmed)
	const byPosition = "(argument 4, not repeated here)"
	for _, c := range []struct{ path, says, named string }{
		{"docs/who-mya.md", "no file of this tree or of the branch point", byPosition},
		{"docs/*.md", "not a pattern", byPosition},
		{"docs", "not a folder", "docs"},
	} {
		refusedNothing(t, root, "usage/invalid-flag-value", []string{c.says, c.named},
			"decide", "The facilitator may approve the act", "--rule-text", c.path, "--rule-issue", openRuleIss)
	}
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "notes.md"), []byte("Elsewhere.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"linked/notes.md", ".git/config"} {
		refusedNothing(t, root, "usage/invalid-flag-value", []string{"the repository's own files", path},
			"decide", "The facilitator may approve the act", "--rule-text", path, "--rule-issue", openRuleIss)
	}
	if err := os.Symlink("who-may.md", filepath.Join(root, "docs", "alias.md")); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, root, "add", "docs/alias.md")
	gitCommit(t, root, "commit", "-q", "-m", "a link")
	gitCmd(t, root, "rm", "-q", "docs/alias.md")
	refusedNothing(t, root, "usage/invalid-flag-value", []string{"not a link this branch removes", "name the file it led to"},
		"decide", "The facilitator may approve the act", "--rule-text", "docs/alias.md", "--rule-issue", openRuleIss)
	gitCmd(t, root, "rm", "-q", "docs/other.md")
	d := decideJSON(t, "The page goes with the act", "--rule-text", "docs/other.md")
	if body := recordedFile(t, root, d.Path); !strings.Contains(body, "\nrule_texts_edited: true\n") {
		t.Errorf("a removed text is not an edited one:\n%s", body)
	}
}

// heldRepo is ruleRepo armed, with the facilitator on auto, so a one-way door
// is held.
func heldRepo(t *testing.T) string {
	t.Helper()
	root := ruleRepo(t, ruleArmed)
	commitConfig(t, root, `{"facilitator":{"mode":"auto"}}`+"\n")
	return root
}

func heldRecording(path string, more ...string) []string {
	return append([]string{"decide", "The facilitator may approve the act", "--door", "one-way", "--rule-text", path}, more...)
}

// A held decision is asked for the issue and never told to edit the text.
func TestDecideHeldIsAskedOnlyForTheIssue(t *testing.T) {
	root := heldRepo(t)
	msg := refusedNothing(t, root, "usage/missing-required-flag", []string{"held for the facilitator", "--rule-issue <iss-N>", ruleTextPath},
		heldRecording(ruleTextPath)...)
	// No form of the word: a held refusal has no cause to speak of editing.
	if strings.Contains(msg, "edit") {
		t.Errorf("a held decision is told to edit: %s", msg)
	}
	// Beside --json a held door is also said on stderr, so the two are read apart.
	var stdout, stderr strings.Builder
	args := heldRecording(ruleTextPath, "--rule-issue", openRuleIss, "--json")
	if code := run(args, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, stdout.String(), stderr.String())
	}
	var d decisions.Decision
	if err := json.Unmarshal([]byte(stdout.String()), &d); err != nil {
		t.Fatalf("not a record: %v\n%s", err, stdout.String())
	}
	body := recordedFile(t, root, d.Path)
	if d.HeldFor != "facilitator" || !strings.Contains(body, "\nrule_issue: "+openRuleIss+"\n") || strings.Contains(body, "rule_texts_edited") {
		t.Errorf("want a held record naming the issue:\n%s", body)
	}
}

func TestDecideHeldWithASilentIssueIsNotToldToEdit(t *testing.T) {
	root := heldRepo(t)
	msg := refusedNothing(t, root, "usage/invalid-flag-value", []string{"does not list docs/other.md", "held"},
		heldRecording("docs/other.md", "--rule-issue", openRuleIss)...)
	if strings.Contains(msg, "edit the text") {
		t.Errorf("a held decision is told to edit: %s", msg)
	}
}

// A new rule text is not recorded beside a decision nobody has confirmed.
func TestDecideHeldRefusesAChangedText(t *testing.T) {
	root := heldRepo(t)
	editText(t, root)
	refusedNothing(t, root, "usage/invalid-flag-value", []string{"held for the facilitator", "put each back", ruleTextPath},
		heldRecording(ruleTextPath, "--rule-issue", openRuleIss)...)
	d := decideJSON(t, "The facilitator may approve the act", "--door", "two-way", "--rule-text", ruleTextPath)
	body := recordedFile(t, root, d.Path)
	if d.HeldFor != "" || !strings.Contains(body, "\nrule_texts_edited: true\n") {
		t.Errorf("a decision that is not held keeps the edited mark:\n%s", body)
	}
}

// A keep answer names the texts and the issue that go back to the earlier rule.
func TestDecideKeepNamesTheRuleTextsToPutBack(t *testing.T) {
	ruleRepo(t, ruleArmed)
	d := decideJSON(t, "The facilitator may approve the act", "--rule-text", ruleTextPath, "--rule-issue", openRuleIss)
	atPersonsTerminal(t, true, true)
	code, out, errOut := reviewRun(t, d.ID+"\n", "decide", "--reviewed", d.ID, "--keep")
	if code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	for _, want := range []string{"Rule texts to put back", ruleTextPath, openRuleIss} {
		if !strings.Contains(out, want) {
			t.Errorf("the keep answer does not name %q:\n%s", want, out)
		}
	}
}

// Where git cannot say whether a named text is changed, the refusal says that,
// why, and what to do, and a held decision is not recorded.
func TestDecideSaysItCannotTellWhetherATextIsChanged(t *testing.T) {
	root := ruleRepo(t, ruleArmed)
	gitCmd(t, root, "branch", "-m", "lone")
	why := []string{"cannot be told", "git can name no default branch", "git remote set-head origin --auto", ruleTextPath}

	msg := refusedNothing(t, root, "usage/missing-required-flag", append([]string{"--rule-issue <iss-N>"}, why...),
		"decide", "The facilitator may approve the act", "--rule-text", ruleTextPath)
	if strings.Contains(msg, "not edited") {
		t.Errorf("a text git cannot answer for is called unedited: %s", msg)
	}
	d := decideJSON(t, "The facilitator may approve the act", "--rule-text", ruleTextPath, "--rule-issue", openRuleIss)
	if body := recordedFile(t, root, d.Path); strings.Contains(body, "rule_texts_edited") {
		t.Errorf("marked edited:\n%s", body)
	}

	auto := decideFacilitatorAuto
	decideFacilitatorAuto = func(context.Context, string) bool { return true }
	t.Cleanup(func() { decideFacilitatorAuto = auto })
	msg = refusedNothing(t, root, "usage/invalid-flag-value", append([]string{"held for the facilitator"}, why...),
		heldRecording(ruleTextPath, "--rule-issue", openRuleIss)...)
	if strings.Contains(msg, "edit") {
		t.Errorf("a held decision is told to edit: %s", msg)
	}
}

// Beside a text left as it was, one git cannot answer for is said apart.
func TestDecideSaysWhichAnswerEachTextGot(t *testing.T) {
	root := ruleRepo(t, ruleArmed)
	for rel, body := range map[string]string{".gitignore": ".abcd/.work.local/\nign/\n", "ign/x.md": "An ignored text.\n"} {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	both := []string{"decide", "The facilitator may approve the act", "--rule-text", "docs/other.md", "--rule-text", "ign/x.md"}
	refusedNothing(t, root, "usage/missing-required-flag",
		[]string{"not edited on this branch: docs/other.md;", "whether this branch edits ign/x.md cannot be told", "git ignores it"}, both...)
	refusedNothing(t, root, "usage/invalid-flag-value",
		[]string{"does not list docs/other.md, ign/x.md", "leaves docs/other.md as it was", "whether this branch edits ign/x.md cannot be told", "git ignores it"},
		append(both, "--rule-issue", openRuleIss)...)
}

// writeStray adds lines before the record's frontmatter closes.
func writeStray(t *testing.T, root, rel, lines string) {
	t.Helper()
	body := strings.Replace(recordedFile(t, root, rel), "\n---\n", "\n"+lines+"---\n", 1)
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

const olderMark = "reviewed_by: \"Ada Example\"\nreviewed_at: 2026-12-17T10:00:00Z\nverdict: kept\n"

// Acting on the finding is the person's mark alone: `--reviewed` writes it in
// place of the lines, and nothing is taken out before.
func TestDecideReviewWritesTheMarkOverLinesThatAreNone(t *testing.T) {
	root := ruleRepo(t, ruleArmed)
	d := decideJSON(t, "The facilitator may approve the act", "--rule-text", ruleTextPath, "--rule-issue", openRuleIss)
	writeStray(t, root, d.Path, olderMark)
	got := lintRuling(t, root)
	if len(got) != 1 || !strings.Contains(got[0].Message, "leave the lines") || !strings.Contains(got[0].Message, "abcd decide --reviewed "+d.ID) {
		t.Fatalf("want the mark asked for, got %+v", got)
	}
	atPersonsTerminal(t, true, true)
	code, out, errOut := reviewRun(t, d.ID+"\n", "decide", "--reviewed", d.ID, "--keep")
	if code != 0 || !strings.Contains(out, "read as kept") {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	body := recordedFile(t, root, d.Path)
	if strings.Count(body, "reviewed_by:") != 1 || strings.Count(body, "reviewed_at:") != 1 || strings.Count(body, "verdict:") != 1 ||
		!strings.Contains(body, "\nreviewed_by: \"the person\"\n") || !strings.Contains(body, "\nverdict: kept\n") ||
		!strings.Contains(body, "\nrule_issue: "+openRuleIss+"\n") {
		t.Errorf("want one mark in place of the lines:\n%s", body)
	}
	if got := lintRuling(t, root); len(got) != 0 {
		t.Errorf("once marked: %+v", got)
	}
	if code, out, errOut := reviewRun(t, d.ID+"\n", "decide", "--reviewed", d.ID); code != 2 {
		t.Errorf("over the mark: exit %d:\n%s%s", code, out, errOut)
	}
}

// Where nothing reports the lines, they are not written over.
func TestDecideReviewLeavesAMarkNothingReports(t *testing.T) {
	root := ruleRepo(t, "")
	d := decideJSON(t, "The facilitator may approve the act")
	writeStray(t, root, d.Path, olderMark)
	before := recordedFile(t, root, d.Path)
	atPersonsTerminal(t, true, true)
	if code, out, errOut := reviewRun(t, d.ID+"\n", "decide", "--reviewed", d.ID); code != 2 || recordedFile(t, root, d.Path) != before {
		t.Errorf("exit %d:\n%s%s", code, out, errOut)
	}
}

// The advice for a checkout with no default branch is run as it is written in
// a clone that fetched one branch only.
func TestDecideAdviceForNoDefaultBranchWorksInASingleBranchClone(t *testing.T) {
	up := ruleRepo(t, ruleArmed)
	gitCmd(t, up, "checkout", "-q", "-b", "feature")
	gitCommit(t, up, "commit", "-q", "--allow-empty", "-m", "work")
	gitCmd(t, up, "checkout", "-q", "-")
	clone := filepath.Join(t.TempDir(), "clone")
	gitCmd(t, up, "clone", "-q", "--single-branch", "--branch", "feature", "file://"+up, clone)
	t.Chdir(clone)
	args := []string{"decide", "The facilitator may approve the act", "--rule-text", ruleTextPath}
	msg := refusedNothing(t, clone, "usage/missing-required-flag", []string{"cannot be told", "no default branch"}, args...)
	advice := regexp.MustCompile("`(git [^`]+)`").FindAllStringSubmatch(msg, -1)
	if len(advice) == 0 {
		t.Fatalf("no command advised: %s", msg)
	}
	for _, m := range advice {
		words := strings.Fields(m[1])[1:]
		for i := range words {
			words[i] = strings.Trim(words[i], "'")
		}
		gitCmd(t, clone, words...)
	}
	refusedNothing(t, clone, "usage/missing-required-flag", []string{"not edited on this branch: " + ruleTextPath}, args...)
}

// Where the checkout's remotes are all named other than origin, the advice
// makes a local main from the remote's default branch, says that this main does
// not follow the remote, and every command it gives runs: the first makes the
// main and later brings it up to date, the second does so where a working tree
// has it checked out. After each, another person's change to a text is not taken
// for an edit of this branch.
func TestDecideAdviceForNoDefaultBranchWorksWhereNoRemoteIsOrigin(t *testing.T) {
	cases := map[string]struct{ remote, other, shown string }{
		"one remote":                {remote: "upstream", shown: "git fetch upstream "},
		"two remotes":               {remote: "upstream", other: "fork", shown: "git fetch <remote> "},
		"a name not typed as it is": {remote: "up;stream", shown: "git fetch <remote> "},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			up := ruleRepo(t, ruleArmed)
			gitCmd(t, up, "branch", "-m", "dev")
			gitCmd(t, up, "checkout", "-q", "-b", "feature")
			gitCommit(t, up, "commit", "-q", "--allow-empty", "-m", "work")
			gitCmd(t, up, "checkout", "-q", "dev")
			clone := filepath.Join(t.TempDir(), "clone")
			gitCmd(t, up, "clone", "-q", "--single-branch", "--branch", "feature", "file://"+up, clone)
			gitCmd(t, clone, "remote", "rename", "origin", c.remote)
			if c.other != "" {
				gitCmd(t, clone, "remote", "add", c.other, "file://"+up)
			}
			t.Chdir(clone)
			args := []string{"decide", "The facilitator may approve the act", "--rule-text", ruleTextPath}
			msg := refusedNothing(t, clone, "usage/missing-required-flag",
				[]string{"cannot be told", "no default branch", c.shown, "does not follow the remote by itself"}, args...)
			if strings.Contains(msg, "origin") {
				t.Errorf("a remote the checkout does not have is named: %s", msg)
			}
			advice := regexp.MustCompile("`(git [^`]+)`").FindAllStringSubmatch(msg, -1)
			if len(advice) != 2 {
				t.Fatalf("want the command that fetches and the one for a checked-out main, got %d: %s", len(advice), msg)
			}
			follow := func(dir string, n int) {
				words := strings.Fields(advice[n][1])[1:]
				for i := range words {
					words[i] = strings.ReplaceAll(words[i], "<remote>", c.remote)
				}
				gitCmd(t, dir, words...)
			}
			// somebodyElse changes the text on the remote's default branch, and
			// this branch merges that without touching its own copy of it.
			somebodyElse := func(body string) {
				if err := os.WriteFile(filepath.Join(up, filepath.FromSlash(ruleTextPath)), []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
				gitCommit(t, up, "commit", "-q", "-am", "somebody else's change")
				gitCmd(t, clone, "fetch", "-q", c.remote, "HEAD")
				gitCommit(t, clone, "merge", "-q", "--no-edit", "FETCH_HEAD")
			}
			left := []string{"not edited on this branch: " + ruleTextPath}

			follow(clone, 0)
			refusedNothing(t, clone, "usage/missing-required-flag", left, args...)

			somebodyElse("The facilitator approves the act.\n")
			follow(clone, 0)
			refusedNothing(t, clone, "usage/missing-required-flag", left, args...)

			checkedOut := filepath.Join(t.TempDir(), "main")
			gitCmd(t, clone, "worktree", "add", "-q", checkedOut, "main")
			somebodyElse("An agent approves the act.\n")
			follow(checkedOut, 1)
			refusedNothing(t, clone, "usage/missing-required-flag", left, args...)
		})
	}
}

// A text git is told not to look at is not called unchanged, and the advice
// lets git answer.
func TestDecideSaysHowToLetGitLook(t *testing.T) {
	root := ruleRepo(t, ruleArmed)
	gitCmd(t, root, "update-index", "--assume-unchanged", ruleTextPath)
	editText(t, root)
	refusedNothing(t, root, "usage/missing-required-flag",
		[]string{"cannot be told", "git is told not to look", "git update-index --no-assume-unchanged"},
		"decide", "The facilitator may approve the act", "--rule-text", ruleTextPath)
	gitCmd(t, root, "update-index", "--no-assume-unchanged", ruleTextPath)
	d := decideJSON(t, "The facilitator may approve the act", "--rule-text", ruleTextPath)
	if !d.RuleTextsEdited {
		t.Errorf("with the flag off: %+v", d)
	}
}

// A decide command another screen or message shows, or this repository's
// AGENTS.md gives a session, is one an armed repository accepts.
func TestDecideCommandsShownElsewhereAreAccepted(t *testing.T) {
	// Read before ruleRepo moves the test out of the source tree.
	agents, err := os.ReadFile(filepath.Join(repoRootForTest(t), "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	ruleRepo(t, ruleArmed)
	var shown []string
	for _, g := range drainGroups(false) {
		if g.key == drainRuling {
			shown = append(shown, g.command)
		}
	}
	if len(shown) == 0 {
		t.Fatal("the drain shows no recording command")
	}
	quoted := regexp.MustCompile("`(abcd decide \"<[^`]+)`")
	for _, auto := range []bool{false, true} {
		route := quoted.FindAllStringSubmatch(autonomy.QuestionRoute(auto), -1)
		if len(route) == 0 {
			t.Fatalf("the route %s shows no recording command", map[bool]string{false: "not on auto", true: "on auto"}[auto])
		}
		for _, m := range route {
			shown = append(shown, m[1])
		}
	}
	given := quoted.FindAllStringSubmatch(string(agents), -1)
	if len(given) == 0 {
		t.Fatal("AGENTS.md shows no recording command")
	}
	for _, m := range given {
		// Prose wraps, so a command may run over two lines there.
		shown = append(shown, strings.Join(strings.Fields(m[1]), " "))
	}
	command := regexp.MustCompile(`^abcd decide "<[a-z]+>"(.*)$`)
	for i, c := range shown {
		m := command.FindStringSubmatch(c)
		if m == nil {
			t.Fatalf("not a recording: %q", c)
		}
		args := append([]string{"decide", fmt.Sprintf("The ruling stands, number %d", i)}, strings.Fields(m[1])...)
		if code, out, errOut := reviewRun(t, "", args...); code != 0 {
			t.Errorf("%q: exit %d:\n%s%s", c, code, out, errOut)
		}
	}
}
