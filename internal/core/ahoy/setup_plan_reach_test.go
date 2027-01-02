package ahoy

import (
	"slices"
	"strings"
	"testing"
)

// TestPlanSaysWhatGitStopsIgnoringUnderProceed: a file that says only proceed
// takes private visibility, which takes /memory/ out of the block of a
// repository that had saved none. The plan says git stops ignoring it.
func TestPlanSaysWhatGitStopsIgnoringUnderProceed(t *testing.T) {
	setupHermetic(t)
	repo := planRepo(t, map[string]string{
		".gitignore":   string(rewrittenIgnore(nil, []string{".abcd/.work.local/", "/memory/"})),
		"memory/n.txt": "n\n",
	})
	p := &sheetPrompter{sheet: map[string]string{PlanQuestionID: "proceed"}}
	if _, err := Install(repo, planOpts(), p); err != nil {
		t.Fatal(err)
	}
	if _, inside, _ := readIgnoreFile(repo); slices.ContainsFunc(inside, isMemoryLine) {
		t.Fatalf("the fixture kept /memory/: %q", inside)
	}
	items := planItems(p.plans[0])
	if !strings.Contains(items, "git no longer ignores") || !strings.Contains(items, "/memory/") {
		t.Errorf("the plan does not say git stops ignoring /memory/:\n%s", items)
	}
}

// needsText is the report's steps left for the person, one a line.
func needsText(res InstallResult) string {
	var b strings.Builder
	for _, s := range res.Report.NeedsYou {
		b.WriteString(s.Step + " | " + s.Why + "\n")
	}
	return b.String()
}

// TestAPublicRepositorySetUpIsNotPartial: with public visibility git ignores
// abcd's documentation check file by design, so its absence is no step for the
// person, and no number of an issue of abcd's is shown to them.
func TestAPublicRepositorySetUpIsNotPartial(t *testing.T) {
	setupHermetic(t)
	repo := planRepo(t, publicProject())
	settle(t, repo)
	opts := installOpts()
	opts.ValueOverrides["visibility"] = "public"
	for run := 1; run <= 2; run++ {
		res, err := Install(repo, opts, RefusingPrompter{})
		if err != nil {
			t.Fatal(err)
		}
		if said := needsText(res) + notesJoined(res.Notes); strings.Contains(said, "iss-") {
			t.Errorf("run %d shows an issue number of abcd's: %s", run, said)
		}
		if res.Status == "partial" || len(res.Report.NeedsYou) != 0 {
			t.Errorf("run %d: status %q, needs you:\n%s", run, res.Status, needsText(res))
		}
	}
}

// TestADeclinedChangeLeavesACompleteRepositoryComplete: the person says no to
// changing a setting of a repository abcd is wholly set up in. The report says
// it was not changed, and does not call the repository partly set up.
func TestADeclinedChangeLeavesACompleteRepositoryComplete(t *testing.T) {
	setupHermetic(t)
	repo := planRepo(t, nil)
	settle(t, repo)
	if res, err := Install(repo, installOpts(), RefusingPrompter{}); err != nil || res.Status != "clean" {
		t.Fatalf("the fixture is not complete: %v %q %s", err, res.Status, needsText(res))
	}
	again := InstallOptions{VerifyProvenance: acceptProvenance, ValueOverrides: map[string]string{"visibility": "public"}}
	res, err := Install(repo, again, RefusingPrompter{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(res.DeclinedCategories, string(ConfigChange)) {
		t.Fatalf("the fixture declined nothing: %q %q", res.DeclinedCategories, res.Notes)
	}
	if res.Status == "partial" || len(res.Report.NeedsYou) != 0 {
		t.Errorf("status %q, needs you:\n%s", res.Status, needsText(res))
	}
	if noted := strings.Join(res.Report.Noted, "\n"); !strings.Contains(noted, "You declined the settings changes") {
		t.Errorf("the report does not say the change was declined:\n%s", noted)
	}
}

// TestADeclineThatLeavesSomethingMissingIsPartial: the same no on a
// repository abcd is not yet set up in leaves a step for the person.
func TestADeclineThatLeavesSomethingMissingIsPartial(t *testing.T) {
	setupHermetic(t)
	repo := planRepo(t, nil)
	settle(t, repo)
	opts := installOpts()
	opts.Yes, opts.ApprovedCategories = false, map[GapCategory]bool{SafeAutocreate: true}
	res, err := Install(repo, opts, RefusingPrompter{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != "partial" || !strings.Contains(needsText(res), "config-change") {
		t.Errorf("status %q, declined %q, needs you:\n%s", res.Status, res.DeclinedCategories, needsText(res))
	}
}
