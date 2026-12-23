package embargo

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCheckFindsAnIDWrittenBesideALetterOfAnotherScript: only an ASCII letter
// or digit goes on with an id, so a letter of another script written straight
// before or after one is text around it. A title keeps the rule for any letter.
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
	wantKinds(t, cf.text(t, "see a"+ghsaOpen+"\n"))
	wantKinds(t, cf.text(t, "see "+cveOpen+"1\n"))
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

	res, err := Check(CheckRequest{Home: cf.f.home, RepoRoot: r.Root(), Range: base + ".." + sha})
	if err != nil {
		t.Fatal(err)
	}
	wantKinds(t, res, KindAdvisoryID)
	if f := res.Findings[0]; f.Where != "added line in a file the commit changes" {
		t.Fatalf("added-line finding %+v", f)
	}
}
