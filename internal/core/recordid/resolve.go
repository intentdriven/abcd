package recordid

// resolve.go is the READ side of this package: given a repository, which record
// ids actually exist?
//
// The mint answers "what is a fresh id"; a resolver answers "does the id this
// payload cites name a real record". Both questions are about the same id space
// and the same filename grammar, so they share a home — a second resolver living
// next to a consumer (an ingest seam, a lint rule) would drift from the minting
// side the first time a family moved.
//
// Only the five ID-BEARING families are resolvable: intents, specs, issues,
// ADRs and decision records (dcn, itd-2609151138388536). The brief carries no
// per-entry id, and the principles carry a slug-keyed one (`prn-<filename
// stem>`, adr-2609021016270132) that no citation grammar admits, so a citation
// of either cannot be validated by id here; a caller that needs to reference
// them does so in prose, never as a citation.
//
// The scan is deliberately SHALLOW (a family root plus one bucket level) and
// symlink-refusing: the record families are flat-with-buckets by construction, an
// unbounded walk would let a pathological tree dominate the cost of an ingest,
// and following a link would let a planted symlink make a record appear to exist.

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

// CitedIDRe is the canonical grammar of a cited record id: one of the five
// id-bearing family prefixes, a hyphen, and a bare decimal N. It is exported
// because every ingest boundary that accepts a citation must bound and shape the
// string BEFORE it is looked up or echoed, and they must all agree on the shape.
// Its families are familyRoots' prefixes, so a family the resolver reads is one
// a citation may name, and no other.
var CitedIDRe = regexp.MustCompile(`^(?:` + familyAlternation() + `)-[0-9]+$`)

// citedIDPartsRe splits a cited id into its family and its number, folding case.
// It is CitedIDRe's grammar with the two halves captured, and it exists so the
// canonicaliser below cannot drift from the shape every ingest boundary bounds a
// citation with.
var citedIDPartsRe = regexp.MustCompile(`(?i)^(` + familyAlternation() + `)-([0-9]+)$`)

// CitedFamilies returns the id-bearing family prefixes a citation may name, in
// familyRoots' order: the one list CitedIDRe is built from. It is exported for
// a caller that has to recognise or describe those families in a shape of its
// own (the inbox's rewrite of a sender's ids, a refusal naming what a citation
// may be), so that caller cannot keep a copy that misses a family when one is
// added. The slice is fresh on every call; a caller may keep or change it.
func CitedFamilies() []string {
	out := make([]string, len(familyRoots))
	for i, fam := range familyRoots {
		out[i] = fam.prefix
	}
	return out
}

// CitedIDForms describes the cited grammar in words for a refusal to quote:
// every family as `<prefix>-N`, comma-separated, the last after "or" (`itd-N,
// spc-N, iss-N, adr-N, or dcn-N`). It is derived from CitedFamilies, so a
// message saying what a citation may be says what CitedIDRe accepts.
func CitedIDForms() string {
	fams := CitedFamilies()
	forms := make([]string, len(fams))
	for i, f := range fams {
		forms[i] = f + "-N"
	}
	if len(forms) < 2 {
		return strings.Join(forms, "")
	}
	return strings.Join(forms[:len(forms)-1], ", ") + ", or " + forms[len(forms)-1]
}

// familyAlternation is CitedFamilies as a regular-expression alternation. The
// prefixes are quoted although each is plain letters, so a family spelt with a
// metacharacter could never widen the grammar.
func familyAlternation() string {
	fams := CitedFamilies()
	for i, f := range fams {
		fams[i] = regexp.QuoteMeta(f)
	}
	return strings.Join(fams, "|")
}

// CanonCitedID folds a cited id into the one spelling Lookup keys on: lower-case
// family, number with its leading zeros trimmed. "" when the string is not a
// cited id at all.
//
// A record's PROSE writes a handle in whatever spelling reads best in the
// sentence — `ADR-6's concern`, `spc-009`, `Adr-0035` — while the resolver's keys
// are built from filenames and are uniformly lower-case and unpadded. Without one
// canonicaliser between them, a reader of the resolver would report a record that
// plainly exists as naming nothing, which is the single worst failure a citation
// gate can have: it trains the author to distrust it.
//
// This is the general form of CanonADRID, which stays as the ADR-only door its
// two callers (the read-side resolver, the mint's presence check) already use.
// Both trim TEXTUALLY, never through an integer parse, for the reason canonADRNum
// states: a number wider than any integer type must still canonicalise rather
// than collapse to "not a record". An all-zero number is refused on the same
// terms — the allocator issues no zero id, so nothing can ever answer to one.
func CanonCitedID(s string) string {
	m := citedIDPartsRe.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	trimmed := strings.TrimLeft(m[2], "0")
	if trimmed == "" {
		return ""
	}
	return strings.ToLower(m[1]) + "-" + trimmed
}

// SameID reports whether two references name the same record — CanonCitedID's
// comparison, and the one every reader of a record link has to make.
//
// It exists because the record writes one handle in more than one spelling. A
// spec's `intent:` back-link, an intent's `spec_id`, a citation in prose: all
// three are `itd-7`, `itd-007` or `ITD-7` at the author's discretion, and
// record-lint calls every spelling green. A reader comparing the strings
// literally therefore disagrees with the gate about two records that plainly
// match — and where the readers of ONE question disagree with each other, the
// question has two answers: an intent can ship while a spec still holds it open,
// and that spec becomes unclosable because the verb cannot find the intent the
// lint can. One primitive is what stops that, so every intent-link comparison
// goes through here.
//
// A value that is not a cited id at all matches NOTHING, including another such
// value: `intent: null` on two specs does not make them realise one pseudo-record
// named "null". That is the fail-closed half — an unresolvable link is a defect
// for the lint to report, never a group to join.
func SameID(a, b string) bool {
	ca := CanonCitedID(a)
	return ca != "" && ca == CanonCitedID(b)
}

// adrFileRe matches an ADR filename NNNN-slug.md and captures the number. ADRs
// are the one family whose file does not carry its own id spelling, so the id is
// derived from the numeric prefix.
var adrFileRe = regexp.MustCompile(`^([0-9]+)-[^/]*\.md$`)

// adrHandleRe matches an ADR id in every spelling the record writes it in. It is
// case-insensitive and tolerant of padding because `adr-0012`, `adr-12` and
// `ADR-12` are one handle, not three records — the reading the record-lint gate,
// the citation resolver and the `abcd <id>` dispatch all already take.
var adrHandleRe = regexp.MustCompile(`(?i)^adr-([0-9]+)$`)

// CanonADRID canonicalises an ADR id to the one spelling every claimant of that
// decision resolves to: lower-case `adr-` and the number with its leading zeros
// trimmed. "" when the string is not an ADR id at all.
//
// ADRs are the one family carrying TWO id vintages: the hand-numbered ordinals
// 0001–0058, which keep their ids and filenames, and the minted
// `adr-<yymmddHHMMSS><rrrr>` form the 2026-09-01 ruling adopted. Both are the
// same `[0-9]+` grammar, so one canonicaliser serves both — which is the point of
// keeping it here rather than once per reader.
func CanonADRID(id string) string { return canonADRNum(adrHandleRe, id) }

// ADRFileID derives an ADR's canonical id from its filename: `0037-<slug>.md` →
// `adr-37`, `2609012206053814-<slug>.md` → `adr-2609012206053814`. "" when the
// name is not an ADR record's.
//
// It is exported because two sides must judge exactly the same files: the read-side
// resolver below, and the mint's presence check (core/decide), which redraws when a
// candidate id already names a record. A second copy of this derivation would let
// the mint re-issue an id the resolver already answers for.
func ADRFileID(name string) string { return canonADRNum(adrFileRe, name) }

// canonADRNum is the shared body of the two above: match, trim the leading zeros,
// render the canonical handle.
//
// The trim is TEXTUAL, never an integer parse. A minted id is 16 digits and an
// ordinal is 4, but neither the grammar nor any record bounds the width — and a
// parse that overflows returns "", which reads to every caller as "not a record"
// and drops a present decision in silence. Trimming text has no such edge and
// agrees with the parse for every number a parse can represent.
func canonADRNum(re *regexp.Regexp, s string) string {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	// An all-zero number is not an id: no adr-0 was ever issued, and admitting one
	// would let `0000-x.md` claim a handle no citation can name.
	trimmed := strings.TrimLeft(m[1], "0")
	if trimmed == "" {
		return ""
	}
	return "adr-" + trimmed
}

// maxScanEntries bounds how many directory entries one scan may take in: over
// every family for NewResolver, over the paths given for NewResolverFromPaths,
// over one family elsewhere. It stops a runaway tree and is not a size to stay
// under; refusing is safe because the caller fails closed on the error. A folder
// is listed whole before its entries are counted. The listings behind
// NewResolverFromPaths end sooner: git's answer is capped at 8 MiB (pendingref's
// maxTreeListing, findings' maxListing), which is near 60,000 records at about
// 140 bytes each.
const maxScanEntries = 200_000

// overLimit is the one refusal for a record past limit. It says whose limit it
// is, because a record that has only grown has nothing in it to repair.
func overLimit(limit int) error {
	return fmt.Errorf("recordid: more than %d record files; refusing to scan further (this is abcd's own limit, not a fault in a record)", limit)
}

// IssuesRelDir is the issue ledger's root under a repository, repo-relative and
// slash-separated. It is the one spelling: every package that reaches the ledger
// names it through this constant, so a move of the ledger is one edit.
const IssuesRelDir = ".abcd/work/issues"

// ADRsRelDir is the decision store's root under a repository, repo-relative and
// slash-separated, spelled once for the resolver and every reader that walks
// the store the resolver's way.
const ADRsRelDir = ".abcd/development/decisions/adrs"

// DecisionsRelDir is the decision records' folder, repo-relative and
// slash-separated: one flat folder of `dcn-<id>-<slug>.md` files, one per
// decision (adr-2610110925465593). It sits in the shared working tier beside
// the issue ledger, and every package that reaches it names it through this
// constant or through internal/core/decisions, which re-exports it.
const DecisionsRelDir = ".abcd/work/decisions"

// familyRoots names each id-bearing family's store, repo-relative and
// slash-separated. Written once, in the order a reader expects them.
//
// The decision records' prefix is `dcn`, not `dec`: the lifeboat keys a line of
// a managed repository's frozen decisions log as `dec-L<line>`, and a distinct
// prefix keeps the two apart for a reader as well as for the grammar (spec
// spc-2610110931381316, decision 16). The folder is flat, which the shallow
// scan reads as a root with no buckets.
var familyRoots = []struct {
	prefix string
	dir    string
}{
	{"itd", ".abcd/development/intents"},
	{"spc", ".abcd/development/specs"},
	{"iss", IssuesRelDir},
	{"adr", ADRsRelDir},
	{"dcn", DecisionsRelDir},
}

// Resolver is the live record-id set of one repository, read once. It is a
// snapshot: build it at the start of a validation pass and use it throughout, so
// every citation in one payload is judged against the same view of the record.
type Resolver struct {
	ids map[string][]string
}

// AmbiguousIDError is the refusal a lookup gives when two or more files in one
// family answer to the same id. Every reader that resolves an id to a file
// wants ONE file; answering with whichever sorts first would let a second
// claimant (an `0037-a.md` beside `0037-x.md`) speak for the record, so the
// lookup names every claimant and lets record-lint's uniqueness rules say
// which one has to go.
type AmbiguousIDError struct {
	ID    string
	Paths []string // repo-relative, slash-separated, in scan order
}

func (e *AmbiguousIDError) Error() string {
	return fmt.Sprintf("recordid: %s is claimed by %d files (%s); an id names one record, so remove or renumber all but one",
		e.ID, len(e.Paths), strings.Join(e.Paths, ", "))
}

// NewResolver reads repoRoot's record families and returns the resolver over
// them.
//
// An ABSENT family is not an error — a repository need not carry every store, and
// its ids simply do not resolve. An unreadable family that IS present IS an
// error: reporting "this id names no record" when the truth is "the store could
// not be read" would refuse a correct citation, so the scan fails closed and lets
// the caller say what actually happened.
func NewResolver(repoRoot string) (*Resolver, error) {
	return newResolver(repoRoot, maxScanEntries)
}

// newResolver is NewResolver with the limit given, so a test can reach the
// refusal with a handful of files.
func newResolver(repoRoot string, limit int) (*Resolver, error) {
	r := &Resolver{ids: map[string][]string{}}
	budget := limit
	for _, fam := range familyRoots {
		if err := r.scanFamily(repoRoot, fam.prefix, fam.dir, limit, &budget); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// LookupOne resolves one id against its own family's store alone, for a caller
// that needs a single record rather than a snapshot of the whole record: it
// reads one family where NewResolver reads five, so a fault in another family's
// store is not this lookup's refusal. An id whose prefix names no family
// resolves to nothing, as Lookup would answer it; an id two files claim is
// Lookup's *AmbiguousIDError.
func LookupOne(repoRoot, id string) (string, bool, error) {
	prefix, _, ok := strings.Cut(id, "-")
	if !ok {
		return "", false, nil
	}
	r, err := NewFamilyResolver(repoRoot, prefix)
	if err != nil {
		return "", false, err
	}
	return r.Lookup(id)
}

// NewFamilyResolver is the resolver over one family's store of repoRoot
// alone, read as LookupOne reads it, for a caller that asks about many ids of
// that family and reads the store once. A prefix that names no family is an
// empty resolver.
func NewFamilyResolver(repoRoot, prefix string) (*Resolver, error) {
	r := &Resolver{ids: map[string][]string{}}
	for _, fam := range familyRoots {
		if fam.prefix != prefix {
			continue
		}
		budget := maxScanEntries
		if err := r.scanFamily(repoRoot, fam.prefix, fam.dir, maxScanEntries, &budget); err != nil {
			return nil, err
		}
		break
	}
	return r, nil
}

// Lookup returns the repo-relative path of the record id, and whether it exists.
// A malformed id simply does not resolve — callers that must distinguish
// "malformed" from "absent" check CitedIDRe first, which they do anyway to bound
// the string before echoing it. An id two or more files claim is refused with an
// *AmbiguousIDError naming them all: the caller asked which file IS the record,
// and no answer but "these, and the record must be repaired" is true.
func (r *Resolver) Lookup(id string) (string, bool, error) {
	paths := r.ids[id]
	switch len(paths) {
	case 0:
		return "", false, nil
	case 1:
		return paths[0], true, nil
	}
	return "", true, &AmbiguousIDError{ID: id, Paths: append([]string(nil), paths...)}
}

// Has reports whether any file answers to the record id. It is the existence
// question alone — does a citation name a real record — which a duplicate does
// not change: the id names a record either way, and the duplicate is
// record-lint's uniqueness finding, not a missing citation.
func (r *Resolver) Has(id string) bool { return len(r.ids[id]) > 0 }

// ADRFiles lists every file in the decision store that carries an ADR id,
// repo-relative and sorted, read exactly as the resolver reads the store: the
// root and one bucket level, never through a link. It is the one listing
// record-lint's adr_id_unique judges, so the gate and the lookup it protects
// cannot disagree about which files claim a decision.
func ADRFiles(repoRoot string) ([]string, error) {
	r := &Resolver{ids: map[string][]string{}}
	budget := maxScanEntries
	if err := r.scanFamily(repoRoot, "adr", ADRsRelDir, maxScanEntries, &budget); err != nil {
		return nil, err
	}
	var out []string
	for _, paths := range r.ids {
		out = append(out, paths...)
	}
	sort.Strings(out)
	return out, nil
}

// Len reports how many record ids resolved — the size of the live record.
func (r *Resolver) Len() int { return len(r.ids) }

// FamilyRootDirs lists the id-bearing families' store roots, repo-relative and
// slash-separated, in the order the resolver reads them: the pathspecs a reader
// of another tree (a commit's, through git) lists to see what the resolver would
// see there.
func FamilyRootDirs() []string {
	out := make([]string, 0, len(familyRoots))
	for _, fam := range familyRoots {
		out = append(out, fam.dir)
	}
	return out
}

// NewResolverFromPaths is NewResolver over a listing of another tree rather
// than the working tree: paths are repo-relative, slash-separated regular files
// (a `git ls-tree -r` of a commit, its links and submodules already dropped),
// and each is recorded exactly where the shallow scan would find it, directly in
// a family root or one bucket below. So a record on another branch resolves by
// the same derivation as one here, and there is still one reading of what names
// a record (iss-2611031731385043). A deeper path, or one outside every family,
// is ignored as the scan ignores it, and the scan's entry budget holds here too.
func NewResolverFromPaths(paths []string) (*Resolver, error) {
	return newResolverFromPaths(paths, maxScanEntries)
}

// newResolverFromPaths is NewResolverFromPaths with the limit given, as
// newResolver is NewResolver.
func newResolverFromPaths(paths []string, limit int) (*Resolver, error) {
	r := &Resolver{ids: map[string][]string{}}
	if len(paths) > limit {
		return nil, overLimit(limit)
	}
	sorted := append([]string(nil), paths...)
	sort.Strings(sorted)
	for _, p := range sorted {
		for _, fam := range familyRoots {
			rest, ok := strings.CutPrefix(p, fam.dir+"/")
			if !ok || rest == "" {
				continue
			}
			parts := strings.Split(rest, "/")
			switch len(parts) {
			case 1:
				r.record(fam.prefix, fam.dir, parts[0])
			case 2:
				if parts[0] != "" {
					r.record(fam.prefix, path.Join(fam.dir, parts[0]), parts[1])
				}
			}
		}
	}
	return r, nil
}

// scanFamily reads one family root and, one level down, each of its buckets. It
// decrements the shared entry budget so the ceiling is over the whole scan rather
// than per family; limit is what the budget began at, for the refusal to name.
func (r *Resolver) scanFamily(repoRoot, prefix, relDir string, limit int, budget *int) error {
	entries, err := readDirIfPresent(filepath.Join(repoRoot, filepath.FromSlash(relDir)))
	if err != nil {
		return fmt.Errorf("recordid: reading %s: %w", relDir, err)
	}
	for _, e := range entries {
		if *budget--; *budget < 0 {
			return overLimit(limit)
		}
		// Never follow a link: a symlinked file could make a record appear to
		// exist, and a symlinked directory could walk the scan out of the repo.
		if e.Type()&os.ModeSymlink != 0 {
			continue
		}
		if !e.IsDir() {
			r.record(prefix, relDir, e.Name())
			continue
		}
		bucketRel := path.Join(relDir, e.Name())
		inner, err := readDirIfPresent(filepath.Join(repoRoot, filepath.FromSlash(bucketRel)))
		if err != nil {
			return fmt.Errorf("recordid: reading %s: %w", bucketRel, err)
		}
		for _, f := range inner {
			if *budget--; *budget < 0 {
				return overLimit(limit)
			}
			if f.IsDir() || f.Type()&os.ModeSymlink != 0 {
				continue
			}
			r.record(prefix, bucketRel, f.Name())
		}
	}
	return nil
}

// record derives name's id for its family and, when it has one, adds the file to
// the id's claimants. Every claimant is kept, never only the first in scan
// order: Lookup refuses an id with two, so no reader is handed whichever
// duplicate happens to sort first.
func (r *Resolver) record(prefix, relDir, name string) {
	id := fileID(prefix, name)
	if id == "" {
		return
	}
	r.ids[id] = append(r.ids[id], path.Join(relDir, name))
}

// fileID derives a record id from a filename within its family. The four
// slug-prefixed families spell their own id (itd-104-<slug>.md); ADRs carry a
// bare number instead (0037-<slug>.md → adr-37), read through the one exported
// derivation the mint's presence check also calls.
func fileID(prefix, name string) string {
	if prefix == "adr" {
		return ADRFileID(name)
	}
	m := idRe(prefix).FindStringSubmatch(name)
	if m == nil {
		return ""
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n <= 0 {
		return ""
	}
	// Rebuilt from the parsed integer, never from the matched text, so a
	// zero-padded filename cannot mint a second spelling of the same id.
	return prefix + "-" + strconv.Itoa(n)
}

// readDirIfPresent reads a directory, treating "absent" and "not a directory" as
// an empty listing and refusing a symlinked root outright. Every other fault is
// returned so the caller fails closed.
func readDirIfPresent(dir string) ([]os.DirEntry, error) {
	fi, err := os.Lstat(dir)
	if err != nil {
		// Absent, or a prefix component that is not a directory: both mean "this
		// family is not here", which is a legitimate repository shape.
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			return nil, nil
		}
		return nil, err
	}
	if !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return nil, nil
	}
	return os.ReadDir(dir)
}

// handleInTextRe finds a record handle written anywhere in running text: any
// family the record mints a numbered id in, or a scope-condition identity, as a
// whole token in any case. It is wider than CitedIDRe on purpose. CitedIDRe
// bounds what an INGEST accepts as a citation; this answers whether a piece of
// prose carries genealogy at all — a reading item, a disposition or a condition
// named in a sentence is as much a pointer back into the record as an ADR is.
// A slug after the number does not stop it being one: `itd-4-a-slug` names
// itd-4, which is prose_citation_resolves' reading of the same shape. A
// memory note's id (mem, internal/core/memnote) is one too, since the memory
// recall brings notes back into running text (spc-2610111627213138 step 2).
var handleInTextRe = regexp.MustCompile(
	`(?i)(?:^|[^A-Za-z0-9-])((?:` + handleFamilies + `)-[0-9]+)(?:$|[^A-Za-z0-9])`)

// handleFamilies are the families handleInTextRe finds, as an alternation.
const handleFamilies = `adr|itd|spc|iss|dcn|rdi|rdg|dsp|adm|srp|rfm|cond|mem`

// idNumberHeadRe is what stands before a numbered id's number: a family
// HandleInText finds, or a build run's (run, which the same allocator mints),
// opening a word, then the hyphen.
var idNumberHeadRe = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9-])(?:` + handleFamilies + `|run)-$`)

// maxIDNumberDigits bounds a record id's number: a minted one is 16 digits, so a
// longer run of digits, a commit's or a digest's length among them, is not one.
const maxIDNumberDigits = 20

// IDNumberAt reports whether text[start:end] is the whole number of a numbered
// id written in running text: decimal digits only, at most maxIDNumberDigits of
// them, directly after a family and its hyphen, with no letter or digit after
// them (a hyphen may follow, as a slug does). It is how a reader that looks for
// some other name in prose, a commit's among them, knows a record id's digits
// are not one.
func IDNumberAt(text string, start, end int) bool {
	if start < 0 || end > len(text) || start >= end || end-start > maxIDNumberDigits {
		return false
	}
	for i := start; i < end; i++ {
		if text[i] < '0' || text[i] > '9' {
			return false
		}
	}
	if end < len(text) {
		if c := text[end]; c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			return false
		}
	}
	return idNumberHeadRe.MatchString(text[:start])
}

// HandleInText returns the first record handle the text carries, and whether it
// carries one. It is the one answer the principles lint and the reading
// assembler give to "does this statement cite?" (spc-2609020626042471): the lint
// refuses a typed principle whose statement cites, and the assembler refuses an
// assembly whose projected principle still does, so the two cannot disagree
// about what a citation looks like.
func HandleInText(s string) (string, bool) {
	m := handleInTextRe.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	return m[1], true
}
