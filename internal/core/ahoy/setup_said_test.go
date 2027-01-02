package ahoy

import (
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/identity"
	"github.com/intentdriven/abcd/internal/core/question"
	"github.com/intentdriven/abcd/internal/core/statusline"
	"github.com/intentdriven/abcd/internal/gittest"
)

// TestTheShortFormSaysWhereNoListOfNamingFilesCouldBeMade: the question that
// moves a stored identity says in its short form too that abcd could not list
// the files naming it, since the person answers from that form.
func TestTheShortFormSaysWhereNoListOfNamingFilesCouldBeMade(t *testing.T) {
	for name, s := range map[string]identitySearch{"git did not answer": {failed: true}, "too long to read": {long: true}} {
		warning := identityMentionsAsked(s)
		text := legacyPinQuestionPrefix + "Sam <sam@person.example>, in " + identity.LegacyPinRelPath +
			", which tells every other contributor to commit as you." + warning + "\nMove it to your own record?"
		short := BriefQuestion(SetupConfirmQuestion(1, text))
		if !slices.ContainsFunc(short.Material, func(m question.Block) bool {
			return strings.Contains(m.Text, strings.TrimSpace(warning))
		}) {
			t.Errorf("%s: the short form shows %+v, not the warning", name, short.Material)
		}
	}
}

// TestAPageWithEveryPartIsNotAskedAbout: where the page already has every part
// that could be offered, no question is raised: none for a host to put, and
// none listed as not taken.
func TestAPageWithEveryPartIsNotAskedAbout(t *testing.T) {
	setupHermetic(t)
	r := gittest.NewRepo(t)
	r.Write("CHANGELOG.md", "# Changes\n")
	r.Write("README.md", "# P\n\n![abcd](https://img.shields.io/badge/abcd-managed-blue)\n\n"+
		"## Contents\n\n[Changelog](CHANGELOG.md)\n\n## License\n")
	_, res := proceed(t, r.Root(), planOpts())
	if slices.Contains(res.OptionalSkipped, ReadmeOfferGapID) {
		t.Errorf("the offer is listed as not taken: %q", res.OptionalSkipped)
	}
	if !slices.ContainsFunc(res.Report.Noted, func(s string) bool { return strings.HasPrefix(s, readmeOwnLead) }) {
		t.Errorf("the report does not say which parts the page already has: %q", res.Report.Noted)
	}
	det, err := DryRun(r.Root())
	if err != nil {
		t.Fatal(err)
	}
	if det.Readme != nil || hasGapID(det.Gaps, ReadmeOfferGapID) {
		t.Errorf("a host is still given the question: %+v", det.Readme)
	}
}

// TestThePlanNamesTheStatusLinePartAnAnswersFileTurnsOff.
func TestThePlanNamesTheStatusLinePartAnAnswersFileTurnsOff(t *testing.T) {
	h := newConsentHost(t)
	off := string(statusline.AskedKeys()[0])
	p := &consentPrompter{yes: true, sheet: map[string]string{elementPromptPrefix + off: "off"}}
	if _, err := Install(h.repo, h.opts, p); err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(p.plans[0].Defaults, func(d PlanDefault) bool { return d.Key == elementPromptPrefix+"*" })
	if i < 0 {
		t.Fatalf("the plan lists no status line default: %+v", p.plans[0].Defaults)
	}
	if v := p.plans[0].Defaults[i].Value; v == "all on" || !strings.Contains(v, off) {
		t.Errorf("the plan says %q with %s turned off", v, off)
	}
}

// TestNoPartIsPlacedInsideARawHTMLBlock: a line opening with "# " inside a
// script, style or textarea block is not the page's title.
func TestNoPartIsPlacedInsideARawHTMLBlock(t *testing.T) {
	want := []readmePartWant{{Name: "links", Body: "[Changelog](CHANGELOG.md)"}}
	for _, tag := range []string{"script", "style", "textarea", "pre"} {
		block := "<" + tag + ">\n# not a title\n</" + tag + ">\n"
		page := block + "\n# Title\n\nprose\n"
		out, _, err := planReadmeParts([]byte(page), want)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(out), block+"\n# Title\n\n<!-- BEGIN ABCD:links") {
			t.Errorf("%s: the part did not go under the title:\n%s", tag, out)
		}
	}
}

// TestALinkNobodyCanSeeIsNotTheOwnersPart: a link shown as indented code and a
// link definition nothing uses are no licence link; ones the page shows are.
func TestALinkNobodyCanSeeIsNotTheOwnersPart(t *testing.T) {
	for _, tc := range []struct {
		page string
		own  bool
	}{
		{"Example:\n\n    [terms](LICENSE)\n", false},
		{"# P\n\n\t[terms](LICENSE)\n", false},
		{"- item\n\n    [terms](LICENSE)\n", true},
		{"Read\n    [terms](LICENSE)\n", true},
		{"<p>\n    <a href=\"LICENSE\">terms</a>\n</p>\n", true},
		{"[terms]: LICENSE\n", false},
		{"See [terms].\n\n[terms]: LICENSE\n", true},
		{"See [the terms][t].\n\n[t]: LICENSE\n", true},
	} {
		if got := readOwn([]byte(tc.page)).has("licence", "acme/tool", ""); got != tc.own {
			t.Errorf("%q counted as the owner's own: %v, want %v", tc.page, got, tc.own)
		}
	}
}
