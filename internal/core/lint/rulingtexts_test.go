package lint

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/decisions"
)

// rulingtexts_test.go: the ruling_texts rule (iss-2612251255369938). The two
// fixtures keep the ids of the records that showed the gap, with text of their
// own: one recorded after the rule's start that declares nothing, and one whose
// named issue stays open.

const (
	// silentDecision declares nothing.
	silentDecision     = "dcn-2612161202217130"
	silentDecisionDate = "2026-12-16"
	// promisedDecision names its texts and an issue to reword them.
	promisedDecision     = "dcn-2612111025096591"
	promisedDecisionDate = "2026-12-11"
)

const rulingTextsRuleArmed = `{"rules": {"ruling_texts": {"enabled": true, "severity": "blocker", "since": "2026-12-01"}}}`

func rulingTextsRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, body := range files {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// decisionFile is one decision record's path and bytes, with fields added to
// its frontmatter.
func decisionFile(id, date, fields string) (string, string) {
	return ".abcd/work/decisions/" + id + "-a-ruling.md",
		"---\nid: " + id + "\nslug: a-ruling\ndate: " + date + "\non_auto: true\n" + fields +
			"---\n" + date + " — The facilitator may do the act without asking first.\n"
}

func issueAt(status string) (string, string) {
	return ".abcd/work/issues/" + status + "/iss-2612111025302103-reword-the-texts.md",
		"---\nschema_version: 1\nid: \"iss-2612111025302103\"\nslug: \"reword-the-texts\"\n---\n\nReword the texts.\n"
}

const promisedFields = "rule_texts: [\"commands/act.md\", \"internal/core/act/rules.go\"]\nrule_issue: iss-2612111025302103\n"

func rulingTextsFindings(t *testing.T, config, root, today string) []Finding {
	t.Helper()
	cfg, err := ParseConfig([]byte(config))
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	now, err := time.Parse("2006-01-02 15:04", today+" 23:59")
	if err != nil {
		t.Fatal(err)
	}
	all, err := LintAt(cfg, root, now)
	if err != nil {
		t.Fatalf("LintAt: %v", err)
	}
	var out []Finding
	for _, f := range all {
		if f.RuleID == "ruling_texts" {
			out = append(out, f)
		}
	}
	return out
}

func TestRulingTextsReportsADecisionWithNoDeclaration(t *testing.T) {
	rel, body := decisionFile(silentDecision, silentDecisionDate, "")
	root := rulingTextsRepo(t, map[string]string{rel: body})
	got := rulingTextsFindings(t, rulingTextsRuleArmed, root, silentDecisionDate)
	if len(got) != 1 || got[0].File != rel || got[0].Severity != "blocker" {
		t.Fatalf("want one blocker on %s, got %+v", rel, got)
	}
	for _, want := range []string{"rule_texts: none", "--no-rule-text", "--rule-text"} {
		if !strings.Contains(got[0].Message, want) {
			t.Errorf("message %q does not name %q", got[0].Message, want)
		}
	}
}

// The start date is inclusive, and a decision recorded before it is never
// reported.
func TestRulingTextsStartDate(t *testing.T) {
	before, beforeBody := decisionFile("dcn-2611302359590001", "2026-11-30", "")
	on, onBody := decisionFile("dcn-2612010000000001", "2026-12-01", "")
	root := rulingTextsRepo(t, map[string]string{before: beforeBody, on: onBody})
	got := rulingTextsFindings(t, rulingTextsRuleArmed, root, "2027-03-01")
	if len(got) != 1 || got[0].File != on {
		t.Fatalf("want only %s reported, got %+v", on, got)
	}
}

// Declaring none, and naming texts the same change edited, both pass however
// long ago.
func TestRulingTextsPassesADeclarationWithNothingOwed(t *testing.T) {
	for name, fields := range map[string]string{
		"none":   "rule_texts: none\n",
		"edited": "rule_texts: [\"commands/act.md\"]\nrule_texts_edited: true\n",
	} {
		t.Run(name, func(t *testing.T) {
			rel, body := decisionFile(silentDecision, silentDecisionDate, fields)
			root := rulingTextsRepo(t, map[string]string{rel: body})
			if got := rulingTextsFindings(t, rulingTextsRuleArmed, root, "2027-03-01"); len(got) != 0 {
				t.Fatalf("want no finding, got %+v", got)
			}
		})
	}
}

// The seventh day after the decision's date is the last on which its named
// issue may stand open unreported. The eighth day reports it, as a warning
// unless overdue_severity says otherwise.
func TestRulingTextsReportsAnIssueStillOpenAfterSevenDays(t *testing.T) {
	rel, body := decisionFile(promisedDecision, promisedDecisionDate, promisedFields)
	issRel, issBody := issueAt("open")
	root := rulingTextsRepo(t, map[string]string{rel: body, issRel: issBody})
	for _, day := range []string{promisedDecisionDate, "2026-12-18"} {
		if got := rulingTextsFindings(t, rulingTextsRuleArmed, root, day); len(got) != 0 {
			t.Fatalf("on %s want no finding, got %+v", day, got)
		}
	}
	got := rulingTextsFindings(t, rulingTextsRuleArmed, root, "2026-12-19")
	if len(got) != 1 || got[0].File != rel || got[0].Severity != "warn" || !strings.Contains(got[0].Message, "iss-2612111025302103") {
		t.Fatalf("on the eighth day want one warning naming the issue, got %+v", got)
	}
	strict := strings.Replace(rulingTextsRuleArmed, `"since"`, `"overdue_severity": "blocker", "since"`, 1)
	if got := rulingTextsFindings(t, strict, root, "2026-12-19"); len(got) != 1 || got[0].Severity != "blocker" {
		t.Fatalf("overdue_severity blocker: got %+v", got)
	}
}

func TestRulingTextsPassesAClosedIssue(t *testing.T) {
	for _, status := range []string{"resolved", "wontfix"} {
		t.Run(status, func(t *testing.T) {
			rel, body := decisionFile(promisedDecision, promisedDecisionDate, promisedFields)
			issRel, issBody := issueAt(status)
			root := rulingTextsRepo(t, map[string]string{rel: body, issRel: issBody})
			if got := rulingTextsFindings(t, rulingTextsRuleArmed, root, "2027-03-01"); len(got) != 0 {
				t.Fatalf("want no finding, got %+v", got)
			}
		})
	}
}

// Naming texts with neither an issue nor the edited mark, naming an issue no
// record carries, and a declaration that says nothing readable are each
// reported.
func TestRulingTextsReportsADeclarationThatLeavesTheTextsUntracked(t *testing.T) {
	for name, tc := range map[string]struct{ fields, want string }{
		"texts alone":   {"rule_texts: [\"commands/act.md\"]\n", "rule_issue"},
		"unknown issue": {"rule_texts: [\"commands/act.md\"]\nrule_issue: iss-7\n", "iss-7 for its rule texts, and no record in .abcd/work/issues/ carries that id; name an open issue the ledger carries"},
		"empty list":    {"rule_texts: []\n", "rule_texts: none"},
		"another word":  {"rule_texts: later\n", "`none`"},
	} {
		t.Run(name, func(t *testing.T) {
			rel, body := decisionFile(silentDecision, silentDecisionDate, tc.fields)
			root := rulingTextsRepo(t, map[string]string{rel: body})
			got := rulingTextsFindings(t, rulingTextsRuleArmed, root, silentDecisionDate)
			if len(got) != 1 || got[0].Severity != "blocker" || !strings.Contains(got[0].Message, tc.want) ||
				strings.Contains(got[0].Message, "rule_texts_edited") {
				t.Fatalf("want one blocker naming %q, got %+v", tc.want, got)
			}
		})
	}
}

// A record the decisions reader refuses cannot be judged, so one dated since
// the start is reported rather than passed over.
func TestRulingTextsReportsAnUnreadableRecord(t *testing.T) {
	rel := ".abcd/work/decisions/" + silentDecision + "-a-ruling.md"
	old := ".abcd/work/decisions/dcn-2611302359590001-a-ruling.md"
	root := rulingTextsRepo(t, map[string]string{rel: "no frontmatter\n", old: "no frontmatter\n"})
	got := rulingTextsFindings(t, rulingTextsRuleArmed, root, silentDecisionDate)
	if len(got) != 1 || got[0].File != rel {
		t.Fatalf("want one finding on %s, got %+v", rel, got)
	}
	_, skipped, err := decisions.List(root)
	if err != nil || len(skipped) != 2 {
		t.Fatalf("want both records skipped: %+v %v", skipped, err)
	}
	for _, s := range skipped {
		if s.Path == rel && !strings.Contains(got[0].Message, s.Reason) {
			t.Errorf("the message %q does not give the reader's reason %q", got[0].Message, s.Reason)
		}
	}
}

// Unarmed, the lint says nothing about a decision.
func TestRulingTextsUnarmedReportsNothing(t *testing.T) {
	rel, body := decisionFile(silentDecision, silentDecisionDate, "")
	root := rulingTextsRepo(t, map[string]string{rel: body})
	for _, config := range []string{`{}`, strings.Replace(rulingTextsRuleArmed, "true", "false", 1)} {
		if got := rulingTextsFindings(t, config, root, "2027-03-01"); len(got) != 0 {
			t.Fatalf("%s: want no finding, got %+v", config, got)
		}
	}
}

// An armed rule with no readable start date would judge every record or none,
// so the configuration is refused.
func TestRulingTextsRefusesAnArmedRuleWithoutAStartDate(t *testing.T) {
	for _, tc := range []struct{ config, want string }{
		{`{"rules": {"ruling_texts": {"enabled": true, "severity": "blocker"}}}`, "since"},
		{`{"rules": {"ruling_texts": {"enabled": true, "severity": "blocker", "since": "26 December"}}}`, "since"},
		{`{"rules": {"ruling_texts": {"enabled": true, "severity": "blocker", "since": "2026-12-01", "overdue_severity": "loud"}}}`, "overdue_severity"},
	} {
		_, err := ParseConfig([]byte(tc.config))
		if err == nil || !strings.Contains(err.Error(), "ruling_texts") || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: want a refusal naming %s, got %v", tc.config, tc.want, err)
		}
	}
}

// This repository arms the rule, from a start date.
func TestRulingTextsArmedInRealConfig(t *testing.T) {
	cfg, err := LoadConfig(filepath.Join("..", "..", "..", ".abcd", "record-lint.json"))
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	rc, ok := cfg.Rules["ruling_texts"]
	if !ok || !rc.Enabled || rc.Severity != severityBlocker {
		t.Fatalf("record-lint.json must arm ruling_texts as a blocker: %+v", rc)
	}
}

// A decision the person withdrew changes nothing, so nothing of it is chased.
func TestRulingTextsLeavesAWithdrawnDecisionAlone(t *testing.T) {
	mark := "reviewed_by: \"the person\"\nreviewed_at: 2026-12-20T10:00:00Z\n"
	for verdict, want := range map[string]int{"kept": 0, "accepted": 1} {
		t.Run(verdict, func(t *testing.T) {
			rel, body := decisionFile(silentDecision, silentDecisionDate, mark+"verdict: "+verdict+"\n")
			root := rulingTextsRepo(t, map[string]string{rel: body})
			if got := rulingTextsFindings(t, rulingTextsRuleArmed, root, "2027-03-01"); len(got) != want {
				t.Fatalf("want %d findings, got %+v", want, got)
			}
		})
	}
}

// A hand-written value the reader leaves out is reported, and never repeated,
// even where what is left would pass.
func TestRulingTextsReportsARefusedHandWrittenValue(t *testing.T) {
	for name, tc := range map[string]struct{ fields, field string }{
		"a home path": {"rule_texts: [\"/Users/someone/plan.md\", \"commands/act.md\"]\nrule_texts_edited: true\n", "`rule_texts`"},
		"a bad issue": {"rule_texts: [\"commands/act.md\"]\nrule_texts_edited: true\nrule_issue: someone\n", "`rule_issue`"},
	} {
		t.Run(name, func(t *testing.T) {
			rel, body := decisionFile(silentDecision, silentDecisionDate, tc.fields)
			root := rulingTextsRepo(t, map[string]string{rel: body})
			got := rulingTextsFindings(t, rulingTextsRuleArmed, root, silentDecisionDate)
			if len(got) != 1 || got[0].Severity != "blocker" || !strings.Contains(got[0].Message, tc.field) {
				t.Fatalf("want one blocker naming %s, got %+v", tc.field, got)
			}
			if strings.Contains(got[0].Message, "someone") {
				t.Errorf("the message repeats the value: %q", got[0].Message)
			}
		})
	}
}

// An id chooses its date, so one dated after today is reported.
func TestRulingTextsReportsADecisionDatedAfterToday(t *testing.T) {
	rel, body := decisionFile("dcn-2705010000000001", "2027-05-01", "rule_texts: none\n")
	root := rulingTextsRepo(t, map[string]string{rel: body})
	got := rulingTextsFindings(t, rulingTextsRuleArmed, root, "2027-04-30")
	if len(got) != 1 || got[0].File != rel || !strings.Contains(got[0].Message, "after today") {
		t.Fatalf("want one finding on %s, got %+v", rel, got)
	}
	if got := rulingTextsFindings(t, rulingTextsRuleArmed, root, "2027-05-01"); len(got) != 0 {
		t.Fatalf("on its own date want no finding, got %+v", got)
	}
}

// An overdue issue of a held decision does not ask for its texts to be
// reworded; once the decision is accepted it does.
func TestRulingTextsSaysAHeldDecisionWaits(t *testing.T) {
	accepted := "held_for: facilitator\nreviewed_by: \"the person\"\nreviewed_at: 2026-12-12T10:00:00Z\nverdict: accepted\n"
	for name, tc := range map[string]struct{ fields, says, never string }{
		"waiting":  {"held_for: facilitator\n", "waits for the facilitator", "reword them"},
		"answered": {accepted, "reword them", "waits for the facilitator"},
	} {
		t.Run(name, func(t *testing.T) {
			rel, body := decisionFile(promisedDecision, promisedDecisionDate, promisedFields+tc.fields)
			issRel, issBody := issueAt("open")
			root := rulingTextsRepo(t, map[string]string{rel: body, issRel: issBody})
			got := rulingTextsFindings(t, rulingTextsRuleArmed, root, "2027-03-01")
			if len(got) != 1 || !strings.Contains(got[0].Message, tc.says) || strings.Contains(got[0].Message, tc.never) {
				t.Fatalf("want one finding saying %q, got %+v", tc.says, got)
			}
		})
	}
}

// A held decision whose texts are marked as changed is reported until it is
// answered.
func TestRulingTextsReportsAHeldDecisionWithChangedTexts(t *testing.T) {
	edited := "rule_texts: [\"commands/act.md\"]\nrule_texts_edited: true\nheld_for: facilitator\n"
	rel, body := decisionFile(silentDecision, silentDecisionDate, edited)
	root := rulingTextsRepo(t, map[string]string{rel: body})
	got := rulingTextsFindings(t, rulingTextsRuleArmed, root, silentDecisionDate)
	if len(got) != 1 || got[0].Severity != "blocker" || !strings.Contains(got[0].Message, "waits for the facilitator") {
		t.Fatalf("want one blocker, got %+v", got)
	}
	rel, body = decisionFile(silentDecision, silentDecisionDate,
		edited+"reviewed_by: \"the person\"\nreviewed_at: 2026-12-17T10:00:00Z\nverdict: accepted\n")
	root = rulingTextsRepo(t, map[string]string{rel: body})
	if got := rulingTextsFindings(t, rulingTextsRuleArmed, root, silentDecisionDate); len(got) != 0 {
		t.Fatalf("an accepted decision: want no finding, got %+v", got)
	}
}

// Only the mark `abcd decide --reviewed` writes withdraws a decision or answers
// a held one.
func TestRulingTextsCountsOnlyTheVerbsMark(t *testing.T) {
	const by, when = "reviewed_by: \"the person\"\n", "reviewed_at: 2026-12-17T10:00:00Z\n"
	for name, mark := range map[string]string{
		"no instant":              by,
		"no name":                 when,
		"another name":            "reviewed_by: someone\n" + when,
		"no such day":             by + "reviewed_at: 2026-02-30T10:00:00Z\n",
		"no instant of that form": by + "reviewed_at: soon\n",
	} {
		t.Run(name, func(t *testing.T) {
			// Said to be kept, it is still judged.
			rel, body := decisionFile(silentDecision, silentDecisionDate, mark+"verdict: kept\n")
			root := rulingTextsRepo(t, map[string]string{rel: body})
			if got := rulingTextsFindings(t, rulingTextsRuleArmed, root, silentDecisionDate); !reports(got, "declares no rule texts") {
				t.Errorf("kept: want the missing declaration reported, got %+v", got)
			}
			// Held, it is still waiting.
			rel, body = decisionFile(silentDecision, silentDecisionDate,
				"rule_texts: [\"commands/act.md\"]\nrule_texts_edited: true\nheld_for: facilitator\n"+mark)
			root = rulingTextsRepo(t, map[string]string{rel: body})
			if got := rulingTextsFindings(t, rulingTextsRuleArmed, root, silentDecisionDate); !reports(got, "waits for the facilitator") {
				t.Errorf("held: want it reported as waiting, got %+v", got)
			}
		})
	}
}

// A file whose name dates it by no day is record_schema's to report, once: this
// rule cannot place it before or after its start.
func TestRulingTextsLeavesAnUndatableRecordToRecordSchema(t *testing.T) {
	body := "---\nid: dcn-12\nslug: a-ruling\ndate: " + silentDecisionDate + "\n---\n" + silentDecisionDate + " — A ruling.\n"
	config := strings.Replace(rulingTextsRuleArmed, `{"rules": {`,
		`{"rules": {"record_schema": {"enabled": true, "severity": "blocker", "record_stores": {"dcn": ".abcd/work/decisions"}}, `, 1)
	for _, name := range []string{"notes.md", "dcn-12-a-ruling.md", "dcn-2612161202217130-Not_A_Slug.md"} {
		t.Run(name, func(t *testing.T) {
			rel := ".abcd/work/decisions/" + name
			root := rulingTextsRepo(t, map[string]string{rel: body})
			cfg, err := ParseConfig([]byte(config))
			if err != nil {
				t.Fatal(err)
			}
			all, err := LintAt(cfg, root, time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC))
			if err != nil {
				t.Fatal(err)
			}
			var rules []string
			for _, f := range all {
				if f.File == rel {
					rules = append(rules, f.RuleID)
				}
			}
			if len(rules) != 1 || rules[0] != "record_schema" {
				t.Errorf("want one record_schema finding, got %v: %+v", rules, all)
			}
		})
	}
}

// reports reports whether one of findings says says.
func reports(findings []Finding, says string) bool {
	return slices.ContainsFunc(findings, func(f Finding) bool { return strings.Contains(f.Message, says) })
}

// Lines that are no mark stay where they are and are reported until the person
// marks the decision: taking them out could change what it counts as.
func TestRulingTextsKeepsAskingUntilThePersonMarks(t *testing.T) {
	const by, when = "reviewed_by: \"the person\"\n", "reviewed_at: 2026-12-17T10:00:00Z\n"
	issRel, issBody := issueAt("open")
	for name, tc := range map[string]struct {
		lines string
		want  int
	}{
		"no lines":                {"", 0},
		"the mark":                {by + when + "verdict: accepted\n", 0},
		"no instant":              {by, 1},
		"no name":                 {when, 1},
		"a blank name":            {"reviewed_by:\n", 1},
		"verdict alone":           {"verdict: kept\n", 1},
		"an older release's mark": {"reviewed_by: \"Ada Example\"\n" + when, 1},
	} {
		t.Run(name, func(t *testing.T) {
			for _, fields := range []string{promisedFields + "held_for: facilitator\n", "rule_texts: none\n"} {
				rel, body := decisionFile(promisedDecision, promisedDecisionDate, fields+tc.lines)
				root := rulingTextsRepo(t, map[string]string{rel: body, issRel: issBody})
				got := rulingTextsFindings(t, rulingTextsRuleArmed, root, promisedDecisionDate)
				if len(got) != tc.want {
					t.Fatalf("%q: want %d findings, got %+v", fields, tc.want, got)
				}
				if tc.want == 0 {
					continue
				}
				for _, says := range []string{"leave the lines", "`abcd decide --reviewed " + promisedDecision + "`", "`--keep`", "after v0.19.2", "`abcd update`"} {
					if !reports(got, says) {
						t.Errorf("%q: the finding does not say %q: %+v", fields, says, got)
					}
				}
				if got[0].Severity != "blocker" || reports(got, "take those lines out") || reports(got, "Ada Example") {
					t.Errorf("%q: got %+v", fields, got)
				}
			}
		})
	}
}

// An issue folder that leads out of the checkout is refused, as the decisions
// folder is.
func TestRulingTextsRefusesAnIssueFolderOutsideTheCheckout(t *testing.T) {
	cfg, err := ParseConfig([]byte(rulingTextsRuleArmed))
	if err != nil {
		t.Fatal(err)
	}
	rel, body := decisionFile(promisedDecision, promisedDecisionDate, promisedFields)
	issRel, issBody := issueAt("open")
	for _, linked := range []string{".abcd/work/issues", ".abcd/work/issues/open"} {
		root := rulingTextsRepo(t, map[string]string{rel: body, issRel: issBody})
		outside := filepath.Join(t.TempDir(), "moved")
		abs := filepath.Join(root, filepath.FromSlash(linked))
		if err := os.Rename(abs, outside); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, abs); err != nil {
			t.Fatal(err)
		}
		if _, err := checkRulingTexts(root, cfg.Rules["ruling_texts"], time.Now()); err == nil || !strings.Contains(err.Error(), linked) {
			t.Errorf("%s: got %v, want it refused by name", linked, err)
		}
	}
}
