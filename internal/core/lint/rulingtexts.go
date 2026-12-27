package lint

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/core/recordid"
)

// ruleRulingTexts is the check of iss-2612251255369938: a decision recorded
// from the rule's `since` date declares the texts it changes on who approves or
// does an act, or that it changes none, and an issue it names to reword them is
// closed within a week.
//
// It judges what stands in the record. Whether a text was edited in the change
// that recorded the decision is asked once, by `abcd decide`, which writes the
// answer down (rule_texts_edited): the merged tree no longer says which change
// edited what. A record is taken on trust: its declaration, marks and date are
// judged by their form, not by whether what they say is so.
const ruleRulingTexts = "ruling_texts"

// rulingTextsDays is how long past a decision's date its named issue may stay
// open: the seventh day is accepted, the eighth is reported.
const rulingTextsDays = 7

// RulingTextsAsked reports whether the repository at repoRoot arms the
// ruling_texts rule for a decision dated on at, which is when `abcd decide`
// asks for the declaration. A repository with no record-lint configuration
// arms nothing; one that cannot be loaded is an error, for the caller to say.
func RulingTextsAsked(repoRoot string, at time.Time) (bool, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return false, err
	}
	defer root.Close()
	cfg, err := LoadConfigInRoot(root, recordLintConfigPath)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return false, nil
	case err != nil:
		return false, err
	}
	rc, ok := cfg.Rules[ruleRulingTexts]
	return ok && rc.Enabled && at.UTC().Format(time.DateOnly) >= rc.Since, nil
}

// checkRulingTexts judges every decision record dated cfg.Since or later. The
// issue's deadline is a matter of the calendar, so it is reported at
// overdue_severity, a warning unless the configuration says otherwise; a
// declaration missing or incomplete is reported at the rule's severity.
func checkRulingTexts(repoRoot string, cfg RuleConfig, now time.Time) ([]Finding, error) {
	ledger := filepath.ToSlash(issuesDirOf(cfg))
	folders := []string{decisions.RelDir, ledger}
	for _, status := range issueStatusDirs {
		folders = append(folders, path.Join(ledger, status))
	}
	for _, dir := range folders {
		if err := resolvedInsideRoot(repoRoot, filepath.Join(repoRoot, filepath.FromSlash(dir))); err != nil {
			return nil, &configError{ruleRulingTexts + ": " + dir + " " + err.Error()}
		}
	}
	records, skipped, err := decisions.List(repoRoot)
	if err != nil {
		return nil, err
	}
	issues, err := issueStatuses(repoRoot, issuesDirOf(cfg))
	if err != nil {
		return nil, err
	}
	overdue := cfg.OverdueSeverity
	if overdue == "" {
		overdue = severityWarn
	}

	var out []Finding
	add := func(file, severity, msg string) {
		out = append(out, Finding{File: file, Line: 1, RuleID: ruleRulingTexts, Severity: severity, Message: msg})
	}
	// A refused record is placed against the start by its file name. A name
	// that gives no day is left to record_schema, which reports every such
	// file: a finding here would say the same fault twice.
	for _, s := range skipped {
		id, _, ok := recordid.SplitRecordFilename(decisions.Family, path.Base(s.Path))
		if !ok || recordid.DateFromStamp(strings.TrimPrefix(id, decisions.Family+"-")) < cfg.Since {
			continue
		}
		reason := strings.ReplaceAll(s.Reason, repoRoot+string(filepath.Separator), "")
		add(s.Path, cfg.Severity, "the record cannot be read as a decision, so whether it declares its rule texts is not known; "+
			"mend it: "+reason)
	}
	today := now.UTC().Format(time.DateOnly)
	for _, d := range records {
		// Only a mark in the form `abcd decide --reviewed` writes answers a
		// decision here. A withdrawn one is not chased: where its texts were
		// changed already, the keep answer names what goes back, and nothing
		// checks it.
		verdict := d.MarkedVerdict()
		if d.Date < cfg.Since || verdict == decisions.VerdictKept {
			continue
		}
		if d.Date > today {
			add(d.Path, cfg.Severity, "the decision is dated "+d.Date+", after today: `abcd decide` dates a record the day "+
				"it mints it, so give the record the id and date of the day it was decided")
		}
		for _, field := range d.RefusedRuleFields {
			want := "`none`, or a list of paths relative to the repository's root"
			if field == "rule_issue" {
				want = "an issue id, iss-<N>"
			}
			add(d.Path, cfg.Severity, "the decision's `"+field+"` holds something that is not "+want+
				", which is left out and not repeated here; correct it")
		}
		if d.StrayMark() {
			// The lines stay until then: taking them out could change what
			// the decision counts as with nobody asked.
			add(d.Path, cfg.Severity, "the decision's `reviewed_by`, `reviewed_at` or `verdict` lines are not the review mark: "+
				"leave the lines as they are, and the person marks the decision at a terminal with `abcd decide --reviewed "+
				d.ID+"`, adding `--keep` where the earlier rule stands, which writes the mark in their place. An abcd released "+
				"after v0.19.2 does this; an older one refuses, so update it first (`abcd update`)")
		}
		if d.NoRuleText {
			continue
		}
		// A held decision is not acted on until the facilitator answers it.
		held := d.HeldFor != "" && verdict == ""
		if held && d.RuleTextsEdited {
			add(d.Path, cfg.Severity, "the decision waits for the facilitator, so its texts stay as they are: put back what "+
				"was made of them, and name in `rule_issue` the open issue that lists them, in place of `rule_texts_edited`")
		}
		if len(d.RuleTexts) == 0 {
			if !slices.Contains(d.RefusedRuleFields, "rule_texts") {
				add(d.Path, cfg.Severity, "the decision declares no rule texts: add `rule_texts: none` to its frontmatter, or "+
					"`rule_texts: [\"<path>\", ...]` naming each text on who approves or does an act that it changes "+
					"(`abcd decide` writes these with --no-rule-text or --rule-text <path>)")
			}
			continue
		}
		if d.RuleIssue == "" {
			if !d.RuleTextsEdited && !slices.Contains(d.RefusedRuleFields, "rule_issue") {
				add(d.Path, cfg.Severity, "the decision names texts it changes and nothing says they were reworded: add "+
					"`rule_issue: iss-<N>` naming the open issue that lists them and will reword them")
			}
			continue
		}
		statuses, found := issues[d.RuleIssue]
		switch {
		case !found:
			add(d.Path, cfg.Severity, "the decision names "+d.RuleIssue+" for its rule texts, and no record in "+
				filepath.ToSlash(issuesDirOf(cfg))+"/ carries that id; name an open issue the ledger carries")
		case slices.Contains(statuses, "open"):
			decided, err := time.Parse(time.DateOnly, d.Date)
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", ruleRulingTexts, d.Path, err)
			}
			if today > decided.AddDate(0, 0, rulingTextsDays).Format(time.DateOnly) {
				then := "so the texts it changes may still say the old thing: reword them and resolve the issue"
				if held {
					then = "and it waits for the facilitator: its texts stay as they are until the facilitator answers it"
				}
				add(d.Path, overdue, fmt.Sprintf("%s is still open more than %d days after this decision of %s, %s",
					d.RuleIssue, rulingTextsDays, d.Date, then))
			}
		}
	}
	return out, nil
}

// issueStatuses is every issue id the ledger carries with the status folders
// holding it.
func issueStatuses(repoRoot, issuesDir string) (map[string][]string, error) {
	files, err := listIssueLedger(repoRoot, issuesDir)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, f := range files {
		out[f.id] = append(out[f.id], f.status)
	}
	return out, nil
}
