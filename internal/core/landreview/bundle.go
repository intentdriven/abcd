package landreview

// bundle.go holds a role's review to the person's own list of what a provider
// elsewhere is sent, oracle.bundles, as a build's connected review is held to
// it. Only a vertex block takes a role, and one counts as elsewhere wherever it
// points, so every role review is held. A review with no role reads no list.

import (
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// maxFirstCommits bounds the listing of a history's first commits.
const maxFirstCommits = 1 << 20

// allPaths is the entry that lets every file of the project be sent.
const allPaths = "path:**"

// firstCommits lists the first commits of base's history for oracle.LoadBundle,
// as a build's connected review lists them (implement/loop).
func firstCommits(root, base string) func(firstParent bool) ([]string, error) {
	return func(firstParent bool) ([]string, error) {
		if err := gitutil.RequireFullHistory(root); err != nil {
			return nil, err
		}
		args := []string{"rev-list", "--max-parents=0"}
		if firstParent {
			args = append(args, "--first-parent")
		}
		list, err := gitutil.RunCappedAsStored(root, maxFirstCommits, append(args, base, "--")...)
		if err != nil {
			return nil, err
		}
		return strings.Fields(list), nil
	}
}

// listFor is the list and cap that hold for role's review of the project whose
// default branch holds base. It refuses a list that cannot be read or applied,
// a project the list does not name, and a list without a part every role's
// request holds.
func listFor(o Options, root, role, base string) (oracle.Bundle, error) {
	roots, _ := layered.RootsFor(o.Cwd)
	if roots.Repo == "" {
		roots.Repo = root
	}
	kind := oracle.BundleCodeReview
	if role == RoleSecurity {
		kind = oracle.BundleSecurityReview
	}
	where := layered.Config.MachineOrigin()
	b, err := oracle.LoadBundle(roots, kind, firstCommits(root, base))
	if err != nil {
		return b, refuse(2, "%s; put it right in %s, or this checkout's history where the reason names that; "+
			"nothing was sent", termsafe.Sanitize(fsutil.RedactHome(err.Error())), where)
	}
	if b.Unnamed {
		return b, refuse(2, "your %s names projects and not this one, so nothing of it is sent; add projects.%s to it, "+
			"in %s; nothing was sent", oracle.BundlesKey, b.Own, where)
	}
	if b.ListKey == "" {
		return b, nil
	}
	for _, part := range []string{oracle.PartDiff, oracle.PartCommitMessages} {
		if !b.Has(part) {
			return b, refuse(2, "your list %s does not let the review's %s be sent, and a role's review holds it; "+
				"add %q to that list, in %s; nothing was sent", b.ListKey, strings.ReplaceAll(part, "_", " "), part, where)
		}
	}
	return b, nil
}

// listAllows refuses a written list that does not let every file the reviewer
// would be given be sent: each file the change touches, and, since the reading
// tools open any file of the folder, each file it leaves alone. files is what
// the tools can open, and over what the folder holds over the base. Only real
// paths are compared: over.Gone holds every touched one, those left out of the
// folder too. A refusal shows a path as show has it.
func listAllows(b oracle.Bundle, files []string, over runner.ProjectOverlay, show func(string) string) error {
	if b.ListKey == "" {
		return nil
	}
	changes := b.Has(oracle.PartChangedFiles)
	where := layered.Config.MachineOrigin()
	touched := slices.Clone(over.Gone)
	for _, f := range over.Files {
		touched = append(touched, f.Path)
	}
	refused := func(path, what, entry string) error {
		return refuse(2, "your list %s does not let %s be sent, %s; add %q to that list, in %s; nothing was sent",
			b.ListKey, termsafe.SanitizeLine(show(path)), what, entry, where)
	}
	if !changes {
		for _, path := range touched {
			if !b.Named(path) {
				return refused(path, "a file the change touches", oracle.PartChangedFiles)
			}
		}
	}
	held := map[string]bool{}
	for _, path := range touched {
		held[path] = true
	}
	for _, path := range files {
		if !held[path] && !b.Named(path) {
			return refused(path, "a file the change leaves alone, which the reading tools could open", allPaths)
		}
	}
	return nil
}

// underCap refuses a request of size bytes that the person's cap does not let
// be sent.
func underCap(b oracle.Bundle, size int) error {
	if b.Cap <= 0 || size <= b.Cap {
		return nil
	}
	return refuse(2, "the review request holds %d bytes, over the cap of %d that %s sets; raise that figure in %s, "+
		"or make the change smaller; nothing was sent", size, b.Cap, b.CapKey, layered.Config.MachineOrigin())
}
