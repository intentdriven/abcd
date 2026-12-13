package reflect

import (
	"os"
	"path"
	"sort"

	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// maxOwedChecked bounds how many release tags Owed reads, newest first, so a
// repository with a long history does not make the board slow: each tag
// costs one listing of its tree.
const maxOwedChecked = 40

// Owed is every release tag in the repository at root whose retrospective is
// owed, newest first (iss-2612130843545293): a release that shipped at least
// one intent, read as BuildSeed reads it, with no retrospective in the store.
// The cut's nudge was said once and then lost, so the board names these until
// each is written.
//
// The store starts at its oldest retrospective: a release older than it was
// cut before the repository kept retrospectives, and is not owed. A store
// that holds none yet owes the newest release's alone. A prerelease is never
// owed. It writes nothing.
func Owed(root string) ([]string, error) {
	semvers, err := launch.GitExistingTags(root)
	if err != nil {
		return nil, err
	}
	var tags []launch.Semver
	for _, s := range semvers {
		if s.Prerelease == "" && s.Build == "" {
			tags = append(tags, s)
		}
	}
	if len(tags) == 0 {
		return nil, nil
	}
	sort.Slice(tags, func(i, j int) bool { return launch.CoreGreater(tags[i], tags[j]) })
	written, err := writtenRetrospectives(root)
	if err != nil {
		return nil, err
	}
	// floor is the oldest release the store answers for.
	floor := -1
	for i, t := range tags {
		if written[t.Tag()] {
			floor = i
		}
	}
	if floor < 0 {
		floor = 0
	}
	floor = min(floor, maxOwedChecked-1)
	corpus, err := intent.Load(root)
	if err != nil {
		return nil, err
	}
	trees := map[string]map[string]string{}
	var owed []string
	for i := 0; i <= floor; i++ {
		tag := tags[i].Tag()
		if written[tag] {
			continue
		}
		prev := previousIn(semvers, tags[i])
		members, err := shippedByCached(root, tag, prev, corpus, trees)
		if err != nil {
			return nil, err
		}
		if len(members) > 0 {
			owed = append(owed, tag)
		}
	}
	return owed, nil
}

// writtenRetrospectives is the set of release tags the store holds a
// retrospective for. A store a symlink or a file occupies is refused, as the
// seed refuses it.
func writtenRetrospectives(root string) (map[string]bool, error) {
	ok, err := fsutil.ProbeRealDirAll(root, RetrospectivesRelDir)
	if err != nil || !ok {
		return map[string]bool{}, err
	}
	entries, err := os.ReadDir(path.Join(root, RetrospectivesRelDir))
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, e := range entries {
		if !e.IsDir() || !IsReleaseTag(e.Name()) {
			continue
		}
		if present, err := outputPresent(root, outputRel(e.Name())); err == nil && present {
			out[e.Name()] = true
		}
	}
	return out, nil
}

// shippedByCached is shippedBy with each tag's listing of shipped/ read once
// across the tags Owed walks.
func shippedByCached(root, tag, prev string, corpus intent.Corpus, trees map[string]map[string]string) ([]member, error) {
	list := func(ref string) (map[string]string, error) {
		if m, ok := trees[ref]; ok {
			return m, nil
		}
		m, err := shippedAt(root, ref)
		if err == nil {
			trees[ref] = m
		}
		return m, err
	}
	return shippedByFrom(root, tag, prev, corpus, list)
}
