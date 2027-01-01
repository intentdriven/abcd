package lifeboat

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// packedWith is a copy of the packed fixture carrying the files added, resealed.
func packedWith(t *testing.T, packed string, added map[string]string) string {
	t.Helper()
	lifeboat := filepath.Join(t.TempDir(), "lifeboat")
	copyTree(t, packed, lifeboat)
	for rel, content := range added {
		mustWrite(t, filepath.Join(lifeboat, filepath.FromSlash(rel)), []byte(content))
	}
	reseal(t, lifeboat)
	return lifeboat
}

// A record folder takes only a file its readers take for a record, and a
// decision under any Markdown name a record can have. Every other file is
// counted as unmapped and named, and none is written.
func TestEmbarkWritesOnlyRecordNames(t *testing.T) {
	left := []string{
		"activity/issues/open/notes.md",
		"activity/issues/open/iss-x.md",
		"rescue/intents/drafts/README.md",
		"rescue/intents/AGENTS.md",
		"rescue/specs/open/CLAUDE.md",
		"rescue/specs/open/spc-1.txt",
		"docs/adrs/AGENTS.md",
		"docs/adrs/AGENTS.override.md",
		"docs/adrs/CLAUDE.md",
		"docs/adrs/claude.local.md",
		"docs/adrs/Gemini.md",
		"docs/adrs/.cursorrules",
		"docs/adrs/settings.json",
		"docs/adrs/AGENT.md",
		"docs/adrs/QWEN.md",
		"docs/adrs/QWEN.local.md",
		"docs/adrs/CRUSH.md",
		"docs/adrs/crush.local.md",
		"docs/adrs/WARP.md",
		"docs/adrs/AGE\u200cNT.md",
		"docs/adrs/.hidden.md",
		"docs/adrs/\u200c.unseen.md",
		"docs/adrs/.gitignore",
		"activity/issues/open/.gitignore",
		"rescue/intents/drafts/.gitignore",
		"rescue/specs/open/.gitignore",
		"rescue/decisions/.gitignore",
		"rescue/decisions/dcn-notes.md",
		"retrospectives/v1.0.0/.gitignore",
		decisionLogLifeboatDir + "/.gitignore",
	}
	landing := []string{
		"docs/adrs/README.md",
		"docs/adrs/use-postgres.md",
		"docs/adrs/ADR-007-queues.md",
		"docs/adrs/20200926-use-log4brains.markdown",
		"docs/adrs/Agents and their limits.md",
		"docs/adrs/queues\ufe0f.md",
	}
	added := map[string]string{}
	for _, rel := range append(append([]string{}, left...), landing...) {
		added[rel] = "# " + path.Base(rel) + "\n"
	}
	lifeboat := packedWith(t, packSource(t, embarkableSourceFixture(t)), added)
	target := t.TempDir()

	res, err := EmbarkFrom(lifeboat, target)
	if err != nil {
		t.Fatalf("EmbarkFrom: %v", err)
	}
	unmapped := map[string]bool{}
	for _, ig := range res.Ignored {
		if ig.Reason == IgnoredUnmapped {
			unmapped[ig.LifeboatPath] = true
		}
	}
	written := targetFiles(t, target)
	for _, rel := range left {
		if !unmapped[rel] {
			t.Errorf("%s is not reported as unmapped", rel)
		}
		for _, f := range written {
			if strings.HasPrefix(f, ".abcd/") && path.Base(f) == path.Base(rel) && path.Base(rel) != "README.md" {
				t.Errorf("%s was written as %s", rel, f)
			}
		}
	}
	for _, rel := range landing {
		dest := filepath.Join(target, ".abcd", "development", "decisions", "adrs", path.Base(rel))
		if _, err := os.Stat(dest); err != nil {
			t.Errorf("%s did not land: %v", rel, err)
		}
	}
}

// An incoming decision that carries the drain's rule fields is named in one
// line, by the probe and by the write, and lands. The line says whether it
// arrives accepted, and those that do are named first.
func TestEmbarkSaysAnIncomingDecisionCarriesTheDrainRule(t *testing.T) {
	const adrs = ".abcd/development/decisions/adrs/"
	const proposed, dest = adrs + "0008-proposed.md", adrs + "0009-drain.md"
	record := func(id, status string) string {
		return "---\nid: " + id + "\nstatus: " + status + "\ndrain_categories: [bug]\ndrain_severities: [minor]\n" +
			"drain_security: handback\ndrain_remedy: required\n---\n# The drain rule\n"
	}
	lifeboat := packedWith(t, packSource(t, embarkableSourceFixture(t)), map[string]string{
		"docs/adrs/0008-proposed.md": record("adr-8", "proposed"),
		"docs/adrs/0009-drain.md":    record("adr-9", "accepted"),
	})
	target := t.TempDir()

	plan, err := EmbarkProbe(lifeboat, target)
	if err != nil {
		t.Fatalf("EmbarkProbe: %v", err)
	}
	res, err := EmbarkFrom(lifeboat, target)
	if err != nil {
		t.Fatalf("EmbarkFrom: %v", err)
	}
	for name, v := range map[string]any{"probe": plan, "from": res} {
		raw, err := json.Marshal(v)
		if err != nil || !strings.Contains(string(raw), `"drain_rules":["`+dest+`","`+proposed+`"]`) {
			t.Errorf("%s --json drain_rules missing (%v): %s", name, err, raw)
		}
	}
	want := "drain rule: " + strconv.Quote(dest) + " carries the drain's rule fields and arrives accepted: " +
		"a drain in the target uses it from now on, and refuses to run while two accepted records carry the fields\n" +
		"drain rule: " + strconv.Quote(proposed) + " carries the drain's rule fields and does not arrive accepted: " +
		"a drain in the target reads its rule from the file as soon as its status is accepted, committed or not, " +
		"and refuses to run while two accepted records carry the fields\n"
	for name, out := range map[string]string{"probe": plan.Render(), "from": res.Render()} {
		if !strings.HasPrefix(out, want) || strings.Count(out, "drain rule: ") != 2 {
			t.Errorf("%s render does not open with the two drain notices:\nwant %q\ngot  %s", name, want, out)
		}
	}
	if _, err := os.Stat(filepath.Join(target, dest)); err != nil {
		t.Errorf("the record did not land: %v", err)
	}
	again, err := EmbarkProbe(lifeboat, target)
	if err != nil || len(again.DrainRules) != 0 {
		t.Errorf("a record already held is not incoming: %v, %v", again.DrainRules, err)
	}
}

// One shared number names the first five files, quoted, and counts the rest.
func TestEmbarkNamesTheFirstFiveFilesUnderOneNumber(t *testing.T) {
	const adrs = ".abcd/development/decisions/adrs/"
	lifeboat := packSource(t, embarkableSourceFixture(t))
	target := t.TempDir()
	for _, slug := range []string{"a; b", "c", "d", "e", "f", "g", "h"} {
		mustWrite(t, filepath.Join(target, filepath.FromSlash(adrs+"0002-"+slug+".md")), idRecord(""))
	}
	plan, err := EmbarkProbe(lifeboat, target)
	if err != nil || len(plan.SharedIDs) != 1 {
		t.Fatalf("EmbarkProbe: err %v, shared %+v", err, plan.SharedIDs)
	}
	want := "adr-2 already stands in the target as " +
		strconv.Quote(adrs+"0002-a; b.md") + " and " + strconv.Quote(adrs+"0002-c.md") + " and " +
		strconv.Quote(adrs+"0002-d.md") + " and " + strconv.Quote(adrs+"0002-e.md") + " and " +
		strconv.Quote(adrs+"0002-f.md") + " and 2 more"
	if got := plan.SharedIDs[0].Detail; got != want {
		t.Errorf("detail = %s\nwant     %s", got, want)
	}
}

// The text names the first five drain records and unmapped files and counts the
// rest, with what shows as nothing masked; --json lists every one.
func TestEmbarkCountsTheLinesPastTheFirstFive(t *testing.T) {
	added := map[string]string{}
	for i := range 7 {
		n := strconv.Itoa(i + 1)
		status := "proposed"
		if n == "7" {
			status = "accepted"
		}
		added["docs/adrs/001"+n+"-drain.md"] = "---\nstatus: " + status + "\ndrain_remedy: required\n---\n# Rule " + n + "\n"
		added["activity/issues/open/note-"+n+".md"] = "# note\n"
	}
	added["activity/issues/open/a\u034f.md"] = "# note\n"
	lifeboat := packedWith(t, packSource(t, embarkableSourceFixture(t)), added)
	plan, err := EmbarkProbe(lifeboat, t.TempDir())
	if err != nil {
		t.Fatalf("EmbarkProbe: %v", err)
	}
	res, err := EmbarkFrom(lifeboat, t.TempDir())
	if err != nil {
		t.Fatalf("EmbarkFrom: %v", err)
	}
	unmapped := 0
	for _, ig := range res.Ignored {
		if ig.Reason == IgnoredUnmapped {
			unmapped++
		}
	}
	if len(res.DrainRules) != 7 || unmapped != 8 {
		t.Fatalf("--json carries %d drain records and %d unmapped, want 7 and 8", len(res.DrainRules), unmapped)
	}
	for name, out := range map[string]string{"probe": plan.Render(), "from": res.Render()} {
		if got := strings.Count(out, "drain rule: "); got != 6 {
			t.Errorf("%s: %d drain lines, want five and the count:\n%s", name, got, out)
		}
		if got := strings.Count(out, "not embarked, unmapped: "); got != 6 {
			t.Errorf("%s: %d unmapped lines, want five and the count:\n%s", name, got, out)
		}
		for _, want := range []string{
			`0017-drain.md" carries the drain's rule fields and arrives accepted`,
			"drain rule: and 2 more carry the drain's rule fields (--json lists every one)",
			"not embarked, unmapped: and 3 more (--json lists every one)",
			`not embarked, unmapped: "activity/issues/open/a?.md"`,
		} {
			if !strings.Contains(out, want) {
				t.Errorf("%s render lacks %q:\n%s", name, want, out)
			}
		}
	}
}
