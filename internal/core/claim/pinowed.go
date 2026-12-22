package claim

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// A release whose plugin catalogue pin is still owed (iss-2612222305158750). In
// a repository that publishes a plugin archive, the catalogue moves to a new
// release on a change of its own, after the tag (`abcd launch pin`), and a cut
// called done at the tag leaves every install and update on the previous
// release with nothing saying so. What shows it is already on disk in any
// checkout that has fetched: the releases the default branch's CHANGELOG.md
// dates, their tags, and the release the catalogue on that branch names. So the
// view and the prompt's block compare them, and touch no network.

const (
	// maxPinFile caps the contract, the manifest and the catalogue, a few KiB
	// each as written: a decode does not stop at a deadline, so the cap is what
	// bounds it.
	maxPinFile = 256 << 10
	// maxPinCandidates is how many dated releases past the catalogue's are
	// asked for a tag: the newest, whatever order the changelog lists them in.
	maxPinCandidates = 20
	// pinOwedBudget bounds the read where the caller's context has no deadline.
	pinOwedBudget = 10 * time.Second
	// pinOwedShare is the part of a deadline's remaining time the read may
	// take: one third, so the block it is read for keeps the rest.
	pinOwedShare = 3
)

// PinOwed is a release dated on the default branch and tagged that the plugin
// catalogue there does not name yet: the release's tag, and the older one the
// catalogue names. Both are composed from parsed numbers, never a file's or a
// ref's text.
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
// not read. The changelog says which versions are releases and a tag that one
// was cut, so a stray tag is never read as a release, and one dated and not yet
// tagged is still being cut.
//
// It holds itself to a share of ctx's remaining time, so a slow repository loses
// this answer and leaves the rest of that time to what is drawn after it.
func readPinOwed(ctx context.Context, root string, o Options) *PinOwed {
	budget := pinOwedBudget
	if by, ok := ctx.Deadline(); ok {
		budget = min(budget, time.Until(by)/pinOwedShare)
	}
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	atDefault := func(rel string, maxBytes int) []byte {
		data, err := storedGitCtx(ctx, root, maxBytes, "cat-file", "blob", "refs/remotes/"+Remote+"/HEAD:"+rel)
		if err != nil {
			return nil
		}
		return []byte(data)
	}
	if !launch.DeclaresPluginArchiveIn(atDefault(launch.VersionLocationFile, maxPinFile)) {
		return nil
	}
	names, ok := launch.CataloguedRelease(atDefault(launch.PluginManifestFile, maxPinFile), atDefault(launch.CatalogFile, maxPinFile))
	if !ok {
		return nil
	}
	later := releasesPast(ctx, names, atDefault("CHANGELOG.md", changelog.MaxChangelogBytes))
	if len(later) == 0 {
		return nil
	}
	// Each candidate is asked for by its full name, among the checkout's own
	// tags, which any fetch brings, and origin's release tags as `abcd status`
	// last fetched them. Git answers a name with every ref below it too, so the
	// listing is read line by line and only the names asked for are kept: refs
	// pushed below one cannot fill it.
	ask, tagged := []string{"for-each-ref", "--format=%(refname)"}, map[string]bool{}
	for _, v := range later {
		for _, ref := range []string{"refs/tags/" + v.Tag(), ReleaseTagsTracking + v.Tag()} {
			ask, tagged[ref] = append(ask, ref), false
		}
	}
	trace(ask...)
	if err := gitutil.EachAsStoredContext(ctx, root, maxListingLine, func(ref string) {
		if _, asked := tagged[ref]; asked {
			tagged[ref] = true
		}
	}, ask...); err != nil {
		return nil
	}
	for _, v := range later {
		if tagged["refs/tags/"+v.Tag()] || tagged[ReleaseTagsTracking+v.Tag()] {
			return &PinOwed{Release: v.Tag(), Names: names.Tag(), session: o.Session}
		}
	}
	return nil
}

// releasesPast is the newest maxPinCandidates releases past names that log
// dates, newest first and each once, whatever order it lists them in. It is nil
// once ctx has ended, however many headings are left.
func releasesPast(ctx context.Context, names launch.Semver, log []byte) []launch.Semver {
	var later []launch.Semver
	changelog.EachDatedRelease(log, func(r changelog.DatedRelease) bool {
		if ctx.Err() != nil {
			later = nil
			return false
		}
		v, err := launch.ParseSemver(r.Version)
		if err != nil || !launch.CoreGreater(v, names) {
			return true
		}
		at := slices.IndexFunc(later, func(kept launch.Semver) bool { return !launch.CoreGreater(kept, v) })
		switch {
		case at < 0:
			later = append(later, v)
		case launch.CoreGreater(v, later[at]):
			later = slices.Insert(later, at, v)
		}
		later = later[:min(len(later), maxPinCandidates)]
		return true
	})
	return later
}
