package oracle

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// bundles.go reads oracle.bundles (itd-2609301918174237's key, as much of it as
// a connected review needs, spc-2612281014127771 step 6): the list of parts and
// the size cap the person sets for what a provider elsewhere is sent. Only the
// person's own file is read; LoadConnected says a repository's value is
// skipped.
//
//	"oracle": {"bundles": {
//	  "cap_bytes": 400000,
//	  "projects": {"<root commit, in full>": {
//	    "cap_bytes": 100000,
//	    "kinds": {"code_review": ["brief", "diff", "changed_files", "path:docs/**"]}
//	  }}
//	}}

// BundlesKey is the setting.
const BundlesKey = "oracle.bundles"

// The kinds of list a connected review reads, one a role.
const (
	BundleCodeReview     = "code_review"
	BundleSecurityReview = "security_review"
)

// otherBundleKinds are the kinds itd-2609301918174237 names. abcd reads no list
// of theirs yet; they are known, so that a misspelt kind is told from them.
var otherBundleKinds = []string{"intent_audit", "intent_consistency", "release_changelog", "reading"}

// The parts a review's list names.
const (
	PartLane           = "lane"
	PartBrief          = "brief"
	PartReport         = "report"
	PartFixReports     = "fix_reports"
	PartResolutions    = "resolutions"
	PartCommitMessages = "commit_messages"
	PartDiff           = "diff"
	PartChangedFiles   = "changed_files"
)

// reviewParts are those parts in the order a request holds them: abcd's own
// list, which is all of them.
var reviewParts = []string{PartLane, PartBrief, PartReport, PartFixReports, PartResolutions,
	PartCommitMessages, PartDiff, PartChangedFiles}

// bundlePath opens an entry that names files by their path.
const bundlePath = "path:"

const (
	maxBundleEntries = 64
	maxBundlePattern = 256
	maxBundleProject = 1024
)

// The members are kept raw and each decoded by itself (member), so that one set
// to null is told from one left out.
type bundlesSetting struct {
	Cap      json.RawMessage `json:"cap_bytes"`
	Projects json.RawMessage `json:"projects"`
}

type bundleProject struct {
	Cap   json.RawMessage `json:"cap_bytes"`
	Kinds json.RawMessage `json:"kinds"`
}

// member is the value of a member the file holds, T's zero for one left out.
// null is refused, as a list's is: read as left out it would send more than the
// person set.
func member[T any](raw json.RawMessage) (T, error) {
	var v T
	if len(raw) == 0 {
		return v, nil
	}
	return layered.Decode[T](raw)
}

// Bundle is what one kind of review may be sent from one project.
type Bundle struct {
	// Entries is the list in force, as written; ListKey the key it was read
	// from, "" where it is abcd's own.
	Entries []string
	ListKey string
	// Cap is the most bytes one request may hold, 0 where no cap applies;
	// CapKey the key that set it, or "".
	Cap    int
	CapKey string
	// Unnamed says the setting names projects and this one is not among
	// them, and Own is this project's own first commit where one was asked
	// for. A build's review takes every part for such a project; a role's
	// review started by hand refuses it.
	Unnamed bool
	Own     string
}

// Has reports whether the list names part.
func (b Bundle) Has(part string) bool { return slices.Contains(b.Entries, part) }

// Named reports whether a path: entry of the list names the file at name.
func (b Bundle) Named(name string) bool {
	for _, e := range b.Entries {
		if pattern, ok := strings.CutPrefix(e, bundlePath); ok && pathNamed(pattern, name) {
			return true
		}
	}
	return false
}

// NamesPaths reports whether the list has a path: entry.
func (b Bundle) NamesPaths() bool {
	return slices.ContainsFunc(b.Entries, func(e string) bool { return strings.HasPrefix(e, bundlePath) })
}

// Applied says which list and which cap were applied, for the run's record.
func (b Bundle) Applied() string {
	list := "abcd's own list, every part"
	if b.ListKey != "" {
		list = fmt.Sprintf("the list %s (%s)", b.ListKey, termsafe.Sanitize(strings.Join(b.Entries, ", ")))
		if len(b.Entries) == 0 {
			list = fmt.Sprintf("the list %s, which is empty", b.ListKey)
		}
	}
	limit := "no size cap"
	switch {
	case b.Cap > 0:
		limit = fmt.Sprintf("a cap of %d bytes (%s)", b.Cap, b.CapKey)
	case b.CapKey != "":
		limit = fmt.Sprintf("no size cap (%s)", b.CapKey)
	}
	return "under " + list + ", and " + limit
}

// LoadBundle is the list and cap the person's own file holds for kind in one
// project. firsts gives first commits of the project's history, and is asked
// only where the file names any project: with firstParent, the one its
// first-parent line ends at, the project's own; without, every one it reaches.
// The entry under the project's own first commit holds, whatever else is named.
// Where only another first commit of the history is named, as a merge of
// another project's history brings one in, the project has no entry of its own,
// which is told and not guessed past; so is a first commit that cannot be found.
// The list is the project's, else abcd's own. The cap is the project's, else the
// person's default; one of zero or less is no cap.
func LoadBundle(r layered.Roots, kind string, firsts func(firstParent bool) ([]string, error)) (Bundle, error) {
	b := Bundle{Entries: slices.Clone(reviewParts)}
	// The person's file alone: no repository value widens or narrows this.
	r.Repo, r.RepoAt = "", ""
	s, err := layered.Load(layered.Config, r)
	if err != nil {
		return b, fmt.Errorf("oracle adapter: %w", err)
	}
	// A key under another spelling would be passed over, and the whole of the
	// change sent.
	if err := s.Spelt(BundlesKey); err != nil {
		return b, fmt.Errorf("oracle adapter: %w", err)
	}
	found, err := s.Lookup(BundlesKey)
	if err != nil {
		return b, fmt.Errorf("oracle adapter: %w", err)
	}
	if len(found) == 0 {
		return b, nil
	}
	fail := func(format string, a ...any) (Bundle, error) {
		return b, fmt.Errorf("oracle adapter: %s (machine layer): %s: "+format,
			append([]any{found[0].Origin, BundlesKey}, a...)...)
	}
	f, err := layered.Decode[bundlesSetting](found[0].Raw)
	if err != nil {
		return fail("%w", err)
	}
	standing, err := member[*int64](f.Cap)
	if err != nil {
		return fail("cap_bytes: %w", err)
	}
	raws, err := member[map[string]json.RawMessage](f.Projects)
	if err != nil {
		return fail("projects: %w", err)
	}
	if len(raws) > maxBundleProject {
		return fail("projects names over %d projects", maxBundleProject)
	}
	// Every project's entry is checked, so a fault is told whichever checkout
	// reads the file.
	type entry struct {
		cap   *int64
		kinds map[string][]string
	}
	projects := map[string]entry{}
	for name, raw := range raws {
		if !fullCommit(name) {
			return fail("projects.%s is not a root commit's full object name, in lower case", layered.BoundKey(name))
		}
		p, err := layered.Decode[bundleProject](raw)
		if err != nil {
			return fail("projects.%s: %w", name, err)
		}
		var e entry
		if e.cap, err = member[*int64](p.Cap); err != nil {
			return fail("projects.%s.cap_bytes: %w", name, err)
		}
		if e.kinds, err = member[map[string][]string](p.Kinds); err != nil {
			return fail("projects.%s.kinds: %w", name, err)
		}
		for k, entries := range e.kinds {
			if slices.Contains(otherBundleKinds, k) {
				continue
			}
			if k != BundleCodeReview && k != BundleSecurityReview {
				return fail("projects.%s.kinds.%s is no kind abcd knows; it takes %s", name, layered.BoundKey(k),
					strings.Join(append([]string{BundleCodeReview, BundleSecurityReview}, otherBundleKinds...), ", "))
			}
			if err := checkEntries(entries); err != nil {
				return fail("projects.%s.kinds.%s: %w", name, k, err)
			}
		}
		projects[name] = e
	}
	setCap := func(v *int64, key string) {
		if v != nil {
			b.Cap, b.CapKey = int(max(0, min(*v, 1<<30))), key
		}
	}
	setCap(standing, BundlesKey+".cap_bytes")
	if len(projects) == 0 {
		return b, nil
	}
	untold := func(err error) (Bundle, error) {
		return b, fmt.Errorf("oracle adapter: which project's entry of %s applies cannot be told: %w", BundlesKey, err)
	}
	none := errors.New("no first commit was found")
	own, err := firsts(true)
	if err != nil {
		return untold(err)
	}
	if len(own) != 1 {
		return untold(none)
	}
	b.Own = own[0]
	p, listed := projects[own[0]]
	if !listed {
		all, err := firsts(false)
		if err != nil {
			return untold(err)
		}
		if len(all) == 0 {
			return untold(none)
		}
		if slices.ContainsFunc(all, func(id string) bool { _, ok := projects[id]; return ok }) {
			return fail("this project has no entry of its own: projects names another first commit of its history "+
				"and not its own; add an entry for this project under projects.%s", own[0])
		}
		b.Unnamed = true
		return b, nil
	}
	key := BundlesKey + ".projects." + own[0]
	setCap(p.cap, key+".cap_bytes")
	if entries, ok := p.kinds[kind]; ok {
		b.Entries, b.ListKey = entries, key+".kinds."+kind
	}
	return b, nil
}

func fullCommit(s string) bool {
	return (len(s) == 40 || len(s) == 64) && strings.Trim(s, "0123456789abcdef") == ""
}

// checkEntries refuses a list that names something no request holds, since a
// misspelt part would leave that part out unannounced.
func checkEntries(entries []string) error {
	if entries == nil {
		return fmt.Errorf("null is not a list")
	}
	if len(entries) > maxBundleEntries {
		return fmt.Errorf("it has %d entries; a list has at most %d", len(entries), maxBundleEntries)
	}
	for _, e := range entries {
		pattern, isPath := strings.CutPrefix(e, bundlePath)
		switch {
		case isPath && !pathPattern(pattern):
			return fmt.Errorf("entry %q is no pattern of a path in the repository", layered.BoundKey(e))
		case !isPath && !slices.Contains(reviewParts, e):
			return fmt.Errorf("entry %q is no part of a review; it takes %s and %s<pattern>",
				layered.BoundKey(e), strings.Join(reviewParts, ", "), bundlePath)
		}
	}
	return nil
}

// pathPattern reports whether pattern can name a file of a repository: a path
// from its top, whose segments are names, shell patterns or **.
func pathPattern(pattern string) bool {
	pattern = strings.TrimSuffix(pattern, "/")
	if pattern == "" || len(pattern) > maxBundlePattern {
		return false
	}
	for _, seg := range strings.Split(pattern, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
		if _, err := path.Match(seg, ""); err != nil {
			return false
		}
	}
	return true
}

// pathNamed reports whether pattern names the file at name. A pattern with no
// shell character names that file or everything below that folder. In any
// other, ** stands for any run of folders and *, ? and [] never cross a /.
func pathNamed(pattern, name string) bool {
	pattern = strings.TrimSuffix(pattern, "/")
	if !strings.ContainsAny(pattern, `*?[\`) {
		return name == pattern || strings.HasPrefix(name, pattern+"/")
	}
	parts := strings.Split(name, "/")
	// at[j] says the pattern read so far names the first j segments.
	at := make([]bool, len(parts)+1)
	at[0] = true
	for _, seg := range strings.Split(pattern, "/") {
		next := make([]bool, len(parts)+1)
		reached := false
		for j := range next {
			switch {
			case seg == "**":
				reached = reached || at[j]
				next[j] = reached
			case j > 0 && at[j-1]:
				next[j], _ = path.Match(seg, parts[j-1])
			}
		}
		at = next
	}
	return at[len(parts)]
}
