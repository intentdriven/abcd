// Package spec is abcd's transport-agnostic native spec store (intent
// lifecycle, itd-64). It owns the in-memory model of spec records and the
// disk operations that mint, load, and transition them. Every function takes a
// structured request and returns a structured result; nothing here writes to
// stdout or knows about a CLI, MCP, or hook surface — the front doors under
// internal/surface/* marshal these results for their transport.
//
// A spec record is a markdown file under
// <repoRoot>/.abcd/development/specs/{open,closed}/spc-N-<slug>.md. The bucket
// directory IS the status (directory-as-truth: open/ vs closed/, with no
// status: frontmatter field), mirroring how intents encode their lifecycle by
// bucket. The load-bearing field is intent: itd-N, the link a spec declares to
// the intent it realises.
//
// Frontmatter is read by the shared internal/core/frontmatter line scanner, not
// a YAML parser — the package pulls in zero new dependencies. Ids are validated
// against strict regexes before any path is built, so a hostile id can never
// traverse out of the spec store.
package spec

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/provenance"
	"github.com/intentdriven/abcd/internal/core/recordid"
)

// Bucket directory names. The directory a spec file lives in is its status.
const (
	StatusOpen   = "open"
	StatusClosed = "closed"
)

// Repo-relative store locations.
const (
	// SpecsRelDir is the spec-store root, relative to the repo worktree.
	SpecsRelDir = ".abcd/development/specs"
)

// maxSpecFileBytes caps any spec markdown file read (trust boundary).
const maxSpecFileBytes = 256 * 1024

// A spec id and its load-bearing intent link constrain what path this package
// will build (path-traversal defence); the predicates that decide it live in
// internal/core/recordid, because the record-lint gate has to refuse exactly the
// set this package refuses — content exemption or not — and a second copy of the
// pattern is a copy that can drift (iss-2608270500207987).

var (
	// slugRe constrains a slug to kebab-case, since a slug becomes a filename.
	slugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	// specNumRe extracts the numeric N from a spec id or a spec_id value that may
	// carry a trailing slug (spc-1, spc-2-thing).
	specNumRe = regexp.MustCompile(`^spc-([0-9]+)`)
	// specFileRe matches a spec-store filename and captures its id.
	specFileRe = regexp.MustCompile(`^(spc-[0-9]+)-.*\.md$`)
)

// IsRecordFile reports whether a file of this name in a status folder is read
// as a spec.
func IsRecordFile(name string) bool { return specFileRe.MatchString(name) }

// Spec is one spec record. Status is the bucket it was found in; Path is
// repo-relative (never an absolute local path).
type Spec struct {
	ID     string `json:"id"`     // spc-N
	Slug   string `json:"slug"`   // kebab-case
	Intent string `json:"intent"` // itd-N, the load-bearing link
	Status string `json:"status"` // open | closed (directory-as-truth)
	Path   string `json:"path"`   // repo-relative markdown path
	// Intents is every intent a bundle's shared spec realises, in the order they
	// were planned, the first being the one `intent:` names; Bundle is the name
	// the members carry in their own `bundle:` field, which the close ships
	// together (itd-34). Both are empty on an ordinary spec, which realises the
	// one intent its `intent:` names.
	Intents []string `json:"intents,omitempty"`
	Bundle  string   `json:"bundle,omitempty"`
}

// Names reports whether the spec realises intentID: its `intent:` back-link, or
// any member its `intents:` list carries. The match is canonical
// (recordid.SameID), for the reason SpecsForIntent states.
func (s Spec) Names(intentID string) bool {
	if recordid.SameID(s.Intent, intentID) {
		return true
	}
	for _, m := range s.Intents {
		if recordid.SameID(m, intentID) {
			return true
		}
	}
	return false
}

// Members is every intent the spec realises, in order: its `intent:` back-link
// first, then each `intents:` entry not already listed. A hand-written list
// that omits `intent:` still has it counted, and a repeat (canonically, as
// Names compares) counts once. An ordinary spec has the one member.
func (s Spec) Members() []string {
	out := []string{s.Intent}
	for _, m := range s.Intents {
		if !slices.ContainsFunc(out, func(have string) bool { return recordid.SameID(have, m) }) {
			out = append(out, m)
		}
	}
	return out
}

// RecordFileID is the spec id a record's file name carries, by the pattern the store
// reads names with.
func RecordFileID(name string) (string, bool) {
	m := specFileRe.FindStringSubmatch(name)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// Store is the in-memory set of spec records discovered under both buckets.
type Store struct {
	Specs []Spec `json:"specs"`
}

// Lookup returns the spec the given reference names; ok is false when absent.
//
// Matching is on the spec NUMBER, not the literal string, because that is the
// comparison record-lint makes: a spec_id is written bare (spc-9), with its slug
// (spc-9-widget), and zero-padded (spc-009) across the record, and all three are
// lint-green. A literal-only compare would let the lifecycle verbs refuse a
// record the lint accepts. An exact string match still wins when the store holds
// one, so a caller that names a record precisely gets that record; two specs
// sharing a number is a record defect the lint's spec_id_unique rule flags (the
// mint never produces one: it redraws while a candidate names a spec here, and
// this lookup is the presence check it redraws against).
func (s Store) Lookup(specID string) (Spec, bool) {
	for _, sp := range s.Specs {
		if sp.ID == specID {
			return sp, true
		}
	}
	for _, sp := range s.Specs {
		if SameNum(sp.ID, specID) {
			return sp, true
		}
	}
	return Spec{}, false
}

// ByIntent returns the FIRST spec linked to the given intent id; ok is false
// when no spec realises that intent. An intent owns one or more specs
// (adr-2609151513118583), so a caller that must reason about the whole set —
// "does this intent still have an open spec?" — asks SpecsForIntent or
// OpenSpecsForIntent instead. This one answers only "does any spec claim it",
// which is what the one-sided-link reports need.
//
// The match is canonical (recordid.SameID) for the reason SpecsForIntent states.
func (s Store) ByIntent(intentID string) (Spec, bool) {
	for _, sp := range s.Specs {
		if sp.Names(intentID) {
			return sp, true
		}
	}
	return Spec{}, false
}

// SpecsForIntent returns every spec whose back-link names intentID, ordered by
// spec number — which for a native timestamp-numeric id is the order they were
// minted in, so an intent's specs read as the delivery sequence they are.
//
// The spec's `intent:` field is the source of truth for the link: an intent
// carries a scalar spec_id naming the spec it was planned with, and nothing on
// the intent side can carry a SET, so the set of specs realising an intent is
// derived here from the back-links and nowhere else. Every reader that has to
// answer "is this intent still being delivered" reads this, so the question has
// one answer (adr-2609151513118583, invariant 17).
//
// The match is CANONICAL (recordid.SameID), never literal, and that is what
// makes the one answer one: record-lint resolves an intent handle on its number
// with its leading zeros trimmed, so a back-link written `itd-007` is green and
// names itd-7. Comparing the strings here instead made the store and the lint
// answer the same question differently — the lint saw two specs on one intent
// while the store saw one, so the intent shipped with the second spec still
// open, and that spec could then never be closed, because the verb resolving its
// back-link found no intent of that spelling. One primitive, one answer.
//
// A bundle's shared spec realises every member it lists, so a member other than
// the first is found through the spec's `intents:` list (Spec.Names).
func (s Store) SpecsForIntent(intentID string) []Spec {
	var out []Spec
	for _, sp := range s.Specs {
		if sp.Names(intentID) {
			out = append(out, sp)
		}
	}
	sortByNumber(out)
	return out
}

// OpenSpecsForIntent is SpecsForIntent narrowed to the open bucket — the
// question the lifecycle actually asks at a close: does this intent have an
// open spec left?
func (s Store) OpenSpecsForIntent(intentID string) []Spec {
	var out []Spec
	for _, sp := range s.SpecsForIntent(intentID) {
		if sp.Status == StatusOpen {
			out = append(out, sp)
		}
	}
	return out
}

// sortByNumber orders specs by their spec NUMBER, ascending — the order a
// reader expects an intent's specs in, because a native id is timestamp-numeric
// so the number IS the minting order. It sorts in place through the one spec-id
// number parser, so a legacy variable-width id (spc-9 before spc-10) orders
// correctly where a string sort would not. A reference carrying no usable
// number sorts first and keeps its relative order.
func sortByNumber(specs []Spec) {
	sort.SliceStable(specs, func(i, j int) bool { return specNum(specs[i].ID) < specNum(specs[j].ID) })
}

// Validate enforces the id regexes and that intent is a well-formed itd-N. It
// is the fail-closed guard both Load and the minting path run before trusting a
// record's id in a filesystem path.
func Validate(s Spec) error {
	if !recordid.ValidSpecID(s.ID) {
		return fmt.Errorf("spec: id %q must match ^spc-[0-9]+$", s.ID)
	}
	if !recordid.ValidIntentID(s.Intent) {
		return fmt.Errorf("spec %s: intent %q must match ^itd-[0-9]+$", s.ID, s.Intent)
	}
	return nil
}

// specNum extracts the numeric N from a spec id or spec_id value, or 0 if none.
func specNum(id string) int {
	n, _ := parseSpecNum(id)
	return n
}

// parseSpecNum extracts the numeric N from a spec id or spec_id value; ok is
// false when the value carries no usable number.
func parseSpecNum(id string) (int, bool) {
	m := specNumRe.FindStringSubmatch(id)
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		// An over-int64 (or otherwise unparseable) number names nothing: Atoi
		// returns the clamped MaxInt64 alongside the error, and keeping it would
		// let every such spelling compare equal to the clamp, so SameNum would
		// equate two values that name no spec. Treat it as no number.
		return 0, false
	}
	return n, true
}

// SameNum reports whether two spec references name the same spec number — the
// canonical comparison the record lint makes, so a verb using it can never
// refuse a spelling the lint accepts (spc-9, spc-9-widget, spc-009 are one
// spec). A value carrying no usable number (null, "spc-", "spc-abc", an
// over-int64 N) matches nothing, including another such value.
func SameNum(a, b string) bool {
	an, aok := parseSpecNum(a)
	bn, bok := parseSpecNum(b)
	return aok && bok && an == bn
}

// HasNum reports whether v is a spec reference carrying a usable number. It is
// the tolerant counterpart of the ^spc-[0-9]+$ argument grammar, for validating
// a STORED spec_id, which the record lint lets carry a slug or zero padding.
func HasNum(v string) bool {
	_, ok := parseSpecNum(v)
	return ok
}

// stubMarker is the opening of the author-guidance placeholder renderSpec mints.
// BodyIsStub keys on the same constant, so the template and the detector cannot
// drift (lockstep-tested).
const stubMarker = "_Draft: describe what "

// BodyIsStub reports whether a spec body still carries the minted placeholder —
// i.e. no human has written the design record yet.
func BodyIsStub(content string) bool {
	return strings.Contains(content, stubMarker)
}

// stubSection is one section of the minted spec stub: a heading and its body.
type stubSection struct {
	heading string
	body    string
}

// stepsPlaceholder is the guidance the minted `## Steps` section carries. It is
// a whole-line italic paragraph, the shape ParseSteps skips before the first
// step, so the minted section lists no step and the spec is built as one.
const stepsPlaceholder = "_No steps listed: the spec is built as one step. To split it, list the steps " +
	"in order as `1. <title>`, each with `- packages:` and `- tests:` indented beneath it; " +
	"`- landed: <pull request or commit>` marks a step that has landed._"

// stubSections is the ONE list of sections a minted spec carries, in order. A
// section the stub gains is one entry here, never a second hand-edit of the
// renderer; `## Steps` stays last, so a section added before it reads above
// the list of steps. steps seeds the Steps section (a remainder's unlanded
// steps); none seeds the placeholder.
func stubSections(id, intentID string, steps []Step) []stubSection {
	// A clear author-guidance placeholder, not a bare "TODO" that reads as drift:
	// the spec body is the design record the intent's fidelity review audits against.
	summary := fmt.Sprintf("%s%s delivers for %s — scope, approach, and how "+
		"it satisfies the intent's Acceptance Criteria. This spec is the design record "+
		"the fidelity review audits against._", stubMarker, id, intentID)
	stepsBody := stepsPlaceholder
	if listed := renderSteps(steps); listed != "" {
		stepsBody = strings.TrimRight(listed, "\n")
	}
	return []stubSection{
		{heading: "## Summary", body: summary},
		{heading: FootprintHeading, body: footprintStubBody},
		{heading: StepsHeading, body: stepsBody},
	}
}

// renderSpec is the minimal spec-file body: frontmatter carrying the id, slug,
// and the load-bearing intent link, a title, and the stub sections.
func renderSpec(id, slug, intentID string, stamp provenance.Stamp) string {
	return renderSpecWithSteps(id, slug, intentID, stamp, nil)
}

// renderSpecWithSteps is renderSpec with the Steps section seeded from steps.
func renderSpecWithSteps(id, slug, intentID string, stamp provenance.Stamp, steps []Step) string {
	return renderSpecRecord(id, slug, intentID, nil, "", stamp, steps)
}

// renderSpecRecord is the one spec renderer: a bundle's shared spec adds the
// `intents:` list and the `bundle:` name beside the `intent:` link, and an
// ordinary spec carries neither key.
func renderSpecRecord(id, slug, intentID string, intents []string, bundle string, stamp provenance.Stamp, steps []Step) string {
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "id: %s\n", id)
	fmt.Fprintf(&b, "slug: %s\n", slug)
	fmt.Fprintf(&b, "intent: %s\n", intentID)
	if len(intents) > 0 {
		fmt.Fprintf(&b, "intents: [%s]\n", strings.Join(intents, ", "))
		fmt.Fprintf(&b, "bundle: %s\n", bundle)
	}
	// The disclosure pair (itd-178), bare like every other scalar in this block
	// and written together — a lone key is a state no write path produces.
	fmt.Fprintf(&b, "%s: %s\n", provenance.KeyOrigin, stamp.OriginValue())
	fmt.Fprintf(&b, "%s: %s\n", provenance.KeyProductionMode, stamp.ModeValue())
	b.WriteString("---\n")
	fmt.Fprintf(&b, "# %s\n", slug)
	for _, sec := range stubSections(id, intentID, steps) {
		fmt.Fprintf(&b, "\n%s\n\n%s\n", sec.heading, sec.body)
	}
	return b.String()
}
