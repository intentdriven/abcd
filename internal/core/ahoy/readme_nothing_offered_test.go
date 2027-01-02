package ahoy

import (
	"slices"
	"strings"
	"testing"
)

// A README question that would offer no part is not counted, shown or planned
// by any caller, and one that would offer a part is asked
// (iss-2612301119066587).

// allButBadges already has every part a project not declared public can be
// offered. A public one can still be offered the two forge badges.
const allButBadges = `# Loom

![managed with abcd](https://img.shields.io/badge/managed%20with-abcd-blue)

## Contents

- [Use](#use)

## Use

Weave. The [changelog](CHANGELOG.md) says what moved.

## Licence

MIT.
`

func allButBadgesProject(config string) map[string]string {
	files := publicProject()
	files["README.md"] = allButBadges
	if config == "" {
		delete(files, ".abcd/config.json")
	} else {
		files[".abcd/config.json"] = config
	}
	return files
}

// TestNoReadmeQuestionWaitsWhereNoPartIsOffered: the after-update offer reads
// the plain detection, and counts the question only where setup would ask it.
func TestNoReadmeQuestionWaitsWhereNoPartIsOffered(t *testing.T) {
	setupHermetic(t)
	standInWaiting(t, nil, nil)
	for _, tc := range []struct {
		name, visibility, page string
		waits                  bool
	}{
		{"private with every part", "private", allButBadges, false},
		{"public, the badges lacking", "public", allButBadges, true},
		{"private, the licence lacking", "private", strings.Replace(allButBadges, "## Licence\n\nMIT.\n", "", 1), true},
	} {
		files := allButBadgesProject(`{"repo":{"visibility":"` + tc.visibility + `"}}`)
		files["README.md"] = tc.page
		repo := planRepo(t, files)
		det, err := Detect(repo)
		if err != nil {
			t.Fatal(err)
		}
		set, err := Waiting(repo, det, "v0.15.0", "v0.16.0")
		if err != nil {
			t.Fatal(err)
		}
		if got := slices.Contains(keysOf(set.Questions), ReadmePromptKey); got != tc.waits {
			t.Errorf("%s: the README question waits: %v, want %v", tc.name, got, tc.waits)
		}
	}
}

// TestBeforeTheSettingsExistNoEmptyReadmeQuestion: on a first setup a project
// is not declared public, and the dry run, the plan and the run agree on that.
func TestBeforeTheSettingsExistNoEmptyReadmeQuestion(t *testing.T) {
	setupHermetic(t)
	repo := planRepo(t, allButBadgesProject(""))
	det, err := DryRun(repo)
	if err != nil {
		t.Fatal(err)
	}
	if det.Readme != nil && len(det.Readme.offered()) == 0 {
		t.Errorf("the dry run carries a README question offering no part: %q", det.Readme.Asks[0].Questions[0].Ask)
	}
	if hasGapID(det.Gaps, ReadmeOfferGapID) {
		t.Errorf("the dry run raises a README question with nothing to offer")
	}
	plan, _ := proceed(t, repo, planOpts())
	for _, d := range plan.Defaults {
		if d.Key == ReadmePromptKey {
			t.Errorf("the plan names README parts for a run that puts no question about them: %+v", d)
		}
	}
}

// TestAFirstSetupMadePublicStillAsksAboutTheBadges: where the run itself
// declares the project public, by a flag or at the value question, the badges
// are offered in that run.
func TestAFirstSetupMadePublicStillAsksAboutTheBadges(t *testing.T) {
	badges := []string{"build-badge", "release-badge"}
	t.Run("by flag, planned", func(t *testing.T) {
		setupHermetic(t)
		repo := planRepo(t, allButBadgesProject(""))
		opts := planOpts()
		opts.ValueOverrides = map[string]string{"visibility": "public"}
		plan, res := proceed(t, repo, opts)
		written := readmePartsIn(t, repo)
		if !slices.Equal(written, badges) {
			t.Errorf("wrote %v, want %v (notes %q)", written, badges, res.Notes)
		}
		wantPlanNamesWritten(t, plan, written)
	})
	t.Run("at the value question", func(t *testing.T) {
		setupHermetic(t)
		repo := planRepo(t, allButBadgesProject(""))
		p := &helpedPrompter{confirm: approveCategories, answers: map[string]string{
			"visibility": "public", ReadmePromptKey: "yes",
		}}
		adopt := true
		res, err := Install(repo, InstallOptions{Adopt: &adopt, VerifyProvenance: acceptProvenance}, p)
		if err != nil {
			t.Fatal(err)
		}
		if got := readmePartsIn(t, repo); !slices.Equal(got, badges) {
			t.Errorf("wrote %v, want %v (asked %q, notes %q)", got, badges, p.readmeKeys(), res.Notes)
		}
	})
}
