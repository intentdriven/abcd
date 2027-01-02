package ahoy

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// takeOutTheLine is the words of the step that asks for the ignore line over
// abcd's banned-names file to be removed.
const takeOutTheLine = "take out the ignore line"

func stepsOf(r SetupReport) string {
	var steps []string
	for _, s := range r.NeedsYou {
		steps = append(steps, s.Step)
	}
	return strings.Join(steps, "\n")
}

// TestAPublicProjectsOwnIgnoreLineLeavesNoStep: public visibility keeps .abcd/
// out of git, whoever wrote the line that does it, so no step is left about
// the file abcd would otherwise write there.
func TestAPublicProjectsOwnIgnoreLineLeavesNoStep(t *testing.T) {
	setupHermetic(t)
	r := gittest.NewRepo(t)
	r.Write(".gitignore", "/.abcd/\n")
	opts := installOpts()
	opts.ValueOverrides = map[string]string{"visibility": "public"}
	for run := range 2 {
		res, err := Install(r.Root(), opts, &planPrompter{})
		if err != nil {
			t.Fatal(err)
		}
		if got := stepsOf(res.Report); strings.Contains(got, takeOutTheLine) {
			t.Errorf("run %d asks for the owner's line to go:\n%s", run+1, got)
		}
		if !detectBanlistHealth(r.Root()).publicByDesign {
			t.Errorf("run %d does not read the line as public visibility's own", run+1)
		}
	}
}

// TestAKeptLineIsNotAlsoAStep: a public repository made private with --yes
// keeps the line for all of .abcd/, and the report says to leave it or answer
// for it; it does not also say to take it out.
func TestAKeptLineIsNotAlsoAStep(t *testing.T) {
	setupHermetic(t)
	repo := gittest.NewRepo(t).Root()
	opts := installOpts()
	opts.ValueOverrides = map[string]string{"visibility": "public"}
	if _, err := Install(repo, opts, &planPrompter{}); err != nil {
		t.Fatal(err)
	}
	opts.ValueOverrides = map[string]string{"visibility": "private"}
	res, err := Install(repo, opts, &planPrompter{})
	if err != nil {
		t.Fatal(err)
	}
	noted := strings.Join(res.Report.Noted, "\n")
	if !strings.Contains(noted, "leave .gitignore as it is, do nothing") {
		t.Fatalf("the fixture kept no line: %q, notes %q", res.Report.Noted, res.Notes)
	}
	if got := stepsOf(res.Report); strings.Contains(got, takeOutTheLine) {
		t.Errorf("the report also asks for the line to go:\n%s", got)
	}
}

// TestALineOfTheOwnersStillLeavesItsStep: in a private project a line of the
// owner's that covers abcd's banned-names file is still theirs to take out.
func TestALineOfTheOwnersStillLeavesItsStep(t *testing.T) {
	setupHermetic(t)
	r := gittest.NewRepo(t)
	r.Write(".gitignore", "/.abcd/\n")
	res, err := Install(r.Root(), installOpts(), &planPrompter{})
	if err != nil {
		t.Fatal(err)
	}
	if got := stepsOf(res.Report); !strings.Contains(got, takeOutTheLine) {
		t.Errorf("no step names the owner's line:\n%s", got)
	}
}
