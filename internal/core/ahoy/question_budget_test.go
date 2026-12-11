package ahoy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/tools"
	"github.com/intentdriven/abcd/internal/gittest"
)

// Setup's question budget (itd-2610240823055889, criterion 5, as
// dcn-2611201429114791 and dcn-2612111428163372 rule it): an account that has
// never used abcd, answering every question with the suggested answer at a
// terminal, is asked at most six questions (the abcd download, the shell
// settings, the plan screen, the commit identity, the status line and the
// commit checks) plus one for each missing tool setup offers to install. The
// commit-checks question is asked only in a clone whose committed hooks exist
// and git does not run. Each of the six is its own question (criterion 3): the
// budget is met by asking nothing else, never by folding one of them into the
// plan's proceed.

// budgetedQuestions are the questions the budget counts, by the id setup gives
// each (setupConfirmID; the plan screen's own id).
var budgetedQuestions = []string{
	PlanQuestionID,
	DownloadQuestionID,
	ShellPathOfferGapID,
	UnrecordedGapID,
	StatusLineOfferGapID,
	HooksArmGapID,
}

// questionBudget is the most questions a fresh account is asked with tools
// missing tools offered to it.
func questionBudget(tools int) int { return len(budgetedQuestions) + tools }

// budgetPrompter is a person at a terminal giving every question its suggested
// answer: proceed on the plan, yes to each question only they can approve, a
// value question's default. It keeps every question it is asked, by id.
type budgetPrompter struct {
	asked []string
	plans []SetupPlan
}

func (p *budgetPrompter) Plan(sp SetupPlan) (PlanChoice, bool) {
	p.plans = append(p.plans, sp)
	p.asked = append(p.asked, PlanQuestionID)
	return PlanProceed, true
}

func (p *budgetPrompter) Confirm(q string) bool {
	id := setupConfirmID(q)
	if id == "" {
		id = "confirm: " + q
	}
	p.asked = append(p.asked, id)
	return true
}

func (p *budgetPrompter) Prompt(key string, _ []string, def string) string {
	p.asked = append(p.asked, "value: "+key)
	return def
}

func (p *budgetPrompter) AtTerminal() bool { return true }

// freshAccount stands up an account that has never used abcd: a home of its
// own with no abcd in it, abcd not on the PATH (so setup offers the
// download), ~/.local/bin not on the PATH (so it offers the shell settings),
// a zsh login shell whose settings setup edits, the assistant's settings file present with no status line (so it offers
// the status line), and a global git identity it has never recorded for abcd
// (so it offers the commit identity). toolMissing says whether gitleaks is missing
// (setup offers its own copy) or already installed.
func freshAccount(t *testing.T, toolMissing bool) InstallOptions {
	t.Helper()
	release := []byte("#!/bin/sh\necho abcd v9.9.9\n")
	sum := sha256.Sum256(release)
	t.Cleanup(swapDownloadTag(func(string) string { return "v9.9.9" }))
	home, _ := setupUserScope(t, gitOnlyDir(t))
	t.Setenv("ABCD_PLUGIN_ROOT", "")
	harnessFixture(t, harnessSettingsWith(""))
	zshUser(t)
	global := filepath.Join(home, ".gitconfig")
	if err := os.WriteFile(global, []byte("[user]\n\tname = Pat Example\n\temail = pat@example.com\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	var calls [][]string
	fakeToolRun(t, &calls)
	if !toolMissing {
		installed := t.TempDir()
		if err := os.WriteFile(filepath.Join(installed, "gitleaks"), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		missing := newToolInstaller
		newToolInstaller = func(guard string) *tools.Installer {
			in := missing(guard)
			in.LookPath = func(n string) (string, error) {
				p := filepath.Join(installed, n)
				if _, err := os.Stat(p); err != nil {
					return "", errors.New("absent")
				}
				return p, nil
			}
			in.Getenv = func(k string) string {
				if k == "PATH" {
					return installed
				}
				return ""
			}
			return in
		}
		t.Cleanup(func() { newToolInstaller = missing })
	}
	opts := planOpts()
	opts.DownloadAbcd = func(string) (DownloadedRelease, error) {
		return DownloadedRelease{Bytes: release, SHA256: hex.EncodeToString(sum[:])}, nil
	}
	return opts
}

// budgetRepo is a fresh clone. With unarmedHooks, git runs no hooks path in
// it, so the hooks setup commits are offered the commit-checks question; else
// the clone already points git at them, as a clone whose checks run does.
func budgetRepo(t *testing.T, unarmedHooks bool) string {
	t.Helper()
	repo := gittest.NewRepo(t).Root()
	if !unarmedHooks {
		if out, err := exec.Command("git", "-C", repo, "config", "--local", "core.hooksPath", guardHooksDirRelPath).CombinedOutput(); err != nil {
			t.Fatalf("arming the hooks path: %v: %s", err, out)
		}
	}
	return repo
}

// TestAFreshAccountIsAskedWithinTheBudget runs setup at a terminal on a fresh
// account with the suggested answers, with and without committed hooks git
// does not run and with and without a missing tool, and counts what it asks:
// nothing outside the budget's questions, each of them at most once, and no
// more than six plus one per tool offered.
func TestAFreshAccountIsAskedWithinTheBudget(t *testing.T) {
	for _, tc := range []struct {
		unarmedHooks, toolMissing bool
	}{{true, true}, {true, false}, {false, true}, {false, false}} {
		t.Run(fmt.Sprintf("unarmed hooks %v, tool missing %v", tc.unarmedHooks, tc.toolMissing), func(t *testing.T) {
			opts := freshAccount(t, tc.toolMissing)
			toolsAsked := 0
			opts.ConfirmTool = func(tools.Explanation) tools.Answer {
				toolsAsked++
				return tools.Answer{Yes: true}
			}
			repo := budgetRepo(t, tc.unarmedHooks)
			p := &budgetPrompter{}
			res, err := Install(repo, opts, p)
			if err != nil {
				t.Fatal(err)
			}
			if res.Status == "aborted" || res.Status == "refused" {
				t.Fatalf("status %q, notes %q", res.Status, res.Notes)
			}
			t.Logf("asked %q and %d tool question(s)", p.asked, toolsAsked)

			// Every budgeted question is put, so the run measures the budget
			// at its fullest; the commit checks only where the hooks are unarmed.
			for _, id := range budgetedQuestions {
				want := id != HooksArmGapID || tc.unarmedHooks
				if got := slices.Contains(p.asked, id); got != want {
					t.Errorf("%s asked %v, want %v: %q (notes %q)", id, got, want, p.asked, res.Notes)
				}
			}
			wantTools := 0
			if tc.toolMissing {
				wantTools = 1
			}
			if toolsAsked != wantTools {
				t.Errorf("asked %d tool questions, want %d", toolsAsked, wantTools)
			}

			for i, q := range p.asked {
				if !slices.Contains(budgetedQuestions, q) {
					t.Errorf("asked %q, a question outside the budget", q)
				}
				if slices.Contains(p.asked[:i], q) {
					t.Errorf("asked %q twice", q)
				}
			}
			if n := len(p.asked) + toolsAsked; n > questionBudget(toolsAsked) {
				t.Errorf("asked %d questions; the budget is %d (six plus %d tool question(s)): %q",
					n, questionBudget(toolsAsked), toolsAsked, p.asked)
			}

			// The live brief session question, the team's and none of the
			// six, waits for a run that does not set the account up: the plan
			// does not promise it, and the report says how to answer it.
			if len(p.plans) != 1 {
				t.Fatalf("the plan was shown %d times", len(p.plans))
			}
			if slices.ContainsFunc(p.plans[0].AsksYou, isSessionsAsk) {
				t.Errorf("the plan lists the live brief session question this run does not ask: %q", p.plans[0].AsksYou)
			}
			if !slices.Contains(res.OptionalSkipped, SessionsOfferGapID) {
				t.Errorf("the report does not list the live brief session question it left waiting: %q", res.OptionalSkipped)
			}
		})
	}
}

// isSessionsAsk reports whether a plan line is the live brief session question.
func isSessionsAsk(line string) bool {
	return strings.HasPrefix(line, "the live brief session question")
}

// TestTheSessionQuestionIsAskedOnceTheAccountIsSetUp: the question a fresh
// account's run leaves waiting is not dropped (dcn-2610281346391743): the
// next run, with the account set up, lists it on the plan and asks it, still
// within the budget.
func TestTheSessionQuestionIsAskedOnceTheAccountIsSetUp(t *testing.T) {
	opts := freshAccount(t, false)
	repo := budgetRepo(t, true)
	first := &budgetPrompter{}
	if _, err := Install(repo, opts, first); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(first.asked, "value: "+SessionsPromptKey) {
		t.Fatalf("the fresh account's run asked the live brief session question: %q", first.asked)
	}
	next := &budgetPrompter{}
	res, err := Install(repo, opts, next)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(next.asked, "value: "+SessionsPromptKey) {
		t.Fatalf("the next run did not ask the live brief session question: %q (status %q, notes %q)", next.asked, res.Status, res.Notes)
	}
	if len(next.plans) != 1 || !slices.ContainsFunc(next.plans[0].AsksYou, isSessionsAsk) {
		t.Errorf("the next run's plan does not list the question it asks: %+v", next.plans)
	}
	if len(next.asked) > questionBudget(0) {
		t.Errorf("the next run asked %d questions: %q", len(next.asked), next.asked)
	}
}
