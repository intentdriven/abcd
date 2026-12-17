package cli

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/interview"
	"github.com/intentdriven/abcd/internal/core/reflect"
	"github.com/intentdriven/abcd/internal/term"
)

// intent_interview_brief_test.go holds `abcd intent interview` to step 9 of
// spc-2610161751056096 at the front door: the role is handed a copy of the
// planning brief, a brief abcd cannot look at refuses before anything runs,
// and a brief the role could not read ends the interview naming it.

const planningBriefRel = intent.PlanningBriefsRelDir + "/itd-5.md"

// briefedPlanningRepo is planningRepo with a planning brief for its draft,
// returning the repository's root and the brief's full path.
func briefedPlanningRepo(t *testing.T) (root, brief string) {
	t.Helper()
	root = planningRepo(t).Root()
	brief = filepath.Join(root, filepath.FromSlash(planningBriefRel))
	if err := os.MkdirAll(filepath.Dir(brief), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(brief, []byte("Q1. Does the press release stand?\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return root, brief
}

// TestIntentInterviewHandsTheRoleACopyOfThePlanningBrief: the seed names the
// copy abcd made in the run's turn folder, holding the brief's own bytes.
func TestIntentInterviewHandsTheRoleACopyOfThePlanningBrief(t *testing.T) {
	routeMachine(t, interview.RolePlanningInterviewer)
	script := interviewStub(t, stubQuestion("Product Q1", "Does the press release stand?", ""), `{"done":{"summary":"It stands."}}`)
	root, brief := briefedPlanningRepo(t)
	if stderr, err := interviewRun(t, false, term.Mono, "intent", "interview", "itd-5", "--answers", planningAnswersFile(t)); err != nil {
		t.Fatalf("err = %v\n%s", err, stderr)
	}
	seen, err := os.ReadFile(filepath.Join(script, "turn-1.brief.seen.md"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`"planning_brief":"([^"]*)"`).FindSubmatch(seen)
	if m == nil || !strings.HasPrefix(string(m[1]), interview.TurnsRel+"/planning-") {
		t.Fatalf("the seed does not name a copy in the run's turn folder: %q\n%s", m, seen)
	}
	want, _ := os.ReadFile(brief)
	if got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(string(m[1])))); err != nil || string(got) != string(want) {
		t.Fatalf("the copy holds %q (%v), want %q", got, err, want)
	}
}

// TestIntentInterviewRefusesAPlanningBriefItCannotLookAt: a planning brief
// abcd cannot read for any reason but its absence refuses before anything
// runs, exit 2, naming the brief and writing nothing, rather than run the
// interview without its questions.
func TestIntentInterviewRefusesAPlanningBriefItCannotLookAt(t *testing.T) {
	for name, spoil := range map[string]func(t *testing.T, brief string) error{
		"no permission": func(t *testing.T, brief string) error {
			if os.Geteuid() == 0 {
				t.Skip("a file's mode does not stop root reading it")
			}
			return os.Chmod(brief, 0)
		},
		"a folder abcd may not search": func(t *testing.T, brief string) error {
			if os.Geteuid() == 0 {
				t.Skip("a folder's mode does not stop root searching it")
			}
			dir := filepath.Dir(brief)
			t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
			return os.Chmod(dir, 0)
		},
		"a link": func(_ *testing.T, brief string) error {
			return errors.Join(os.Rename(brief, brief+".real"), os.Symlink("itd-5.md.real", brief))
		},
		"a directory": func(_ *testing.T, brief string) error {
			return errors.Join(os.Remove(brief), os.Mkdir(brief, 0o700))
		},
		"a file where its folder should be": func(_ *testing.T, brief string) error {
			dir := filepath.Dir(brief)
			return errors.Join(os.RemoveAll(dir), os.WriteFile(dir, nil, 0o600))
		},
	} {
		t.Run(name, func(t *testing.T) {
			routeMachine(t, interview.RolePlanningInterviewer)
			script := interviewStub(t, `{"done":{"summary":"x"}}`)
			root, brief := briefedPlanningRepo(t)
			if err := spoil(t, brief); err != nil {
				t.Fatal(err)
			}
			_, err := interviewRun(t, false, term.Mono, "intent", "interview", "itd-5", "--answers", planningAnswersFile(t))
			if exitCodeOf(err) != 2 || !strings.Contains(err.Error(), planningBriefRel) || !strings.Contains(err.Error(), "nothing was run") {
				t.Fatalf("exit %d, err %v", exitCodeOf(err), err)
			}
			if strings.Contains(err.Error(), root) {
				t.Errorf("the refusal carries the checkout's full path: %v", err)
			}
			if _, err := os.Stat(filepath.Join(script, "turn-1.argv.json")); !os.IsNotExist(err) {
				t.Error("the runner was started")
			}
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(interview.TurnsRel))); !os.IsNotExist(err) {
				t.Error("a turns directory was made")
			}
		})
	}
}

// TestIntentInterviewEndsOnAFileTheRoleCouldNotRead: a receipt saying a file
// the seed names was not read ends the interview, exit 1, naming it as the
// person knows it, the planning brief where they keep it, with no readiness
// reported. A name the seed does not give is not repeated.
func TestIntentInterviewEndsOnAFileTheRoleCouldNotRead(t *testing.T) {
	const record = ".abcd/development/intents/drafts/itd-5-a-draft.md"
	for said, want := range map[string]string{
		"turn-1.planning-brief.md": "could not read " + planningBriefRel + ",",
		record:                     "could not read " + record + ",",
		path.Dir(record):           "could not read " + path.Dir(record) + ",",
		"notes/elsewhere.md":       "not one of the files abcd gave it",
	} {
		t.Run(said, func(t *testing.T) {
			routeMachine(t, interview.RolePlanningInterviewer)
			interviewStub(t, `{"unread":"`+said+`"}`)
			briefedPlanningRepo(t)
			stderr, err := interviewRun(t, false, term.Mono, "intent", "interview", "itd-5", "--answers", planningAnswersFile(t))
			if exitCodeOf(err) != 1 || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "`abcd intent interview itd-5`") ||
				strings.Contains(err.Error(), "elsewhere") {
				t.Fatalf("exit %d, err %v\n%s", exitCodeOf(err), err, stderr)
			}
		})
	}
}

// TestReflectInterviewEndsOnARecordTheRoleCouldNotRead: the records the
// retrospective's seed lists are the files its role was given.
func TestReflectInterviewEndsOnARecordTheRoleCouldNotRead(t *testing.T) {
	routeMachine(t, interview.RoleReflectionComposer)
	r := retroRepo(t)
	seed, err := reflect.BuildSeed(r.Root(), "v0.2.0")
	if err != nil || len(seed.Records()) == 0 {
		t.Fatalf("the seed names %q, %v", seed.Records(), err)
	}
	for _, rel := range seed.Records() {
		interviewStub(t, `{"unread":"`+rel+`"}`)
		_, err := interviewRun(t, false, term.Mono, "reflect", "interview", "v0.2.0", "--proceed", "--answers", retroAnswersFile(t))
		if exitCodeOf(err) != 1 || !strings.Contains(err.Error(), "could not read "+rel+",") {
			t.Errorf("%s: exit %d, err %v", rel, exitCodeOf(err), err)
		}
	}
}
