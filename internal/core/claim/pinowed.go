package claim

import (
	"context"
	"fmt"
	"strings"

	"github.com/intentdriven/abcd/internal/core/launch"
)

// A release whose plugin catalogue pin is still owed (iss-2612222305158750). In
// a repository that publishes a plugin archive, the catalogue moves to a new
// release on a change of its own, after the tag (`abcd launch pin`), and a cut
// called done at the tag leaves every install and update on the previous
// release with nothing saying so. The two facts that show it are already on
// disk in any checkout that has fetched: the newest release tag on the default
// branch, and the release the catalogue on that branch names. So the view and
// the prompt's block compare them, and touch no network.

// maxPinFile caps each of the three files the read takes, and maxPinTags the
// listing of release tags.
const (
	maxPinFile = 1 << 20
	maxPinTags = 1 << 20
)

// PinOwed is a release tagged on the default branch that the plugin catalogue
// there does not name yet: the release's tag, and the older one the catalogue
// names. Both are composed from parsed numbers, never a file's or a ref's text.
type PinOwed struct {
	Release, Names string
	session        string
}

// Line is how the verb and the block say it.
func (p PinOwed) Line() string {
	return fmt.Sprintf("%s is tagged, but the plugin catalogue on the default branch, as last fetched here, still names %s, "+
		"so plugin installs and updates still get %s: once the release is published, run `abcd launch pin --tag %s` and land the change, "+
		"unless an open pull request already moves it", p.Release, p.Names, p.Names, p.Release)
}

// key is the marker the block keeps the line shown by: once per session for a
// release and what the catalogue names, so every new session is told while it
// stands.
func (p PinOwed) key() string {
	return hashedKey("pin-owed\x00" + p.session + "\x00" + p.Release + "\x00" + p.Names)
}

// readPinOwed compares the two at origin's default branch as this checkout last
// fetched it, never in the working tree, where another branch's catalogue would
// answer. It is nil when nothing is owed and when there is nothing to compare: a
// repository that publishes no plugin archive (which costs one git call), no
// origin/HEAD, a catalogue that names no release's archive, or a file that does
// not read. Only a tag the default branch holds counts, so neither a tag of the
// person's own on a branch nor one of another line is read as a release here.
func readPinOwed(ctx context.Context, root string, o Options) *PinOwed {
	const ref = "refs/remotes/" + Remote + "/HEAD"
	var files [3][]byte
	for i, rel := range []string{launch.VersionLocationFile, launch.PluginManifestFile, launch.CatalogFile} {
		data, err := storedGitCtx(ctx, root, maxPinFile, "cat-file", "blob", ref+":"+rel)
		if err != nil {
			return nil
		}
		files[i] = []byte(data)
	}
	names, ok := launch.CataloguedRelease(files[0], files[1], files[2])
	if !ok {
		return nil
	}
	// The checkout's own tags, which any fetch brings, and origin's release tags
	// as `abcd status` last fetched them: whichever is newer is what is known.
	listed, err := storedGitCtx(ctx, root, maxPinTags, "for-each-ref", "--merged="+ref, "--format=%(refname)", "refs/tags/v*", ReleaseTagsTracking)
	if err != nil {
		return nil
	}
	newest := names
	for _, name := range strings.Fields(listed) {
		v, err := launch.ParseReleaseTag(name[strings.LastIndexByte(name, '/')+1:])
		if err == nil && launch.CoreGreater(v, newest) {
			newest = v
		}
	}
	if newest == names {
		return nil
	}
	return &PinOwed{Release: newest.Tag(), Names: names.Tag(), session: o.Session}
}
