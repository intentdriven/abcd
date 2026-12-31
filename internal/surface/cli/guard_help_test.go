package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/guard"
)

// TestGuardCheckSentenceNamesTheFetchAMergeLineMakes: for a line holding a
// merge command or a GitHub settings change the check reads facilitator.mode at origin's default branch as
// just fetched (loadRepoGuard, landing.ReadFetchedFacilitator), so its sentence
// may not say it writes nothing, and it names that fetch
// (iss-2612020610271797).
func TestGuardCheckSentenceNamesTheFetchAMergeLineMakes(t *testing.T) {
	cmd, _, err := NewRootCommand().Find([]string{"guard", "check"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(cmd.Short, "Writes nothing") {
		t.Errorf("the sentence says the check writes nothing: %q", cmd.Short)
	}
	if !strings.Contains(cmd.Short, "Writes only a fetch, for a merge or setting;") {
		t.Errorf("the sentence does not name the fetch a merge line makes: %q", cmd.Short)
	}
	// Exit 2 is every line the guard could not judge (commands/guard.md: a
	// parse failure, a registry that does not load or is switched off, no
	// command or one over 1 MiB), not a parse failure alone.
	if !strings.Contains(cmd.Short, "exit 2 when it cannot judge.") {
		t.Errorf("the sentence does not say exit 2 is a line it cannot judge: %q", cmd.Short)
	}
}

// TestGuardCheckHelpSaysHowAVariableIsRead: the check's help does not list a
// variable as the program's name, as a flag or in a string a shell runs among
// what an allow does not see, since the guard refuses each, and it names what a
// variable does carry past it.
func TestGuardCheckHelpSaysHowAVariableIsRead(t *testing.T) {
	cmd, _, err := NewRootCommand().Find([]string{"guard", "check"})
	if err != nil {
		t.Fatal(err)
	}
	help := strings.Join(strings.Fields(cmd.Long), " ")
	_, unseen, ok := strings.Cut(help, "What an allow still does not see")
	if !ok {
		t.Fatal("the help lists nothing an allow does not see")
	}
	reg := guard.Defaults()
	for _, c := range []struct {
		line, claim string
		refused     bool
	}{
		{`$GIT land --approve`, "as the program's name", true},
		{`${GIT:-git} land --approve`, "`${VAR:-git}`", true},
		{`git commit --"$VAR"`, "as a flag (`--$VAR`)", true},
		{`sh -c "git commit --$VAR"`, "inside an interpreter payload", true},
		{`$P make`, "`$P make`", false},
		{`git commit "$VAR"`, "a word that is wholly a `$(…)` or a variable", false},
	} {
		d, err := reg.Check(c.line)
		if err != nil {
			t.Fatalf("%q: %v", c.line, err)
		}
		if refused := d.Verdict == guard.VerdictBlock; refused != c.refused {
			t.Errorf("%q: refused %v, want %v (%q)", c.line, refused, c.refused, d.EntryID)
		}
		if listed := strings.Contains(unseen, c.claim); listed == c.refused {
			t.Errorf("%q: the help lists %q as unseen %v, and the guard refuses it %v", c.line, c.claim, listed, c.refused)
		}
	}
}
