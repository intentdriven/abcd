package ahoy

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// The plan screen lists what a yes writes, and a yes writes what it lists
// (iss-2612301119044112).

// sheetPrompter answers setup from an answers file: off a terminal, the plan
// screen put to it, and a question it holds no answer for recorded as one the
// run stopped on.
type sheetPrompter struct {
	sheet    map[string]string
	plans    []SetupPlan
	unsigned []string
}

func (p *sheetPrompter) Plan(sp SetupPlan) (PlanChoice, bool) {
	p.plans = append(p.plans, sp)
	c, _ := PlanChoiceOf(p.sheet[PlanQuestionID])
	return c, true
}
func (p *sheetPrompter) SheetAnswer(id string) (string, bool) {
	v, ok := p.sheet[id]
	return v, ok
}
func (p *sheetPrompter) Confirm(q string) bool {
	id := setupConfirmID(q)
	v, ok := p.sheet[id]
	if !ok {
		p.unsigned = append(p.unsigned, id)
	}
	return v == "yes"
}
func (p *sheetPrompter) Prompt(key string, _ []string, _ string) string {
	v, ok := p.sheet[key]
	if !ok {
		p.unsigned = append(p.unsigned, key)
	}
	return v
}
func (p *sheetPrompter) AtTerminal() bool { return false }

// planRepo is a repository with a forge origin holding files.
func planRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	r := gittest.NewRepo(t)
	r.Git("remote", "add", "origin", "https://github.com/owner/repo.git")
	for rel, body := range files {
		writeFixture(t, r.Root(), rel, body, 0o644)
	}
	return r.Root()
}

// publicProject is a project declared public, with everything the README
// parts are read from.
func publicProject() map[string]string {
	return map[string]string{
		"LICENSE":                  "MIT License\n\nCopyright\n",
		"CHANGELOG.md":             "# Changelog\n",
		".github/workflows/ci.yml": "on: push\n",
		".abcd/config.json":        `{"repo":{"visibility":"public"}}`,
	}
}

func proceed(t *testing.T, repo string, opts InstallOptions) (SetupPlan, InstallResult) {
	t.Helper()
	p := &planPrompter{choice: PlanProceed}
	res, err := Install(repo, opts, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.plans) != 1 {
		t.Fatalf("the plan was put %d times; status %q notes %q", len(p.plans), res.Status, res.Notes)
	}
	return p.plans[0], res
}

// planValueOf is the value the plan lists for the default key, and whether it
// lists that default at all.
func planValueOf(p SetupPlan, key string) (string, bool) {
	for _, d := range p.Defaults {
		if d.Key == key {
			return d.Value, true
		}
	}
	return "", false
}

func planItems(p SetupPlan) string {
	var items []string
	for _, g := range p.Changes {
		items = append(items, g.Items...)
	}
	return strings.Join(items, "\n")
}

// readmePartsIn is the names of the parts README.md in repo holds.
func readmePartsIn(t *testing.T, repo string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repo, readmeFileName))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range parseReadmeParts(data).parts {
		names = append(names, p.Name)
	}
	slices.Sort(names)
	return names
}

var readmePartPlanWords = map[string]string{
	"release-badge": "the release badge",
	"build-badge":   "the build badge",
	"abcd-badge":    "the managed-with-abcd badge",
	"licence":       "the licence line",
	"links":         "the links",
	"contents":      "the table of contents",
}

// wantPlanNamesWritten fails unless the plan's README value names, before its
// first semicolon, exactly the parts written.
func wantPlanNamesWritten(t *testing.T, plan SetupPlan, written []string) {
	t.Helper()
	value, ok := planValueOf(plan, ReadmePromptKey)
	if !ok {
		t.Fatalf("the plan lists no README default, and the run wrote %v", written)
	}
	said, _, _ := strings.Cut(value, ";")
	for name, words := range readmePartPlanWords {
		if strings.Contains(said, words) != slices.Contains(written, name) {
			t.Errorf("the plan says %q; the run wrote %v, so %q is wrong", value, written, words)
		}
	}
}

// TestPlanShowsTheReadmePartsProceedWrites: in a project declared public the
// release and build badges are on by default, so the plan names them beside
// the licence line and the links.
func TestPlanShowsTheReadmePartsProceedWrites(t *testing.T) {
	setupHermetic(t)
	repo := planRepo(t, publicProject())
	plan, _ := proceed(t, repo, planOpts())
	written := readmePartsIn(t, repo)
	if !slices.Equal(written, []string{"build-badge", "licence", "links", "release-badge"}) {
		t.Fatalf("wrote %v, want the two badges, the licence line and the links", written)
	}
	wantPlanNamesWritten(t, plan, written)
}

// TestPlanNamesOnlyTheReadmePartsItWrites: a part with nothing to be read
// from is not listed as written.
func TestPlanNamesOnlyTheReadmePartsItWrites(t *testing.T) {
	setupHermetic(t)
	repo := planRepo(t, map[string]string{"CHANGELOG.md": "# Changelog\n"})
	plan, _ := proceed(t, repo, planOpts())
	written := readmePartsIn(t, repo)
	if !slices.Equal(written, []string{"links"}) {
		t.Fatalf("wrote %v, want the links alone", written)
	}
	wantPlanNamesWritten(t, plan, written)
}

// TestPlanShowsTheFlagsValueNotTheDefault: a value a flag gives is what the
// plan lists, since it is what the run writes.
func TestPlanShowsTheFlagsValueNotTheDefault(t *testing.T) {
	setupHermetic(t)
	repo := planRepo(t, map[string]string{"LICENSE": "MIT License\n", "CHANGELOG.md": "# C\n"})
	opts := planOpts()
	opts.ReadmeParts = "licence"
	opts.ValueOverrides = map[string]string{"visibility": "public", "docs_target": "agents_md"}
	plan, _ := proceed(t, repo, opts)
	for key, want := range map[string]string{"visibility": "public", "docs_target": "agents_md"} {
		if v, ok := planValueOf(plan, key); !ok || !strings.HasPrefix(v, want) {
			t.Errorf("the plan says %q for %s, and the run writes %q", v, key, want)
		}
	}
	written := readmePartsIn(t, repo)
	if !slices.Equal(written, []string{"licence"}) {
		t.Fatalf("wrote %v, want the licence line alone", written)
	}
	wantPlanNamesWritten(t, plan, written)
}

// TestPlanLeavesOutWhatNothingWrites: a default the run writes nothing for is
// not listed. A project whose records are kept out of git gets no
// documentation check file, and with no copy of abcd to link and none to
// download nothing is put on the PATH.
func TestPlanLeavesOutWhatNothingWrites(t *testing.T) {
	setupHermetic(t)
	coldCache(t)
	repo := planRepo(t, publicProject())
	plan, res := proceed(t, repo, planOpts())
	if _, err := os.Stat(filepath.Join(repo, ".abcd", "docs-lint.json")); err == nil {
		t.Fatalf("the fixture wrote the documentation check's file; writes %v", res.Writes)
	}
	if v, ok := planValueOf(plan, emDashPromptKey); ok {
		t.Errorf("the plan lists %q for the em dash rule, and no file takes it", v)
	}
	if !slices.Contains(res.writeKinds, writeCommandEntry) && strings.Contains(planItems(plan), "abcd is not on PATH") {
		t.Errorf("the run wrote no command entry, yet the plan shows the gap \"abcd is not on PATH\" as a change:\n%s", planItems(plan))
	}
}

// TestPlanSaysPluginForAPluginRepository: a repository carrying a plugin
// manifest is declared a plugin, not the default application.
func TestPlanSaysPluginForAPluginRepository(t *testing.T) {
	setupHermetic(t)
	repo := planRepo(t, map[string]string{pluginManifestRelPath: `{"name":"x"}`})
	plan, _ := proceed(t, repo, planOpts())
	if v, ok := planValueOf(plan, artefactKindKey); !ok || v != "plugin" {
		t.Errorf("the plan says %q (listed %v), and the run declares a plugin", v, ok)
	}
}

// TestPlanListsTheDeepScanItWrites: on a first setup with the scanner on the
// PATH the run records the deep scan's answer, so the plan lists it.
func TestPlanListsTheDeepScanItWrites(t *testing.T) {
	setupHermetic(t)
	bin := t.TempDir()
	writeFixture(t, bin, "trufflehog", "#!/bin/sh\nexit 0\n", 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	repo := planRepo(t, nil)
	plan, _ := proceed(t, repo, planOpts())
	cfg, err := readConfig(repo)
	if err != nil {
		t.Fatal(err)
	}
	if _, written := boolVal(subMap(cfg, "scan"), "deep"); !written {
		t.Fatal("the fixture recorded no deep scan answer")
	}
	if v, ok := planValueOf(plan, "scan_deep"); !ok || v != "off" {
		t.Errorf("the run recorded the deep scan off; the plan says %q (listed %v)", v, ok)
	}
}

// TestProceedFromAFileWritesWhatThePlanShows: a file that answers the plan
// with proceed and nothing else takes every default the plan lists, and the
// plan lists nothing that only a person at a terminal is asked.
func TestProceedFromAFileWritesWhatThePlanShows(t *testing.T) {
	setupHermetic(t)
	repo := planRepo(t, publicProject())
	config := filepath.Join(repo, ".abcd", "config.json")
	if err := os.WriteFile(config, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := &sheetPrompter{sheet: map[string]string{PlanQuestionID: "proceed"}}
	res, err := Install(repo, planOpts(), p)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range p.unsigned {
		if id != HooksArmGapID && id != StatusLineOfferGapID {
			t.Errorf("proceed from a file still asked %q", id)
		}
	}
	plan := p.plans[0]
	for _, key := range []string{OracleRoutingMachineGapID, OracleRoutingRepoGapID} {
		if _, ok := planValueOf(plan, key); !ok {
			t.Errorf("the plan lists no default for %s", key)
		}
	}
	for _, key := range []string{ReadmePromptKey, DrainRuleOfferGapID} {
		if v, ok := planValueOf(plan, key); ok {
			t.Errorf("the plan lists %q for %s, which no file answers", v, key)
		}
	}
	if !slices.Contains(res.writeKinds, writeRouting) {
		t.Errorf("the routing tables the plan lists were not written: %v", res.Writes)
	}
	if slices.Contains(res.writeKinds, writeDrainRule) || len(readmePartsIn(t, repo)) != 0 {
		t.Errorf("wrote what the plan does not list: %v", res.Writes)
	}
	cfg, err := readConfig(repo)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := stringVal(subMap(cfg, "repo"), "visibility"); v != "private" {
		t.Errorf("visibility = %q, want the listed default", v)
	}
	if v, _ := stringVal(subMap(cfg, "docs"), "target"); v != docsTargetDefault {
		t.Errorf("docs target = %q, want the listed default", v)
	}
}

// TestAFilesOwnValueStandsUnderProceed: a value the file gives is what the
// plan lists and what is written, and an offer it answers no is not listed.
func TestAFilesOwnValueStandsUnderProceed(t *testing.T) {
	setupHermetic(t)
	repo := planRepo(t, nil)
	p := &sheetPrompter{sheet: map[string]string{
		PlanQuestionID: "proceed", "visibility": "public", OracleRoutingRepoGapID: "no",
	}}
	if _, err := Install(repo, planOpts(), p); err != nil {
		t.Fatal(err)
	}
	if v, _ := planValueOf(p.plans[0], "visibility"); !strings.HasPrefix(v, "public") {
		t.Errorf("the plan says %q, and the file says public", v)
	}
	if v, ok := planValueOf(p.plans[0], OracleRoutingRepoGapID); ok {
		t.Errorf("the plan lists %q for a table the file declines", v)
	}
	cfg, err := readConfig(repo)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := stringVal(subMap(cfg, "repo"), "visibility"); v != "public" {
		t.Errorf("visibility = %q, want the file's public", v)
	}
}

// The report's needs-you list describes the repository as the run left it.

// TestAFinishedRunLeavesNothingTheRunDid: a run with nothing left to do lists
// nothing under needs you, and in particular no step it has just done.
func TestAFinishedRunLeavesNothingTheRunDid(t *testing.T) {
	setupHermetic(t)
	repo := gitRepo(t)
	settle(t, repo)
	res, err := Install(repo, installOpts(), RefusingPrompter{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != "clean" || len(res.Writes) == 0 {
		t.Fatalf("status %q remaining %v writes %v", res.Status, res.Remaining, res.Writes)
	}
	if len(res.Report.NeedsYou) != 0 {
		t.Errorf("a finished run lists as needing the person: %+v", res.Report.NeedsYou)
	}
}

// TestOptionalOffersPassedOverAreNotLeft: the optional offers a run did not
// take stay under optional_skipped, never under needs you.
func TestOptionalOffersPassedOverAreNotLeft(t *testing.T) {
	setupHermetic(t)
	binOnPath(t)
	repo := planRepo(t, nil)
	res, err := Install(repo, installOpts(), RefusingPrompter{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(res.OptionalSkipped, ReadmeOfferGapID) {
		t.Fatalf("optional_skipped = %v", res.OptionalSkipped)
	}
	for _, s := range res.Report.NeedsYou {
		for _, id := range res.OptionalSkipped {
			if id != HooksArmGapID && s.Step == optionalSkippedHelp[id].Action {
				t.Errorf("an offer passed over is listed as left: %q", s.Step)
			}
		}
	}
}

// TestARunWithSomethingLeftIsNotClean: any step under needs you keeps the run
// from being reported clean.
func TestARunWithSomethingLeftIsNotClean(t *testing.T) {
	setupHermetic(t)
	t.Setenv("SHELL", "")
	repo := gitRepo(t)
	_, res := proceed(t, repo, planOpts())
	if len(res.Report.NeedsYou) == 0 {
		t.Fatalf("the fixture left nothing: %q", res.Notes)
	}
	if res.Status == "clean" || res.Status == "already_up_to_date" {
		t.Errorf("status %q with something left: %+v", res.Status, res.Report.NeedsYou)
	}
	if res.Headline != statusHeadline["partial"] {
		t.Errorf("headline %q", res.Headline)
	}
}
