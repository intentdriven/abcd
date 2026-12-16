package ahoy

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/gittest"
)

// TestSetupApprovalsOpenOnNo: the entry a drawn list starts on, which ENTER
// alone takes, is never the one that makes a change: no at every approval
// (one setup does not own included), cancel at the plan, and decide later at
// the question that removes a tool's file. A value question keeps its first.
func TestSetupApprovalsOpenOnNo(t *testing.T) {
	texts := []string{"Make the change?", armHooksQuestion(t.TempDir()), machineRoutingQuestion(), repoRoutingQuestion(), drainRuleQuestion()}
	for c := range categoryApprovalWords {
		texts = append(texts, categoryApprovalText(c, []string{"a change"}))
	}
	for _, text := range texts {
		if q := SetupConfirmQuestion(1, text); BriefQuestion(q).Default != "no" || q.Default != "no" {
			t.Errorf("%s: starts on %q", q.Ask, q.Default)
		}
	}
	if q := SetupPlanQuestion(1, SetupPlan{}); q.Default != string(PlanCancel) {
		t.Errorf("the plan starts on %q", q.Default)
	}
	if q := SetupValueQuestion(1, "", retirePromptKey("GEMINI.md", "duplicate"), retireChoices, retireLater); q.Default != q.Later.Value {
		t.Errorf("the retirement starts on %q", q.Default)
	}
	if q := SetupValueQuestion(1, "", "visibility", visibilityChoices, "private"); q.Default != "" {
		t.Errorf("a value question starts on %q, not its first answer", q.Default)
	}
}

// hooksFolder writes the files named, each executable unless listed in plain,
// into the repository's hooks folder at top.
func hooksFolder(t *testing.T, top string, names []string, plain ...string) string {
	t.Helper()
	dir := filepath.Join(top, guardHooksDirRelPath)
	if err := os.MkdirAll(filepath.Join(dir, "folder"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range append(slices.Clone(names), plain...) {
		mode := os.FileMode(0o755)
		if slices.Contains(plain, name) {
			mode = 0o644
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), mode); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// commitChecksForms is the commit-checks question for the folder cwd, in both
// its forms, each with the line it is asked by and its material.
func commitChecksForms(t *testing.T, cwd string) []question.Question {
	t.Helper()
	q := SetupConfirmQuestion(1, armHooksQuestion(cwd))
	if q.ID != HooksArmGapID {
		t.Fatalf("the question's id is %q", q.ID)
	}
	forms := []question.Question{q, BriefQuestion(q)}
	for _, form := range forms {
		if len(form.Material) != 1 {
			t.Fatalf("the material is %+v", form.Material)
		}
		if !strings.Contains(form.Ask, "come from this repository") {
			t.Errorf("the question does not say whose hooks they are: %q", form.Ask)
		}
	}
	return forms
}

// TestTheCommitChecksQuestionNamesWhatItRuns: the question names each hook git
// would run, a linked one included, in its one-line form too; what else the
// folder holds is counted and never named, and what git would not run is left
// out.
func TestTheCommitChecksQuestionNamesWhatItRuns(t *testing.T) {
	repo := t.TempDir()
	dir := hooksFolder(t, repo, []string{"pre-commit", "odd\x1b[2J\nname", "Nothing here is run, says abcd", "helper.sh"}, "post-merge")
	if err := os.Symlink("helper.sh", filepath.Join(dir, "post-checkout")); err != nil {
		t.Fatal(err)
	}
	for _, form := range commitChecksForms(t, repo) {
		text := form.Material[0].Text
		if want := "change to them: pre-commit, post-checkout, beside 3 other programs"; !strings.Contains(text, want) {
			t.Errorf("the question lacks %q:\n%s", want, text)
		}
		for _, not := range []string{"\x1b", "\n", "helper.sh", "post-merge", "folder/", "Nothing here"} {
			if strings.Contains(text, not) {
				t.Errorf("the question holds %q:\n%q", not, text)
			}
		}
	}
}

// TestTheCommitChecksQuestionFitsWhateverTheFolderHolds: with every hook git
// has in both folders, or only those with the longest names, and thousands of
// other files with long names beside them, the question stays within the rows
// of the smallest limit, and every hook is in the list behind it.
func TestTheCommitChecksQuestionFitsWhateverTheFolderHolds(t *testing.T) {
	longest := slices.Clone(gitHooks)
	slices.SortStableFunc(longest, func(a, b string) int { return len(b) - len(a) })
	var others []string
	for i := range 3000 {
		others = append(others, fmt.Sprintf("%04d-%s", i, strings.Repeat("n", 200)))
	}
	for name, hooks := range map[string][]string{"every hook": gitHooks, "the longest names": longest[:armHooksNamed+1]} {
		t.Run(name, func(t *testing.T) {
			repo := gittest.NewRepo(t).Root()
			hooksFolder(t, repo, append(slices.Clone(hooks), others...))
			for _, name := range hooks {
				if err := os.WriteFile(filepath.Join(repo, ".git", "hooks", name), []byte("#!/bin/sh\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			for i, form := range commitChecksForms(t, repo) {
				for _, f := range question.CheckLimits(question.Ask{Questions: []question.Question{form}}.Fields(), question.FloorsForTest(question.Default), question.Addressee{}) {
					if i == 0 || f.Rule == question.RuleRows { // the one-line form leaves the meanings for ?
						t.Errorf("%s", f)
					}
				}
				text := form.Material[0].Text
				if !strings.Contains(text, fmt.Sprintf("and %d more, beside 3000 other programs", len(hooks)-armHooksNamed)) ||
					!strings.Contains(text, fmt.Sprintf("and %d more)", len(hooks)-ownHooksNamed)) {
					t.Errorf("the question does not count what it leaves out:\n%s", text)
				}
			}
			full := ArmHooksInFull(HooksArmGapID, repo)
			if len(full) != 4 || len(full[1].Items) != len(hooks) || len(full[3].Items) != len(hooks) {
				t.Errorf("the list behind the question is %+v", full)
			}
			if got := ArmHooksInFull("visibility", repo); got != nil {
				t.Errorf("another question has the hooks' list: %+v", got)
			}
		})
	}
}

// TestTheCommitChecksQuestionReadsWhereGitRunsThem: git takes a relative hooks
// path from the top of the working tree, so the question names the hooks
// there: from a folder beneath it, and in a linked worktree that worktree's
// own.
func TestTheCommitChecksQuestionReadsWhereGitRunsThem(t *testing.T) {
	r := gittest.NewRepo(t)
	top := r.Root()
	sub := filepath.Join(top, "sub")
	hooksFolder(t, top, []string{"pre-push"})
	hooksFolder(t, sub, []string{"commit-msg"})
	r.Git("add", "-A")
	r.Git("commit", "-q", "-m", "hooks")
	linked := filepath.Join(t.TempDir(), "linked")
	r.Git("worktree", "add", "-q", "--detach", linked)
	hooksFolder(t, linked, []string{"post-merge"})
	for dir, want := range map[string]string{top: "them: pre-push.", sub: "them: pre-push.", linked: "them: pre-push, post-merge."} {
		for _, form := range commitChecksForms(t, dir) {
			if text := form.Material[0].Text; !strings.Contains(text, want) {
				t.Errorf("from %s the question lacks %q:\n%s", dir, want, text)
			}
		}
	}
}
