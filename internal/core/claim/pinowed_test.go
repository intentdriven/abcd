package claim

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/launch"
)

// A published release's plugin catalogue pin still owed
// (iss-2612222305158750): moving the catalogue is a step of its own after the
// tag, so while the newest release the default branch dates and a tag names is
// later than the release the catalogue there names, the view and the prompt's
// block say so. The repository here is an invented one with a plugin of its own.

const (
	pinContract   = ".abcd/config/version-location.json"
	pinManifest   = ".claude-plugin/plugin.json"
	pinCatalogue  = ".claude-plugin/marketplace.json"
	pinChangelog  = "CHANGELOG.md"
	declaresPin   = `{"publishes_plugin_archive": true}`
	exampleDigest = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

// archiveSource is a catalogue source naming tag's archive of the example app.
func archiveSource(tag string) string {
	return `{"source": "archive", "url": "https://github.com/example-org/example-app/releases/download/` + tag +
		`/example-plugin-` + tag + `.zip", "sha256": "` + exampleDigest + `"}`
}

// pluginTree is the four files the read takes: contract, source as the
// plugin's catalogue source with another plugin listed before it, and a
// changelog dating each of dated, in that order.
func pluginTree(contract, source string, dated ...string) map[string]string {
	log := "# Changelog\n\n## [Unreleased]\n"
	for _, v := range dated {
		log += "\n## [" + v + "] - 2026-01-02\n\n- A change.\n"
	}
	return map[string]string{
		pinContract: contract,
		pinManifest: `{"name": "example", "repository": "https://github.com/example-org/example-app"}`,
		pinCatalogue: `{"plugins": [{"name": "other", "source": ` + archiveSource("v9.9.9") + `}, {"name": "example", "source": ` +
			source + `}]}`,
		pinChangelog: log,
	}
}

// but is files with rel holding body instead, or left out when body is "".
func but(files map[string]string, rel, body string) map[string]string {
	files[rel] = body
	if body == "" {
		delete(files, rel)
	}
	return files
}

// TestAReleaseTheCatalogueDoesNotNameIsOwedAPin: the line names both releases
// and the command, in the view and in the block; a session is told once, and
// the next session is told again.
func TestAReleaseTheCatalogueDoesNotNameIsOwedAPin(t *testing.T) {
	w := newWorld(t)
	w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.9.0"), "1.10.0", "1.9.0"))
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
	w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.9.0"), "1.10.0", "1.9.0"))
	w.tagOrigin("v1.10.0")
	p := w.clone("9+pat@users.noreply.github.com", "")
	if p.read().PinOwed == nil {
		t.Fatal("nothing is owed before the pin lands")
	}
	w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.10.0"), "1.10.0", "1.9.0"))
	p.git("fetch", "-q", "origin")
	if owed := p.read().PinOwed; owed != nil {
		t.Fatalf("a pin that landed is still owed: %+v", *owed)
	}
}

// TestAReleaseStillBeingCutDoesNotHideAnOwedPin: a release dated and not yet
// tagged is still being cut, and the tagged one before it is the one named.
func TestAReleaseStillBeingCutDoesNotHideAnOwedPin(t *testing.T) {
	w := newWorld(t)
	w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.9.0"), "1.11.0", "1.10.0", "1.9.0"))
	w.tagOrigin("v1.10.0")
	p := w.clone("9+pat@users.noreply.github.com", "")
	if owed := p.read().PinOwed; owed == nil || owed.Release != "v1.10.0" {
		t.Fatalf("the pin owed = %+v; want v1.10.0", owed)
	}
}

// TestTheNewestReleaseIsNamedHoweverTheChangelogIsOrdered: with more releases
// past the catalogue's than are asked for a tag, listed oldest first, the newest
// is still the one named.
func TestTheNewestReleaseIsNamedHoweverTheChangelogIsOrdered(t *testing.T) {
	var dated []string
	for minor := 9; minor <= 11+maxPinCandidates; minor++ {
		dated = append(dated, fmt.Sprintf("1.%d.0", minor))
	}
	newest := "v" + dated[len(dated)-1]
	w := newWorld(t)
	w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.9.0"), dated...))
	w.tagOrigin("v1.10.0")
	w.tagOrigin(newest)
	p := w.clone("9+pat@users.noreply.github.com", "")
	if owed := p.read().PinOwed; owed == nil || owed.Release != newest {
		t.Fatalf("the pin owed = %+v; want %s", owed, newest)
	}
}

// TestTheReleasesPastTheCatalogueAreTheNewestOnceEach: a heading said again takes
// no other release's place, and one at or before the catalogue's, or whose
// version no release tag may hold, is left out.
func TestTheReleasesPastTheCatalogueAreTheNewestOnceEach(t *testing.T) {
	log := "## [1234567890.0.0] - x\n## [1.9.0] - x\n## [1.11.0] - x\n## [0.1.0] - x\n## [1.12.0] - x\n" +
		strings.Repeat("## [1.12.0] - x\n", 2*maxPinCandidates) + "## [1.10.0] - x\n## [2.0.0] - x\n"
	var got []string
	for _, v := range releasesPast(context.Background(), launch.Semver{Major: 1, Minor: 9}, []byte(log)) {
		got = append(got, v.Tag())
	}
	if want := []string{"v2.0.0", "v1.12.0", "v1.11.0", "v1.10.0"}; !slices.Equal(got, want) {
		t.Fatalf("the releases past v1.9.0 = %v; want %v", got, want)
	}
}

// TestNoMoreReleasesAreAskedForThanTheCap: the oldest past it are let go, so
// what git is asked stays bounded whatever the changelog holds.
func TestNoMoreReleasesAreAskedForThanTheCap(t *testing.T) {
	var log strings.Builder
	for minor := 10; minor < 10+3*maxPinCandidates; minor++ {
		fmt.Fprintf(&log, "## [1.%d.0] - x\n", minor)
	}
	got := releasesPast(context.Background(), launch.Semver{Major: 1, Minor: 9}, []byte(log.String()))
	if len(got) != maxPinCandidates || got[0].Minor != 9+3*maxPinCandidates || got[len(got)-1].Minor != 10+2*maxPinCandidates {
		t.Fatalf("%d releases are asked for, %v; want the newest %d", len(got), got, maxPinCandidates)
	}
}

// TestAChangelogOfHeadingsIsLeftAtTheDeadline: the scan of a changelog that is
// nothing but headings ends with the read's time, so it never holds the prompt.
func TestAChangelogOfHeadingsIsLeftAtTheDeadline(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := releasesPast(ctx, launch.Semver{Major: 1, Minor: 9}, []byte("## [1.10.0] - x\n## [1.11.0] - x\n")); got != nil {
		t.Fatalf("a scan past its deadline answered %v", got)
	}
}

// TestRefsBelowATagsNameDoNotHideAnOwedPin: a listing answers a name with every
// ref below it, so the tags are looked up by name and only one that is found is
// listed; a flood of refs below a release still being cut is never read, and
// leaves the tagged release before it said.
func TestRefsBelowATagsNameDoNotHideAnOwedPin(t *testing.T) {
	w := newWorld(t)
	w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.9.0"), "1.11.0", "1.10.0", "1.9.0"))
	w.tagOrigin("v1.10.0")
	p := w.clone("9+pat@users.noreply.github.com", "")
	sha := strings.TrimSpace(p.git("rev-parse", "refs/tags/v1.10.0^{commit}"))
	var refs strings.Builder
	for i := range 600 {
		fmt.Fprintf(&refs, "create refs/tags/v1.11.0/%s%04d %s\n", strings.Repeat("a", 180), i, sha)
	}
	runGitStdin(t, p.dir, refs.String(), "update-ref", "--stdin")
	calls, _ := gitOnPath(t, 0, nil)
	calls()
	if owed := p.read().PinOwed; owed == nil || owed.Release != "v1.10.0" {
		t.Fatalf("the pin owed = %+v; want v1.10.0", owed)
	}
	for _, c := range calls() {
		if strings.Contains(c, "for-each-ref") && strings.Contains(c, "v1.11.0") {
			t.Errorf("the tag is asked for by a listing, which every ref below it answers: %s", c)
		}
	}
}

// TestATagNamedAsAReleasesRefDoesNotTagIt: git looks a missing refs/tags/v1.11.0
// up again below refs/tags, so a tag whose own name is that ref answers for a
// release still being cut; the tagged release before it is the one named.
func TestATagNamedAsAReleasesRefDoesNotTagIt(t *testing.T) {
	w := newWorld(t)
	w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.9.0"), "1.11.0", "1.10.0", "1.9.0"))
	w.tagOrigin("v1.10.0")
	w.tagOrigin("refs/tags/v1.11.0")
	p := w.clone("9+pat@users.noreply.github.com", "")
	if ref := p.git("for-each-ref", "refs/tags/refs/tags/v1.11.0"); ref == "" {
		t.Fatal("the checkout holds no tag named as the release's ref; the case is not drawn")
	}
	if owed := p.read().PinOwed; owed == nil || owed.Release != "v1.10.0" {
		t.Fatalf("the pin owed = %+v; want v1.10.0", owed)
	}
}

// TestATagThatDiffersInCaseDoesNotTagARelease: where the file system ignores
// case, git finds a tag V1.11.0 it has not packed under the name v1.11.0 too, so
// the name it stores is what counts. Elsewhere the two are plainly apart.
func TestATagThatDiffersInCaseDoesNotTagARelease(t *testing.T) {
	w := newWorld(t)
	w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.9.0"), "1.11.0", "1.10.0", "1.9.0"))
	w.tagOrigin("v1.10.0")
	p := w.clone("9+pat@users.noreply.github.com", "")
	w.tagOrigin("V1.11.0")
	p.git("fetch", "--tags", "origin") // a clone packs its refs, a fetch leaves them loose
	if ref := p.git("for-each-ref", "refs/tags/V1.11.0"); ref == "" {
		t.Fatal("the checkout holds no tag V1.11.0; the case is not drawn")
	}
	if owed := p.read().PinOwed; owed == nil || owed.Release != "v1.10.0" {
		t.Fatalf("the pin owed = %+v; want v1.10.0", owed)
	}
}

// TestATagOnlyTheStatusFetchBroughtIsRead: a checkout that fetches no tags of
// its own still holds origin's release tags from abcd status.
func TestATagOnlyTheStatusFetchBroughtIsRead(t *testing.T) {
	w := newWorld(t)
	w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.9.0"), "1.10.0", "1.9.0"))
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

// sideRelease pushes files to origin's branch name, off its default branch,
// with tags on that commit.
func (w *world) sideRelease(name string, files map[string]string, tags ...string) {
	w.t.Helper()
	w.seed.Git("checkout", "-q", "-b", "side")
	w.treeOnMain(files) // commits to the branch checked out, so main is as it was
	w.seed.Git("push", "-q", "origin", "side:refs/heads/"+name)
	sha := w.seed.Git("rev-parse", "side")
	for _, tag := range tags {
		runGit(w.t, w.bare, "tag", tag, sha)
	}
	w.seed.Git("checkout", "-q", "-f", "main")
}

// TestOnlyOriginsDefaultBranchRaisesTheLine: with no origin/HEAD, or one whose
// branch is gone, git looks the name up again among the tags, and a fetch
// writes origin's branch HEAD to it. Neither is the default branch, whatever it
// holds, so nothing is said.
func TestOnlyOriginsDefaultBranchRaisesTheLine(t *testing.T) {
	const head = "refs/remotes/origin/HEAD"
	raising := func() map[string]string { return pluginTree(declaresPin, archiveSource("v0.0.1"), "9.9.9") }
	unset := func(p *participant) { p.git("remote", "set-head", "origin", "--delete") }
	for name, draw := range map[string]func(w *world, p *participant){
		"a tag named as origin/HEAD, which is not set": func(w *world, p *participant) {
			w.sideRelease("side", raising(), head, "v9.9.9")
			p.git("fetch", "-q", "--tags", "origin")
			unset(p)
		},
		"a tag named as origin/HEAD, whose branch is gone": func(w *world, p *participant) {
			w.sideRelease("side", raising(), head, "v9.9.9")
			p.git("fetch", "-q", "--tags", "origin")
			p.git("symbolic-ref", head, "refs/remotes/origin/gone")
		},
		"origin's branch HEAD, with origin/HEAD not set": func(w *world, p *participant) {
			unset(p)
			w.sideRelease("HEAD", raising(), "v9.9.9")
			p.git("fetch", "-q", "--tags", "origin")
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.9.0"), "1.9.0"))
			p := w.clone("9+pat@users.noreply.github.com", "")
			draw(w, p)
			if log := p.git("cat-file", "blob", head+":"+pinChangelog); !strings.Contains(log, "9.9.9") {
				t.Fatalf("%s does not answer with the side branch's files; the case is not drawn:\n%s", head, log)
			}
			if owed := p.read().PinOwed; owed != nil {
				t.Fatalf("a pin is owed by what is not the default branch: %+v", *owed)
			}
		})
	}
}

// TestNoPinIsOwed: a repository that publishes no plugin archive, a catalogue
// at or past the newest release, one that names no release's archive, a release
// with no tag, a tag the changelog dates no release for, and files that do not
// read each say nothing.
func TestNoPinIsOwed(t *testing.T) {
	owing := func() map[string]string {
		return pluginTree(declaresPin, archiveSource("v1.9.0"), "1.10.0", "1.9.0")
	}
	cut := []string{"v1.10.0"}
	for name, c := range map[string]struct {
		files map[string]string
		tags  []string
	}{
		"no contract":                {but(owing(), pinContract, ""), cut},
		"publishes no archive":       {but(owing(), pinContract, `{"publishes_plugin_archive": false}`), cut},
		"declares nothing":           {but(owing(), pinContract, `{}`), cut},
		"the declaration is no bool": {but(owing(), pinContract, `{"publishes_plugin_archive": "true"}`), cut},
		"the contract does not read": {but(owing(), pinContract, `{`), cut},
		"no manifest":                {but(owing(), pinManifest, ""), cut},
		"the plugin is not listed":   {but(owing(), pinManifest, `{"name": "absent"}`), cut},
		"no catalogue":               {but(owing(), pinCatalogue, ""), cut},
		"no changelog":               {but(owing(), pinChangelog, ""), cut},
		"a catalogue too large":      {but(owing(), pinCatalogue, owing()[pinCatalogue]+strings.Repeat(" ", 300<<10)), cut},
		"the source is a path":       {pluginTree(declaresPin, `"./"`, "1.10.0"), cut},
		"the catalogue is current":   {pluginTree(declaresPin, archiveSource("v1.10.0"), "1.10.0", "1.9.0"), []string{"v1.9.0", "v1.10.0"}},
		"the catalogue is ahead":     {pluginTree(declaresPin, archiveSource("v1.11.0"), "1.10.0"), cut},
		"no tag":                     {owing(), nil},
		"a tag that dates nothing":   {owing(), []string{"v9.9.9", "v1.9.0"}},
		"a tag that only ends so":    {owing(), []string{"x/v1.10.0", "v1.10.0-rc.1", "v1.10.0/x"}},
		"a tag named as the ref is":  {owing(), []string{"refs/tags/v1.10.0", ReleaseTagsTracking + "v1.10.0"}},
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
	t.Run("no origin/HEAD", func(t *testing.T) {
		w := newWorld(t)
		w.treeOnMain(owing())
		w.tagOrigin("v1.10.0")
		p := w.clone("9+pat@users.noreply.github.com", "")
		p.git("remote", "set-head", "origin", "--delete")
		if owed := p.read().PinOwed; owed != nil {
			t.Fatalf("a pin is owed with no default branch known: %+v", *owed)
		}
	})
}

// TestARepositoryThatPublishesNothingPaysOneRead: the prompt reads this in every
// repository, so one that declares no plugin archive is asked for its contract
// and nothing more, whatever else it holds.
func TestARepositoryThatPublishesNothingPaysOneRead(t *testing.T) {
	w := newWorld(t)
	w.treeOnMain(but(pluginTree(declaresPin, archiveSource("v1.9.0"), "1.10.0"), pinContract, `{}`))
	p := w.clone("9+pat@users.noreply.github.com", "")
	calls, _ := gitOnPath(t, 0, nil)
	calls()
	p.read()
	var asked []string
	for _, c := range calls() {
		if strings.Contains(c, "refs/remotes/origin/HEAD:") {
			asked = append(asked, c)
		}
	}
	if len(asked) != 1 || !strings.HasSuffix(asked[0], ":"+pinContract) {
		t.Fatalf("the default branch was asked for:\n%s\nwant the contract alone", strings.Join(asked, "\n"))
	}
}

// TestASlowPinReadCostsOnlyItsOwnLine: a git that hangs on this read is ended on
// the read's own share of the prompt's deadline, so the block still carries the
// announcement beside it; the line, never marked shown, comes at a later prompt.
func TestASlowPinReadCostsOnlyItsOwnLine(t *testing.T) {
	w := newWorld(t)
	w.treeOnMain(pluginTree(declaresPin, archiveSource("v1.9.0"), "1.10.0", "1.9.0"))
	w.tagOrigin("v1.10.0")
	maya := w.clone("5+maya@users.noreply.github.com", "")
	pat := w.clone("9+pat@users.noreply.github.com", "")
	maya.announceAs("merging", "#1012")
	pat.status(nil)
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not on PATH")
	}
	bin := t.TempDir()
	hang := filepath.Join(bin, "hang")
	script := "#!/bin/sh\ncase \"$*\" in\n*HEAD:" + pinContract + ") if [ -e '" + hang + "' ]; then exec sleep 600; fi ;;\nesac\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hang, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	got := pat.sessionNotes("one")
	if !strings.Contains(got, "merging #1012") || strings.Contains(got, "launch pin") {
		t.Fatalf("the block beside a hung pin read:\n%s\nwant the announcement, and no pin line", got)
	}
	if err := os.Remove(hang); err != nil {
		t.Fatal(err)
	}
	if got := pat.sessionNotes("one"); !strings.Contains(got, "`abcd launch pin --tag v1.10.0`") {
		t.Fatalf("the next prompt:\n%s\nwant the pin line the hung read lost", got)
	}
}
