package claim

import (
	"strings"
	"testing"
)

// A published release's plugin catalogue pin still owed
// (iss-2612222305158750): moving the catalogue is a step of its own after the
// tag, so while the newest release tag on the default branch is later than the
// release the catalogue there names, the view and the prompt's block say so.
// The repository here is an invented one with a plugin of its own.

const (
	pinContract   = ".abcd/config/version-location.json"
	pinManifest   = ".claude-plugin/plugin.json"
	pinCatalogue  = ".claude-plugin/marketplace.json"
	declaresPin   = `{"publishes_plugin_archive": true}`
	exampleDigest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

// archiveSource is a catalogue source naming tag's archive of the example app.
func archiveSource(tag string) string {
	return `{"source": "archive", "url": "https://github.com/example-org/example-app/releases/download/` + tag +
		`/example-plugin-` + tag + `.zip", "sha256": "` + exampleDigest + `"}`
}

// pluginTree is the three files the read takes, with source as the plugin's
// catalogue source and another plugin listed before it.
func pluginTree(contract, source string) map[string]string {
	return map[string]string{
		pinContract: contract,
		pinManifest: `{"name": "example", "repository": "https://github.com/example-org/example-app"}`,
		pinCatalogue: `{"plugins": [{"name": "other", "source": ` + archiveSource("v9.9.9") + `}, {"name": "example", "source": ` +
			source + `}]}`,
	}
}

// TestAReleaseTheCatalogueDoesNotNameIsOwedAPin: the line names both releases
// and the command, in the view and in the block; a session is told once, and
// the next session is told again.
func TestAReleaseTheCatalogueDoesNotNameIsOwedAPin(t *testing.T) {
	w := newWorld(t)
	w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.9.0")))
	w.tagOrigin("v1.9.0")
	w.tagOrigin("v1.10.0")
	p := w.clone("9+pat@users.noreply.github.com", "")
	owed := p.read().PinOwed
	if owed == nil || owed.Release != "v1.10.0" || owed.Names != "v1.9.0" {
		t.Fatalf("the pin owed = %+v; want v1.10.0 over v1.9.0", owed)
	}
	line := owed.Line()
	for _, want := range []string{"v1.10.0 is tagged", "still names v1.9.0", "`abcd launch pin --tag v1.10.0`"} {
		if !strings.Contains(line, want) {
			t.Errorf("the line %q lacks %q", line, want)
		}
	}
	if got := p.sessionNotes("one"); !strings.Contains(got, "- "+line+"\n") {
		t.Fatalf("the block:\n%s\nlacks the line %q", got, line)
	}
	if got := p.sessionNotes("one"); strings.Contains(got, line) {
		t.Fatalf("the same session is told twice:\n%s", got)
	}
	if got := p.sessionNotes("two"); !strings.Contains(got, line) {
		t.Fatalf("a new session is not told:\n%s", got)
	}
}

// TestALandedPinClearsTheLine: once the default branch as fetched names the
// newest release, nothing is owed.
func TestALandedPinClearsTheLine(t *testing.T) {
	w := newWorld(t)
	w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.9.0")))
	w.tagOrigin("v1.10.0")
	p := w.clone("9+pat@users.noreply.github.com", "")
	if p.read().PinOwed == nil {
		t.Fatal("nothing is owed before the pin lands")
	}
	w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.10.0")))
	p.git("fetch", "-q", "origin")
	if owed := p.read().PinOwed; owed != nil {
		t.Fatalf("a pin that landed is still owed: %+v", *owed)
	}
}

// TestATagOnlyTheStatusFetchBroughtIsRead: a checkout that fetches no tags of
// its own still holds origin's release tags from abcd status.
func TestATagOnlyTheStatusFetchBroughtIsRead(t *testing.T) {
	w := newWorld(t)
	w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.9.0")))
	p := w.clone("9+pat@users.noreply.github.com", "")
	p.git("config", "remote.origin.tagOpt", "--no-tags")
	w.tagOrigin("v1.10.0")
	p.status(nil)
	if tags := p.git("tag"); tags != "" {
		t.Fatalf("the checkout holds tags of its own: %q", tags)
	}
	if owed := p.read().PinOwed; owed == nil || owed.Release != "v1.10.0" {
		t.Fatalf("the pin owed = %+v; want v1.10.0", owed)
	}
}

// TestNoPinIsOwed: a repository that publishes no plugin archive, a catalogue
// at or past the newest tag, one that names no release's archive, a tag that is
// no release or is not on the default branch, and files that do not read each
// say nothing.
func TestNoPinIsOwed(t *testing.T) {
	behind := archiveSource("v1.9.0")
	for name, c := range map[string]struct {
		files map[string]string
		tags  []string
	}{
		"no contract":                {map[string]string{pinManifest: `{"name": "example"}`, pinCatalogue: pluginTree("", behind)[pinCatalogue]}, []string{"v1.10.0"}},
		"publishes no archive":       {pluginTree(`{"publishes_plugin_archive": false}`, behind), []string{"v1.10.0"}},
		"declares nothing":           {pluginTree(`{}`, behind), []string{"v1.10.0"}},
		"the declaration is no bool": {pluginTree(`{"publishes_plugin_archive": "true"}`, behind), []string{"v1.10.0"}},
		"the contract does not read": {pluginTree(`{`, behind), []string{"v1.10.0"}},
		"the catalogue is current":   {pluginTree(declaresPin, archiveSource("v1.10.0")), []string{"v1.9.0", "v1.10.0"}},
		"the catalogue is ahead":     {pluginTree(declaresPin, archiveSource("v1.11.0")), []string{"v1.10.0"}},
		"the source is a path":       {pluginTree(declaresPin, `"./"`), []string{"v1.10.0"}},
		"the plugin is not listed":   {map[string]string{pinContract: declaresPin, pinManifest: `{"name": "absent"}`, pinCatalogue: pluginTree("", behind)[pinCatalogue]}, []string{"v1.10.0"}},
		"no tag":                     {pluginTree(declaresPin, behind), nil},
		"a tag that is no release":   {pluginTree(declaresPin, behind), []string{"v2.0.0-rc.1", "v2", "nightly"}},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.treeOnMain(c.files)
			for _, tag := range c.tags {
				w.tagOrigin(tag)
			}
			p := w.clone("9+pat@users.noreply.github.com", "")
			if owed := p.read().PinOwed; owed != nil {
				t.Fatalf("a pin is owed: %+v", *owed)
			}
		})
	}
	t.Run("a tag off the default branch", func(t *testing.T) {
		w := newWorld(t)
		w.treeOnMain(pluginTree(declaresPin, behind))
		p := w.clone("9+pat@users.noreply.github.com", "")
		p.git("commit", "-q", "--allow-empty", "-m", "mine")
		p.git("tag", "v1.10.0")
		if owed := p.read().PinOwed; owed != nil {
			t.Fatalf("a tag of the checkout's own is read as a release: %+v", *owed)
		}
	})
}
