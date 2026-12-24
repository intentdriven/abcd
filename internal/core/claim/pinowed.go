package claim

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/launch"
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
// origin/HEAD pointing at a branch of origin's, a catalogue that names no
// release's archive, or a file that does not read. The changelog says which
// versions are releases and a tag that one was cut, so a stray tag is never read
// as a release, and one dated and not yet tagged is still being cut.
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
	read := func(at, rel string, maxBytes int) []byte {
		data, err := storedGitCtx(ctx, root, maxBytes, "cat-file", "blob", at+":"+rel)
		if err != nil {
			return nil
		}
		return []byte(data)
	}
	declares := func(at string) bool {
		return launch.DeclaresPluginArchiveIn(read(at, launch.VersionLocationFile, maxPinFile))
	}
	// stored is what a listing gives for the ref of exactly this name, the one git
	// stores it under, ahead of any below it: the object it holds and, for a
	// symbolic ref, the ref it points at. Both are "" where there is no such ref,
	// a symbolic one whose branch is gone among them.
	stored := func(ref string) (object, target string) {
		row, err := storedGitCtx(ctx, root, 64<<10, "for-each-ref", "--count=1", "--format=%(refname) %(objectname) %(symref)", ref)
		name, rest, _ := strings.Cut(row, " ")
		if err != nil || name != ref {
			return "", ""
		}
		object, target, _ = strings.Cut(rest, " ")
		return object, target
	}
	// The first read only says whether to go on, so a repository that publishes
	// nothing pays that one call. cat-file looks a name it does not find up again
	// below refs/tags, so with origin/HEAD unset or its branch gone a tag of that
	// name answers it, and a fetch writes origin's branch HEAD to an unset one.
	// So nothing said rests on it: origin/HEAD has to point at a branch of
	// origin's, and all four files, the declaration again, are read at the commit
	// it holds.
	head := "refs/remotes/" + Remote + "/HEAD"
	if !declares(head) {
		return nil
	}
	tip, branch := stored(head)
	if !strings.HasPrefix(branch, "refs/remotes/"+Remote+"/") || !declares(tip) {
		return nil
	}
	atDefault := func(rel string, maxBytes int) []byte { return read(tip, rel, maxBytes) }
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
	// last fetched them. cat-file gives each name one answer, in the order
	// asked; a listing (for-each-ref) would answer it with every ref below it,
	// which whoever pushes tags could make as long as they like.
	var refs []string
	for _, v := range later {
		refs = append(refs, "refs/tags/"+v.Tag(), ReleaseTagsTracking+v.Tag())
	}
	out, err := storedGitInput(ctx, root, strings.Join(refs, "\n")+"\n", 64<<10, "cat-file", "--batch-check=%(objecttype)")
	kinds := strings.Split(string(out), "\n")
	if err != nil || len(kinds) < len(refs) {
		return nil
	}
	// cat-file looks a name it does not find up again below refs/tags, so a tag
	// stored as refs/tags/refs/tags/<tag> answers for a release not tagged yet,
	// and where the file system ignores case a tag V1.2.0 answers for v1.2.0. The
	// ref about to be named is therefore held to the name git stores it under.
	for i, ref := range refs {
		if kinds[i] != "commit" && kinds[i] != "tag" {
			continue
		}
		if object, _ := stored(ref); object != "" {
			return &PinOwed{Release: later[i/2].Tag(), Names: names.Tag(), session: o.Session}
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
		v, err := launch.ParseReleaseTag("v" + r.Version)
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
