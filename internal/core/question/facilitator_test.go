package question

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The auto-facilitator rule (iss-2611241109321287; dcn-2611241109230165):
// while facilitator.mode is auto, a question to the technical facilitator is
// refused unless one line says why it is still the person's.

var testActs = []string{"publish", "money", "other-reserved"}

// autoState is a managed checkout on auto whose mode names whom.
func autoState(whom Person) State {
	return State{Repo: true, Badge: true, Mode: whom, Auto: true, Acts: testActs}
}

// headed is the well-built tab under header, with lines added before its
// question.
func headed(header string, lines ...string) Tab {
	tab := wellBuiltTab()
	tab.Header = header
	if len(lines) > 0 {
		i := strings.LastIndex(tab.Text, "\n")
		tab.Text = tab.Text[:i] + "\n" + strings.Join(lines, "\n") + "\n" + tab.Text[i:]
	}
	return tab
}

// onlyAutoFinding asserts v refuses on one auto-facilitator finding on tab 1,
// and returns it.
func onlyAutoFinding(t *testing.T, v Verdict) Finding {
	t.Helper()
	if v.Outcome != OutcomeRefuse || len(v.Findings) != 1 || v.Findings[0].Rule != RuleAutoFacilitator || v.Findings[0].Tab != 1 {
		t.Fatalf("outcome %q with findings:\n%s\nwant a refusal on the one auto-facilitator finding", v.Outcome, render(v.Findings))
	}
	if !v.AutoApplied {
		t.Error("the verdict does not say the rule applied")
	}
	return v.Findings[0]
}

// TestAutoFacilitatorRefusesATechTab: on auto, a Tech chip with no line is
// refused, and the remedy says to decide and record it, and names the line and
// every class for a person-only act.
func TestAutoFacilitatorRefusesATechTab(t *testing.T) {
	for _, whom := range []Person{Unnamed, ProductThinker, Facilitator} {
		f := onlyAutoFinding(t, Decide(one(headed("Tech Q1")), autoState(whom), Default))
		for _, want := range []string{"`abcd decide`", "`Only you: <class>, <reason>`", "publish", "money", "other-reserved", "asked-for", "critical"} {
			if !strings.Contains(f.Remedy, want) {
				t.Errorf("the remedy misses %q: %s", want, f.Remedy)
			}
		}
	}
}

// TestAutoFacilitatorAdmitsAValidLine: one line naming a class and at least
// three words of reason passes, and other-reserved passes where the reason
// names a command page or an invariant of the brief.
func TestAutoFacilitatorAdmitsAValidLine(t *testing.T) {
	for _, line := range []string{
		"Only you: money, it spends your own",
		"only you: publish , the release goes out",
		"Only you: asked-for, you asked me to",
		"Only you: other-reserved, the mode page reserves it",
		"Only you: other-reserved, commands/mode.md reserves it",
		"Only you: other-reserved, a brief invariant says so",
		"Only you: critical, the harm is lost work",
		"only you: Critical , it would harm every saved file",
	} {
		t.Run(line, func(t *testing.T) {
			v := Decide(one(headed("Tech Q1", line)), autoState(Facilitator), Default)
			if v.Outcome != OutcomeAdmit || len(v.Findings) != 0 || !v.AutoApplied {
				t.Errorf("outcome %q, applied %v, findings:\n%s", v.Outcome, v.AutoApplied, render(v.Findings))
			}
		})
	}
}

// TestAutoFacilitatorRefusesABadLine: an unknown class, no reason, a reason
// under three words, two lines and an other-reserved naming no page are each
// refused, each with a remedy of its own.
func TestAutoFacilitatorRefusesABadLine(t *testing.T) {
	missing := onlyAutoFinding(t, Decide(one(headed("Tech Q1")), autoState(Facilitator), Default)).Remedy
	seen := map[string]string{missing: "no line"}
	for _, tc := range []struct {
		name  string
		lines []string
		want  string
	}{
		{"unknown class", []string{"Only you: design, it is a big one"}, "not a class"},
		{"no reason", []string{"Only you: money"}, "at least three words"},
		{"two lines", []string{"Only you: money, it spends your own", "Only you: publish, the release goes out"}, "Keep one"},
		{"other naming no page", []string{"Only you: other-reserved, this one feels big"}, "command page or the brief invariant"},
		{"critical naming no harm", []string{"Only you: critical, this really matters a lot"}, "names the harm"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := onlyAutoFinding(t, Decide(one(headed("Tech Q1", tc.lines...)), autoState(Facilitator), Default))
			if !strings.Contains(f.Remedy, tc.want) || !strings.Contains(f.Remedy, "`abcd decide`") {
				t.Errorf("the remedy misses %q or `abcd decide`: %s", tc.want, f.Remedy)
			}
			if other, ok := seen[f.Remedy]; ok {
				t.Errorf("the remedy is the one of %s: %s", other, f.Remedy)
			}
			seen[f.Remedy] = tc.name
		})
	}
	for _, line := range []string{"Only you: money,", "Only you: money, two words", "Only you:"} {
		onlyAutoFinding(t, Decide(one(headed("Tech Q1", line)), autoState(Facilitator), Default))
	}
}

// TestAutoFacilitatorLeavesOthersAsTheyWere: a human mode, a Setup or Product
// chip, another tool's question, and a number header for the product thinker
// or nobody are judged as before.
func TestAutoFacilitatorLeavesOthersAsTheyWere(t *testing.T) {
	human := autoState(Facilitator)
	human.Auto = false
	for _, tc := range []struct {
		name, header string
		s            State
		want         Outcome
	}{
		{"human", "Tech Q1", human, OutcomeAdmit},
		{"setup chip", "Setup Q1/4", autoState(Facilitator), OutcomeAdmit},
		{"product chip", "Product Q1", autoState(Facilitator), OutcomeAdmit},
		{"another tool's", "Labels", autoState(Facilitator), OutcomeAdmitUnchecked},
		{"number, product thinker", "Q1", autoState(ProductThinker), OutcomeAdmit},
		{"number, nobody", "Q1", autoState(Unnamed), OutcomeAdmit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := Decide(one(headed(tc.header)), tc.s, Default)
			if v.Outcome != tc.want || len(v.Findings) != 0 || v.AutoApplied {
				t.Errorf("outcome %q, applied %v, findings:\n%s", v.Outcome, v.AutoApplied, render(v.Findings))
			}
		})
	}
	onlyAutoFinding(t, Decide(one(headed("Q1")), autoState(Facilitator), Default))
	away := autoState(Facilitator)
	away.Away = true
	if v := Decide(one(headed("Tech Q1")), away, Default); v.Outcome != OutcomeRefuseAway || len(v.Findings) != 0 {
		t.Errorf("away: outcome %q, findings %v", v.Outcome, rulesOf(v.Findings))
	}
}

// TestAutoFacilitatorRefusesOneTabOfFour: the rule is read tab by tab.
func TestAutoFacilitatorRefusesOneTabOfFour(t *testing.T) {
	f := Fields{Tabs: []Tab{
		headed("Product Q1"), headed("Setup Q2"), headed("Tech Q3"),
		headed("Tech Q4", "Only you: money, it spends your own"),
	}}
	v := Decide(f, autoState(Unnamed), Default)
	if v.Outcome != OutcomeRefuse || len(v.Findings) != 1 || v.Findings[0].Rule != RuleAutoFacilitator || v.Findings[0].Tab != 3 {
		t.Fatalf("outcome %q, findings:\n%s\nwant the one finding on tab 3", v.Outcome, render(v.Findings))
	}
}

// TestAutoFacilitatorModeUnreadIsLoud: an unread facilitator.mode refuses
// nothing, and the verdict lists the store and the rule it left unapplied, only
// where the call holds a tab of the facilitator's.
func TestAutoFacilitatorModeUnreadIsLoud(t *testing.T) {
	boom := errors.New("unreadable")
	unread := func(whom Person) State {
		s := autoState(whom)
		s.Auto, s.AutoErr = false, boom
		return s
	}
	for _, tc := range []struct {
		name, header string
		s            State
	}{
		{"tech chip", "Tech Q1", unread(Unnamed)},
		{"number, facilitator", "Q1", unread(Facilitator)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := Decide(one(headed(tc.header)), tc.s, Default)
			if v.Outcome != OutcomeUnchecked || !v.Partial || len(v.Findings) != 0 || len(v.Unread) != 1 ||
				v.Unread[0].Store != StoreFacilitator || !slices.Equal(v.Unread[0].Rules, []Rule{RuleAutoFacilitator}) {
				t.Errorf("outcome %q, partial %v, unread %+v, findings %v", v.Outcome, v.Partial, v.Unread, rulesOf(v.Findings))
			}
		})
	}
	for _, header := range []string{"Product Q1", "Setup Q1", "Labels"} {
		if v := Decide(one(headed(header)), unread(Facilitator), Default); v.Partial {
			t.Errorf("%s: partial over a mode it never needed: %+v", header, v.Unread)
		}
	}
	// A number header whose person cannot be read either: the mode store
	// names the rule too.
	s := autoState(Unnamed)
	s.ModeErr = boom
	v := Decide(one(headed("Q1")), s, Default)
	if v.Outcome != OutcomeUnchecked || len(v.Unread) != 1 || v.Unread[0].Store != StoreMode ||
		!slices.Equal(v.Unread[0].Rules, []Rule{RuleRegister, RuleAutoFacilitator}) {
		t.Errorf("mode unread on auto: outcome %q, unread %+v", v.Outcome, v.Unread)
	}
}

// TestAutoFacilitatorNamesAuthorityAsAQueuedStepDoes: what an other-reserved
// reason must name is what a queued other-reserved step must name. The core
// imports no autonomy package, so the pattern is read from its source.
func TestAutoFacilitatorNamesAuthorityAsAQueuedStepDoes(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "autonomy", "act.go"))
	if err != nil {
		t.Fatal(err)
	}
	harm := regexp.MustCompile("namesHarm = regexp\\.MustCompile\\(`([^`]+)`\\)").FindSubmatch(src)
	if harm == nil || namesHarmRe.String() != string(harm[1]) {
		t.Errorf("the check's harm pattern is %q, a queued step's %q", namesHarmRe, harm)
	}
	if want := `Matters = []string{"` + AskedFor + `", "` + Critical + `"}`; !strings.Contains(string(src), want) {
		t.Errorf("a queued step does not take the check's two matters: want %s", want)
	}
	m := regexp.MustCompile("namesAuthority = regexp\\.MustCompile\\(`([^`]+)`\\)").FindSubmatch(src)
	if m == nil {
		t.Fatal("autonomy/act.go states no namesAuthority pattern")
	}
	if got := namesAuthorityRe.String(); got != string(m[1]) {
		t.Errorf("the check's pattern is %q, a queued step's %q", got, m[1])
	}
}

// TestAPageGivesAHeaderTheRuleLeavesAlone: on auto with the mode at the
// technical facilitator, a number header is theirs and is refused, while the
// chip a command page gives keeps the question the person's.
func TestAPageGivesAHeaderTheRuleLeavesAlone(t *testing.T) {
	onlyAutoFinding(t, Decide(one(headed("Q1")), autoState(Facilitator), Default))
	for _, header := range []string{"Setup Q1", "Product Q1"} {
		for _, f := range Decide(one(headed(header)), autoState(Facilitator), Default).Findings {
			if f.Rule == RuleAutoFacilitator {
				t.Errorf("%q is refused: %s", header, f.Remedy)
			}
		}
	}
}

// TestAutoFacilitatorMatchesTheClassInAnyCase: the class is read in any letter
// case.
func TestAutoFacilitatorMatchesTheClassInAnyCase(t *testing.T) {
	for _, line := range []string{
		"Only you: Money, it spends your own",
		"ONLY YOU: OTHER-RESERVED, the mode page reserves it",
		"Only you: Asked-For, you asked me to",
	} {
		v := Decide(one(headed("Tech Q1", line)), autoState(Facilitator), Default)
		if v.Outcome != OutcomeAdmit || len(v.Findings) != 0 {
			t.Errorf("%q: outcome %q, findings:\n%s", line, v.Outcome, render(v.Findings))
		}
	}
	// The other-reserved reason is still asked for under any case.
	onlyAutoFinding(t, Decide(one(headed("Tech Q1", "Only you: Other-Reserved, this one feels big")), autoState(Facilitator), Default))
}

// TestAutoFacilitatorALineThatIsWrongIsCorrected: each fault in a line that is
// present is answered with its own correction first, and a doubled line with
// the way to keep quoted text from counting.
func TestAutoFacilitatorALineThatIsWrongIsCorrected(t *testing.T) {
	for name, tc := range map[string]struct {
		lines []string
		opens string
	}{
		"unknown class": {[]string{"Only you: design, it is a big one"}, "Correct the line"},
		"no reason":     {[]string{"Only you: money"}, "Correct the line"},
		"two lines":     {[]string{"Only you: money, it spends your own", "Only you: publish, the release goes out"}, "Keep one"},
		"no page named": {[]string{"Only you: other-reserved, this one feels big"}, "Correct the line"},
	} {
		f := onlyAutoFinding(t, Decide(one(headed("Tech Q1", tc.lines...)), autoState(Facilitator), Default))
		if !strings.HasPrefix(f.Remedy, tc.opens) {
			t.Errorf("%s: the remedy does not open with %q: %s", name, tc.opens, f.Remedy)
		}
		if name == "two lines" && !strings.Contains(f.Remedy, "quoted material") {
			t.Errorf("%s: the remedy does not say quoted material may hold one: %s", name, f.Remedy)
		}
		if f.Part == "question text" {
			t.Errorf("%s: the finding does not name the line as the part", name)
		}
	}
}

// TestAutoFacilitatorTheLineIsNoMaterial: a tab whose only text above the
// question is the new line still quotes nothing.
func TestAutoFacilitatorTheLineIsNoMaterial(t *testing.T) {
	tab := wellBuiltTab()
	tab.Header = "Tech Q1"
	tab.Text = "Only you: money, it spends your own\nNow: nothing is spent.\nChange later: say so.\nShall it be spent?"
	v := Decide(one(tab), autoState(Facilitator), Default)
	if rules := rulesOf(v.Findings); !slices.Equal(rules, []Rule{RuleThingFirst}) {
		t.Errorf("rules %v, findings:\n%s\nwant the thing-first finding alone", rules, render(v.Findings))
	}
}
