package release

// digest.go — the cut's fourth write: the release digest (spc-2610170635097509).
//
// A repository that declares `release.digest` in its .abcd/config.json gets
// each cut's release appended to that file: the cut's next tag, the tag it was
// cut from, and every validated changelog line with the records it cites and
// their impact (internal/core/releasedigest). abcd declares the file its binary
// embeds, so the binary built from a release's tag carries every release up to
// its own. A repository that declares nothing gets no digest.

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdrepo"
	"github.com/intentdriven/abcd/internal/core/afterupdate"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/releasedigest"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// DigestKey is the configuration key that declares the digest's path.
const DigestKey = "release.digest"

// maxDigestPathBytes bounds the declared path; a real one is a few dozen
// bytes.
const maxDigestPathBytes = 512

// declaredDigest is the repository-relative path root's .abcd/config.json
// declares under release.digest, or "" when it declares none. Only the
// repository layer is read: the digest is part of the repository's release,
// so a machine's own config never decides where a cut writes. The release
// namespace is claimed, so a misspelt key is refused naming the file.
func declaredDigest(root string) (string, error) {
	return declaredDigestIn(layered.Roots{Repo: root, HomeRefused: true})
}

// declaredDigestAt is declaredDigest reading .abcd/config.json from commit's
// tree, as stored, rather than from the working tree.
func declaredDigestAt(root, commit string) (string, error) {
	return declaredDigestIn(layered.Roots{Repo: root, HomeRefused: true, RepoAt: commit, RepoAtName: short(commit), RepoAtAsStored: true})
}

func declaredDigestIn(roots layered.Roots) (string, error) {
	s, err := layered.Load(layered.Config, roots)
	if err != nil {
		return "", err
	}
	if err := s.Claim("release", "digest"); err != nil {
		return "", err
	}
	v, err := layered.Get(s, DigestKey, "", checkDigestPath)
	if err != nil {
		return "", err
	}
	if v.Layer != layered.Repo {
		return "", nil
	}
	return v.V, nil
}

// checkDigestPath refuses a declared path that is not a clean,
// slash-separated, relative path to a .json file inside the tree and outside
// .abcd/ and .git/. .abcd/ never reaches a released binary (AGENTS.md,
// Boundaries), so a digest there could never be embedded; .git/ is not the
// tree. The first segment is compared case-insensitively, because on a
// case-insensitive filesystem .ABCD/ is .abcd/.
func checkDigestPath(p string) error {
	switch {
	case p == "":
		return errors.New("an empty path; remove the key to write no digest")
	case len(p) > maxDigestPathBytes:
		return fmt.Errorf("a path longer than %d bytes", maxDigestPathBytes)
	case strings.Contains(p, `\`):
		return errors.New("a path with a backslash; write it with forward slashes, relative to the repository root")
	case !fs.ValidPath(p):
		return errors.New("not a clean relative path inside the repository (no leading /, no . or .. segment, no empty segment)")
	}
	first, _, _ := strings.Cut(p, "/")
	switch {
	case strings.EqualFold(first, ".abcd"):
		return errors.New("a path under .abcd/, which never reaches a released binary, so the digest could not be embedded")
	case strings.EqualFold(first, ".git"):
		return errors.New("a path under .git/, which is not the working tree")
	case path.Ext(p) != ".json":
		return errors.New("a path that does not end in .json")
	}
	return nil
}

// planDigest resolves the declared digest and reads the file the cut appends
// to, before anything is written: a declaration that does not resolve, a
// directory that is not in the tree, or a present file that cannot be read is
// a stop. It records the undo; the bytes are composed by composeDigest once
// the payload is accepted.
func planDigest(root string, plan *cutPlan) error {
	rel, err := declaredDigest(root)
	if err != nil {
		return fmt.Errorf("reading %s: %w", DigestKey, err)
	}
	if rel == "" {
		return nil
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer r.Close()
	if dir := path.Dir(rel); dir != "." {
		fi, err := r.Stat(dir)
		if err != nil || !fi.IsDir() {
			return fmt.Errorf("%s declares %s, but its directory %s is not a directory inside the repository; "+
				"create it, or declare a path whose directory exists", DigestKey, rel, dir)
		}
	}
	existing, err := fsutil.ReadGuardedInRoot(r, rel, releasedigest.MaxBytes)
	switch {
	case err == nil:
		if _, err := releasedigest.Parse(existing); err != nil {
			return fmt.Errorf("the release digest %s cannot take this cut: %w; restore the file the last cut wrote", rel, err)
		}
		plan.undo.digestExisted = true
		plan.undo.digestBefore = existing
	case errors.Is(err, os.ErrNotExist):
	default:
		return fmt.Errorf("reading the release digest %s: %w", rel, err)
	}
	plan.digestRel = rel
	plan.undo.digestRel = rel
	return nil
}

// composeDigest appends the cut's release to the digest planDigest read: the
// next tag, the base tag, and each accepted line in the CHANGELOG's order with
// every record it cites and that record's impact.
func composeDigest(plan *cutPlan, cut Cut, entries []ChangelogEntry) error {
	if plan.digestRel == "" {
		return nil
	}
	impact := map[string]releasedigest.Impact{}
	for _, e := range append(append([]Entry{}, cut.Added...), cut.Removed...) {
		impact[e.ID] = releasedigest.Impact(e.Impact)
	}
	rel := releasedigest.Release{Tag: cut.NextTag, BaseTag: cut.BaseTag}
	for _, e := range orderedEntries(entries) {
		recs := make([]releasedigest.Record, 0, len(e.Records))
		for _, id := range e.Records {
			recs = append(recs, releasedigest.Record{ID: id, Impact: impact[id]})
		}
		rel.Entries = append(rel.Entries, releasedigest.Entry{Line: e.Text, Records: recs})
	}
	out, err := releasedigest.Append(plan.undo.digestBefore, rel)
	if err != nil {
		return fmt.Errorf("the release digest %s cannot take this cut: %w", plan.digestRel, err)
	}
	plan.digest = out
	plan.digestRelease = rel
	return nil
}

// newsActionsApply reports whether the repository at root is held to the
// update-news table the running binary carries (afterupdate.ActionGaps): only
// abcd's own repository is, a fork included (abcdrepo.RootCommit), since its
// digest is the one an abcd binary embeds and its update news is told from
// that table. Any other repository's digest is its own, and abcd's table says
// nothing about it. The root is read as stored (gitutil.RootCommitAsStored),
// as every check that decides a checkout is abcd's own reads it, so no
// replace ref or graft can move a checkout into or out of the table's reach.
// A test swaps the seam.
var newsActionsApply = func(root string) bool {
	sha, err := gitutil.RootCommitAsStored(root)
	return err == nil && sha == abcdrepo.RootCommit
}

// checkNewsActions stops a cut whose release would add a breaking entry to
// the digest with no update-news action for it (iss-2612130843481342). The
// gap was found only by TestEveryBreakingChangeInTheDigestHasAnAction, in the
// preflight after the roll had written the digest; the cut's practice run and
// its ingest now read the same check before anything is written. The table is
// the running binary's, which in a source checkout is the tree's own build
// (scripts/abcd.sh).
func checkNewsActions(root string, plan *cutPlan) error {
	if plan.digestRel == "" || !newsActionsApply(root) {
		return nil
	}
	gaps := afterupdate.ActionGaps(plan.digestRelease)
	if len(gaps) == 0 {
		return nil
	}
	var named []string
	for _, g := range gaps {
		why := "no action"
		if !g.Missing {
			why = "an incomplete action"
		}
		named = append(named, fmt.Sprintf("%s (%s)", g.Key, why))
	}
	return fmt.Errorf("the cut's breaking change(s) %s have no complete update-news action in %s; "+
		"add one keyed on the record ids each breaking line cites, in the same change, then cut again "+
		"(nothing was written)", strings.Join(named, ", "), afterupdate.ActsFile)
}
