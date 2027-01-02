package ahoy

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/core/shellpath"
	"github.com/intentdriven/abcd/internal/gittest"
)

// heldQuestion is the value question h as setup builds it (valueQuestion, the
// builder every front door uses), offering every choice the help names. A
// question a flag answers is held with no default, as the install asks it;
// any other with its last choice standing in for the default, so the
// decide-later meaning that names a default is held too.
func heldQuestion(n int, h PromptHelp) question.Question {
	choices := make([]string, len(h.Choices))
	for i, c := range h.Choices {
		choices[i] = c.Value
	}
	def := ""
	if h.Flag == "" && len(choices) > 0 {
		def = choices[len(choices)-1]
	}
	return valueQuestion(n, h, choices, def)
}

// confirmQuestion is the approval whose text ends on its question, tail, as
// setup builds it (SetupConfirmQuestion): the text before the tail is the
// material (an indented line an item of a list), the tail the question, its
// id the one given, and the answers yes, no and decide later.
func confirmQuestion(t *testing.T, n int, id, text, tail string) question.Question {
	t.Helper()
	q := SetupConfirmQuestion(n, text)
	if q.Ask != tail {
		t.Fatalf("%s: the question is %q, not its tail %q", id, q.Ask, tail)
	}
	if q.ID != id {
		t.Fatalf("%s: setup ids the question %q", id, q.ID)
	}
	return q
}

// setupLimitsOwed is every limit a setup question breaks today, as
// "<question id> <rule>". It is empty: iss-2610031236155833's questions all fit
// since itd-2610030814013772 retired claude_md and both (docs_target) and the
// 2026-10-03 fit (artefact_kind, visibility, the machine routing offer).
// oracle_backend is not asked while one answer has an adapter (the 2026-10-03
// ruling), so it owes nothing while it stays unasked. The list may only shrink: a
// question that newly breaks a limit fails, and so does a line here that no
// longer breaks, so the fix deletes its line.
var setupLimitsOwed = map[string]bool{}

// TestEverySetupQuestionPassesTheLimits holds every fixed question the install
// builds, the value questions (every PromptHelp, the status line's elements
// included) and the routing confirmation's two offers, to question.CheckLimits
// through their field view (spc-2610030944505997 step 4: "every fixed question
// abcd builds (setup, routing) passing CheckLimits"). The words are core's, so
// a change to one that breaks a limit fails here, not in front of a person.
// What breaks a limit today is owed by name in setupLimitsOwed. A question the
// install does not ask is not held to them.
func TestEverySetupQuestionPassesTheLimits(t *testing.T) {
	holdSetupQuestions(t, question.Default, setupLimitsOwed)
}

// TestEverySetupQuestionPassesTheLimitsAtTheFloors holds the same questions,
// the README pair built at those limits, to the floor of every configurable
// key (question.FloorsForTest): a repository that sets the least it may still has
// every setup question admitted whole (itd-2610301914350541 decision 3).
func TestEverySetupQuestionPassesTheLimitsAtTheFloors(t *testing.T) {
	holdSetupQuestions(t, question.FloorsForTest(question.Default), map[string]bool{})
}

// holdSetupQuestions is TestEverySetupQuestionPassesTheLimits at the limits l,
// with owed the findings allowed by name.
func holdSetupQuestions(t *testing.T, l question.Limits, owed map[string]bool) {
	t.Helper()
	var helps []PromptHelp
	for _, h := range promptHelp {
		if h.Key == "oracle_backend" && !oracleBackendAsked() {
			continue // not asked while one answer has an adapter; it returns with a second
		}
		helps = append(helps, h)
	}
	for k := range statusLineElementAbout {
		h, ok := helpFor(elementPromptPrefix + string(k))
		if !ok {
			t.Fatalf("no help for the status-line element %s", k)
		}
		helps = append(helps, h)
	}
	sort.Slice(helps, func(i, j int) bool { return helps[i].Key < helps[j].Key })
	// The visibility question is held twice: as most repositories see it, and
	// as a repository whose .abcd/ holds tracked records sees it, with public's
	// caveat, its tallest form, labelled so a finding names which form broke.
	tracked := visibilityHelp(true)
	tracked.Key = "visibility (tracked)"
	helps = append(helps, tracked)

	var qs []question.Question
	for i, h := range helps {
		qs = append(qs, heldQuestion(i+1, h))
	}
	qs = append(qs,
		confirmQuestion(t, len(qs)+1, OracleRoutingMachineGapID, machineRoutingQuestion(), oracleRoutingMachineQuestionTail),
		confirmQuestion(t, len(qs)+2, OracleRoutingRepoGapID, repoRoutingQuestion(), oracleRoutingRepoQuestionTail),
		shellPathLimitQuestion(t, len(qs)+3),
		armHooksLimitQuestion(t, len(qs)+4),
		ignoreLineLimitQuestion(t, len(qs)+5),
		ignoreLineLimitQuestion(t, len(qs)+6, "first", "second", "third", "fourth", "fifth"))

	var asks []question.Ask
	for _, q := range qs {
		asks = append(asks, question.Ask{Questions: []question.Question{q}})
	}
	// The README pair (spc-2610031704338417 step 4): Q1 alone, and every
	// part's tab in the calls of at most four the page makes, each built as
	// the run builds it, with its current setting, its change-later line and
	// its example, in the projects that make them tallest.
	asks = append(asks, readmeLimitAsks(t, l)...)

	broken := map[string]bool{}
	for _, a := range asks {
		for _, f := range question.Check(a) {
			t.Errorf("%s: structural: %s", askLabel(a, f.Tab), f)
		}
		for _, f := range question.CheckLimits(a.Fields(), l, question.Addressee{}) {
			key := askLabel(a, f.Tab) + " " + string(f.Rule)
			broken[key] = true
			if !owed[key] {
				t.Errorf("%s: %s", askLabel(a, f.Tab), f)
			}
		}
	}
	for key := range owed {
		if !broken[key] {
			t.Errorf("%q is owed in setupLimitsOwed but the question no longer breaks it; delete its line", key)
		}
	}
}

// askLabel names the question at tab (counted from one) of a, or the call as
// a whole for tab zero.
func askLabel(a question.Ask, tab int) string {
	if tab < 1 || tab > len(a.Questions) {
		ids := make([]string, len(a.Questions))
		for i, q := range a.Questions {
			ids[i] = q.ID
		}
		return "(" + strings.Join(ids, ", ") + ")"
	}
	return a.Questions[tab-1].ID
}

// readmeLimitAsks is every call the README pair makes, in the projects whose
// words are tallest: a public project with long names, every link, a long
// table of contents and a build workflow, so every part has an example to
// show; a public project whose README's headings, quoted in its table of
// contents, would trip a style rule (an em dash in a list item, a bold or a
// dunder heading, iss-2610120129098206); a project not declared public, whose Q1 says so; a public project
// where no part can be written, so every tab says why instead; and a public
// project whose eight long-named workflows hold no ci.yml, so the build badge's
// reason would name every one of them.
func readmeLimitAsks(t *testing.T, l question.Limits) []question.Ask {
	t.Helper()
	long := "a-rather-long-owner-name-of-39-chars-xx"
	var headings strings.Builder
	headings.WriteString("# Project\n")
	for _, h := range []string{"Installing it on every platform it supports", "Configuring the tool for a team",
		"Running the test suite", "Contributing changes", "Security reports", "Licence and credits"} {
		headings.WriteString("\n## " + h + "\n")
	}
	full := readmeRepo(t, "https://github.com/"+long+"/"+long+"-with-a-longer-repository-name.git", map[string]string{
		"LICENSE": "MIT License\n", "CHANGELOG.md": "x\n", "CONTRIBUTING.md": "x\n", "SECURITY.md": "x\n",
		"CODE_OF_CONDUCT.md": "x\n", ".github/workflows/continuous-integration.yml": "on: push\n",
		"README.md": headings.String(), ".abcd/config.json": `{"repo": {"visibility": "public"}}`,
	})
	private := readmeRepo(t, "", map[string]string{".abcd/config.json": `{"repo": {"visibility": "private"}}`})
	empty := readmeRepo(t, "https://github.com/owner/repo.git", map[string]string{
		"README.md": "# Project\n", ".github/workflows/build-and-test.yml": "x\n",
		".github/workflows/release-candidates.yml": "x\n", ".github/workflows/nightly-checks.yml": "x\n",
		".abcd/config.json": `{"repo": {"visibility": "public"}}`,
	})
	workflows := map[string]string{"README.md": "# Project\n", ".abcd/config.json": `{"repo": {"visibility": "public"}}`}
	for _, n := range []string{"build-and-test-on-every-supported-platform", "codeql-analysis-of-the-go-sources",
		"dependency-review-of-every-pull-request", "release-candidates-for-the-next-version",
		"nightly-checks-against-the-latest-toolchain", "documentation-site-render-and-publish",
		"scheduled-secret-scanning-of-the-history", "merge-queue-sweep-of-dropped-entries"} {
		workflows[".github/workflows/"+n+".yml"] = "on: push\n"
	}
	many := readmeRepo(t, "https://github.com/owner/repo.git", workflows)
	styled := readmeRepo(t, "https://github.com/owner/repo.git", map[string]string{
		"README.md":         "# Project\n\n## Usage\n\n## Install — fast\n\n## The **core** of __init__\n",
		".abcd/config.json": `{"repo": {"visibility": "public"}}`,
	})
	var out []question.Ask
	for _, repo := range []string{full, private, empty, many, styled} {
		v, ok := readmeView(repo, l)
		if !ok {
			t.Fatalf("no README view in %s", repo)
		}
		out = append(out, v.Asks...)
	}
	return out
}

// shellPathLimitQuestion is the shell-settings offer in its tallest form: a
// new file abcd would create, in a folder below the home.
func shellPathLimitQuestion(t *testing.T, n int) question.Question {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home) // paths shown in the tilde form, as a person sees them
	dir := filepath.Join(home, ".local", "bin")
	plan := shellpath.PlanFor(shellpath.Env{Home: home, Shell: "/bin/bash", GOOS: "darwin"}, dir)
	if plan.State != shellpath.Offer {
		t.Fatalf("no offer to hold to the limits: %+v", plan)
	}
	text := shellPathQuestion(dir, plan)
	_, tail := splitConfirm(text)
	return confirmQuestion(t, n, ShellPathOfferGapID, text, tail)
}

// armHooksLimitQuestion is the commit-checks offer in its tallest form: a
// clone whose .git/hooks holds hooks of its own that would stop running.
func armHooksLimitQuestion(t *testing.T, n int) question.Question {
	t.Helper()
	repo := gittest.NewRepo(t).Root()
	for _, dir := range []string{filepath.Join(repo, ".githooks"), filepath.Join(repo, ".git", "hooks")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, h := range []string{"pre-commit", "pre-merge-commit", "commit-msg", "prepare-commit-msg", "pre-push"} {
			if err := os.WriteFile(filepath.Join(dir, h), []byte("#!/bin/sh\n"), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	return confirmQuestion(t, n, HooksArmGapID, armHooksQuestion(repo), armHooksAsk)
}

// ignoreLineLimitQuestion is the offer to replace the /.abcd/ line in its
// tallest forms: abcd's lines go, with own more lines of the person's, and
// each name is long.
func ignoreLineLimitQuestion(t *testing.T, n int, own ...string) question.Question {
	t.Helper()
	repo := gittest.NewRepo(t)
	held := "# BEGIN ABCD\n/.abcd/\n/memory/\n"
	for _, name := range own {
		held += "/a-folder-of-the-persons-own/" + name + "-with-a-long-name-that-says-what-it-holds/\n"
	}
	repo.Write(".gitignore", held+"# END ABCD\n")
	for _, name := range []string{"first", "second", "third", "fourth", "fifth"} {
		repo.Write(".abcd/development/research/notes/"+name+"-note-with-a-long-name-that-says-what-it-holds-in-full.md", "x\n")
	}
	plan := planIgnoreBlock(repo.Root(), "private", "private")
	if plan.replace == nil {
		t.Fatalf("no offer to hold to the limits: %+v", plan)
	}
	files, _ := wouldUncover(repo.Root(), plan)
	return confirmQuestion(t, n, IgnoreLineGapID, ignoreLineQuestion("private", plan, files), ignoreLineAsk)
}

// setupPlanLimitsOwed is every limit the setup plan breaks today, as
// "<plan> at the <limits>: <rule>". The plan is drawn at a terminal and,
// through commands/ahoy.md, relayed to the host's question tool as the plan
// screen's material, where a rows overrun is admitted with a note and cut
// off at the window. It is empty: since iss-2611152326582649 the plan is
// quoted in counts, with every item behind ? (PlanInFull). The list may only
// shrink: a plan that newly breaks a limit fails, and so does a line here
// that no longer breaks.
var setupPlanLimitsOwed = map[string]bool{}

// tallestSetupPlan is a plan longer than any detection builds: every place
// with more items than setup has gaps, every default, and every question only
// a person answers, so its counts run to two digits in every clause.
func tallestSetupPlan() SetupPlan {
	p := SetupPlan{AsksYou: []string{}}
	for _, where := range []string{planWhere["repo"], planWhere["machine"], planWhere["user"]} {
		g := PlanGroup{Where: where}
		for i := range 40 {
			g.Items = append(g.Items, fmt.Sprintf("a change of some length, number %d in its place", i+1))
		}
		p.Changes = append(p.Changes, g)
	}
	p.Changes[0].Items[0] = planAdoptItem
	for _, d := range planDefaultFor {
		p.Defaults = append(p.Defaults, d.def)
	}
	for i := range 12 {
		p.AsksYou = append(p.AsksYou, fmt.Sprintf("a question only you answer, number %d", i+1))
	}
	return p
}

// TestSetupPlanQuestionPassesTheLimitsAtTheFloors (itd-2610301914350541,
// ac-23): the setup plan, as a fresh repository's detection builds it, with
// nothing to change, and longer than any detection builds, is held to abcd's
// defaults and to the floor of every key; what it breaks today is owed by
// name in setupPlanLimitsOwed.
func TestSetupPlanQuestionPassesTheLimitsAtTheFloors(t *testing.T) {
	setupHermetic(t)
	repo := t.TempDir()
	if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	det, err := Detect(repo)
	if err != nil {
		t.Fatal(err)
	}
	plans := map[string]SetupPlan{
		"a fresh repository": buildSetupPlan(newPlanFacts(repo, det, InstallOptions{}, "", &planPrompter{}),
			[]string{"the repository's visibility", "where agents read their instructions"}),
		"nothing to change": {},
		"the tallest plan":  tallestSetupPlan(),
	}
	broken := map[string]bool{}
	for name, plan := range plans {
		ask := question.Ask{Questions: []question.Question{SetupPlanQuestion(1, plan)}}
		for _, f := range question.Check(ask) {
			t.Errorf("%s: structural: %s", name, f)
		}
		for lname, l := range map[string]question.Limits{"defaults": question.Default, "floors": question.FloorsForTest(question.Default)} {
			for _, f := range question.CheckLimits(ask.Fields(), l, question.Addressee{}) {
				key := name + " at the " + lname + ": " + string(f.Rule)
				broken[key] = true
				if !setupPlanLimitsOwed[key] {
					t.Errorf("%s at the %s: %s", name, lname, f)
				}
			}
		}
	}
	for key := range setupPlanLimitsOwed {
		if !broken[key] {
			t.Errorf("%q is owed in setupPlanLimitsOwed but the plan no longer breaks it; delete its line", key)
		}
	}
}
