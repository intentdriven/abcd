package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/core/question"
)

// The verb and the hook decide alike (spc-2610301917245442, step 1): on every
// draft of testdata/questions/corpus/, in every checkout state the gate reads,
// `abcd guard question` and `abcd guard hook` of the same build give the same
// answer, because both call questionState and question.Decide. The mode store
// unreadable is one of those states: an older-form chipped draft is judged on
// its chip there, a number-form one by every rule but the register, and one
// with no header in abcd's grammar runs unchecked in every state but away
// (spc-2610301917245442, step 3; decision 36).

// questionRules is every rule of the limits check, each of which the corpus
// holds one draft for.
var questionRules = []question.Rule{
	question.RuleHeader, question.RuleQuestionsPerCall, question.RuleOptions, question.RuleLabelWords,
	question.RuleMeaningSentences, question.RuleDecideLater, question.RuleNoBold, question.RuleNeverRecommended,
	question.RuleRegister, question.RuleNowAndChangeLater, question.RuleThingFirst, question.RuleEmDashListItem,
	question.RuleRows, question.RuleNoPreview, question.RuleAutoFacilitator,
}

// questionCorpusState is one checkout state a draft is judged in. Each makes
// a fresh fixture and leaves the process standing in it.
type questionCorpusState struct {
	name  string
	make  func(t *testing.T) string
	badge bool // the hook marks an admitted question of abcd's open here
	// start is the mode the state sets before the call, where the badge
	// shows and the store reads: hookOutcome reads it, not the mode after
	// the call, which an older-form chip has just changed.
	start mode.State
}

var questionCorpusStates = []questionCorpusState{
	{"outside every repository", func(t *testing.T) string {
		t.Setenv("HOME", t.TempDir())
		dir := realPath(t, t.TempDir())
		t.Chdir(dir)
		return dir
	}, false, ""},
	{"unmanaged", unmanagedRepo, false, ""},
	{"managed", managedCheckout, true, mode.Managed},
	{"managed, product thinker", func(t *testing.T) string {
		root := managedCheckout(t)
		setMode(t, root, mode.ProductThinker)
		return root
	}, true, mode.ProductThinker},
	{"managed, facilitator", func(t *testing.T) string {
		root := managedCheckout(t)
		setMode(t, root, mode.Facilitator)
		return root
	}, true, mode.Facilitator},
	{"managed, facilitator, on auto", func(t *testing.T) string {
		root := autoCheckout(t, "auto")
		setMode(t, root, mode.Facilitator)
		return root
	}, true, mode.Facilitator},
	{"away", func(t *testing.T) string {
		root := awayCheckout(t)
		setAwayHere(t)
		return root
	}, true, ""},
	{"away record unreadable", func(t *testing.T) string {
		root := awayCheckout(t)
		setAwayHere(t)
		if err := os.Chmod(awayStore(t, root).RecordPath(), 0o666); err != nil {
			t.Fatal(err)
		}
		return root
	}, true, ""},
	{"mode store unreadable", func(t *testing.T) string {
		root := managedCheckout(t)
		if err := os.WriteFile(modeFile(root), []byte("sideways\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return root
	}, true, ""},
	// The question limits a repository sets (spc-2610301950037469, step 2),
	// each from a configuration fixture under corpus/config/: values in
	// force, a value the resolver refuses, and a file it cannot parse, which
	// leaves abcd's question checked at the defaults.
	{"limits in force", corpusConfig("limits-in-force"), false, ""},
	{"limits refused", corpusConfig("limits-refused"), false, ""},
	{"limits unparseable", corpusConfig("limits-unparseable"), false, ""},
	{"root unfindable", func(t *testing.T) string {
		root := managedCheckout(t)
		setMode(t, root, mode.ProductThinker)
		fakeGit(t, `case "$*" in *rev-parse*) echo 'fatal: refused' >&2; exit 128;; esac
exec "$REAL_GIT" "$@"`)
		return root
	}, false, ""},
}

// corpusConfig is a checkout state: an unmanaged repository whose
// .abcd/config.json is the named fixture of corpus/config/.
func corpusConfig(name string) func(t *testing.T) string {
	return func(t *testing.T) string {
		repo := unmanagedRepo(t)
		body, err := os.ReadFile(filepath.Join(questionCorpusDir, "config", name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		writeRepoQuestionConfig(t, repo, string(body))
		return repo
	}
}

// denyHeadRe reads the count a limits refusal's head line gives.
var denyHeadRe = regexp.MustCompile(`^Blocked by the abcd guard \(question tool\): ([0-9]+) part\(s\)`)

// hookOutcome reads what the hook did with a call as one of Decide's
// outcomes. A silent admission is admit or admit-unchecked; it is told apart
// only where the badge shows and the mode read managed before the call, by
// whether the question was marked open: under a mode naming somebody an
// unchecked question is marked open too, so the answer resets that mode. The
// mode is the state's starting one, never the mode after the call, which an
// older-form chip has just changed.
func hookOutcome(t *testing.T, stdout, stderr string, code int, root string, st questionCorpusState) (outs []question.Outcome, reason, note string) {
	t.Helper()
	switch {
	case isDeny(stdout):
		reason = mustDeny(t, stdout, stderr, code)
		if strings.Contains(reason, "the person is away") {
			return []question.Outcome{question.OutcomeRefuseAway}, reason, ""
		}
		return []question.Outcome{question.OutcomeRefuse}, reason, ""
	case code == 0 && stdout != "":
		var out struct {
			HookSpecificOutput struct {
				AdditionalContext string `json:"additionalContext"`
			} `json:"hookSpecificOutput"`
		}
		if err := json.Unmarshal([]byte(stdout), &out); err != nil {
			t.Fatalf("the hook's stdout is neither a deny nor a note: %q", stdout)
		}
		return []question.Outcome{question.OutcomeAdmitWithRowsNote}, "", out.HookSpecificOutput.AdditionalContext
	case code == 0:
		if st.badge {
			if !markedOpen(t, root) {
				return []question.Outcome{question.OutcomeAdmitUnchecked}, "", ""
			}
			if st.start == mode.Managed {
				return []question.Outcome{question.OutcomeAdmit}, "", ""
			}
			return []question.Outcome{question.OutcomeAdmit, question.OutcomeAdmitUnchecked}, "", ""
		}
		return []question.Outcome{question.OutcomeAdmit, question.OutcomeAdmitUnchecked}, "", ""
	case code == 1:
		return []question.Outcome{question.OutcomeUnchecked}, "", ""
	}
	t.Fatalf("the hook answered with exit %d (stdout %q, stderr %q)", code, stdout, stderr)
	return nil, "", ""
}

// findingOf is a finding of the verb's JSON as the check made it.
func findingOf(f questionFindingJSON) question.Finding {
	return question.Finding{Tab: f.Tab, Part: f.Part, Rule: question.Rule(f.Rule), Value: f.Value, Limit: f.Limit, Remedy: f.Remedy, Plain: f.Plain}
}

// TestGuardQuestionAndHookDecideAlike: for every draft of the corpus in every
// state, the verb's outcome is the hook's, and the findings the hook names in
// its deny or its note are the verb's.
func TestGuardQuestionAndHookDecideAlike(t *testing.T) {
	ents, err := os.ReadDir(questionCorpusDir)
	if err != nil {
		t.Fatal(err)
	}
	var drafts []string
	for _, e := range ents {
		if name, ok := strings.CutSuffix(e.Name(), ".json"); ok {
			drafts = append(drafts, name)
		}
	}
	if len(drafts) < 20 {
		t.Fatalf("the corpus holds %d drafts; want the 21-fault case, the 25-row case, one per rule and the clean drafts", len(drafts))
	}
	for _, rule := range questionRules {
		if !slices.Contains(drafts, "rule-"+string(rule)) {
			t.Errorf("the corpus has no draft for the %s rule", rule)
		}
	}
	for _, st := range questionCorpusStates {
		for _, name := range drafts {
			t.Run(st.name+"/"+name, func(t *testing.T) {
				root := st.make(t)
				res, _, _ := runQuestionVerb(t, name)
				var in struct {
					Questions json.RawMessage `json:"questions"`
				}
				if err := json.Unmarshal(corpusDraft(t, name), &in); err != nil {
					t.Fatal(err)
				}
				payload := askToolPayload(t, root, map[string]json.RawMessage{"questions": in.Questions})
				stdout, stderr, code := runGuard(payload, "guard", "hook")
				outs, reason, note := hookOutcome(t, stdout, stderr, code, root, st)
				if !slices.Contains(outs, res.Hook) {
					t.Fatalf("the verb says %q, the hook did %v (exit %d, stdout %q, stderr %q)", res.Hook, outs, code, stdout, stderr)
				}
				var refusing, rows []questionFindingJSON
				for _, f := range res.Findings {
					if f.Refuses {
						refusing = append(refusing, f)
					} else {
						rows = append(rows, f)
					}
				}
				switch {
				case res.Refused != nil:
					// A refused limit: the verb carries it whatever the
					// draft, and the hook refuses abcd's draft on it, naming
					// it and no asking rule.
					if res.Hook == question.OutcomeRefuse {
						if !strings.Contains(reason, "a question limit in this repository's configuration is refused") || !strings.Contains(reason, res.Refused.Why) {
							t.Errorf("the deny does not name the verb's refusal %q:\n%s", res.Refused.Why, reason)
						}
						if len(res.Findings) != 0 || denyHeadRe.MatchString(reason) {
							t.Errorf("a refused limit must refuse on the configuration alone: findings %+v, reason:\n%s", res.Findings, reason)
						}
					}
				case res.Hook == question.OutcomeRefuse:
					m := denyHeadRe.FindStringSubmatch(reason[strings.Index(reason, "Blocked by"):])
					if m == nil {
						t.Fatalf("the deny has no head line:\n%s", reason)
					}
					if n, _ := strconv.Atoi(m[1]); n != len(refusing) {
						t.Errorf("the deny counts %d parts, the verb %d", n, len(refusing))
					}
					// One line per rule and tab, every group named, none
					// cut (spc-2610301917245442, step 2).
					fs := make([]question.Finding, len(refusing))
					for i, f := range refusing {
						fs[i] = findingOf(f)
					}
					for _, g := range question.GroupFindings(fs) {
						if !strings.Contains(reason+"\n", g.String()+"\n") {
							t.Errorf("the deny lacks the verb's group line %q:\n%s", g.String(), reason)
						}
					}
					if strings.Contains(reason, "more part(s)") {
						t.Errorf("the deny cuts its list short:\n%s", reason)
					}
				case res.Hook == question.OutcomeAdmitWithRowsNote:
					if len(refusing) != 0 || len(rows) == 0 {
						t.Errorf("a rows note with findings %+v", res.Findings)
					}
					for _, f := range rows {
						if !strings.Contains(note, fmt.Sprintf("tab %d is %s", f.Tab, f.Value)) {
							t.Errorf("the note lacks tab %d's rows %q:\n%s", f.Tab, f.Value, note)
						}
					}
				case res.Hook == question.OutcomeRefuseAway, res.Hook == question.OutcomeAdmitUnchecked:
					if len(res.Findings) != 0 {
						t.Errorf("%s with findings %+v", res.Hook, res.Findings)
					}
				case res.Hook == question.OutcomeAdmit:
					if len(res.Findings) != 0 {
						t.Errorf("admit with findings %+v", res.Findings)
					}
				}
				if st.name == "mode store unreadable" {
					// A chipped draft is judged on its chip with the mode
					// unread, so one that breaks a rule is refused; nothing
					// is marked open beside the store the gate could not
					// read.
					if res.Abcds && len(refusing) > 0 && res.Hook != question.OutcomeRefuse {
						t.Errorf("abcd's draft with %d refusing findings: hook %q, want refuse", len(refusing), res.Hook)
					}
					if markedOpen(t, root) {
						t.Error("a question was marked open with the mode store unread")
					}
				}
				if rule, ok := strings.CutPrefix(name, "rule-"); ok && st.name == firesIn(rule) &&
					!slices.ContainsFunc(res.Findings, func(f questionFindingJSON) bool { return f.Rule == rule }) {
					t.Errorf("the %s draft draws no %s finding: %+v", name, rule, res.Findings)
				}
				if name == "clean-unchipped" && !strings.HasPrefix(st.name, "away") && res.Hook != question.OutcomeAdmitUnchecked {
					t.Errorf("a draft with no header in abcd's grammar: hook %q, want admit-unchecked whatever the mode", res.Hook)
				}
				if res.Partial != (len(res.Unread) > 0) {
					t.Errorf("partial %v with unread %+v", res.Partial, res.Unread)
				}
			})
		}
	}
}

// firesIn is the corpus state in which the draft of a rule must draw it: the
// auto-facilitator rule judges only a checkout on auto, every other rule any.
func firesIn(rule string) string {
	if rule == string(question.RuleAutoFacilitator) {
		return "managed, facilitator, on auto"
	}
	return "unmanaged"
}
