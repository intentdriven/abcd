package embargo

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCheckFindsAnIDWrittenBesideALetterOfAnotherScript: a letter of another
// script written straight before or after an id is text around it. A title
// keeps the rule for any letter.
func TestCheckFindsAnIDWrittenBesideALetterOfAnotherScript(t *testing.T) {
	cf := newCheckFixture(t)
	for _, letter := range []string{"\u00e9", "\u0434", "\u4fee"} {
		for _, tc := range []struct{ id, kind string }{
			{ghsaOpen, KindAdvisoryID},
			{cveOpen, KindReservedCVE},
			{ghsaRealShaped, KindUnlistedAdvisoryID},
		} {
			wantKinds(t, cf.text(t, "see "+letter+tc.id+"\n"), tc.kind)
			wantKinds(t, cf.text(t, "see "+tc.id+letter+"\n"), tc.kind)
		}
		wantKinds(t, cf.text(t, "see "+letter+titleOpen+"\n"))
		wantKinds(t, cf.text(t, "see "+titleOpen+letter+"\n"))
	}
}

// TestCheckEndsAnIDOnlyAtAnASCIILetterOrDigitAsWritten: nothing written before
// an id hides it, and only an ASCII letter or digit of the text itself goes on
// with it after, not a character the fold reads as one.
func TestCheckEndsAnIDOnlyAtAnASCIILetterOrDigitAsWritten(t *testing.T) {
	cf := newCheckFixture(t)
	for _, tc := range []struct{ name, before, after string }{
		{"an ASCII letter before", "a", ""},
		{"a sign that folds to letters before", "\u2116", ""},
		{"a superscript digit after", "", "\u00b9"},
		{"full-width characters around", "\uff49\uff44", "\uff11"},
		{"a letter and its accent after", "", "e\u0301"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantKinds(t, cf.text(t, "see "+tc.before+ghsaOpen+tc.after), KindAdvisoryID)
			wantKinds(t, cf.text(t, "see "+tc.before+cveOpen+tc.after), KindReservedCVE)
			wantKinds(t, cf.text(t, "see "+tc.before+ghsaRealShaped+tc.after), KindUnlistedAdvisoryID)
		})
	}
	t.Run("an escape before, in an added line", func(t *testing.T) {
		r := cf.f.repo
		r.Write("notes.go", "package notes\n")
		r.Commit("add notes")
		base := r.Git("rev-parse", "HEAD")
		r.Write("notes.go", "package notes\n\nconst note = \"see\\n"+ghsaOpen+"\"\n")
		r.Commit("add a note")
		res, err := CheckContext(context.Background(), CheckRequest{Home: cf.f.home, RepoRoot: r.Root(), Range: base + "..HEAD"})
		if err != nil {
			t.Fatal(err)
		}
		wantKinds(t, res, KindAdvisoryID)
	})
	for _, id := range []string{ghsaOpen, cveOpen, ghsaRealShaped} {
		for _, after := range []string{"a", "Z", "1"} {
			wantKinds(t, cf.text(t, "see "+id+after+"\n"))
		}
	}
}

// TestCheckFindsAnIDWhereverItStands: an id is found wherever it stands in the
// text, and a longer id of the same shape is told apart from it.
func TestCheckFindsAnIDWhereverItStands(t *testing.T) {
	cf := newCheckFixture(t)
	found := func(t *testing.T, body, kind string) {
		t.Helper()
		wantKinds(t, cf.text(t, body), kind)
	}
	t.Run("one", func(t *testing.T) {
		found(t, "see "+ghsaOpen+"\u200ba", KindAdvisoryID)
		found(t, "see "+cveOpen+"\u00ad1", KindReservedCVE)
		found(t, "see "+ghsaRealShaped+"\u200ba", KindUnlistedAdvisoryID)
	})
	t.Run("two", func(t *testing.T) {
		found(t, "see "+ghsaOpen+"\u0308", KindAdvisoryID)
		found(t, "see "+ghsaRealShaped+"\u0301", KindUnlistedAdvisoryID)
		res := cf.text(t, "see "+ghsaOpen[:len(ghsaOpen)-1]+"\u1e8d")
		wantKinds(t, res, KindAdvisoryID)
		if got := res.Findings[0].Snippet; strings.Contains(got, "\u1e8d") {
			t.Fatalf("the line shows part of the id: %q", got)
		}
	})
	for _, body := range []string{"see " + ghsaOpen + "x\n", "see " + ghsaRealShaped + "2\n", "see " + cveOpen + "1\n"} {
		wantKinds(t, cf.text(t, body))
		wantKinds(t, cf.text(t, utf16LE(body)))
	}
}

// TestCheckNamesNoFileWhoseNameIsNotUTF8: such a name may show what was not
// matched in it, so a finding names the file by the fallback. The commit is
// built in the index, since some file systems refuse the name.
func TestCheckNamesNoFileWhoseNameIsNotUTF8(t *testing.T) {
	cf := newCheckFixture(t)
	r := cf.f.repo
	r.Write("notes.txt", "one\n")
	r.Commit("add notes")
	base := r.Git("rev-parse", "HEAD")
	body := filepath.Join(t.TempDir(), "body")
	if err := os.WriteFile(body, []byte("see "+ghsaOpen+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	blob := r.Git("hash-object", "-w", body)
	r.Git("update-index", "--add", "--cacheinfo", "100644,"+blob+",w\xffde.txt")
	sha := r.Git("commit-tree", r.Git("write-tree"), "-p", base, "-m", "add a file")

	res, err := CheckContext(context.Background(), CheckRequest{Home: cf.f.home, RepoRoot: r.Root(), Range: base + ".." + sha})
	if err != nil {
		t.Fatal(err)
	}
	wantKinds(t, res, KindAdvisoryID)
	if f := res.Findings[0]; f.Where != "added line in a file the commit changes" {
		t.Fatalf("added-line finding %+v", f)
	}
}
