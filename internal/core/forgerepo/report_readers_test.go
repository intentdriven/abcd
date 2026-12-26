package forgerepo_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/forgerepo"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/issuerecord"
	"github.com/intentdriven/abcd/internal/core/lint"
	"github.com/intentdriven/abcd/internal/gittest"
)

// One text of reported_in is accepted by every reader of a record or refused by
// every one of them, for the same reason: the ledger, the intent store, the
// release cut and record-lint (itd-2612251109551385). No reason repeats the
// value.

func item(n int) string { return fmt.Sprintf("https://github.com/o/r/issues/%d", n) }

func list(n int) string {
	var quoted []string
	for i := 1; i <= n; i++ {
		quoted = append(quoted, `"`+item(i)+`"`)
	}
	return "reported_in: [" + strings.Join(quoted, ", ") + "]"
}

var readerCases = []struct {
	name, lines string
	held        int    // the addresses an accepted text holds
	rule        string // what a refusal says, "" for an accepted text
}{
	{"two quoted", list(2), 2, ""},
	{"ten", list(10), 10, ""},
	{"bare", "reported_in: [" + item(1) + "]", 1, ""},
	{"a comment after", list(1) + " # seen", 1, ""},
	{"no space after the colon", `reported_in:["` + item(1) + `"]`, 1, ""},
	{"empty list", "reported_in: []", 0, ""},
	{"nothing", "reported_in:", 0, ""},
	{"nothing and an indented comment", "reported_in:\n  # to fill in", 0, ""},
	{"an indented comment, then an item", "reported_in:\n  # to fill in\n  - " + item(1), 0, "written inline on one line"},
	{"null", "reported_in: null", 0, ""},
	{"tilde", "reported_in: ~", 0, ""},
	{"single quotes", "reported_in: ['" + item(1) + "']", 0, "single quotes"},
	{"a trailing comma", `reported_in: ["` + item(1) + `",]`, 0, "single quotes"},
	{"escaped slashes", `reported_in: ["https:\/\/github.com\/o\/r\/issues\/1"]`, 0, "single quotes"},
	{"an open quote", `reported_in: ["` + item(1) + `]`, 0, "single quotes"},
	{"eleven", list(11), 0, "at most 10"},
	{"a mail address", `reported_in: ["jane@example.org"]`, 0, "does not begin with https://"},
	{"a comma in an address", `reported_in: ["` + item(1) + `,jane"]`, 0, "single quotes"},
	{"a scalar", `reported_in: "jane@example.org"`, 0, "written inline on one line"},
	{"a block", "reported_in:\n  - jane@example.org", 0, "written inline on one line"},
	{"indented", "  reported_in: jane@example.org", 0, "written inline on one line"},
	{"indented under a key", "extra:\n  reported_in: jane@example.org", 0, "written inline on one line"},
	{"no colon", "reported_in jane@example.org", 0, "written inline on one line"},
	{"no colon before a link", "reported_in https://github.com/o/r/issues/1?jane", 0, "written inline on one line"},
}

// judge checks one reader's answer to one case: msg is its refusal, "" where it
// accepted, and got the addresses it read.
func judge(t *testing.T, reader, name, msg, rule string, got []string, held int) {
	t.Helper()
	if strings.Contains(strings.ToLower(msg), "jane") {
		t.Errorf("%s, %s: the refusal repeats the value: %s", reader, name, msg)
	}
	switch {
	case rule == "" && msg != "":
		t.Errorf("%s, %s: refused: %s", reader, name, msg)
	case rule != "" && !strings.Contains(msg, rule):
		t.Errorf("%s, %s: said %q, want %q", reader, name, msg, rule)
	}
	if got != nil && len(got) != held {
		t.Errorf("%s, %s: read %d addresses, want %d", reader, name, len(got), held)
	}
}

func TestEveryReaderJudgesOneTextAlike(t *testing.T) {
	repo := gittest.NewRepo(t)
	repo.Record(".abcd/work/issues/resolved/iss-1-first.md", "iss-1", "fix")
	repo.Commit("the released state")
	repo.Git("tag", "v0.1.0")
	for i, c := range readerCases {
		repo.Write(fmt.Sprintf(".abcd/work/issues/resolved/iss-%d-s.md", 100+i),
			fmt.Sprintf("---\nid: iss-%d\nimpact: fix\n%s\n---\n\nbody\n", 100+i, c.lines))
	}
	repo.Commit("resolve the cases")
	set, err := changelog.ShippedSince(repo.Root(), "v0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	cut := map[string]changelog.Record{}
	for _, rec := range set.Added {
		cut[rec.ID] = rec
	}

	for i, c := range readerCases {
		id := fmt.Sprintf("iss-%d", 100+i)

		issue := "---\nschema_version: 1\nid: " + id + "\nslug: s\nseverity: minor\ncategory: bug\nsource: manual-test\nfound_during: t\n" + c.lines + "\n---\n\nbody\n"
		fm, _, err := issuerecord.Parse(issue)
		if err == nil {
			err = issuerecord.ValidateStrict(fm)
		}
		msg, held := "", []string(nil)
		if err != nil {
			msg = err.Error()
		} else if l, ok := fm["reported_in"].([]string); ok {
			held = l
		}
		judge(t, "ledger", c.name, msg, c.rule, held, c.held)

		addrs, err := forgerepo.RecordReports(strings.Split(issue, "\n"))
		msg = ""
		if err != nil {
			msg = err.Error()
		}
		judge(t, "the shared reader", c.name, msg, c.rule, addrs, c.held)

		rec, ok := cut[id]
		if !ok {
			t.Errorf("the cut, %s: the record is not in the cut", c.name)
		} else {
			judge(t, "the cut", c.name, rec.ReportsUnread, c.rule, nil, 0)
		}

		root := gittest.NewRepo(t)
		root.Write(".abcd/development/intents/drafts/itd-5-five.md",
			"---\nid: itd-5\nslug: five\nspec_id: null\nkind: null\n"+c.lines+"\n---\n\n# Five\n")
		corpus, err := intent.Load(root.Root())
		if err != nil {
			t.Errorf("the intent store, %s: %v", c.name, err)
		} else if it, ok := corpus.Lookup("itd-5"); !ok {
			t.Errorf("the intent store, %s: the record did not load", c.name)
		} else {
			judge(t, "the intent store", c.name, it.ReportedInMalformed, c.rule, it.ReportedIn, c.held)
		}

		root.Write("work/issues/open/"+id+"-s.md", issue)
		root.Write("rec/intents/drafts/itd-5-five.md", "---\nid: itd-5\nslug: five\nspec_id: null\nkind: null\n"+c.lines+"\n---\n# draft\n")
		findings, err := lint.Lint(lint.Config{Roots: []string{"rec"}, Rules: map[string]lint.RuleConfig{
			"record_schema": {Enabled: true, Severity: "blocker", RecordStores: map[string]string{"itd": "rec/intents", "iss": "work/issues"}},
		}}, root.Root())
		if err != nil {
			t.Fatal(err)
		}
		said := map[string][]string{}
		for _, f := range findings {
			if strings.Contains(strings.ToLower(f.Message), "jane") {
				t.Errorf("record-lint, %s: a finding repeats the value: %s: %s", c.name, f.File, f.Message)
			}
			if strings.HasPrefix(f.Message, "reported_in: ") {
				said[f.File] = append(said[f.File], f.Message)
			}
		}
		for _, file := range []string{"work/issues/open/" + id + "-s.md", "rec/intents/drafts/itd-5-five.md"} {
			if c.rule == "" && len(said[file]) != 0 {
				t.Errorf("record-lint, %s: %s was refused: %v", c.name, file, said[file])
			}
			if c.rule != "" && !slices.ContainsFunc(said[file], func(m string) bool { return strings.Contains(m, c.rule) }) {
				t.Errorf("record-lint, %s: %s: said %v, want %q", c.name, file, said[file], c.rule)
			}
		}
	}
}
