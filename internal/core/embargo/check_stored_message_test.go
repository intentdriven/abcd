package embargo

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// handMadeCommit writes a commit object over base's tree with an encoding
// header and message as given, byte for byte, which `git commit` would not
// write, and returns its id.
func handMadeCommit(t *testing.T, cf checkFixture, base, encoding, message string) string {
	t.Helper()
	r := cf.f.repo
	obj := "tree " + r.Git("rev-parse", base+"^{tree}") + "\n" +
		"parent " + base + "\n" +
		"author Alice <alice@example.com> 1700000000 +0000\n" +
		"committer Alice <alice@example.com> 1700000000 +0000\n" +
		"encoding " + encoding + "\n" +
		"\n" + message
	file := filepath.Join(t.TempDir(), "commit")
	if err := os.WriteFile(file, []byte(obj), 0o600); err != nil {
		t.Fatal(err)
	}
	return r.Git("hash-object", "-t", "commit", "-w", file)
}

// TestCheckReadsTheStoredBytesOfAMessageItsEncodingHeaderDoesNotMatch: git
// converts a message from the encoding its header names, so a header that does
// not match the text hides that text from the converted form. The stored bytes
// are what a push sends.
func TestCheckReadsTheStoredBytesOfAMessageItsEncodingHeaderDoesNotMatch(t *testing.T) {
	cf := newCheckFixture(t)
	r := cf.f.repo
	r.Write("notes.txt", "one\n")
	r.Commit("add notes")
	base := r.Git("rev-parse", "HEAD")
	// An even count of bytes, so the conversion from UTF-16 succeeds.
	message := "fixes " + ghsaOpen + "\n"
	if len(message)%2 != 0 {
		message += "\n"
	}
	sha := handMadeCommit(t, cf, base, "UTF-16BE", message)
	if converted := r.Git("log", "-1", "--format=%B", sha); strings.Contains(converted, ghsaOpen) {
		t.Fatalf("fixture: the converted form must not hold the id, got %q", converted)
	}

	res, err := CheckContext(context.Background(), CheckRequest{Home: cf.f.home, RepoRoot: r.Root(), Range: base + ".." + sha})
	if err != nil {
		t.Fatal(err)
	}
	wantKinds(t, res, KindAdvisoryID)
	if f := res.Findings[0]; f.Source != "commit "+sha || f.Where != "message" || f.Line != 1 {
		t.Fatalf("message finding %+v", f)
	}
}

// TestCheckStillReadsAMessageInAnOlderEncodingByItsConvertedForm: a title kept
// in ISO-8859-1 is not the stored title byte for byte, and is found in the
// converted form.
func TestCheckStillReadsAMessageInAnOlderEncodingByItsConvertedForm(t *testing.T) {
	cf := newCheckFixture(t)
	holdAccentedTitle(t, cf)
	r := cf.f.repo
	r.Write("notes.txt", "one\n")
	r.Commit("add notes")
	base := r.Git("rev-parse", "HEAD")
	sha := handMadeCommit(t, cf, base, "ISO-8859-1", latin1(accentedTitle)+"\n")

	res, err := CheckContext(context.Background(), CheckRequest{Home: cf.f.home, RepoRoot: r.Root(), Range: base + ".." + sha})
	if err != nil {
		t.Fatal(err)
	}
	wantKinds(t, res, KindAdvisoryTitle)
}

// TestCheckConvertsAMessageToUTF8WhateverTheRepositorySays: git's own output
// encoding follows the repository's i18n settings, which would leave an older
// encoding's message as it is stored.
func TestCheckConvertsAMessageToUTF8WhateverTheRepositorySays(t *testing.T) {
	cf := newCheckFixture(t)
	holdAccentedTitle(t, cf)
	r := cf.f.repo
	r.Write("notes.txt", "one\n")
	r.Commit("add notes")
	base := r.Git("rev-parse", "HEAD")
	r.Git("config", "i18n.commitEncoding", "ISO-8859-1")
	sha := handMadeCommit(t, cf, base, "ISO-8859-1", latin1(accentedTitle)+"\n")

	res, err := CheckContext(context.Background(), CheckRequest{Home: cf.f.home, RepoRoot: r.Root(), Range: base + ".." + sha})
	if err != nil {
		t.Fatal(err)
	}
	wantKinds(t, res, KindAdvisoryTitle)
	if got := res.Findings[0].Snippet; got != "" {
		t.Fatalf("a message stored in another encoding prints no snippet, got %q", got)
	}
}

// TestCheckPrintsNoLineOfAMessageItsTwoFormsReadDifferently: each form masks
// only what it matched, so a line of one may show what the other matched.
func TestCheckPrintsNoLineOfAMessageItsTwoFormsReadDifferently(t *testing.T) {
	cf := newCheckFixture(t)
	holdAccentedTitle(t, cf)
	r := cf.f.repo
	r.Write("notes.txt", "one\n")
	r.Commit("add notes")
	base := r.Git("rev-parse", "HEAD")
	sha := handMadeCommit(t, cf, base, "ISO-8859-1", "see "+ghsaOpen+" on "+accentedTitle+"\n")

	res, err := CheckContext(context.Background(), CheckRequest{Home: cf.f.home, RepoRoot: r.Root(), Range: base + ".." + sha})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) == 0 {
		t.Fatal("the message must be refused")
	}
	for _, f := range res.Findings {
		if f.Snippet != "" {
			t.Fatalf("finding prints a line of the message: %+v", f)
		}
	}
}

const accentedTitle = "Caf\u00e9 ledger reads past the na\u00efve boundary"

// latin1 is title's bytes in ISO-8859-1.
func latin1(title string) string {
	return strings.NewReplacer("\u00e9", "\xe9", "\u00ef", "\xef").Replace(title)
}

// holdAccentedTitle adds an advisory under embargo titled accentedTitle.
func holdAccentedTitle(t *testing.T, cf checkFixture) {
	t.Helper()
	st, err := cf.s.Verify()
	if err != nil {
		t.Fatal(err)
	}
	at := fixedNow
	st.Advisories = append(st.Advisories, Advisory{GHSAID: "GHSA-cccc-cccc-cccc", IssueID: "iss-2610120000000009", Title: accentedTitle,
		Severity: "major", ForgeState: "draft", Verdict: strp(VerdictVulnerability), DecidedBy: strp("Alice"), DecidedAt: &at})
	if err := cf.s.SaveState(st); err != nil {
		t.Fatal(err)
	}
}

// utf16LE is s, plain ASCII and Latin-1 letters only, in UTF-16 with its mark.
func utf16LE(s string) string {
	out := []byte{0xff, 0xfe}
	for _, r := range s {
		out = append(out, byte(r), byte(r>>8))
	}
	return string(out)
}

// TestCheckReadsATextThatIsNotUTF8AndQuotesNoneOfIt: a NUL byte is dropped
// before matching, so UTF-16 text is read, and no finding quotes a line of a
// text that is not UTF-8, which may show what was not matched.
func TestCheckReadsATextThatIsNotUTF8AndQuotesNoneOfIt(t *testing.T) {
	cf := newCheckFixture(t)
	holdAccentedTitle(t, cf)
	line := "see " + ghsaOpen + " on " + accentedTitle + "\n"
	for name, body := range map[string]string{"UTF-16": utf16LE(line), "Latin-1": latin1(line)} {
		t.Run(name, func(t *testing.T) {
			res := cf.text(t, body)
			if len(res.Findings) == 0 || res.Findings[0].Kind != KindAdvisoryID {
				t.Fatalf("the id must be refused: %+v", res.Findings)
			}
			for _, f := range res.Findings {
				if f.Snippet != "" {
					t.Fatalf("finding prints a line: %+v", f)
				}
			}
		})
	}
}

// TestCheckReadsAnAddedUTF16File: git shows its lines as text, NUL bytes and
// all, and they are read the same way.
func TestCheckReadsAnAddedUTF16File(t *testing.T) {
	cf := newCheckFixture(t)
	r := cf.f.repo
	r.Write("notes.txt", "one\n")
	r.Commit("add notes")
	base := r.Git("rev-parse", "HEAD")
	r.Write("wide.txt", utf16LE("see "+ghsaOpen+"\n"))
	r.Commit("add a wide file")

	res, err := CheckContext(context.Background(), CheckRequest{Home: cf.f.home, RepoRoot: r.Root(), Range: base + "..HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	wantKinds(t, res, KindAdvisoryID)
	if f := res.Findings[0]; f.Where != "added line in wide.txt" || f.Snippet != "" {
		t.Fatalf("added-line finding %+v", f)
	}
}
