package capture

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/core/dryrun"
	"github.com/intentdriven/abcd/internal/core/embargo/storepath"
	"github.com/intentdriven/abcd/internal/core/grounds"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/issuerecord"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/provenance"
	"github.com/intentdriven/abcd/internal/core/record/findingkey"
	"github.com/intentdriven/abcd/internal/core/record/match"
	"github.com/intentdriven/abcd/internal/core/relink"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// mutationPreamble runs the idempotent pre-mutation steps: sweep orphan
// placeholders and (re-)assert the symlink-refused directory shape. Read-only
// entry points (List, Status) deliberately skip it.
//
// The orphan sweep runs UNDER the ledger lock (iss-102): a >60s-stalled capture
// fills its reserved placeholder via commitCapture, which now also holds the
// ledger lock, so the sweep's classify-then-unlink can no longer interleave with
// a commit's fill and delete a just-committed issue file.
func mutationPreamble(repoRoot, issuesRoot string) error {
	return mutationPreambleWith(withLedgerLock, repoRoot, issuesRoot)
}

// ledgerLocker runs fn under the ledger lock. withLedgerLock takes it;
// heldLedgerLock is what a caller already holding it passes, since the flock
// is not reentrant and a second acquisition in one process waits out its
// budget and fails.
type ledgerLocker func(repoRoot, issuesRoot string, fn func() error) error

// heldLedgerLock is the ledgerLocker of a caller that holds the ledger lock
// already: it asserts the ledger's directories, as withLedgerLock does before
// it locks, and runs fn in the caller's hold.
func heldLedgerLock(repoRoot, issuesRoot string, fn func() error) error {
	if err := ensureLedgerDirs(repoRoot, issuesRoot); err != nil {
		return err
	}
	return fn()
}

func mutationPreambleWith(lock ledgerLocker, repoRoot, issuesRoot string) error {
	if err := lock(repoRoot, issuesRoot, func() error {
		return cleanOrphanPlaceholders(repoRoot, issuesRoot)
	}); err != nil {
		return err
	}
	return ensureLedgerDirs(repoRoot, issuesRoot)
}

// Capture appends a new issue to open/ with an auto-assigned (or forced) iss-N.
// The write is transactional: a zero-byte placeholder is reserved, and on any
// failure it is swept. Returns the committed path under open/.
func Capture(req CaptureRequest) (CaptureResult, error) {
	return captureWith(withLedgerLock, req)
}

// captureHeld is Capture for a caller that already holds the ledger lock and
// needs its own read of the ledger and the filing to be one step: the owed
// audit filer's "link, never double" scan (auditowed.go). Every hold Capture
// would take runs in the caller's instead.
func captureHeld(req CaptureRequest) (CaptureResult, error) {
	return captureWith(heldLedgerLock, req)
}

func captureWith(lock ledgerLocker, req CaptureRequest) (CaptureResult, error) {
	repoRoot, issuesRoot, err := resolveRoots(req.RepoRoot, req.IssuesRoot)
	if err != nil {
		return CaptureResult{}, err
	}
	// The closed enumerations are judged as REQUEST members first, so a value
	// the caller passed is refused in terms of the request and its accepted set
	// rather than as malformed frontmatter the caller never wrote
	// (iss-2608290810037524). Nothing has been written yet.
	if err := validateRequestEnums(req); err != nil {
		return CaptureResult{}, err
	}
	// A finding key is written only in the one shape the pass derives, so the
	// ledger reader and record_schema never meet a key capture wrote and they
	// refuse.
	if req.FindingRef != "" && !findingkey.Valid(req.FindingRef) {
		return CaptureResult{}, refused(fmt.Errorf("capture: finding_ref %q is not a finding key (cfk- and sixteen lowercase hex digits); nothing written", req.FindingRef))
	}
	// Every new issue carries a remedy (ruling BX3 of 2026-09-29, itd-82
	// decision 6): the fix it proposes, or, from an automatic filer with none,
	// the one machine value (ruling H12). Refused before anything is written.
	// A record filed before the rule carries none and stays readable; this
	// judges only a new filing.
	if strings.TrimSpace(req.Remedy) == "" {
		return CaptureResult{}, refused(fmt.Errorf(
			"%w: every new issue carries a remedy — name the fix it proposes, one line; an automatic filer with no fix yet writes %q (nothing captured)",
			ErrRemedyRequired, issueschema.MachineRemedy))
	}
	// A finding fixed in the change at hand (criterion 9 of
	// itd-2611251831138387) is judged as resolve judges a resolution, here,
	// before anything is written: what fixed it, and the impact resolved/
	// requires, never defaulted.
	if req.Fixed != "" || req.FixedImpact != "" {
		if strings.TrimSpace(req.Fixed) == "" {
			return CaptureResult{}, refused(fmt.Errorf("capture: --fixed names what fixed the finding; nothing captured"))
		}
		impact, err := changelog.ParseImpact(req.FixedImpact)
		if err != nil {
			return CaptureResult{}, refused(fmt.Errorf("capture --fixed: %w; nothing captured", err))
		}
		req.FixedImpact = string(impact)
	}
	// Each outside report's address is judged, and written from its checked
	// parts, before anything is written (itd-2612251109551385).
	if req.ReportedIn, err = reportsForWrite(repoRoot, req.ReportedIn); err != nil {
		return CaptureResult{}, err
	}
	// A found_at that names a path must name one in THIS checkout
	// (iss-2609120511058115). Checked before the preamble, so a refused capture
	// writes nothing at all — not even the ledger directories.
	slugCap, err := layered.RecordSlugCap(repoRoot)
	if err != nil {
		return CaptureResult{}, err
	}
	if err := checkFoundAt(repoRoot, req.FoundAt); err != nil {
		return CaptureResult{}, err
	}
	// Redact the free-text INPUTS, before the slug is normalised and before the
	// record is rendered. Redacting the rendered file instead treats the
	// structural fields as free text: a home path in the body reaches the
	// caller-derived slug, redaction rewrites it to a bracketed placeholder, and
	// the kebab-case check then REFUSES the capture — turning a leak into a lost
	// finding, which is the outcome this whole path exists to avoid. Normalising
	// after redaction strips the placeholder's brackets instead.
	//
	// Only free text is touched. id, severity, category and source are generated
	// or enum-constrained, so they carry nothing to redact and must not be
	// rewritten. It runs before the preamble, so its one refusal
	// (identityRefusal) writes nothing at all.
	var redacted int
	var degraded string
	var redactErr error
	req.Text, req.Slug, req.FoundAt, req.FoundDuring, redacted, degraded, redactErr =
		redactCaptureInputs(repoRoot, req.Text, req.Slug, req.FoundAt, req.FoundDuring)
	if redactErr != nil {
		return CaptureResult{}, redactErr
	}
	// The remedy is free text too, and the drain hands it to a lane as the brief
	// (itd-82), so it is redacted by the same redactor and counted with the rest.
	{
		r, n, deg, err := redactLedgerText(repoRoot, req.Remedy)
		if err != nil {
			return CaptureResult{}, err
		}
		req.Remedy, redacted = r, redacted+n
		if deg != "" {
			degraded = deg
		}
	}
	// What fixed it is the resolution note, free text redacted as resolve
	// redacts its note.
	if req.Fixed != "" {
		r, n, deg, err := redactLedgerText(repoRoot, strings.TrimSpace(req.Fixed))
		if err != nil {
			return CaptureResult{}, err
		}
		req.Fixed, redacted = r, redacted+n
		if deg != "" {
			degraded = deg
		}
	}
	if err := mutationPreambleWith(lock, repoRoot, issuesRoot); err != nil {
		return CaptureResult{}, err
	}
	// The targets go through the ONE blocked_by validator link shares
	// (link.go): shape, no self-edge, existence in any status folder, duplicates
	// collapsed. The subject is the migrator's ForceID when there is one, since
	// a minted id cannot be named before it exists.
	if req.BlockedBy, err = validateBlockers(issuesRoot, "capture", req.ForceID, req.BlockedBy); err != nil {
		return CaptureResult{}, err
	}

	if strings.TrimSpace(req.FoundDuring) == "" {
		return CaptureResult{}, fmt.Errorf("found_during must be a non-empty string")
	}

	// When no explicit slug was supplied, derive it HERE — from the text that
	// redaction has already rewritten — never from the raw caller text upstream. A
	// caller that kebab-cased the raw text first would smuggle a home path's
	// username past the redactor (which no longer sees a path shape) and into the
	// committed filename (gh-485). Deriving after redaction is what keeps a finding
	// out of the filename; an explicit slug still flows through redactCaptureInputs
	// above.
	if strings.TrimSpace(req.Slug) == "" {
		req.Slug = deriveSlug(req.Text, slugCap)
	}

	slugNorm, err := normaliseSlug(req.Slug, slugCap)
	if err != nil {
		return CaptureResult{}, err
	}
	// Hidden runes — a bidi override, a zero-width rune, a C1 control, DEL — are
	// percent-encoded in the free text the record commits (iss-2608301206073609),
	// with termsafe's one encoder for that boundary. It runs AFTER the slug is
	// derived, because the slug derivation already drops them as separators and
	// an encoded form would put its hex digits into the filename. The line feed
	// and tab stay as they are: the body's structure is not a hidden rune, and a
	// scalar carrying one is still refused by the serialiser as before.
	req.Text = termsafe.EncodeHiddenRunesBlock(req.Text)
	req.FoundAt = termsafe.EncodeHiddenRunesBlock(req.FoundAt)
	req.FoundDuring = termsafe.EncodeHiddenRunesBlock(req.FoundDuring)
	req.Remedy = termsafe.EncodeHiddenRunesBlock(req.Remedy)
	req.Fixed = termsafe.EncodeHiddenRunesBlock(req.Fixed)

	// The mint is timestamp-numeric (adr-45; mechanics per spc-33): it consults
	// no maximum, so the refs-union scan the max+1 allocator needed (iss-115,
	// iss-120) is gone — time orders the ids and entropy separates same-second
	// minters on branches this working tree cannot see.
	issID, placeholder, err := reservePathWith(lock, repoRoot, issuesRoot, slugNorm, req.ForceID)
	if err != nil {
		return CaptureResult{}, err
	}

	result, err := commitCaptureWith(lock, repoRoot, issuesRoot, req, issID, slugNorm, placeholder)
	if err != nil {
		_ = cancelReservation(repoRoot, issuesRoot, placeholder)
		return CaptureResult{}, err
	}
	result.Redacted, result.Degraded = redacted, degraded
	result.NoLocation = strings.TrimSpace(req.FoundAt) == ""
	result.ReportedIn = req.ReportedIn
	// An open record of a grade the findings gate holds a cut for says so at
	// the write, not first at launch ship (iss-2612060937498377).
	result.HoldsCut = result.Status == StateOpen && changelog.BlockingSeverity(string(req.Severity))
	// Machine output carries a repo-relative locator, never an absolute
	// developer-identity path (iss-81).
	result.Path = fsutil.RepoRel(repoRoot, result.Path)
	// The write says whether the record is committed: it never is yet, and a
	// record held only as an untracked file reaches no other branch and no gate
	// (iss-2609100508570527).
	if set, ok := uncommittedLedgerPaths(repoRoot, issuesRoot); ok {
		result.Uncommitted = set[filepath.ToSlash(result.Path)]
	}
	return result, nil
}

// validateRequestEnums refuses a severity, category or source outside its
// closed vocabulary, naming the member and the accepted set — the same sets,
// from core/issueschema, the record validator reads.
func validateRequestEnums(req CaptureRequest) error {
	switch {
	case !validSeverities[req.Severity]:
		return &FieldValueError{Field: "severity", Value: string(req.Severity), Accepted: issueschema.Severities}
	case !validCategories[req.Category]:
		return &FieldValueError{Field: "category", Value: string(req.Category), Accepted: issueschema.Categories}
	case !validSources[req.Source]:
		return &FieldValueError{Field: "source", Value: string(req.Source), Accepted: issueschema.Sources}
	}
	return nil
}

func commitCapture(repoRoot, issuesRoot string, req CaptureRequest, issID, slug, placeholder string) (CaptureResult, error) {
	return commitCaptureWith(withLedgerLock, repoRoot, issuesRoot, req, issID, slug, placeholder)
}

func commitCaptureWith(lock ledgerLocker, repoRoot, issuesRoot string, req CaptureRequest, issID, slug, placeholder string) (CaptureResult, error) {
	// The disclosure pair (itd-178). origin is DERIVED — a capture's text is
	// written directly rather than derived from another record or a reading
	// item, so its route is researcher-authored (which names the route, not who
	// ran the command) and no request member carries it — while the production
	// mode is the closed choice the caller declared, defaulted here so a
	// captured record always carries both keys.
	stamp, err := provenance.NewStamp(provenance.KindResearcherAuthored, req.ProductionMode)
	if err != nil {
		return CaptureResult{}, fmt.Errorf("capture: %w", err)
	}
	fields := []kv{
		{"schema_version", 1},
		{"id", issID},
		{"slug", slug},
		{"severity", string(req.Severity)},
		{"category", string(req.Category)},
		{"source", string(req.Source)},
		{"found_during", req.FoundDuring},
	}
	fm := map[string]any{
		"schema_version": 1,
		"id":             issID,
		"slug":           slug,
		"severity":       string(req.Severity),
		"category":       string(req.Category),
		"source":         string(req.Source),
		"found_during":   req.FoundDuring,
	}
	// Written bare, like every other machine-read scalar: a quoted value reads as
	// a different string to the line scanner the gate compares against.
	fields = append(fields,
		kv{provenance.KeyOrigin, rawScalar(stamp.OriginValue())},
		kv{provenance.KeyProductionMode, rawScalar(stamp.ModeValue())})
	fm[provenance.KeyOrigin] = stamp.OriginValue()
	fm[provenance.KeyProductionMode] = stamp.ModeValue()
	if req.FoundAt != "" {
		fields = append(fields, kv{"found_at", req.FoundAt})
		fm["found_at"] = req.FoundAt
	}
	// lapsed_at is never defaulted: the value is the instant the discipline gave
	// way, and inventing one at write-up would be the reconstruction the lapse log
	// exists to measure (spc-60). It IS trimmed, and the trim is what keeps the two
	// gates agreeing: the reader trims before judging, so an all-whitespace value
	// reads as absent and passes, while the committed-ledger gate reads the same
	// bytes as a present value that is no RFC 3339 instant and blocks. Writing the
	// padding would therefore commit a record capture goes on reading while its own
	// record_schema blocker says it refuses and skips it. Nothing else is
	// normalised — a value that survives the trim is written exactly as given.
	if lapsedAt := strings.TrimSpace(req.LapsedAt); lapsedAt != "" {
		fields = append(fields, kv{"lapsed_at", lapsedAt})
		fm["lapsed_at"] = lapsedAt
	}
	// The remedy is trimmed for the same reason lapsed_at is. Capture has already
	// refused a blank one, so the key is always written on a new record.
	if remedy := strings.TrimSpace(req.Remedy); remedy != "" {
		fields = append(fields, kv{"remedy", remedy})
		fm["remedy"] = remedy
	}
	if req.RelatedIntents != nil {
		fields = append(fields, kv{"related_intents", req.RelatedIntents})
		fm["related_intents"] = req.RelatedIntents
	}
	if req.RelatedSpecs != nil {
		fields = append(fields, kv{"related_specs", req.RelatedSpecs})
		fm["related_specs"] = req.RelatedSpecs
	}
	if req.BlockedBy != nil {
		fields = append(fields, kv{"blocked_by", req.BlockedBy})
		fm["blocked_by"] = req.BlockedBy
	}
	// Written bare: the key is machine-read, and its shape (already checked)
	// holds nothing a quote would protect.
	if req.FindingRef != "" {
		fields = append(fields, kv{"finding_ref", rawScalar(req.FindingRef)})
		fm["finding_ref"] = req.FindingRef
	}

	// A fixed finding's record is the resolved one, judged as resolved/ judges
	// it, and written there in place of the placeholder.
	target, dst := StateOpen, placeholder
	if req.Fixed != "" {
		fields = append(fields, kv{"resolution", req.Fixed}, kv{"impact", rawScalar(req.FixedImpact)})
		fm["resolution"], fm["impact"] = req.Fixed, req.FixedImpact
		target, dst = StateResolved, filepath.Join(issuesRoot, statusDirName[StateResolved], filepath.Base(placeholder))
	}
	// The outside reports the issue came from, and the sentence their record
	// carries (itd-2612251109551385). The sentence joins the body here, after
	// the slug and the filing-time match have read the caller's own words.
	body := req.Text
	if len(req.ReportedIn) > 0 {
		fields = append(fields, kv{issueschema.ReportedInKey, req.ReportedIn})
		fm[issueschema.ReportedInKey] = req.ReportedIn
		body = withReporterSentence(body)
	}
	if err := validateStrict(fm); err != nil {
		return CaptureResult{}, err
	}
	if err := validateInvariants(fm, target, dst); err != nil {
		return CaptureResult{}, err
	}

	content, err := buildIssueText(fields, body)
	if err != nil {
		return CaptureResult{}, err
	}
	if err := refuseUnrenderableBody(filepath.ToSlash(fsutil.RepoRel(repoRoot, placeholder)), content); err != nil {
		return CaptureResult{}, err
	}

	// The checksum re-read + fill runs UNDER the ledger lock (iss-102): the orphan
	// sweep (mutationPreamble) also holds this lock, so a >60s-stalled commit can no
	// longer land its fill in the sweep's classify-then-unlink window and have the
	// just-committed file deleted. If the sweep reclaimed the placeholder first, the
	// re-read fails and the capture reports an error rather than a false success.
	var result CaptureResult
	err = lock(repoRoot, issuesRoot, func() error {
		// Guard the overwrite: the placeholder must still be the zero-byte file we
		// reserved (expected_checksum = sha256("")).
		_, checksum, rerr := readWithChecksum(placeholder)
		if rerr != nil {
			return rerr
		}
		if checksum != emptyChecksum {
			return fmt.Errorf("%w: placeholder %s changed since reservation", ErrChecksumMismatch, placeholder)
		}
		if ledgerRaceHook != nil {
			ledgerRaceHook("write", placeholder)
		}
		// Written inside the ledger's os.Root (iss-2609012037143368): an ancestor
		// swapped since the re-read above cannot carry the record out of the
		// checkout.
		// The filing-time match (itd-2609212137116617) runs here, under the
		// ledger lock, so the ledger it reads is the one the record joins. It
		// adds links to the content and never fails the write.
		var matched *match.Outcome
		if req.Match != nil {
			text := req.Text
			if req.MatchText != "" {
				text = req.MatchText
			}
			content, matched = matchAndLink(repoRoot, issuesRoot, *req.Match, text, req.MatchExcept, content, fm)
		}
		if dst != placeholder {
			// The placeholder goes first, under the same hold, so no reader
			// sees the id in two folders; a write that then fails leaves
			// nothing, and the refusal says so.
			if rerr := removeLedgerFile(repoRoot, issuesRoot, placeholder); rerr != nil {
				return rerr
			}
		}
		if werr := writeLedgerFile(repoRoot, issuesRoot, dst, []byte(content)); werr != nil {
			return werr
		}
		result = CaptureResult{ID: issID, Slug: slug, Path: dst, Status: target, Match: matched}
		return nil
	})
	if err != nil {
		return CaptureResult{}, err
	}
	return result, nil
}

// Resolve moves an open issue to resolved/, writing the resolution note and the
// product impact. resolved/ is gated by issue_impact_valid, so the impact is
// validated against the shared changelog enum up front (empty or invalid is
// refused, never defaulted) and stamped bare alongside the note — the tool's own
// resolve path can never mint a record its own blocker rejects.
//
// The optional ByIntent/BySpec/ByCommit members land as the structured
// resolved_by object (spc-25) in the same atomic transition. Ids are validated
// for existence in their record store before anything is written; the sha must
// name a commit HEAD reaches (commitReachable), since RS003 refuses any other
// stamp at the gate on every branch that carries the record, and a resolution
// stamped too early waits there for an hour rather than here for a merge
// (iss-2612061106219727). No members → no
// resolved_by key at all: provenance is optional, never defaulted.
func Resolve(req ResolveRequest) (TransitionResult, error) {
	res, _, err := resolve(req, false)
	return res, err
}

// PlanResolve is Resolve's dry run (iss-2611281623098395): every check
// Resolve makes, in the order it makes them, so it refuses exactly as Resolve
// would, and the plan of what Resolve would write — the record's move with the
// bytes it would carry, and each file whose links the move repoints — with
// nothing written, no lock taken and nothing provisioned.
func PlanResolve(req ResolveRequest) (TransitionResult, dryrun.Plan, error) {
	return resolve(req, true)
}

func resolve(req ResolveRequest, dry bool) (TransitionResult, dryrun.Plan, error) {
	impact, err := changelog.ParseImpact(req.Impact)
	if err != nil {
		return TransitionResult{}, dryrun.Plan{}, refused(fmt.Errorf("resolve: %w", err))
	}
	rb, err := resolveProvenance(req)
	if err != nil {
		return TransitionResult{}, dryrun.Plan{}, err
	}
	// Validated BEFORE the move, like the impact: a resolution is a conjecture
	// being closed, and recording the route without the reasoning is the thing
	// itd-179 exists to stop. resolveRoots is called for the redactor's repo root
	// alone — the transition below resolves them again for the move itself.
	rr, _, err := resolveRoots(req.RepoRoot, req.IssuesRoot)
	if err != nil {
		return TransitionResult{}, dryrun.Plan{}, err
	}
	g, gRedacted, gDegraded, err := optionalGrounds(rr, "resolve", req.Grounds)
	if err != nil {
		return TransitionResult{}, dryrun.Plan{}, err
	}
	// Validated BEFORE the move, like every other member: the field's job is to
	// take a record OUT of a release, so a value the derivation cannot read is
	// worse than no value at all — it would sit in the ledger looking like an
	// exclusion and never be one.
	if req.ShippedIn != "" && !reShippedIn.MatchString(req.ShippedIn) {
		return TransitionResult{}, dryrun.Plan{}, refused(fmt.Errorf(
			"resolve: --shipped-in %q is not a release tag (want vMAJOR.MINOR.PATCH); nothing written", req.ShippedIn))
	}
	if err := validateRestampMode(req.ProductionMode); err != nil {
		return TransitionResult{}, dryrun.Plan{}, refused(fmt.Errorf("resolve: %w", err))
	}
	extras := []kv{{"impact", rawScalar(string(impact))}}
	if req.ShippedIn != "" {
		// rawScalar, like impact above: a plain string is double-quoted by
		// yamlScalar, and the derivation reads the RAW scalar, so a quoted value
		// arrives as `"v0.6.2"` and fails its own shape check. The first draft of
		// this feature wrote it quoted and read it bare, so the field never
		// excluded anything even once the property was allowed.
		extras = append(extras, kv{"shipped_in", rawScalar(req.ShippedIn)})
	}
	if rb != nil {
		var members nested
		if rb.Intent != "" {
			members = append(members, kv{"intent", rb.Intent})
		}
		if rb.Spec != "" {
			members = append(members, kv{"spec", rb.Spec})
		}
		if rb.Commit != "" {
			members = append(members, kv{"commit", rb.Commit})
		}
		extras = append(extras, kv{"resolved_by", members})
	}
	res, plan, err := transition(req.RepoRoot, req.IssuesRoot, req.ID, "resolve", "resolution", req.Resolution,
		extras, g, req.ProductionMode, StateResolved, dry)
	if err != nil {
		return TransitionResult{}, dryrun.Plan{}, err
	}
	res.ResolvedBy = rb
	res.Redacted += gRedacted
	if res.Degraded == "" {
		res.Degraded = gDegraded
	}
	return res, plan, nil
}

// resolveProvenance validates the resolved_by members before any write: id
// shape and store existence for --intent/--spec (via the shared findRecordFile
// probe promote's link mode also uses), shape and reachability from HEAD for
// --commit (commitReachable). Returns nil when no member was supplied.
func resolveProvenance(req ResolveRequest) (*ResolvedBy, error) {
	if req.ByIntent == "" && req.BySpec == "" && req.ByCommit == "" {
		return nil, nil
	}
	repoRoot, _, err := resolveRoots(req.RepoRoot, req.IssuesRoot)
	if err != nil {
		return nil, err
	}
	if req.ByIntent != "" {
		if !reItdID.MatchString(req.ByIntent) {
			return nil, refused(fmt.Errorf("resolve: --intent %q does not match ^itd-[0-9]+$; nothing written", req.ByIntent))
		}
		if _, ok, err := findRecordFile(repoRoot, intentStoreRelDirs(), req.ByIntent); err != nil {
			return nil, fmt.Errorf("resolve: --intent %s: %w; nothing written", req.ByIntent, err)
		} else if !ok {
			return nil, refused(fmt.Errorf("resolve: --intent %s not found in the intent store; nothing written", req.ByIntent))
		}
	}
	if req.BySpec != "" {
		if !reSpcID.MatchString(req.BySpec) {
			return nil, refused(fmt.Errorf("resolve: --spec %q does not match ^spc-[0-9]+$; nothing written", req.BySpec))
		}
		if _, ok, err := findRecordFile(repoRoot, specStoreRelDirs(), req.BySpec); err != nil {
			return nil, fmt.Errorf("resolve: --spec %s: %w; nothing written", req.BySpec, err)
		} else if !ok {
			return nil, refused(fmt.Errorf("resolve: --spec %s not found in the spec store; nothing written", req.BySpec))
		}
	}
	if req.ByCommit != "" && !reCommitSha.MatchString(req.ByCommit) {
		return nil, refused(fmt.Errorf("resolve: --commit %q is not a 7-64 char lowercase hex sha; nothing written", req.ByCommit))
	}
	if req.ByCommit != "" {
		if err := commitReachable(repoRoot, req.ByCommit); err != nil {
			return nil, err
		}
	}
	return &ResolvedBy{Intent: req.ByIntent, Spec: req.BySpec, Commit: req.ByCommit}, nil
}

// maxCommitAnswer bounds what git may answer about one stamped commit.
const maxCommitAnswer = 1 << 16

// commitCheckTimeout bounds the whole reachability check, since a hook can
// reach resolve and a hook runs on the host's clock.
const commitCheckTimeout = 30 * time.Second

// commitReachable refuses a --commit stamp RS003 would refuse later, at
// preflight or CI, on every branch carrying the record
// (iss-2612061106219727): one that names no commit in this repository, and one
// HEAD does not reach, which it names the branches holding, so the stamp waits
// until the fix is merged in. History is read as stored, as the gate reads it.
// A ledger in no repository has nothing to check a stamp against, as RS003
// has not, and keeps the shape check alone. An embargo store's ledger needs
// the commit to exist and no more: its branch carries records, never the fix,
// and no gate reads it (the store's plan checks the stamp itself).
func commitReachable(repoRoot, sha string) error {
	if !gitutil.RepoShaped(repoRoot) {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), commitCheckTimeout)
	defer cancel()
	out, missing, err := gitutil.RunCappedExitOneAsStoredContext(ctx, repoRoot, maxCommitAnswer, "rev-parse", "--verify", "-q", sha+"^{commit}")
	if err != nil {
		return fmt.Errorf("resolve: --commit %s: reading the commit: %w; nothing written", sha, err)
	}
	if missing {
		return refused(fmt.Errorf("resolve: --commit %s names no commit in this repository, which RS003 refuses; nothing written", sha))
	}
	// git resolves a short name as a ref before an abbreviated object name, so
	// a tag or branch spelled in hex would otherwise answer for a commit that
	// does not exist. The stamp must be a commit's own name: the resolved
	// object has to begin with it, and every later read uses that full name.
	full := strings.TrimSpace(string(out))
	if !strings.HasPrefix(full, sha) {
		return refused(fmt.Errorf("resolve: --commit %s is not the start of a commit's own object name (it names a ref, a tag object, or is longer than this repository's hashes); give the commit's object name; nothing written", sha))
	}
	if storepath.HasStoreShape(repoRoot) {
		return nil
	}
	_, off, err := gitutil.RunCappedExitOneAsStoredContext(ctx, repoRoot, maxCommitAnswer, "merge-base", "--is-ancestor", full, "HEAD")
	if err != nil {
		return fmt.Errorf("resolve: --commit %s: reading whether HEAD reaches it: %w; nothing written", sha, err)
	}
	if !off {
		return nil
	}
	held := "no branch"
	// The holding branches are read as stored too, so a replace ref or graft cannot
	// name a branch that does not hold the commit, or hide one that does.
	if out, err := gitutil.RunCappedBytesAsStoredContext(ctx, repoRoot, "", maxCommitAnswer, "branch", "--all", "--contains", full, "--format=%(refname:short)"); err != nil {
		held = "branches that could not be listed"
	} else if names := strings.Fields(string(out)); len(names) > 0 {
		held = termsafe.SanitizeLine(strings.Join(names, ", "))
	}
	return refused(fmt.Errorf("resolve: --commit %s is not reachable from HEAD (it is on %s), which RS003 refuses; merge the fix in, then resolve; nothing written", sha, held))
}

// reShippedIn is the release-tag shape the derivation accepts. It is duplicated
// from internal/core/changelog deliberately: capture must refuse a value that
// package would silently ignore, and importing it here for one regexp would
// couple the ledger writer to the release deriver. If a third site needs it, it
// wants exporting rather than a third copy.
//
// It sits below Resolve rather than above it: an earlier draft put it between
// Resolve's doc comment and its signature, which silently transferred twelve
// lines of documentation from the function to the regexp.
var reShippedIn = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

// Wontfix moves an open issue to wontfix/, writing the wontfix_reason note and
// the `declined:` grounds derived from it. wontfix/ carries no impact
// (issue_impact_valid gates resolved/ only), so no judgement is stamped.
//
// It needs no new required flag: transition already refuses an empty reason, so
// a wontfix could never be recorded without grounds — what it lacked was the
// TYPE. Grounds overrides the text when the conjecture is worth stating
// separately from the user-facing reason.
func Wontfix(req WontfixRequest) (TransitionResult, error) {
	res, _, err := wontfix(req, false)
	return res, err
}

// PlanWontfix is Wontfix's dry run, on PlanResolve's terms.
func PlanWontfix(req WontfixRequest) (TransitionResult, dryrun.Plan, error) {
	return wontfix(req, true)
}

func wontfix(req WontfixRequest, dry bool) (TransitionResult, dryrun.Plan, error) {
	rr, _, err := resolveRoots(req.RepoRoot, req.IssuesRoot)
	if err != nil {
		return TransitionResult{}, dryrun.Plan{}, err
	}
	g, gRedacted, gDegraded, err := wontfixGrounds(rr, req.Grounds, req.Reason)
	if err != nil {
		return TransitionResult{}, dryrun.Plan{}, err
	}
	if err := validateRestampMode(req.ProductionMode); err != nil {
		return TransitionResult{}, dryrun.Plan{}, refused(fmt.Errorf("wontfix: %w", err))
	}
	var extras []kv
	if len(req.Duplicates) > 0 {
		dups, err := validateDuplicates(req.RepoRoot, req.IssuesRoot, req.ID, req.Duplicates)
		if err != nil {
			return TransitionResult{}, dryrun.Plan{}, err
		}
		extras = append(extras, kv{"duplicates", unionList(dups)})
	}
	res, plan, err := transition(req.RepoRoot, req.IssuesRoot, req.ID, "wontfix", "wontfix_reason", req.Reason,
		extras, &g, req.ProductionMode, StateWontfix, dry)
	if err != nil {
		return TransitionResult{}, dryrun.Plan{}, err
	}
	res.Redacted += gRedacted
	if res.Degraded == "" {
		res.Degraded = gDegraded
	}
	return res, plan, nil
}

// validateRestampMode checks a declared restamp against the closed vocabulary
// before the ledger is touched at all, so a typo costs no lock and no read. An
// undeclared mode is not a value to validate: it means "leave the record's
// existing stamp alone".
//
// Whether the record can BE restamped is a separate question, answered inside
// the transition against the record's own bytes (see restampField).
func validateRestampMode(mode string) error {
	if mode == "" {
		return nil
	}
	_, err := provenance.ParseMode(mode)
	return err
}

// restampField returns the production_mode entry a transition writes, or nothing
// when none was declared. It is the ONE place the restamp rule lives, so the two
// transitions cannot come to differ about it.
//
// It REFUSES a restamp of a record carrying no origin. Every record committed
// before the disclosure keys existed is in that state, and forward-only
// population means none of them is backfilled — so appending a lone
// production_mode there produces exactly the shape record_provenance reports as
// "a state no command produced", against a record the command had just written.
// The pair is written together or not at all.
//
// An undeclared mode writes nothing whatever the record carries: an unstamped
// record must stay resolvable, because the refusal is about the restamp and never
// about the transition.
func restampField(fm map[string]any, issID, mode string) ([]kv, error) {
	if mode == "" {
		return nil, nil
	}
	origin := asString(fm[provenance.KeyOrigin])
	if origin == "" {
		return nil, fmt.Errorf(
			"%s carries no %s, so it predates disclosure and there is nothing to restamp: the pair is written together or not at all, and a lone %s is a state no command produces (nothing written — re-run without --production-mode)",
			issID, provenance.KeyOrigin, provenance.KeyProductionMode)
	}
	// The origin is PARSED, not merely found present (iss-2608300941548519): a
	// restamp beside an origin outside the vocabulary writes a pair no command
	// produces, which is the state this gate exists to keep a command from
	// writing. A record carrying a valid origin and no production_mode is the
	// other half of that question, and it is allowed: the restamp completes it
	// into the pair a command writes.
	if _, err := provenance.ParseOrigin(origin); err != nil {
		return nil, fmt.Errorf(
			"%s carries an %s outside the vocabulary (want %s), so a restamp would write a pair no command produces: correct the %s first (nothing written — or re-run without --production-mode)",
			issID, provenance.KeyOrigin, provenance.OriginList(), provenance.KeyOrigin)
	}
	m, err := provenance.ParseMode(mode)
	if err != nil {
		return nil, err
	}
	return []kv{{provenance.KeyProductionMode, rawScalar(string(m))}}, nil
}

// transition moves an open issue to target, setting the defining note field and
// any extra frontmatter fields (e.g. resolved/'s impact) in one atomic write.
//
// verb is the command the caller is running, and it exists because the grounds
// append needs it. Passing the target STATE instead made one command emit two
// prefixes — `resolve: grounds refused` from the flag check and
// `resolved: grounds refused` from the append — which reads as two different
// commands failing (iss-2608301803425790).
//
// productionMode, when non-empty, restamps the record's production_mode in the
// same write — and is refused against a record that carries no origin, before
// anything is written (restampField).
//
// dry makes it the dry run (PlanResolve, PlanWontfix): the same checks on the
// same bytes, then the plan of the move and the repoint instead of either,
// with no preamble, no lock and nothing written.
func transition(repoRoot, issuesRoot, issID, verb, field, note string, extra []kv, g *grounds.Grounds, productionMode string, target State, dry bool) (TransitionResult, dryrun.Plan, error) {
	rr, ir, err := resolveRoots(repoRoot, issuesRoot)
	if err != nil {
		return TransitionResult{}, dryrun.Plan{}, err
	}
	if !reIssID.MatchString(issID) {
		return TransitionResult{}, dryrun.Plan{}, refused(fmt.Errorf("invalid iss-N identifier: %q", issID))
	}
	if strings.TrimSpace(note) == "" {
		return TransitionResult{}, dryrun.Plan{}, refused(fmt.Errorf("%s must be a non-empty string", field))
	}
	// Every refusal the request alone can settle is raised before the preamble
	// provisions anything: an id the ledger does not hold writes nothing.
	if err := requireHeld(ir, issID); err != nil {
		return TransitionResult{}, dryrun.Plan{}, err
	}
	lock := withLedgerLock
	if dry {
		// The dry run reads the bytes the real run would judge and holds no
		// lock: taking one provisions the ledger, which a dry run never does.
		lock = func(_, _ string, fn func() error) error { return fn() }
	} else if err := mutationPreamble(rr, ir); err != nil {
		return TransitionResult{}, dryrun.Plan{}, err
	}

	// The find→read→move critical section runs under the ledger lock, the SAME
	// lock id allocation takes, so two concurrent conflicting transitions (a
	// resolve and a wontfix on one issue) serialize: the second sees the issue
	// already moved out of open/ and conflicts, instead of both passing the
	// checksum re-read and landing the issue in two status dirs (split-brain).
	var (
		result    TransitionResult
		movedFrom string
		moved     string
	)
	err = lock(rr, ir, func() error {
		src, status, err := findIssue(ir, issID)
		if err != nil {
			return err
		}
		if status != StateOpen {
			return fmt.Errorf("%w: %s already in %s", ErrTransitionConflict, issID, status)
		}

		content, checksum, err := readWithChecksum(src)
		if err != nil {
			return err
		}
		// The restamp is judged against the record's OWN bytes, read here, and
		// refused before any of the writes below are composed.
		currentFM, _, err := parseFrontmatterAndBody(content)
		if err != nil {
			return err
		}
		restamp, err := restampField(currentFM, issID, productionMode)
		if err != nil {
			return err
		}
		// The note is the only free text a transition adds, so it is what gets
		// redacted — before it is written into the record, never after, so no
		// rewritten span can reach a field the validator has already passed.
		redNote, redacted, degraded, err := redactLedgerText(rr, note)
		if err != nil {
			return err
		}
		// Hidden runes are encoded at the record boundary, as the capture body's
		// are (iss-2608301206073609).
		redNote = termsafe.EncodeHiddenRunesBlock(redNote)
		newContent, err := setScalarField(content, field, redNote)
		if err != nil {
			return err
		}
		for _, f := range append(append([]kv{}, extra...), restamp...) {
			switch v := f.val.(type) {
			case nested:
				newContent, err = setMapField(newContent, f.key, v)
			case unionList:
				// Judged against the record's own bytes, read under the lock: a
				// link the record already carries is kept, and the new ones
				// follow it in the order given.
				newContent, err = setListField(newContent, f.key, unionStrings(asStrList(currentFM[f.key]), v))
			default:
				newContent, err = setScalarField(newContent, f.key, f.val)
			}
			if err != nil {
				return err
			}
		}
		// The grounds entry is APPENDED to the body, not set in frontmatter, and
		// it rides the same atomic write as the fields above. A record promoted
		// before it was resolved carries both conjectures afterwards
		// (iss-2608301657354776).
		if g != nil {
			newContent, err = appendGrounds(verb, newContent, *g)
			if err != nil {
				return err
			}
		}

		dst := filepath.Join(ir, statusDirName[target], filepath.Base(src))
		fm, _, err := parseFrontmatterAndBody(newContent)
		if err != nil {
			return err
		}
		if err := validateStrict(fm); err != nil {
			return err
		}
		if err := validateInvariants(fm, target, dst); err != nil {
			return err
		}

		if dry {
			moved = newContent
		} else if err := commitTransition(rr, ir, src, dst, newContent, checksum); err != nil {
			return err
		}
		result = TransitionResult{ID: issID, Path: dst, FromStatus: StateOpen, ToStatus: target,
			Redacted: redacted, Degraded: degraded}
		movedFrom = src
		return nil
	})
	if err != nil {
		return TransitionResult{}, dryrun.Plan{}, err
	}
	if dry {
		plan := dryrun.Plan{Writes: []dryrun.Write{{Path: filepath.ToSlash(fsutil.RepoRel(rr, result.Path)),
			Action: dryrun.Move, From: filepath.ToSlash(fsutil.RepoRel(rr, movedFrom)),
			Bytes: len(moved), Content: []byte(moved)}}}
		result.Relinked, result.RelinkError = previewIssueMove(rr, movedFrom, result.Path, &plan)
		result.Path = fsutil.RepoRel(rr, result.Path)
		return result, plan, nil
	}
	// Repoint every link that named the issue in open/, in a fresh hold of
	// the ledger lock (the links it rewrites include other issues') and the
	// intent store's, taken after the move's hold is released — as the intent
	// verbs repoint after theirs. A failure is reported, not raised: the issue
	// has moved.
	result.Relinked, result.RelinkError = repointMovedIssue(rr, ir, movedFrom, result.Path)
	// Machine output carries a repo-relative locator, never an absolute
	// developer-identity path (iss-81).
	result.Path = fsutil.RepoRel(rr, result.Path)
	return result, dryrun.Plan{}, nil
}

// previewIssueMove is repointMovedIssue's dry run: it adds to plan each file
// the repoint of the move src -> dst would rewrite, folding the moved record's
// own rewrite into its move, and returns the rewrites as repointMovedIssue
// reports them. A ledger outside the repository is linked from nowhere the
// walk reaches, so it plans nothing, as the real repoint does nothing.
func previewIssueMove(repoRoot, src, dst string, plan *dryrun.Plan) ([]relink.Rewrite, string) {
	from, err1 := filepath.Rel(repoRoot, src)
	to, err2 := filepath.Rel(repoRoot, dst)
	if err1 != nil || err2 != nil || !filepath.IsLocal(from) || !filepath.IsLocal(to) {
		return nil, ""
	}
	from, to = filepath.ToSlash(from), filepath.ToSlash(to)
	rw, files, err := relink.Preview(repoRoot, []relink.Move{{From: from, To: to, MovedNow: true}},
		map[string]string{to: string(plan.Writes[0].Content)})
	plan.Rewrites(files)
	if err != nil {
		return rw, err.Error()
	}
	return rw, ""
}

// RepointResolved repoints the links still naming an issue's record in open/ once
// the record stands in resolved/, for a transition a killed call left without its
// repoint. A link already following the move is left as it is. The record's own links
// are read from where it stands, since it may have been edited there.
func RepointResolved(repoRoot, id string) error {
	rr, ir, err := resolveRoots(repoRoot, "")
	if err != nil {
		return err
	}
	found, err := filepath.Glob(filepath.Join(ir, statusDirName[StateResolved], id+"-*"))
	if err != nil {
		return err
	}
	for _, dst := range found {
		src := filepath.Join(ir, statusDirName[StateOpen], filepath.Base(dst))
		if _, errText := repointIssueMove(rr, ir, src, dst, false); errText != "" {
			return fmt.Errorf("%s", errText)
		}
	}
	return nil
}

// repointMovedIssue repoints the links that named an issue's path before a
// transition moved it, through the one primitive every record-moving verb
// shares. A ledger outside the repository (a custom issues root) is linked from
// nowhere the repository's links can reach, so there is nothing to repoint.
//
// The repoint rewrites other ledger records, intents and specs that link to
// the issue, so it runs under this ledger's lock, then the intent store's,
// then the spec store's (intent.WithLedgerThenMintLock, the one order every
// path holding more than one takes). Outside the intent lock, an intent writer landing on a linking
// intent between the repoint's read and its write was erased
// (iss-2609261254247117). The caller has RELEASED the ledger lock its move
// held: waiting for the intent lock inside that hold chained two five-second
// budgets and failed a third process's ledger writer (iss-2609262218059995),
// and the pair never holds the ledger lock while it waits. A pair that cannot
// be taken is reported as the repoint's error, with nothing repointed, and the
// front door names record-lint's links_resolve as what finds each stale link.
func repointMovedIssue(repoRoot, issuesRoot, src, dst string) ([]relink.Rewrite, string) {
	return repointIssueMove(repoRoot, issuesRoot, src, dst, true)
}

// repointIssueMove is repointMovedIssue, saying whether this operation made the move.
func repointIssueMove(repoRoot, issuesRoot, src, dst string, movedNow bool) ([]relink.Rewrite, string) {
	from, err1 := filepath.Rel(repoRoot, src)
	to, err2 := filepath.Rel(repoRoot, dst)
	if err1 != nil || err2 != nil || !filepath.IsLocal(from) || !filepath.IsLocal(to) {
		return nil, ""
	}
	var (
		rw    []relink.Rewrite
		rpErr error
	)
	ledger := func(fn func() error) error { return withLedgerLock(repoRoot, issuesRoot, fn) }
	if err := intent.WithLedgerThenMintLock(repoRoot, ledger, func() error {
		if duringIssueRepoint != nil {
			duringIssueRepoint()
		}
		rw, rpErr = relink.Repoint(repoRoot, []relink.Move{{From: from, To: to, MovedNow: movedNow}})
		return nil
	}); err != nil {
		return nil, err.Error()
	}
	if rpErr != nil {
		return rw, rpErr.Error()
	}
	return rw, ""
}

// duringIssueRepoint is a test seam, nil outside tests: called with the
// ledger lock, the intent store's lock and the spec store's held, before the
// repoint reads anything, so a test can prove the order they are taken in and
// that a concurrent intent or spec writer waits for the repoint's write.
var duringIssueRepoint func()

// removeSourceHook, when non-nil, replaces os.Remove(src) inside
// commitTransition. It is a test-only seam (nil in production, zero overhead)
// used to force a deterministic non-ENOENT remove failure without relying on
// platform-specific filesystem tricks (immutable attributes, read-only
// remounts) that a portable test cannot set up.
var removeSourceHook func(path string) error

// commitTransition re-verifies the source's checksum, writes the destination
// atomically, then removes the source. A concurrent edit surfaces as a
// checksum mismatch or transition conflict rather than a lost update.
//
// A non-ENOENT remove failure (iss-186: EPERM/EROFS/EIO on the source status
// dir) rolls the destination back rather than leaving the issue split across
// both directories — findIssue rejects any id present in more than one status
// dir, so a stranded copy could never again be transitioned without manual
// repair. Rolling back restores the pre-call state (src present, dst absent)
// so the caller can simply retry once the underlying failure clears.
func commitTransition(repoRoot, issuesRoot, src, dst, newContent, expected string) error {
	_, current, err := readWithChecksum(src)
	if os.IsNotExist(err) {
		return fmt.Errorf("%w: %s move source missing", ErrTransitionConflict, src)
	}
	if err != nil {
		return err
	}
	if current != expected {
		return fmt.Errorf("%w: %s changed since it was read", ErrChecksumMismatch, src)
	}
	// The write and both removals resolve inside the ledger's os.Root
	// (iss-2609012037143368). The destination keeps the source's mode
	// (iss-2610181517504705).
	if err := moveLedgerFile(repoRoot, issuesRoot, src, dst, []byte(newContent)); err != nil {
		return err
	}
	removeSrc := func(p string) error { return removeLedgerFile(repoRoot, issuesRoot, p) }
	if removeSourceHook != nil {
		removeSrc = removeSourceHook
	}
	if err := removeSrc(src); err != nil && !os.IsNotExist(err) {
		if rbErr := removeLedgerFile(repoRoot, issuesRoot, dst); rbErr != nil && !os.IsNotExist(rbErr) {
			return fmt.Errorf("%w (rollback of %s also failed: %v)", err, dst, rbErr)
		}
		return err
	}
	return nil
}

// List scans one state (or all) and returns issues sorted ascending by numeric
// N plus a roster of unparseable files. Read-only: no preamble, no dir
// creation, tolerant of a virgin/absent ledger.
func List(req ListRequest) (ListResult, error) {
	repoRoot, ir, err := resolveRoots(req.RepoRoot, req.IssuesRoot)
	if err != nil {
		return ListResult{}, err
	}
	if err := checkOneStatusPerID(repoRoot, ir); err != nil {
		return ListResult{}, err
	}
	state := req.State
	if state == "" {
		state = StateAll
	}
	if state != StateAll && state != StateOpen && state != StateResolved && state != StateWontfix {
		return ListResult{}, fmt.Errorf("state must be all/open/resolved/wontfix, got %q", state)
	}
	issues, skipped, err := scanLedger(ir, state)
	if err != nil {
		return ListResult{}, err
	}
	sortIssues(issues)
	// The blocked_by projection reads open/ whatever the scope, so an open/
	// that cannot be listed is a fault here too: every dependent would read as
	// unblocked.
	openIDs, err := openIDSet(ir)
	if err != nil {
		return ListResult{}, err
	}
	prioritise(issues, openIDs)
	relativiseLedgerPaths(repoRoot, issues, skipped)
	if set, ok := uncommittedLedgerPaths(repoRoot, ir); ok {
		markUncommitted(set, issues)
	}
	// A --json collection is an empty list, never bare null: a consumer that
	// iterates the rows (the capture.md contract) errors on null.
	if issues == nil {
		issues = []Issue{}
	}
	if skipped == nil {
		skipped = []SkipRecord{}
	}
	return ListResult{Issues: issues, Skipped: skipped}, nil
}

// relativiseLedgerPaths rewrites every ledger Path in place to a repo-relative
// locator, so no --json envelope echoes an absolute developer-identity path
// (iss-81). It covers both the structured Path field and a SkipRecord.Error
// string that wraps a guarded-read/parse failure carrying the same absolute path:
// the skipped list rides an exit-0 success envelope, which the CLI's error-path
// scrubber never sees, so the abs path is stripped here for the --json surface.
func relativiseLedgerPaths(repoRoot string, issues []Issue, skipped []SkipRecord) {
	prefix := repoRoot + string(filepath.Separator)
	for i := range issues {
		issues[i].Path = fsutil.RepoRel(repoRoot, issues[i].Path)
	}
	// A skip's path is a file name the ledger holds, which only claims to be a
	// record, and the reader's refusal quotes it and the record's own values;
	// both reach every capture surface's --json skipped list, so they are
	// masked (iss-2610121542258778), and only after the root is stripped: a
	// root holding a rune the mask replaces (a zero-width joiner, a tab) no
	// longer matches once masked, and the absolute path would ride the
	// payload. The id a skip claims is read from the masked name exactly as
	// from the raw one, since a masked rune is never a digit.
	for i := range skipped {
		skipped[i].Path = termsafe.Sanitize(fsutil.RepoRel(repoRoot, skipped[i].Path))
		skipped[i].Error = termsafe.Sanitize(strings.ReplaceAll(skipped[i].Error, prefix, ""))
	}
}

// Status is a pure read: counts per status dir plus up to 10 most-recent open
// issues (newest first). Guaranteed no mutation.
func Status(req StatusRequest) (StatusResult, error) {
	repoRoot, ir, err := resolveRoots(req.RepoRoot, req.IssuesRoot)
	if err != nil {
		return StatusResult{}, err
	}
	if err := checkOneStatusPerID(repoRoot, ir); err != nil {
		return StatusResult{}, err
	}
	var res StatusResult
	open, skOpen, err := scanLedger(ir, StateOpen)
	if err != nil {
		return StatusResult{}, err
	}
	resolved, skRes, err := scanLedger(ir, StateResolved)
	if err != nil {
		return StatusResult{}, err
	}
	wontfix, skWf, err := scanLedger(ir, StateWontfix)
	if err != nil {
		return StatusResult{}, err
	}
	res.OpenCount = len(open)
	res.ResolvedCount = len(resolved)
	res.WontfixCount = len(wontfix)
	res.Skipped = append(append(append([]SkipRecord{}, skOpen...), skRes...), skWf...)
	res.SkippedCount = len(res.Skipped)
	// Every readable record, before the recent-open slice is cut, for the
	// uncommitted count below.
	every := append(append(append([]Issue{}, open...), resolved...), wontfix...)

	// The same predicate List uses, over the scan already in hand: skOpen carries
	// the records open/ holds and the reader refused, and they block too.
	openIDs := openBlockingIDs(open, skOpen)
	// Newest first: higher N is newer (ids are monotonic with creation).
	sort.SliceStable(open, func(i, j int) bool { return issNumber(open[i].ID) > issNumber(open[j].ID) })
	if len(open) > 10 {
		open = open[:10]
	}
	// Derived-priority view over the recent slice: unblocked first, then severity.
	prioritise(open, openIDs)
	if open == nil {
		open = []Issue{}
	}
	res.RecentOpen = open
	relativiseLedgerPaths(repoRoot, res.RecentOpen, res.Skipped)
	// Uncommitted records are counted over every readable record and marked on
	// the rows the board shows (iss-2609100508570527).
	if set, ok := uncommittedLedgerPaths(repoRoot, ir); ok {
		relativiseLedgerPaths(repoRoot, every, nil)
		res.UncommittedCount = markUncommitted(set, every)
		markUncommitted(set, res.RecentOpen)
	}
	return res, nil
}

// Shown is the list as a front door shows it: a copy whose issues carry
// every stored string masked (maskShownText). List itself returns the text as
// stored, because its in-process callers compare it: the drain's judgement
// digests the remedy the lane works from, and a remedy rewritten with a hidden
// rune in place of a '?' masks to the same text and would keep its digest.
func (r ListResult) Shown() ListResult {
	r.Issues = shownCopy(r.Issues)
	return r
}

// Shown is the status as a front door shows it: a copy whose recent-open
// issues carry every stored string masked, as ListResult.Shown.
func (r StatusResult) Shown() StatusResult {
	r.RecentOpen = shownCopy(r.RecentOpen)
	return r
}

// shownCopy masks a copy of issues, so the caller's slice keeps the stored
// text. A nil slice stays nil and an empty one stays empty.
func shownCopy(issues []Issue) []Issue {
	if issues == nil {
		return nil
	}
	out := append([]Issue{}, issues...)
	maskShownText(out)
	return out
}

// maskShownText masks, in place, every string a record stores that a list or
// status payload carries: the body with termsafe.SanitizeBlock, keeping its
// lines, and each frontmatter string and list item with termsafe.Sanitize.
// capture encodes the hidden runes of a body it writes, but a hand-edited or
// repository-shipped record carries whatever it was given, and these payloads
// reach `capture list --json` and `capture status --json`
// (iss-2610121653499543). The mask is the payload's, applied by the front
// door through Shown, never the record's or an in-process caller's: resolve,
// defer, promote and every other rewrite read the record themselves and
// round-trip its stored text. The path is not masked: a
// record the scan reads has a name the filename grammar holds to [a-z0-9-].
func maskShownText(issues []Issue) {
	for i := range issues {
		iss := &issues[i]
		for _, s := range []*string{&iss.ID, &iss.Slug, &iss.FoundDuring, &iss.FoundAt, &iss.LapsedAt,
			&iss.Remedy, &iss.Resolution, &iss.WontfixReason} {
			*s = termsafe.Sanitize(*s)
		}
		iss.Severity = Severity(termsafe.Sanitize(string(iss.Severity)))
		iss.Category = Category(termsafe.Sanitize(string(iss.Category)))
		iss.Source = Source(termsafe.Sanitize(string(iss.Source)))
		for _, l := range []*[]string{&iss.RelatedIntents, &iss.RelatedSpecs, &iss.RelatedIssues, &iss.BlockedBy,
			&iss.Duplicates, &iss.Refines, &iss.Grounds, &iss.BlockedByOpen} {
			*l = termsafe.SanitizeAll(*l)
		}
		if rb := iss.ResolvedBy; rb != nil {
			iss.ResolvedBy = &ResolvedBy{Intent: termsafe.Sanitize(rb.Intent), Spec: termsafe.Sanitize(rb.Spec),
				Commit: termsafe.Sanitize(rb.Commit)}
		}
		iss.Body = termsafe.SanitizeBlock(iss.Body)
	}
}

// severityRank orders severities for the derived-priority view: higher rank
// sorts earlier (critical is most urgent, nitpick least).
var severityRank = map[Severity]int{
	SeverityCritical: 4, SeverityMajor: 3, SeverityMinor: 2, SeverityNitpick: 1,
}

// prioritise applies the read-time priority projection in place: it fills each
// issue's BlockedByOpen with the blocked_by targets still in open/ (openIDs),
// then stably orders unblocked issues ahead of blocked ones and, within each
// group, higher severity first. There is no stored priority — this is a derived
// view so the CLI and any future front door share one ordering. The caller is
// expected to have pre-sorted issues into a deterministic tiebreak order.
func prioritise(issues []Issue, openIDs map[string]bool) {
	for i := range issues {
		var stillOpen []string
		for _, dep := range issues[i].BlockedBy {
			if openIDs[dep] {
				stillOpen = append(stillOpen, dep)
			}
		}
		issues[i].BlockedByOpen = stillOpen
	}
	sort.SliceStable(issues, func(i, j int) bool {
		bi, bj := len(issues[i].BlockedByOpen) > 0, len(issues[j].BlockedByOpen) > 0
		if bi != bj {
			return !bi // unblocked (false) sorts first
		}
		return severityRank[issues[i].Severity] > severityRank[issues[j].Severity]
	})
}

// openIDSet returns the set of ids currently in open/ — the predicate a
// blocked_by target must satisfy to still count as blocking. Read-only. An
// open/ that exists and cannot be listed is the fault readStatusDir names.
func openIDSet(issuesRoot string) (map[string]bool, error) {
	open, skipped, err := scanStatusDir(issuesRoot, StateOpen)
	if err != nil {
		return nil, err
	}
	return openBlockingIDs(open, skipped), nil
}

// openBlockingIDs is that predicate over ONE scan of open/: the ids that listed,
// PLUS the ids of the records the scan had to skip. A record the guarded reader
// refused — a FIFO, a body over the read cap, a symlinked leaf — is still in
// open/, and being unreadable says nothing about whether it was resolved.
// Counting only what parsed rendered every dependent unblocked and sorted it to
// the top of the board while its own blocked_by went on naming the record. The
// unreadable case resolves toward still-blocking: a board that understates
// progress is recoverable, one that invites work whose blocker nobody can read
// is not — and the skip is reported alongside, so the cause is never silent.
func openBlockingIDs(open []Issue, skipped []SkipRecord) map[string]bool {
	set := idSet(open)
	for _, sk := range skipped {
		if id := skippedRecordID(sk.Path); id != "" {
			set[id] = true
		}
	}
	return set
}

// skippedRecordID recovers the id a skipped file's NAME claims, through
// issFileNumRe — the one detection grammar the scan, the resolver and
// record-lint share, so a file the scan counted as a record contributes the id
// that same grammar reads. A name too malformed to carry an ordinal claims no
// id and contributes none: there is nothing to be blocked by.
func skippedRecordID(path string) string {
	m := issFileNumRe.FindStringSubmatch(filepath.Base(path))
	if m == nil {
		return ""
	}
	return issFamily + "-" + m[1]
}

// idSet collects the ids of a slice of issues into a set.
func idSet(issues []Issue) map[string]bool {
	set := make(map[string]bool, len(issues))
	for _, iss := range issues {
		set[iss.ID] = true
	}
	return set
}

// scanLedger reads issues from the requested state(s). Stray/non-matching .md
// files are silently ignored; corrupt matching files go into Skipped. A status
// directory that exists and cannot be listed is a fault, returned as
// readStatusDir names it: the ledger was not read, so no count is reported.
func scanLedger(issuesRoot string, state State) ([]Issue, []SkipRecord, error) {
	var targets []State
	if state == StateAll {
		targets = statusDirs
	} else {
		targets = []State{state}
	}
	var issues []Issue
	var skipped []SkipRecord
	for _, sub := range targets {
		got, sk, err := scanStatusDir(issuesRoot, sub)
		if err != nil {
			return nil, nil, err
		}
		issues = append(issues, got...)
		skipped = append(skipped, sk...)
	}
	return issues, skipped, nil
}

// scanStatusDir reads the records of ONE status directory. The directory is
// listed through readStatusDir, where an absent directory and an unreadable one
// part company once for every reader of the ledger: absent is a virgin ledger
// and reads as no records, while a directory that exists and cannot be listed
// is returned as the error naming it — a reader that counted it as empty would
// report a ledger it never read (iss-2609261241121312, iss-2609261631120364).
func scanStatusDir(issuesRoot string, sub State) ([]Issue, []SkipRecord, error) {
	var issues []Issue
	var skipped []SkipRecord
	dir := filepath.Join(issuesRoot, statusDirName[sub])
	entries, err := readStatusDir(issuesRoot, statusDirName[sub])
	if err != nil {
		return nil, nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		path := filepath.Join(dir, name)
		// The verdict on each file is the record reader's (core/issuerecord),
		// the one record-lint reports from, so a record this scan skips is never
		// green at the gate (iss-2609261631132673).
		fm, body, refusal, claims := issuerecord.Judge(path, statusDirName[sub])
		if !claims {
			continue
		}
		if refusal != nil {
			// The path and the reader's refusal are kept raw here and masked by
			// relativiseLedgerPaths once the checkout's root is stripped from
			// them: a mask applied first changes a root holding a rune the mask
			// replaces, and the strip then misses it.
			skipped = append(skipped, SkipRecord{Path: path, Layer: refusal.Layer, Error: refusal.Err.Error()})
			continue
		}
		issues = append(issues, issueFromFrontmatter(fm, sub, path, body))
	}
	return issues, skipped, nil
}

// sortIssues orders issues ascending by numeric N.
func sortIssues(issues []Issue) {
	sort.SliceStable(issues, func(i, j int) bool {
		return issNumber(issues[i].ID) < issNumber(issues[j].ID)
	})
}

// issNumber extracts N from an iss-N reference; -1 for non-matching input.
func issNumber(s string) int {
	m := reSortIssID.FindStringSubmatch(s)
	if m == nil {
		return -1
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return -1
	}
	return n
}

// checkOneStatusPerID refuses a ledger in which one id is claimed by more than
// one record file (iss-2609100507430423).
//
// WHY IT IS A REFUSAL rather than a row. This store's status model rests on ONE
// fact: the directory a record sits in IS its lifecycle state (adr-3). The one
// state that model cannot represent is a record in two directories at once —
// such an id is open and resolved simultaneously, which is not a status the
// ledger has a word for. Rendering it would mean either printing the id twice
// with two contradictory statuses or picking one arbitrarily, and both answer a
// question that has no answer. So every read of the ledger refuses until the
// duplicate is gone, and the refusal names both files, which is what the fix
// needs: one of them moves or goes.
//
// HOW IT HAPPENS is not hypothetical, and it is not a hand-edit. Landing a batch
// of worker branches produced it: two records were committed to the default
// branch, in open/, AFTER the branches had been cut, and those branches then
// resolved the same issues. Git's rename detection saw an add on one side and a
// delete-plus-add at a different path on the other, paired neither, and the
// integration branch carried both copies. It was found by reading open/ by hand
// and recognising a slug that had already been closed. The convention that
// avoids it is stated with the rest of the record rules in AGENTS.md: a record is
// resolved on the branch that carries it, never re-added to the default branch
// after a branch was cut from it.
//
// It is the READER's check rather than a new rule because the rule already
// exists on both sides of this one and neither covers a read: findIssue refuses
// a TRANSITION on a duplicated id, and record-lint's issue_id_unique refuses a
// COMMITTED tree that carries one. What had no check was the board in between —
// `capture list`, `capture status` and `abcd <iss-N>`, the surfaces a managed
// repository actually has, which rendered the duplicate twice and said nothing.
//
// The scan reads NAMES only: no file is opened, so it costs one readdir per
// status directory and a hostile leaf behind a well-formed name is irrelevant
// here (the guarded read that handles those is scanLedger's).
func checkOneStatusPerID(repoRoot, issuesRoot string) error {
	claims := map[string][]string{}
	var ids []string
	for _, sub := range statusDirs {
		dir := filepath.Join(issuesRoot, statusDirName[sub])
		entries, err := readStatusDir(issuesRoot, statusDirName[sub])
		if err != nil {
			// Absent is tolerated (a virgin ledger); unreadable is a fault, so
			// every read of the ledger that runs this check first — list and
			// status, before scanLedger — never renders an unreadable folder as
			// an empty one (iss-2609261241121312).
			return err
		}
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			names = append(names, e.Name())
		}
		sort.Strings(names)
		for _, name := range names {
			id := recordIDOfFilename(name)
			if id == "" {
				continue
			}
			if len(claims[id]) == 0 {
				ids = append(ids, id)
			}
			claims[id] = append(claims[id], fsutil.RepoRel(repoRoot, filepath.Join(dir, name)))
		}
	}

	// Every conflicting id is named, not the first: an operator fixing a merge
	// artefact should see the whole list in one pass, and a refusal that named one
	// would send them round the loop once per duplicate.
	sort.Strings(ids)
	var conflicts []string
	for _, id := range ids {
		paths := claims[id]
		if len(paths) < 2 {
			continue
		}
		// The two shapes are told apart because the remedy differs: two status
		// folders is a status with no answer, while two files in one folder is a
		// duplicated record whose status is at least legible.
		diagnosis := "the status folder IS the record's status, so an id in two of them at once has no " +
			"defined status at all"
		if oneStatusFolder(paths) {
			diagnosis = "an id is the record's identity across the ledger and must name one record"
		}
		conflicts = append(conflicts, fmt.Sprintf("%s is claimed by %s — %s",
			id, strings.Join(paths, " and "), diagnosis))
	}
	if len(conflicts) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s; move or remove one of each pair so the ledger says which status the record is in",
		ErrDuplicateIssueID, strings.Join(conflicts, "; and "))
}

// oneStatusFolder reports whether every claimant of an id sits in the same status
// directory.
func oneStatusFolder(paths []string) bool {
	for _, p := range paths[1:] {
		if statusDirOfLedgerPath(p) != statusDirOfLedgerPath(paths[0]) {
			return false
		}
	}
	return true
}

// recordIDOfFilename returns the canonical id a ledger filename claims, or "" for
// a file that claims none (README.md, the allocator lock, a stray note).
//
// The number is REBUILT from the parsed ordinal rather than echoed, so a
// zero-padded twin (`iss-007-x.md`) keys with `iss-7` instead of beside it. A
// duplicate detector that keyed on the raw text would fail open on exactly the
// spelling a hand-written file is most likely to carry.
func recordIDOfFilename(name string) string {
	m := issFileNumRe.FindStringSubmatch(name)
	if m == nil {
		return ""
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return ""
	}
	return issFamily + "-" + strconv.Itoa(n)
}

// statusDirOfLedgerPath reads the status directory out of a ledger path — the
// segment before the filename, which is the record's lifecycle state.
func statusDirOfLedgerPath(rel string) string {
	return filepath.Base(filepath.Dir(filepath.FromSlash(rel)))
}
