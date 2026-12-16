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
		if want := "added or changed later too: post-checkout, pre-commit, beside 3 programs"; !strings.Contains(text, want) {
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
// has in both folders, only those with the longest names, or those whose names
// wrap onto the most lines, and other files with long names beside them,
// the question stays within the rows of the smallest limit, and every hook is
// in the list behind it.
func TestTheCommitChecksQuestionFitsWhateverTheFolderHolds(t *testing.T) {
	longest := slices.Clone(gitHooks)
	slices.SortStableFunc(longest, func(a, b string) int { return len(b) - len(a) })
	for _, c := range []struct {
		name        string
		theirs, own []string
		others      int
	}{
		{"every hook", gitHooks, gitHooks, 3000},
		{"the longest names", longest[:4], longest[:4], 3000},
		{"the most lines", []string{"prepare-commit-msg", "pre-merge-commit", "reference-transaction", "pre-auto-gc"}, []string{"reference-transaction"}, 100},
	} {
		t.Run(c.name, func(t *testing.T) {
			repo := gittest.NewRepo(t).Root()
			var others []string
			for i := range c.others {
				others = append(others, fmt.Sprintf("%04d-%s", i, strings.Repeat("n", 200)))
			}
			hooksFolder(t, repo, append(slices.Clone(c.theirs), others...))
			for _, name := range c.own {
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
				want := fmt.Sprintf("and %d more, beside %d programs", len(c.theirs)-armHooksNamed, c.others)
				if text := form.Material[0].Text; !strings.Contains(text, want) {
					t.Errorf("the question lacks %q:\n%s", want, text)
				}
			}
			full := ArmHooksInFull(HooksArmGapID, repo)
			if len(full) != 4 || len(full[1].Items) != len(c.theirs) || len(full[3].Items) != len(c.own) {
				t.Errorf("the list behind the question is %+v", full)
			}
			if got := ArmHooksInFull("visibility", repo); got != nil {
				t.Errorf("another question has the hooks' list: %+v", got)
			}
		})
	}
}

// TestTheCommitChecksQuestionFitsWhicheverHooksItNames: whichever three hooks
// the question names, with one more or ten behind them, other programs beside
// them, and any one hook skipped, alone or with another, it stays within the rows of the smallest limit. Only a name's
// length moves a line's end, so one set of names stands for all of its lengths.
func TestTheCommitChecksQuestionFitsWhicheverHooksItNames(t *testing.T) {
	seen := map[string]bool{}
	for i, first := range gitHooks {
		for j, second := range gitHooks[i+1:] {
			for _, third := range gitHooks[i+j+2:] {
				for _, own := range gitHooks {
					size := fmt.Sprint(len(first), len(second), len(third), len(own))
					if seen[size] {
						continue
					}
					seen[size] = true
					many := []string{first, second, third, "4", "5", "6", "7", "8", "9", "10", "11", "12", "13"}
					for _, theirs := range [][]string{many[:4], many} {
						for _, others := range []int{5, 50000} {
							for _, skipped := range [][]string{{own}, {own, "another"}} {
								text := armHooksText(theirs, others, skipped)
								q := SetupConfirmQuestion(1, text)
								for _, f := range question.CheckLimits(question.Ask{Questions: []question.Question{q}}.Fields(), question.FloorsForTest(question.Default), question.Addressee{}) {
									if f.Rule == question.RuleRows {
										t.Fatalf("%s:\n%s", f.Value, text)
									}
								}
							}
						}
					}
				}
			}
		}
	}
}

// TestTheCommitChecksQuestionNamesFirstWhatRunsOutsideACommit: whatever else
// the folder holds, the hooks git runs at a checkout, a merge or a change of a
// ref or the index are named ahead of those a commit or a push runs.
func TestTheCommitChecksQuestionNamesFirstWhatRunsOutsideACommit(t *testing.T) {
	atCommitOrPush := []string{"pre-commit", "prepare-commit-msg", "commit-msg", "post-commit", "pre-merge-commit", "pre-push"}
	for _, outside := range [][]string{
		{"post-checkout", "post-merge", "reference-transaction"}, {"post-index-change"}, {"post-rewrite"}, {"pre-rebase"}, {"pre-auto-gc"},
	} {
		repo := t.TempDir()
		hooksFolder(t, repo, append(slices.Clone(atCommitOrPush), outside...))
		for _, form := range commitChecksForms(t, repo) {
			if want := "too: " + strings.Join(outside, ", "); !strings.Contains(form.Material[0].Text, want) {
				t.Errorf("the question lacks %q:\n%s", want, form.Material[0].Text)
			}
		}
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
	for dir, want := range map[string]string{top: "too: pre-push.", sub: "too: pre-push.", linked: "too: post-merge, pre-push."} {
		for _, form := range commitChecksForms(t, dir) {
			if text := form.Material[0].Text; !strings.Contains(text, want) {
				t.Errorf("from %s the question lacks %q:\n%s", dir, want, text)
			}
		}
	}
}
