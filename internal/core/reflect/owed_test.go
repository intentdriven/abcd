package reflect

import (
	"slices"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// owedRepo tags five releases: v0.1.0, v0.2.0 and v0.4.0 ship an intent each,
// v0.3.0 ships only a fix, and v0.4.0-rc.1 is a prerelease.
func owedRepo(t *testing.T) *gittest.Repo {
	t.Helper()
	r := gittest.NewRepo(t)
	r.Write(shippedDir+"itd-1-first.md", intentDoc("itd-1", "additive", "", "First", auditedNotes))
	r.Commit("ship itd-1")
	r.Git("tag", "v0.1.0")
	r.Write(shippedDir+"itd-2-second.md", intentDoc("itd-2", "additive", "", "Second", auditedNotes))
	r.Commit("ship itd-2")
	r.Git("tag", "v0.2.0")
	r.Write("fix.txt", "a fix\n")
	r.Commit("a fix alone")
	r.Git("tag", "v0.3.0")
	r.Write(shippedDir+"itd-4-fourth.md", intentDoc("itd-4", "additive", "", "Fourth", auditedNotes))
	r.Commit("ship itd-4")
	r.Git("tag", "v0.4.0-rc.1")
	r.Git("tag", "v0.4.0")
	return r
}

// TestOwedNamesEachReleaseWithShippedIntentsAndNoRetrospective
// (iss-2612130843545293): from the oldest retrospective the store holds, each
// release tag that shipped an intent and has none is owed, newest first; a
// release that shipped no intent, a prerelease and a release whose
// retrospective is present are not.
func TestOwedNamesEachReleaseWithShippedIntentsAndNoRetrospective(t *testing.T) {
	r := owedRepo(t)
	r.Write(RetrospectivesRelDir+"/v0.1.0/README.md", "# v0.1.0\n")
	got, err := Owed(r.Root())
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"v0.4.0", "v0.2.0"}; !slices.Equal(got, want) {
		t.Fatalf("owed = %v, want %v", got, want)
	}
	r.Write(RetrospectivesRelDir+"/v0.4.0/README.md", "# v0.4.0\n")
	if got, err := Owed(r.Root()); err != nil || !slices.Equal(got, []string{"v0.2.0"}) {
		t.Fatalf("with v0.4.0's written, owed = %v, %v; want v0.2.0 alone", got, err)
	}
}

// TestOwedBeforeAnyRetrospectiveIsTheNewestReleaseAlone: a store that holds
// no retrospective yet asks for the newest release's alone, not one for every
// release cut before the repository kept them.
func TestOwedBeforeAnyRetrospectiveIsTheNewestReleaseAlone(t *testing.T) {
	r := owedRepo(t)
	got, err := Owed(r.Root())
	if err != nil || !slices.Equal(got, []string{"v0.4.0"}) {
		t.Fatalf("owed = %v, %v; want v0.4.0 alone", got, err)
	}
	empty := gittest.NewRepo(t)
	empty.Write("a.txt", "a\n")
	empty.Commit("no release")
	if got, err := Owed(empty.Root()); err != nil || len(got) != 0 {
		t.Fatalf("a repository with no release owes %v, %v", got, err)
	}
}
