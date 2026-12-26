package lint

import (
	"path/filepath"
	"strings"
	"testing"
)

// record_schema refuses a reported_in that fails the shape, in the issue and the
// intent store, naming the rule and never the value; an address of another
// repository passes, since this gate never asks about origin.
func TestRecordSchemaJudgesReportedIn(t *testing.T) {
	root := t.TempDir()
	issue := func(id, extra string) string {
		return "---\nschema_version: 1\nid: " + id + "\nslug: ok\nseverity: minor\ncategory: bug\nsource: user-observation\nfound_during: t\n" + extra + "---\n\nan issue\n"
	}
	intentDoc := func(id, extra string) string {
		return "---\nid: " + id + "\nslug: s\nkind: null\nspec_id: null\n" + extra + "---\n# draft\n"
	}
	writeFile(t, root, "work/issues/open/iss-1-ok.md", issue("iss-1", "reported_in: [\"jane@example.org\"]\n"))
	writeFile(t, root, "work/issues/open/iss-2-ok.md", issue("iss-2", "reported_in:\n  - jane@example.org\n"))
	writeFile(t, root, "work/issues/open/iss-3-ok.md", issue("iss-3", "reported_in: [\"https://github.com/o/other/issues/1\"]\n"))
	writeFile(t, root, "rec/intents/drafts/itd-4-s.md", intentDoc("itd-4", "reported_in: [\"http://github.com/o/r/issues/1?jane\"]\n"))
	writeFile(t, root, "rec/intents/drafts/itd-5-s.md", intentDoc("itd-5", "reported_in:\n- jane@example.org\n"))
	writeFile(t, root, "rec/intents/drafts/itd-6-s.md", intentDoc("itd-6", "reported_in: [\"https://github.com/o/r/discussions/2\"]\n"))
	writeFile(t, root, "rec/intents/drafts/itd-7-s.md", intentDoc("itd-7", "reported_in: [\"https://github.com/o/r/issues/1\"]\n  - jane@example.org\n"))
	writeFile(t, root, "rec/intents/drafts/itd-8-s.md", intentDoc("itd-8", "reported_in: [\"https://github.com/o/r/issues/1\"]\nreported_in: [jane@example.org]\n"))

	const second = "reported_in: [\"https://github.com/o/r/issues/1\"]\nhttps://github.com/o/r/issues/2\n"
	const mail = "reported_in: [\"https://github.com/o/r/issues/1\"]\njane@example.org: see the thread\n"
	writeFile(t, root, "work/issues/open/iss-9-ok.md", issue("iss-9", second))
	writeFile(t, root, "work/issues/open/iss-10-ok.md", issue("iss-10", mail))
	writeFile(t, root, "rec/intents/drafts/itd-11-s.md", intentDoc("itd-11", second))
	writeFile(t, root, "rec/intents/drafts/itd-12-s.md", intentDoc("itd-12", mail))

	fs, err := Lint(schemaConfig(), root)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{
		filepath.Join("work/issues", "open", "iss-1-ok.md"),
		filepath.Join("work/issues", "open", "iss-2-ok.md"),
		filepath.Join("rec/intents", "drafts", "itd-4-s.md"),
		filepath.Join("rec/intents", "drafts", "itd-5-s.md"),
		filepath.Join("rec/intents", "drafts", "itd-7-s.md"),
		filepath.Join("rec/intents", "drafts", "itd-8-s.md"),
		filepath.Join("work/issues", "open", "iss-9-ok.md"),
		filepath.Join("work/issues", "open", "iss-10-ok.md"),
		filepath.Join("rec/intents", "drafts", "itd-11-s.md"),
		filepath.Join("rec/intents", "drafts", "itd-12-s.md"),
	} {
		if !findingWith(fs, f, ruleRecordSchema, "reported_in") {
			t.Errorf("expected a reported_in finding on %s: %+v", f, fs)
		}
	}
	for _, f := range fs {
		if strings.Contains(strings.ToLower(f.Message), "jane") {
			t.Errorf("a finding repeats the value: %s: %s", f.File, f.Message)
		}
		if strings.Contains(f.File, "iss-3") || strings.Contains(f.File, "itd-6") {
			t.Errorf("an address of the right shape was refused: %+v", f)
		}
	}
}

// The finding says what each store does with such a record: an intent loads
// without an address, and `capture reported` takes issues only.
func TestRecordSchemaWordsReportedInByStore(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "work/issues/open/iss-1-ok.md", "---\nschema_version: 1\nid: iss-1\nslug: ok\nseverity: minor\ncategory: bug\nsource: user-observation\nfound_during: t\nreported_in: [x]\n---\n\nan issue\n")
	writeFile(t, root, "rec/intents/drafts/itd-4-s.md", "---\nid: itd-4\nslug: s\nkind: null\nspec_id: null\nreported_in: [x]\n---\n# draft\n")
	fs, err := Lint(schemaConfig(), root)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, f := range fs {
		if !strings.HasPrefix(f.Message, "reported_in: ") {
			continue
		}
		seen++
		intentFinding := strings.Contains(f.File, "itd-4")
		if strings.Contains(f.Message, "capture reported") == intentFinding {
			t.Errorf("%s: %s", f.File, f.Message)
		}
		if strings.Contains(f.Message, "loads without an address") != intentFinding {
			t.Errorf("%s: %s", f.File, f.Message)
		}
	}
	if seen != 2 {
		t.Errorf("%d reported_in findings, want one a store: %+v", seen, fs)
	}
}
