// Package recordid is abcd's canonical home for the record-id space: the
// native timestamp-numeric mint (mint.go), the read-side resolver (resolve.go),
// and the one record-filename grammar both sides parse (this file).
//
// THE MINT (adr-45; mechanics per spc-33): every minting family allocates
// <family>-<yymmddHHMMSS><4 random digits> through Minter.Mint — time-ordered,
// coordination-free, offline, and reading no maximum anywhere, so two minters
// sharing a stale view, or two current checkouts sharing the same view, can
// never converge on one id. Captures (iss), intents (itd), specs (spc), the
// reading families, the scope-condition markers and the memory notes (mem,
// internal/core/memnote) all mint this way; a family
// adopts the seam by holding a Minter and naming its family tag, never by
// carrying an allocator of its own (adr-45 ruling 3). Decisions (adr) mint here
// too, per the 2026-09-01 ruling adr-45 ruling 3 deferred: an ADR filed from
// then on is `adr-<stamp>` in a `<stamp>-<slug>.md` file, while the
// hand-numbered ordinals `0001`–`0058` keep their ids and their filenames. Both
// vintages are the same `[0-9]+` grammar, and CanonADRID / ADRFileID (resolve.go)
// are the one derivation every reader of either takes.
//
// The armed record-lint uniqueness rules (issue_id_unique, intent_lifecycle,
// spec_id_unique) stay as the scheme's fail-safe — the cheap assertion that the
// scheme held — never the primary defence (adr-45 ruling 5).
package recordid

import (
	"regexp"
	"strings"
	"sync"
)

// idRe matches a record filename <prefix>-<N>[-<slug>].md and captures N. The
// prefix is a fixed family tag (iss/itd/spc); it is regexp-quoted defensively so
// a caller can never inject metacharacters through it.
//
// Each family's pattern is compiled once and shared: the resolver and peers read
// it once per record file, and a *regexp.Regexp is safe for concurrent use
// (iss-2609261943168303). The cache holds one entry per family tag a caller
// names, and every caller names a fixed one.
func idRe(prefix string) *regexp.Regexp {
	if re, ok := idReByPrefix.Load(prefix); ok {
		return re.(*regexp.Regexp)
	}
	re, _ := idReByPrefix.LoadOrStore(prefix,
		regexp.MustCompile(`^`+regexp.QuoteMeta(prefix)+`-([0-9]+)(?:-[a-z0-9-]+)?\.md$`))
	return re.(*regexp.Regexp)
}

// idReByPrefix is idRe's compiled pattern per family tag.
var idReByPrefix sync.Map

// FilenameNumRe is the canonical record-filename grammar for a prose-handle
// family (iss/itd/spc): <prefix>-<N>[-<slug>].md, capturing N. It is the ONE
// grammar the read-side resolver matches, so a second copy in another package
// would drift and let a gate accept a filename the resolver later refuses when
// the record is cited. It is exported so record-lint validates each store's
// filenames against exactly this pattern rather than a looser local copy that
// accepted an arbitrary tail (iss-2608270908346617).
func FilenameNumRe(prefix string) *regexp.Regexp { return idRe(prefix) }

// NameClaimRe matches a record file name that claims an id of one of the
// families tags names, capturing the id as spelled. It is the loosest reading a
// reader gives a name (FilenameNumRe is the well-formed one), so a reader that
// holds a name to it passes no claimant over: the release cut, the findings
// gate, the lint and the embark id rule read the one pattern.
func NameClaimRe(tags ...string) *regexp.Regexp {
	quoted := make([]string, len(tags))
	for i, t := range tags {
		quoted[i] = regexp.QuoteMeta(t)
	}
	return regexp.MustCompile(`^((?:` + strings.Join(quoted, "|") + `)-[0-9]+)[^/]*\.md$`)
}

// BareFilenameNumRe is the filename grammar of a family whose readers open a
// record by its bare handle alone, <prefix>-<N>.md, capturing N: the reading
// items and dispositions, which the outstanding report, the item locator and
// capture's disposition walk each find as `<handle>.md` and nothing else. A gate
// holding such a family to FilenameNumRe passed a `<prefix>-<N>-<slug>.md` no
// reader ever opens (iss-2608300929274006).
func BareFilenameNumRe(prefix string) *regexp.Regexp {
	return regexp.MustCompile(`^` + regexp.QuoteMeta(prefix) + `-([0-9]+)\.md$`)
}
