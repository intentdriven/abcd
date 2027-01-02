// Package decide is the WRITE side of the architecture decision record: `abcd
// decide --adr "<title>"` mints an ADR id and lays the skeleton the store's
// existing files carry, under `.abcd/development/decisions/adrs/`. A decision
// that is not an ADR is recorded by bare `abcd decide "<text>"` through
// internal/core/decisions instead.
//
// It exists because ADRs were the last record family allocating by hand. Two
// branches minted `0055` and `0056` on the same day for different decisions —
// the add/add collision the timestamp mint removed for captures, intents and
// specs — and the 2026-09-01 ruling (dcn-2609010000000007) took
// the family onto the same seam: an ADR filed from then on is
// `adr-<yymmddHHMMSS><rrrr>`, in a file the stamp orders. The hand-numbered
// ordinals `0001`–`0058` keep their ids and their filenames; nothing is
// renumbered, and every reader admits both vintages through one derivation
// (`recordid.CanonADRID` / `recordid.ADRFileID`).
//
// The boundary is the same one the intent and spec stores draw: the core owns
// the ID, the DATE, the FILENAME and the record's structure; a human owns every
// word of the decision. The skeleton this package writes states nothing — it
// carries the four sections the store's README specifies, each with the question
// it answers, and `status: proposed`, because a freshly minted file is a draft
// whose decision is not yet locked and only its author can say otherwise.
package decide

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// ADRsRelDir is the decision store, repo-relative and slash-separated: the
// resolver's own spelling, so the mint and every lookup name one directory.
const ADRsRelDir = recordid.ADRsRelDir

// adrFamily is the store's id prefix, the family tag the mint splices into every
// native adr id.
const adrFamily = "adr"

// minter is the ADR family's record-id mint seam (adr-45; per-family adoption as
// configuration, ruling 3). The zero value is the production configuration —
// real clock, crypto entropy; tests inject both so a same-instant case is
// deterministic.
var minter recordid.Minter

// mintRetryBudget bounds how many fresh ids one mint draws when a candidate
// already names a record in this checkout — the same-second, same-suffix
// coincidence, redrawn rather than bumped (spc-33 ruling 2). It mirrors the
// intent and spec stores' budget.
const mintRetryBudget = 8

// mintLockTimeout bounds how long Create waits for the store mint lock. A var
// (not const) so a test can shorten it to exercise contention.
var mintLockTimeout = 5 * time.Second

// slugRe is the kebab-case shape a derived slug must land in before it may
// become a filename.
var slugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// Decision is one minted decision record: what it is called, where it landed,
// and the id every citation of it resolves through.
type Decision struct {
	ID    string `json:"id"`
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Date  string `json:"date"`
	Path  string `json:"path"`
	// Redacted counts the spans the redactor replaced in the title before the
	// record was written.
	Redacted int `json:"redacted,omitempty"`
}

// Create mints a decision record for title and writes its skeleton, returning
// what it minted. On any refusal nothing is written.
//
// The id is drawn through the shared record-id seam and reads no maximum (adr-45
// ruling 2): the clock orders the ids and the entropy separates two minters in
// the same second, so a sibling checkout — which no lock here can see — needs no
// coordination to stay distinct. That is the whole point of the change: the
// hand-numbered ordinal had exactly the cross-branch collision no convention can
// close.
func Create(repoRoot, title string) (Decision, error) {
	return create(repoRoot, title, renderSkeleton)
}

// Stated is a decision whose words are already written: a setup offer that
// states a rule the person accepts at a prompt (the drain eligibility record,
// ruling BX2) mints it through the same seam as Create, so its id, date and
// filename come from the one allocator. The person's yes to the offer is the
// decision, so the record is written accepted.
type Stated struct {
	// Title becomes the H1 and the slug, redacted as Create's is.
	Title string
	// Frontmatter is extra frontmatter lines, each "key: value\n", written
	// after the store's nine keys.
	Frontmatter string
	// Body is everything below the H1: the four sections the store carries.
	Body string
}

// CreateStated mints a decision record for s and writes it accepted. On any
// refusal nothing is written.
func CreateStated(repoRoot string, s Stated) (Decision, error) {
	return create(repoRoot, s.Title, func(d Decision) string { return renderStated(d, s) })
}

func create(repoRoot, title string, render func(Decision) string) (Decision, error) {
	trimmed := strings.Join(strings.Fields(title), " ")
	if trimmed == "" {
		return Decision{}, fmt.Errorf("decide: refusing to mint a decision with an empty title")
	}
	// Redact the caller's text through the one canonical scanner BEFORE anything
	// derived from it is built. The slug becomes the committed filename and is
	// derived straight from this title, so a secret or a home path in the prose
	// would otherwise reach the path as well as the body — the leak the intent and
	// capture stores already close at their own mint.
	redacted, spans, err := redactDecisionText(repoRoot, trimmed)
	if err != nil {
		return Decision{}, err
	}
	slugCap, err := layered.RecordSlugCap(repoRoot)
	if err != nil {
		return Decision{}, fmt.Errorf("decide: %w", err)
	}
	slug, err := deriveSlug(redacted, slugCap)
	if err != nil {
		return Decision{}, err
	}

	var created Decision
	err = withMintLock(repoRoot, func() error {
		// Minted under the lock, so the presence check and the write below are one
		// critical section: no decision in this checkout can take the id between
		// the two, and the filename the id forms is free by construction.
		id, err := mintADRID(repoRoot)
		if err != nil {
			return err
		}
		stamp := strings.TrimPrefix(id, adrFamily+"-")
		name := stamp + "-" + slug + ".md"
		rel := filepath.Join(ADRsRelDir, name)
		created = Decision{
			ID:    id,
			Slug:  slug,
			Title: redacted,
			// The date comes off the minted stamp rather than a second clock
			// reading: one id, one instant, and a record whose frontmatter date can
			// never disagree with the file it is written in.
			Date:     recordid.DateFromStamp(stamp),
			Path:     rel,
			Redacted: spans,
		}
		body := render(created)
		if err := fsutil.WriteFileAtomic(filepath.Join(repoRoot, filepath.FromSlash(rel)), []byte(body), 0o644); err != nil {
			return fmt.Errorf("decide: writing %s: %w", rel, err)
		}
		return nil
	})
	if err != nil {
		return Decision{}, err
	}
	return created, nil
}

// deriveSlug lowercases the title, collapses non-[a-z0-9] runs to a single
// hyphen, trims the ends, caps the length, and insists the result is kebab-case
// and non-empty — the slug becomes a filename, so it is validated before any
// path is built.
func deriveSlug(title string, maxLen int) (string, error) {
	collapsed := recordid.Slug(title, maxLen)
	if collapsed == "" {
		return "", fmt.Errorf("decide: title %q has no slug-able characters", title)
	}
	if !slugRe.MatchString(collapsed) {
		return "", fmt.Errorf("decide: derived slug %q is not kebab-case", collapsed)
	}
	return collapsed, nil
}

// mintADRID draws a native adr id that names no decision in this checkout. A
// candidate already present is the same-second, same-suffix coincidence inside
// one checkout, and it is redrawn, never bumped: a bump would re-derive the next
// id from the store's occupancy, a miniature maximum-plus-one (spc-33 ruling 2).
// Called under the mint lock so the check and the caller's write are atomic
// within the checkout.
func mintADRID(repoRoot string) (string, error) {
	for attempt := 0; attempt < mintRetryBudget; attempt++ {
		id, err := minter.Mint(adrFamily)
		if err != nil {
			return "", err
		}
		if !adrPresent(repoRoot, id) {
			return id, nil
		}
	}
	return "", fmt.Errorf("decide: could not mint a free adr id after %d draws", mintRetryBudget)
}

// adrPresent reports whether id names a file in the decision store, judged by
// the ONE shared filename derivation the read-side resolver uses. It sees both
// vintages — an ordinal file and a stamped one — because that derivation does,
// so the mint can never re-issue an id some citation already resolves.
func adrPresent(repoRoot, id string) bool {
	entries, err := os.ReadDir(filepath.Join(repoRoot, filepath.FromSlash(ADRsRelDir)))
	if err != nil {
		return false // absent store is soft; the mint creates it
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if recordid.ADRFileID(e.Name()) == id {
			return true
		}
	}
	return false
}

// Count is how many architecture decision records the store holds, both id
// vintages, judged by the same filename derivation as adrPresent; an absent
// store holds none. It writes nothing.
func Count(repoRoot string) (int, error) {
	entries, err := os.ReadDir(filepath.Join(repoRoot, filepath.FromSlash(ADRsRelDir)))
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() && recordid.ADRFileID(e.Name()) != "" {
			n++
		}
	}
	return n, nil
}

// renderSkeleton lays out the record shape every file in the store carries: the
// nine frontmatter keys, the `ADR-<id>: <Title>` H1, and the four body sections
// the store README specifies, each carrying the question it answers rather than
// an answer nobody has given yet.
func renderSkeleton(d Decision) string {
	var b strings.Builder
	// proposed, not accepted: the binary knows an id and a date, and cannot know
	// that a decision is in force. The author accepts it (Accept, `abcd decide
	// accept`) in the change that states the decision.
	b.WriteString(renderKeys(d, "proposed"))
	b.WriteString(renderCloseAndTitle(d))
	b.WriteString("## Context\n\n")
	b.WriteString("_What forced the decision? What constraints were already locked?_\n\n")
	b.WriteString("## Decision\n\n")
	b.WriteString("_The decision as a positive declaration: \"We will X.\" Accept it with `abcd decide accept " + d.ID + "` once it is in force._\n\n")
	b.WriteString("## Alternatives Considered\n\n")
	b.WriteString("_2–4 options laid out fairly, the chosen one among them; for each, why it was rejected or chosen._\n\n")
	b.WriteString("## Consequences\n\n")
	b.WriteString("_What follows — what is now easier, what is now harder, what new obligations this creates._\n")
	return b.String()
}

// renderKeys writes the opening delimiter and the store's nine frontmatter
// keys with the status given, leaving the block open for a caller's extra keys.
func renderKeys(d Decision, status string) string {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("id: " + d.ID + "\n")
	b.WriteString("slug: " + d.Slug + "\n")
	b.WriteString("status: " + status + "\n")
	b.WriteString("date: " + d.Date + "\n")
	b.WriteString("supersedes: null\n")
	b.WriteString("superseded_by: null\n")
	b.WriteString("related_intents: []\n")
	b.WriteString("related_rfcs: []\n")
	b.WriteString("related_adrs: []\n")
	return b.String()
}

// renderCloseAndTitle writes the closing delimiter and the `ADR-<id>: <Title>`
// H1 below it.
func renderCloseAndTitle(d Decision) string {
	return "---\n\n# ADR-" + strings.TrimPrefix(d.ID, adrFamily+"-") + ": " + d.Title + "\n\n"
}

// renderStated lays out a stated record: the store's frontmatter keys with
// `status: accepted`, the caller's extra keys, the H1, and the caller's body.
// It is built from the same two pieces as the skeleton, so it never searches
// the skeleton for a delimiter.
func renderStated(d Decision, s Stated) string {
	return renderKeys(d, "accepted") + s.Frontmatter + renderCloseAndTitle(d) + s.Body
}

// redactDecisionText sanitises the caller's title through the ONE canonical
// detector — the same scanner the transcript store, the capture ledger, the
// intent store and the launch bundler use.
//
// It FAILS CLOSED on a degraded scanner, taking the intent store's stance rather
// than capture's redact-and-report one: an ADR is durable committed prose, and a
// broken detector must never let an unredacted secret reach it under a false
// "clean" signal. It reuses scanner.Redact, the single masking primitive, so no
// second scanner or masking rule is introduced.
func redactDecisionText(repoRoot, text string) (string, int, error) {
	sc, err := scanner.New(repoRoot)
	if err != nil {
		return "", 0, fmt.Errorf("decide: refusing to persist text with an unavailable scanner: %w", err)
	}
	if unavail, reason := sc.Unavailable(); unavail {
		return "", 0, fmt.Errorf("decide: refusing to persist text with a degraded scanner: %s", reason)
	}
	findings := sc.ScanText(text, "decide")
	// A repository's opt-in scanner augmenter (gitleaks) runs inside
	// ScanText, and a run that failed degrades the scanner during it.
	if unavail, reason := sc.Unavailable(); unavail {
		return "", 0, fmt.Errorf("decide: refusing to persist text with a degraded scanner: %s", reason)
	}
	if len(findings) == 0 {
		return text, 0, nil
	}
	out, spans := scanner.Redact(text, findings)
	return out, spans, nil
}

// withMintLock runs fn while holding an exclusive advisory lock over the
// decision store. It serialises the presence check and the write of one mint
// against concurrent abcd processes in the SAME checkout, which is the one clash
// — same second, same suffix, one directory — that time and entropy leave to the
// store to arbitrate (spc-33 ruling 2). It cannot see a sibling checkout and does
// not need to: the mint reads no maximum, so two checkouts never share the state
// a lock would have to protect. It locks the store's own directory through
// fsutil.WithDirLock, so no lock artefact is left in the committed record tree
// and a symlinked store is refused; fn's own error passes through unchanged.
func withMintLock(repoRoot string, fn func() error) error {
	dir := filepath.Join(repoRoot, filepath.FromSlash(ADRsRelDir))
	// Every level is created and proved real, ancestors included: a leaf
	// Lstat followed by os.MkdirAll refuses a symlinked adrs/ but follows a
	// symlinked .abcd/development and mints the ADR under its target.
	if err := fsutil.EnsureRealDirAll(repoRoot, ADRsRelDir, 0o755); err != nil {
		return fmt.Errorf("decide: creating %s: %w", ADRsRelDir, err)
	}
	ran := false
	err := fsutil.WithDirLock(dir, mintLockTimeout, func() error {
		ran = true
		return fn()
	})
	switch {
	case ran || err == nil:
		return err
	case errors.Is(err, fsutil.ErrLockContention):
		return fmt.Errorf("decide: could not acquire mint lock within %s", mintLockTimeout)
	}
	return fmt.Errorf("decide: opening mint lock on %s: %w", ADRsRelDir, err)
}
