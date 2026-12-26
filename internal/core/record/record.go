// Package record is the read side of `abcd <id>`: dispatch on a record id —
// iss-N, itd-N, spc-N, adr-N, dcn-N, and the ledger's adm-N, srp-N and rfm-N — and report what the record is, its links, and
// the concrete next move for its lifecycle state (spc-26). It is a leaf
// package over the capture, intent, and spec read paths plus a thin adr
// reader; nothing imports it back, and nothing here writes or knows a
// transport.
package record

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/core/frontmatter"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/readingitem"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// IDRe is the family gate: the only positional shapes the root command routes
// here. Anything else stays on the unknown-command path, byte-for-byte.
//
// adm, srp and rfm joined in one edit (spc-2609020626040342): rfm because the
// reframe spec (spc-2609020626048705) landed after it and inherited the gate
// rather than making a second edit; describeReframe is that spec's. The
// reading families rdi, dsp and rdg stay outside it, the residual spc-67 names.
// dcn joined with the decision records' family (spc-2610110931381316, step 1).
var IDRe = regexp.MustCompile(`^(iss|itd|spc|adr|dcn|adm|srp|rfm)-[0-9]+$`)

// adrsRelDir is where decisions live. A file is <N>-<slug>.md carrying an
// `id: adr-N` frontmatter line, in either of the store's two id vintages: the
// hand-numbered ordinals `0001`–`0058` and the minted `<yymmddHHMMSS><rrrr>`
// stamp (the 2026-09-01 ruling). One derivation reads both — recordid.ADRFileID
// for the filename, recordid.CanonADRID for the asked id and the frontmatter
// confirm — so this reader can never be the one that reports a present decision
// as absent.
const adrsRelDir = recordid.ADRsRelDir

// ErrSkippedRecord marks a record whose file IS in its store but that the
// store's reader skipped on read — an unknown or retired property, a malformed
// frontmatter block, a hostile leaf. It is a different answer from "not found":
// the record exists and cannot be described until its file is repaired, so the
// fault names the file and the reader's own reason (iss-2609240200426413).
var ErrSkippedRecord = errors.New("skipped on read")

// Description is the structured answer to "what is this, and what is my next
// move". Paths are repo-relative; Links carries the record's outbound edges
// (spec_id / intent / related_intents / related_issues / resolved_by.* /
// superseded_by) as present.
type Description struct {
	ID        string            `json:"id"`
	Family    string            `json:"family"` // issue | intent | spec | adr | decision | admission | surprise | reframe
	Title     string            `json:"title"`
	Status    string            `json:"status"` // folder/bucket, directory-as-truth; admitted | recorded | open | complete for the folderless ledger families
	Path      string            `json:"path"`
	Links     map[string]string `json:"links,omitempty"`
	NextMoves []string          `json:"next_moves,omitempty"`
	// Reservation is an issue's or an intent's reservation on the shared
	// remote as this checkout last fetched it, read from disk alone; nil for
	// every other family and in a checkout with no remote named origin.
	Reservation *claim.Line `json:"reservation,omitempty"`
	// Severity is an issue's severity, for the text form's state line; empty
	// for every other family. It is not in --json, whose contract it would
	// widen: a consumer reads the record for it.
	Severity string `json:"-"`
	// NextCommand is the one command the text form offers as the next step:
	// built here from abcd's own verb and a well-formed record id alone
	// (nextCommand), never from a record's text, so no hand-written value can
	// put a command in it. Empty when the next move is no single abcd command:
	// a held record (its hold is a person's call), a closed or read-only
	// record, an id that is not well formed. Like Severity it is not in
	// --json, whose next_moves already carry the full advice.
	NextCommand string `json:"-"`
}

// nextCommand is `abcd <verb> <id>` (`abcd <id>` for no verb), or "" when id
// is not well formed: the one way a Description's NextCommand is built.
func nextCommand(verb, id string) string {
	if !IDRe.MatchString(id) {
		return ""
	}
	if verb == "" {
		return "abcd " + id
	}
	return "abcd " + verb + " " + id
}

// clock is the time a reservation is judged at; tests fix it.
var clock = time.Now

// The verb paths a next move may recommend — one closed list, so the
// anti-drift test can assert every recommended verb resolves to a registered
// command in the live cobra tree (a rename breaks the test instead of
// shipping stale advice).
const (
	verbIntentPlan     = "intent plan"
	verbIntentReady    = "intent ready"
	verbIntentUnhold   = "intent unhold"
	verbSpecClose      = "spec close"
	verbCapturePromote = "capture promote"
	verbCaptureResolve = "capture resolve"
	verbCaptureWontfix = "capture wontfix"
	verbCaptureReframe = "capture reframe"
	// verbIntentLink is never written by this package directly: it reaches
	// NextMoves through intent.Ready's spec_link remedies, which the
	// planned-not-ready branch passes through verbatim. It is pinned here so
	// the anti-drift test covers the pass-through path too.
	verbIntentLink = "intent link"
	// verbIntentAudit reaches NextMoves through intent.ReEmitCommand, the
	// re-emit the review reader attaches to an owed entry; the record tests pin
	// that the command is built from this path.
	verbIntentAudit = "intent audit"
	// verbIntentInterview is the planning interview a planned intent is sent to
	// when an unanswered open question is all that keeps it from ready.
	verbIntentInterview = "intent interview"
	// verbBuild is the move for a ready intent whose spec still lists a step not
	// marked landed: `abcd build` opens the first step still to build.
	verbBuild = "build"
)

// RecommendedVerbPaths enumerates every abcd verb path the next-move table can
// emit — including verbs arriving via passed-through intent.Ready remedies —
// for the surface-side anti-drift test.
func RecommendedVerbPaths() []string {
	return []string{
		verbIntentPlan, verbIntentReady, verbIntentInterview, verbIntentLink, verbIntentUnhold, verbIntentAudit, verbSpecClose,
		verbCapturePromote, verbCaptureResolve, verbCaptureWontfix, verbCaptureReframe, verbBuild,
	}
}

// stepOwed reads the steps of the open spec specID through the spec store: the first
// step not marked landed (owed true), or none when every step carries `landed:` or the
// spec lists none. err is set when the spec or its steps cannot be read or parsed (a
// read failure, a Steps section the parser refuses): what is landed is then unknown,
// and nothing else refuses a close over it, so the caller must not send the reader to
// the close.
func stepOwed(repoRoot, specID string) (step spec.Step, owed bool, err error) {
	store, err := spec.Load(repoRoot)
	if err != nil {
		return spec.Step{}, false, err
	}
	sp, ok := store.Lookup(specID)
	if !ok || sp.Status != spec.StatusOpen {
		return spec.Step{}, false, fmt.Errorf("%s is not an open spec in the store", specID)
	}
	steps, err := spec.ReadSteps(repoRoot, sp)
	if err != nil {
		return spec.Step{}, false, err
	}
	rest := spec.Unlanded(steps)
	if len(rest) == 0 {
		return spec.Step{}, false, nil
	}
	return rest[0], true, nil
}

// readyMove is the move and command for a ready intent and its one open spec: build
// the first step not marked landed while one is left (iss-2612071605438809), and close
// the spec only once every step carries `landed:` or the spec lists none. Steps that
// cannot be read send the reader to `abcd intent ready`, whose steps row names the
// fault and its remedy, never to the close (dcn-2612071720463816).
func readyMove(repoRoot, intentID, specID, lead string) (string, string) {
	st, owed, err := stepOwed(repoRoot, specID)
	switch {
	case err != nil:
		return lead + " — the steps of " + specID + " could not be read, so what is landed is unknown: " + termsafe.Sanitize(err.Error()) +
				"; `abcd " + verbIntentReady + " " + intentID + "` names the fault and its remedy, and `abcd " + verbSpecClose + " " + specID +
				"` comes once the steps read and every step carries `landed:`" + closeShips(intentID),
			nextCommand(verbIntentReady, intentID)
	case owed:
		return lead + " — step " + strconv.Itoa(st.Number) + " of " + specID + " (" + termsafe.Sanitize(st.Title) +
				") is not marked landed: build it with `abcd " + verbBuild + " " + intentID + "`, or mark it landed once a change lands it;" +
				" `abcd " + verbSpecClose + " " + specID + "` once every step carries `landed:`" + closeShips(intentID),
			nextCommand(verbBuild, intentID)
	}
	return lead + "; when done, `abcd " + verbSpecClose + " " + specID + "`" + closeShips(intentID), nextCommand(verbSpecClose, specID)
}

// closeShips says what a spec close does to its intent, in the words `abcd spec
// close` itself uses, so a reader of the next move learns that the close is the
// act that ships the intent rather than finding it on a skill page
// (iss-2609100508566033). "When no open spec still names it" keeps it true of an
// intent realised by more than one spec, and of a close that mints a remainder.
func closeShips(intentID string) string {
	return " — the close ships " + intentID + " when no open spec still names it"
}

// Describe locates id in its store (any status folder or bucket) and renders
// the read-only description. A shape-matching id found in no store is an
// error naming the stores searched; Describe never writes.
func Describe(repoRoot, id string) (Description, error) {
	m := IDRe.FindStringSubmatch(id)
	if m == nil {
		return Description{}, fmt.Errorf("record: id %q does not match %s", id, IDRe.String())
	}
	switch m[1] {
	case "iss":
		return withReservation(repoRoot, id)(describeIssue(repoRoot, id))
	case "itd":
		return withReservation(repoRoot, id)(describeIntent(repoRoot, id))
	case "spc":
		return describeSpec(repoRoot, id)
	case "adm":
		return describeAdmission(repoRoot, id)
	case "srp":
		return describeSurprise(repoRoot, id)
	case "rfm":
		return describeReframe(repoRoot, id)
	case "dcn":
		return describeDecision(repoRoot, id)
	default:
		return describeADR(repoRoot, id)
	}
}

// withReservation attaches id's reservation line to a description that was
// found: the view as last fetched, no fetch and no push (itd-2609091034175565).
func withReservation(repoRoot, id string) func(Description, error) (Description, error) {
	return func(d Description, err error) (Description, error) {
		if err != nil {
			return d, err
		}
		if l, ok := claim.LineFor(repoRoot, id, clock(), claim.Options{}); ok {
			d.Reservation = &l
		}
		return d, nil
	}
}

// describeIssue renders an issue: status folder, trail, and the capture-side
// next moves.
func describeIssue(repoRoot, id string) (Description, error) {
	res, err := capture.List(capture.ListRequest{RepoRoot: repoRoot, State: capture.StateAll})
	if err != nil {
		return Description{}, err
	}
	for _, iss := range res.Issues {
		if iss.ID != id {
			continue
		}
		// capture.List returns the record's text as stored (its in-process
		// callers compare it), so the description masks every record string
		// it carries itself: both the text answer and `--json` print it, and
		// encoding/json leaves a bidi override or a tag rune raw
		// (iss-2610121653499543). PromotedInto below reads the raw issue.
		shown := capture.ListResult{Issues: []capture.Issue{iss}}.Shown().Issues[0]
		d := Description{
			ID:       id,
			Family:   "issue",
			Title:    firstLine(shown.Body, shown.Slug),
			Status:   string(iss.Status),
			Path:     termsafe.Sanitize(iss.Path),
			Links:    map[string]string{},
			Severity: string(shown.Severity),
		}
		if len(shown.RelatedIntents) > 0 {
			d.Links["related_intents"] = strings.Join(shown.RelatedIntents, ", ")
		}
		// Promoted is the two-sided join (itd-4 AC3), not the list: an issue may
		// name an intent it was only related to.
		promotedInto, err := capture.PromotedInto(repoRoot, iss)
		if err != nil {
			return Description{}, err
		}
		if rb := shown.ResolvedBy; rb != nil {
			if rb.Intent != "" {
				d.Links["resolved_by.intent"] = rb.Intent
			}
			if rb.Spec != "" {
				d.Links["resolved_by.spec"] = rb.Spec
			}
			if rb.Commit != "" {
				d.Links["resolved_by.commit"] = rb.Commit
			}
		}
		switch {
		case iss.Status == capture.StateOpen && promotedInto != "":
			d.NextMoves = []string{
				"promoted — see the intent it graduated into: `abcd " + promotedInto + "`",
			}
			d.NextCommand = nextCommand("", promotedInto)
		case iss.Status == capture.StateOpen:
			d.NextCommand = nextCommand(verbCapturePromote, id)
			d.NextMoves = []string{
				"graduate it into an intent: `abcd " + verbCapturePromote + " " + id + " --grounds \"<pursued|deferred|declined>: <text>\"`",
				"or close it: `abcd " + verbCaptureResolve + " " + id + " \"<note>\" --impact <...> --grounds \"<pursued|deferred|declined>: <text>\"` / `abcd " + verbCaptureWontfix + " " + id + " \"<reason>\"`",
			}
		default:
			d.NextMoves = []string{"none — the issue is " + string(iss.Status) + "; the trail is above"}
		}
		return d, nil
	}
	// Absent from the parsed issues is not absent from the ledger: a file the
	// reader skipped is still there, and answering "not found" for it sends the
	// reader looking elsewhere for a record sitting in plain sight. The skip
	// reason is the reader's own text — the line `abcd capture list` prints
	// beside the same file — so a reason that carries a remedy (a retired
	// property names `abcd capture migrate --apply`) carries it here unchanged.
	if sk, ok := skippedIssue(res.Skipped, id); ok {
		return Description{}, fmt.Errorf("record: %s is in the issue ledger but was %w: %s: %s",
			id, ErrSkippedRecord, sk.Path, sk.Error)
	}
	return Description{}, fmt.Errorf("record: %s not found in the issue ledger (open/, resolved/, wontfix/)", id)
}

// skippedIssueNumRe reads a skipped file's claimed number the way the reader
// admitted the file to the roster: a base name beginning `iss-` and a digit
// (capture's name-claim test), with the whole leading digit run captured. The
// strict record-filename grammar is the wrong reader here — a malformed
// FILENAME is a class the roster reports, and the strict grammar drops it.
var skippedIssueNumRe = regexp.MustCompile(`^iss-([0-9]+)`)

// skippedIssue finds the skipped-roster entry whose FILENAME claims id. The
// filename is the only identity a skipped record has — its frontmatter is what
// the reader refused — so its leading digit run is compared by number: a
// zero-padded name cannot miss its id, and a sibling whose number merely
// begins with the id's digits cannot answer for it.
func skippedIssue(skipped []capture.SkipRecord, id string) (capture.SkipRecord, bool) {
	want, err := strconv.Atoi(strings.TrimPrefix(id, "iss-"))
	if err != nil {
		return capture.SkipRecord{}, false
	}
	for _, sk := range skipped {
		m := skippedIssueNumRe.FindStringSubmatch(filepath.Base(sk.Path))
		if m == nil {
			continue
		}
		if n, err := strconv.Atoi(m[1]); err == nil && n == want {
			return sk, true
		}
	}
	return capture.SkipRecord{}, false
}

// describeIntent renders an intent: bucket, links, and the lifecycle next
// move — for a planned intent the read-only ready checks pick between "write
// the spec body" and "implement".
func describeIntent(repoRoot, id string) (Description, error) {
	corpus, err := intent.Load(repoRoot)
	if err != nil {
		return Description{}, err
	}
	it, ok := corpus.Lookup(id)
	if !ok {
		return Description{}, fmt.Errorf("record: %s not found in the intent store (drafts/, planned/, shipped/, disciplines/, superseded/)", id)
	}
	fields, title := readRecordHead(filepath.Join(repoRoot, it.Path), it.Slug)
	d := Description{
		ID:     id,
		Family: "intent",
		Title:  title,
		Status: it.Bucket,
		Path:   it.Path,
		Links:  map[string]string{},
	}
	if !frontmatter.IsNull(it.SpecID) && it.SpecID != "" {
		d.Links["spec_id"] = it.SpecID
	}
	// An intent owns one or more specs (adr-2609151513118583). The scalar spec_id
	// names the spec it was planned with, so for an intent that owns more than one
	// it is a true but partial answer: list the whole set with each spec's status,
	// which is what says "half of this is delivered and the rest is open". A
	// single-spec intent gets no second line — spec_id already said it.
	// A store that cannot be read is SAID so rather than rendered as silence: an
	// unreadable store and a single-spec intent produce the same absent line, and
	// the second is a claim about the record that this page would then be making
	// without having looked.
	realising, specErr := specsRealising(repoRoot, id)
	switch {
	case specErr != nil:
		d.Links["specs"] = "(store unreadable: " + specErr.Error() + ")"
	case len(realising) > 1:
		d.Links["specs"] = strings.Join(realising, ", ")
	}
	if len(it.RelatedIssues) > 0 {
		d.Links["related_issues"] = strings.Join(it.RelatedIssues, ", ")
	}
	// Absence is frontmatter.IsEmptyValue's, the question record-lint's
	// supersession gate asks, so `[]`, `{}` and `!!null` name no successor here
	// either (iss-2608301744300631).
	if sup := fields["superseded_by"].Value; !frontmatter.IsEmptyValue(sup) {
		d.Links["superseded_by"] = sup
	}
	if it.Held != "" {
		d.Links["held"] = it.Held
	}

	switch it.Bucket {
	case intent.BucketDrafts:
		d.NextMoves = []string{
			"hold the planning interview (a human-session act), then `abcd " + verbIntentPlan + " " + id + "`",
		}
		d.NextCommand = nextCommand(verbIntentPlan, id)
	case intent.BucketPlanned:
		// The verdict `abcd intent ready` reports, open questions included: plain
		// Ready called a record ready that the verb and the build both refuse on an
		// unanswered question, so this page said "implement" where they said no
		// (iss-2610111759346608).
		ready, err := intent.ReadyWithQuestions(repoRoot, id)
		if err != nil {
			return Description{}, err
		}
		if ready.Ready {
			move, cmd := readyMove(repoRoot, id, ready.SpecID, "ready — implement against the spec body")
			d.NextMoves = []string{move}
			if recordid.ValidSpecID(ready.SpecID) {
				d.NextCommand = cmd
			}
		} else if q, only := onlyOpenQuestionsFails(ready); only {
			d.NextCommand = nextCommand(verbIntentInterview, id)
			// Everything else is in place: what is left is the planning interview's
			// work, not the implementer's.
			d.NextMoves = []string{
				"open questions — " + q.Detail + "; hold the planning interview (`abcd " + verbIntentInterview + " " + id +
					"`, a human-session act) to settle each in the record's `## Decisions`, then re-check with `abcd " + verbIntentReady + " " + id + "`" +
					"; while the person is away (abcd mode autonomous), " + intent.OpenQuestionsAwayRoute,
			}
		} else {
			for _, c := range ready.Checks {
				if c.OK {
					continue
				}
				move := c.Name + ": " + c.Detail
				if c.Remedy != "" {
					move += " — " + c.Remedy
				}
				d.NextMoves = append(d.NextMoves, move)
			}
			d.NextMoves = append(d.NextMoves, "re-check with `abcd "+verbIntentReady+" "+id+"`")
			d.NextCommand = nextCommand(verbIntentReady, id)
		}
	case intent.BucketShipped:
		review, err := intent.ReviewOf(repoRoot, it)
		if err != nil {
			return Description{}, err
		}
		d.NextMoves = []string{shippedReviewMove(review)}
		if review.State == intent.ReviewOwed || review.State == intent.ReviewNone || (review.State == intent.ReviewIngested && review.AuditOwed) {
			d.NextCommand = nextCommand(verbIntentAudit, id)
		}
	case intent.BucketSuperseded:
		target := d.Links["superseded_by"]
		if target == "" {
			target = "its superseding record"
		}
		d.NextMoves = []string{"read the superseding record: " + target}
	default: // disciplines
		d.NextMoves = []string{"none — a discipline is read, not shipped"}
	}
	// A hold is the next move, in front of whatever the bucket would otherwise
	// say: `intent plan` and `spec close` refuse a held record, so a page that
	// led with "plan it" would be telling its reader to run a verb that will
	// refuse. The row names the reason and the verb that lifts it
	// (iss-2609200830076665). What the row can vouch for is the trust boundary
	// hold.go states: the loader read a `held:` line, and a legal line typed by
	// hand reads exactly as the verb's write does; a value in a shape no verb
	// writes is reported as that, never as a reason, and sent to the rule that
	// names the line — as is a legal value on a record in a bucket no verb can
	// hold, where `intent unhold` refuses too and the only remedy is the hand
	// edit that put it there.
	// Lifting a hold is the person's call, so a held record offers no next
	// command at all, neither the unhold nor the move the hold blocks.
	// A report address the rule refuses is named where a malformed hold is. A
	// draft or planned record loses its next command with it, since the verbs
	// that move it refuse it; an audit of a shipped one is not refused.
	if it.ReportedInMalformed != "" {
		move := "`reported_in:` is refused — " + it.ReportedInMalformed + "; "
		if it.Bucket == intent.BucketDrafts || it.Bucket == intent.BucketPlanned {
			move += "`abcd " + verbIntentPlan + "`, `abcd build`, `abcd " + verbSpecClose + "` and `abcd capture promote --intent` refuse the record; "
			d.NextCommand = ""
		}
		d.NextMoves = append([]string{move + "repair the line by hand (record-lint names it)"}, d.NextMoves...)
	}
	if move, ok := holdMove(it, id); ok {
		d.NextMoves = append([]string{move}, d.NextMoves...)
		d.NextCommand = ""
	}
	return d, nil
}

// onlyOpenQuestionsFails reports the open-questions row when it is the one
// GATING check a not-ready verdict fails. Advisory rows are left out of the
// question as they are out of the verdict: a ready intent's page does not list
// them either.
func onlyOpenQuestionsFails(r intent.ReadyResult) (intent.ReadyCheck, bool) {
	var q intent.ReadyCheck
	found := false
	for _, c := range r.Checks {
		if c.OK || c.Advisory {
			continue
		}
		if c.Name != intent.CheckOpenQuestions {
			return intent.ReadyCheck{}, false
		}
		q, found = c, true
	}
	return q, found
}

// shippedReviewMove renders a shipped intent's next move from its review state,
// read by the intent store's one reader of the review marker
// (itd-2609150819445595): owed names the receipt and the re-emit; a record with
// no marker owes the review too, and the re-emit mints its receipt, unless its
// Audit Notes read as a hand-written audit (intent.HandAudited: they name the
// criteria and give a verdict on them), which owes nothing and has no receipt; a
// dead-lettered review is unreviewed and says why; an ingested one owes
// nothing, unless its verdict left a check owed (ruling DQ1c), when the move
// names the owed check, the issue carrying it, and the re-emit that rewrites
// the request for the re-run (iss-2610262033235782).
// The re-emit command is the reader's own (intent.ReEmitCommand), built from
// verbIntentAudit.
func shippedReviewMove(r intent.ReviewEntry) string {
	if r.State == intent.ReviewIngested && r.AuditOwed {
		carried := "no issue carries it"
		if r.AuditOwedIssue != "" {
			carried = "carried by " + r.AuditOwedIssue
		}
		return "fidelity review ingested (receipt " + r.ReceiptID + "), and its verdict left a check owed, " + carried +
			" — re-run it with `" + r.ReEmit + "`"
	}
	switch r.State {
	case intent.ReviewOwed:
		return "fidelity review owed, receipt " + r.ReceiptID + " — re-emit the request with `" + r.ReEmit + "`"
	case intent.ReviewNone:
		return "fidelity review owed, no receipt yet — `" + r.ReEmit + "` mints one and emits the request"
	case intent.ReviewHandAudited:
		return "none: shipped; audited by hand in the record's Audit Notes, with no reviewer's marker"
	case intent.ReviewDeadLetter:
		reason := r.Reason
		if reason == "" {
			reason = "the quarantine block records no reason"
		}
		return "fidelity review dead-lettered (unreviewed), receipt " + r.ReceiptID + ": " + reason
	default:
		return "none — shipped; fidelity review ingested (receipt " + r.ReceiptID + "), its verdict in the record's Audit Notes"
	}
}

// holdMove renders the hold row for a held record, and reports false for a
// record that carries no `held:` key at all.
func holdMove(it intent.Intent, id string) (string, bool) {
	holdable := it.Bucket == intent.BucketDrafts || it.Bucket == intent.BucketPlanned
	switch {
	case it.HeldMalformed:
		return "held, but the `" + intent.HeldKey + ":` value is in a shape no verb writes — `abcd " + verbIntentPlan +
			"` refuses it, and `abcd " + verbIntentUnhold + "` will not remove what it could not have written; repair or remove the line by hand (record-lint's record_provenance rule names it)", true
	case it.Held != "" && !holdable:
		// hold and unhold both refuse this bucket, and spec close refuses a held
		// record before it moves, so the key is here by hand; sending the reader
		// to unhold would name a verb that refuses.
		return "held — " + it.Held + "; but " + it.Bucket + "/ is a bucket no verb can hold (`abcd intent hold` and `abcd " + verbIntentUnhold +
			"` both refuse it, and `abcd " + verbSpecClose + "` refuses a held record before it moves), so the `" + intent.HeldKey +
			":` line was written by hand — remove it by hand (record-lint's record_provenance rule reports it)", true
	case it.Held != "":
		return "held — " + it.Held + "; `abcd " + verbIntentUnhold + " " + id + "` lifts the hold, and `abcd " + verbIntentPlan +
			"` and `abcd " + verbSpecClose + "` refuse until then", true
	}
	return "", false
}

// specsRealising renders every spec that names the given intent as
// "<id> (<status>)", in minting order — the set the 1:n link makes derivable
// from the spec store alone.
//
// A store that cannot be read is RETURNED as an error, not swallowed. Failing
// the whole render over a supplementary line would turn a link report into an
// outage, so the caller still renders the page — but it renders the failure
// where the line would have been. Dropping it silently was worse than either:
// the absent line is exactly what a single-spec intent renders, so a multi-spec
// intent whose store happened to be unreadable was presented, confidently, as an
// intent with one spec.
func specsRealising(repoRoot, intentID string) ([]string, error) {
	store, err := spec.Load(repoRoot)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, sp := range store.SpecsForIntent(intentID) {
		out = append(out, sp.ID+" ("+sp.Status+")")
	}
	return out, nil
}

// describeSpec renders a spec: status, linked intent, and — for an open spec
// — the linked intent's readiness decides the move.
func describeSpec(repoRoot, id string) (Description, error) {
	store, err := spec.Load(repoRoot)
	if err != nil {
		return Description{}, err
	}
	sp, ok := store.Lookup(id)
	if !ok {
		return Description{}, fmt.Errorf("record: %s not found in the spec store (open/, closed/)", id)
	}
	_, title := readRecordHead(filepath.Join(repoRoot, sp.Path), sp.Slug)
	d := Description{
		ID:     id,
		Family: "spec",
		Title:  title,
		Status: sp.Status,
		Path:   sp.Path,
		Links:  map[string]string{"intent": sp.Intent},
	}
	if members := sp.Members(); len(members) > 1 {
		return describeBundleSpec(repoRoot, store, sp, members, d), nil
	}
	if sp.Status == spec.StatusClosed {
		// A closed spec whose intent still has open specs delivered part of it: say
		// which sibling the intent is now waiting on, rather than leaving the reader
		// to wonder why the intent did not ship (adr-2609151513118583).
		if open := store.OpenSpecsForIntent(sp.Intent); len(open) > 0 {
			ids := make([]string, len(open))
			for i, s := range open {
				ids[i] = s.ID
			}
			d.NextMoves = []string{"none — closed; " + sp.Intent + " stays planned until " + strings.Join(ids, ", ") + " closes"}
			return d, nil
		}
		d.NextMoves = []string{"none — closed; the linked intent is " + sp.Intent}
		return d, nil
	}
	// The verdict `abcd intent ready` reports, open questions included, as the
	// intent page reads it: plain Ready sent an intent with an unanswered
	// question to "implement" while the verb and the build refused it
	// (iss-2610112214150230).
	ready, err := intent.ReadyWithQuestions(repoRoot, sp.Intent)
	if err != nil {
		// A one-sided link is the intent store's defect, not a dispatch fault:
		// report the spec and point at the intent rather than failing the render.
		d.NextMoves = []string{"the linked intent " + sp.Intent + " could not be read: " + err.Error()}
		return d, nil
	}
	if ready.Ready {
		move, cmd := readyMove(repoRoot, sp.Intent, id, "implement against this spec's body")
		d.NextMoves = []string{move}
		d.NextCommand = cmd
	} else {
		d.NextMoves = []string{
			"not ready — the gate defers to the intent's failing checks: `abcd " + verbIntentReady + " " + sp.Intent + "`",
		}
		if recordid.ValidIntentID(sp.Intent) {
			d.NextCommand = nextCommand(verbIntentReady, sp.Intent)
		}
	}
	return d, nil
}

// describeBundleSpec renders a bundle's shared spec through every member it
// lists, as its close reads them (iss-2609261215160156): the links name them
// all, a superseded member is passed over and named, and the move reads each
// member still in force — the open specs a closed one waits on, or the
// readiness an open one defers to.
func describeBundleSpec(repoRoot string, store spec.Store, sp spec.Spec, members []string, d Description) Description {
	d.Links["intents"] = strings.Join(members, ", ")
	var live, superseded []string
	corpus, err := intent.Load(repoRoot)
	for _, m := range members {
		if err == nil {
			if it, ok := corpus.Lookup(m); ok && it.Bucket == intent.BucketSuperseded {
				superseded = append(superseded, m)
				continue
			}
		}
		live = append(live, m)
	}
	passedOver := ""
	if len(superseded) > 0 {
		passedOver = " (" + strings.Join(superseded, ", ") + " superseded, passed over)"
	}
	if len(live) == 0 {
		d.NextMoves = []string{"none — every member of bundle " + sp.Bundle + " is superseded" + passedOver}
		return d
	}
	if sp.Status == spec.StatusClosed {
		var waits []string
		for _, m := range live {
			if open := store.OpenSpecsForIntent(m); len(open) > 0 {
				ids := make([]string, len(open))
				for i, s := range open {
					ids[i] = s.ID
				}
				waits = append(waits, m+" stays planned until "+strings.Join(ids, ", ")+" closes")
			}
		}
		if len(waits) > 0 {
			d.NextMoves = []string{"none — closed; " + strings.Join(waits, "; ") + passedOver}
			return d
		}
		d.NextMoves = []string{"none — closed; the linked intents are " + strings.Join(live, ", ") + passedOver}
		return d
	}
	var unread, notReady []string
	firstNotReady := ""
	for _, m := range live {
		// Each member by the verdict `abcd intent ready` reports, open questions
		// included, as describeSpec reads its one intent (iss-2610112214150230).
		ready, err := intent.ReadyWithQuestions(repoRoot, m)
		switch {
		case err != nil:
			unread = append(unread, "the linked intent "+m+" could not be read: "+err.Error())
		case !ready.Ready:
			notReady = append(notReady, "`abcd "+verbIntentReady+" "+m+"`")
			if firstNotReady == "" {
				firstNotReady = m
			}
		}
	}
	switch {
	case len(unread) > 0:
		d.NextMoves = unread
	case len(notReady) > 0:
		d.NextMoves = []string{"not ready — the gate defers to the failing checks of " + strings.Join(notReady, ", ") + passedOver}
		if recordid.ValidIntentID(firstNotReady) {
			d.NextCommand = nextCommand(verbIntentReady, firstNotReady)
		}
	default:
		d.NextMoves = []string{"implement against this spec's body; when done, `abcd " + verbSpecClose + " " + sp.ID + "`" + passedOver}
		d.NextCommand = nextCommand(verbSpecClose, sp.ID)
	}
	return d
}

// describeADR resolves the id through the one record-id resolver and renders
// the decision read-only. Decisions are read, never acted on.
//
// The resolver routes by the filename's number, both id vintages and any
// padding alike, never follows a link, and REFUSES an id two files claim: a
// second `0037-a.md` beside `0037-x.md` must not render in its place, so the
// dispatch surfaces the ambiguity naming both files instead of the first in
// name order.
func describeADR(repoRoot, id string) (Description, error) {
	// The number the caller asked for is the identity; render the canonical
	// spelling of it regardless of how the caller or the file spelled it.
	canonical := recordid.CanonADRID(id)
	if canonical == "" {
		return Description{}, fmt.Errorf("record: malformed adr id %q", id)
	}
	rel, ok, err := recordid.LookupOne(repoRoot, canonical)
	if err != nil {
		return Description{}, fmt.Errorf("record: %s: %w", canonical, err)
	}
	if !ok {
		return Description{}, fmt.Errorf("record: %s not found in %s", canonical, adrsRelDir)
	}
	name := path.Base(rel)
	// readRecordHead refuses anything but a regular file under the size cap,
	// opened with O_NOFOLLOW — the resolver skipped links already, so a hostile
	// leaf meets two independent layers.
	fields, title := readRecordHead(filepath.Join(repoRoot, filepath.FromSlash(rel)), strings.TrimSuffix(name, ".md"))
	// The filename routes; the frontmatter id confirms. Both go through the
	// canonicaliser rather than a byte compare: a quoted, zero-padded or
	// case-shifted id is the same handle its record-lint and citation-resolver
	// siblings accept, so the dispatch must not be the one reader that reports
	// a present record as absent. A refused/empty head yields an empty value
	// that canonicalises to "" and matches no handle, preserving the
	// hostile-leaf guard.
	got := strings.Trim(strings.TrimSpace(fields["id"].Value), `"'`)
	if recordid.CanonADRID(got) != canonical {
		return Description{}, fmt.Errorf("record: %s not found in %s", canonical, adrsRelDir)
	}
	d := Description{
		ID:     canonical,
		Family: "adr",
		Title:  title,
		Status: fields["status"].Value,
		Path:   filepath.FromSlash(rel),
		Links:  map[string]string{},
	}
	// One emptiness question with the supersession gate: an empty collection
	// or an empty node is no successor, never a link to a bracket pair
	// (iss-2608301744300631).
	if sup := fields["superseded_by"].Value; !frontmatter.IsEmptyValue(sup) {
		d.Links["superseded_by"] = sup
	}
	d.NextMoves = []string{"none — decisions are read"}
	return d, nil
}

// describeDecision renders one decision record read-only: the decision in its
// own words, its date, and where it sits. It reads the folder through its one
// reader, decisions.List, as describeIssue reads the ledger through
// capture.List, so the dispatch describes exactly the records the listing
// shows. A padded or case-shifted spelling of the id is the handle the citation
// gate accepts. A file the reader skipped is reported as skipped on read, with
// the reader's reason, never as not found, since it plainly sits in the folder.
// A decision is immutable, as every record is: its one next move is to record a
// correction as a new decision.
func describeDecision(repoRoot, id string) (Description, error) {
	canonical := recordid.CanonCitedID(id)
	if canonical == "" {
		return Description{}, fmt.Errorf("record: malformed dcn id %q", id)
	}
	list, skipped, err := decisions.List(repoRoot)
	if err != nil {
		return Description{}, fmt.Errorf("record: %s: %w", canonical, err)
	}
	var hits []decisions.Decision
	for _, d := range list {
		if recordid.CanonCitedID(d.ID) == canonical {
			hits = append(hits, d)
		}
	}
	switch {
	case len(hits) > 1:
		paths := make([]string, 0, len(hits))
		for _, d := range hits {
			paths = append(paths, d.Path)
		}
		return Description{}, fmt.Errorf("record: %w", &recordid.AmbiguousIDError{ID: canonical, Paths: paths})
	case len(hits) == 1:
		dec := hits[0]
		desc := Description{
			ID:        canonical,
			Family:    "decision",
			Title:     termsafe.Sanitize(firstLine(dec.Text, dec.Slug)),
			Status:    "recorded",
			Path:      termsafe.Sanitize(dec.Path),
			Links:     map[string]string{"date": dec.Date},
			NextMoves: []string{"none — a decision is immutable; a correction is a new decision"},
		}
		// The review's answer (iss-2612162232239900): accepted puts the
		// decision in force; kept withdraws it, the earlier rule standing, and
		// a plan still citing it owes rework before it is ready.
		if dec.Verdict != "" {
			desc.Status = dec.Verdict
			desc.Links["verdict"] = dec.Verdict
		}
		if dec.Verdict == decisions.VerdictKept {
			desc.NextMoves = []string{"none — kept by the person's review: the decision is withdrawn and the earlier rule stands; a plan still citing it is refused by `abcd intent ready` until reworked"}
		}
		return desc, nil
	}
	for _, sk := range skipped {
		fileID, _, ok := recordid.SplitRecordFilename(decisions.Family, path.Base(sk.Path))
		if ok && recordid.CanonCitedID(fileID) == canonical {
			return Description{}, fmt.Errorf("record: %s is in the decisions folder but was %w: %s: %s",
				canonical, ErrSkippedRecord, sk.Path, sk.Reason)
		}
	}
	return Description{}, fmt.Errorf("record: %s not found in %s", canonical, decisions.RelDir)
}

// describeAdmission renders one admission read-only: the grounds as its title,
// and its joins — the run, the proposal and where it sits, and the standing
// disposition over the proposal. The family has no folder, so its status is
// `admitted`; it emits no next move, because an admission is an answer already
// given.
func describeAdmission(repoRoot, id string) (Description, error) {
	issuesRoot := filepath.Join(repoRoot, filepath.FromSlash(capture.LedgerRelPath))
	_, path, err := readingitem.LocateAdmission(issuesRoot, id)
	if err != nil {
		return Description{}, fmt.Errorf("record: %s not found in %s/%s: %w", id, capture.LedgerRelPath, issueschema.AdmissionsDir, err)
	}
	fields, _ := readRecordHead(path, id)
	d := Description{
		ID:     id,
		Family: "admission",
		Title:  headValue(fields, "grounds", id),
		Status: "admitted",
		Path:   filepath.ToSlash(relTo(repoRoot, path)),
		Links:  map[string]string{},
	}
	run, proposal := headValue(fields, "run", ""), headValue(fields, "proposal", "")
	if run != "" {
		d.Links["run"] = run
	}
	if proposal != "" {
		d.Links["proposal"] = proposal
		if _, ppath, err := readingitem.Locate(issuesRoot, proposal); err == nil {
			d.Links["proposal_path"] = filepath.ToSlash(relTo(repoRoot, ppath))
		}
		if recordid.ValidReadingRunID(run) {
			if fate, err := capture.ItemFate(repoRoot, run, proposal); err == nil && len(fate.Dispositions) > 0 {
				d.Links["disposition"] = strings.Join(fate.Dispositions, ", ")
			}
		}
	}
	return d, nil
}

// describeSurprise renders one surprise read-only: its body — the surprise
// itself — as its title, and the occasion it is keyed to. The family has no
// folder, so its status is `recorded`; it emits no next move.
func describeSurprise(repoRoot, id string) (Description, error) {
	if !recordid.ValidSurpriseID(id) {
		return Description{}, fmt.Errorf("record: malformed srp id %q", id)
	}
	issuesRoot := filepath.Join(repoRoot, filepath.FromSlash(capture.LedgerRelPath))
	dir := filepath.Join(issuesRoot, issueschema.SurprisesDir)
	if err := readingitem.RefuseSymlinkedDir(dir); err != nil {
		return Description{}, fmt.Errorf("record: %s: %w", id, err)
	}
	path := filepath.Join(dir, id+".md")
	if fi, err := os.Lstat(path); err != nil || !fi.Mode().IsRegular() {
		return Description{}, fmt.Errorf("record: %s not found in %s/%s", id, capture.LedgerRelPath, issueschema.SurprisesDir)
	}
	fields, body := readRecordHeadAndBody(path)
	d := Description{
		ID:     id,
		Family: "surprise",
		Title:  firstLine(body, id),
		Status: "recorded",
		Path:   filepath.ToSlash(relTo(repoRoot, path)),
		Links:  map[string]string{},
	}
	if occ := headValue(fields, "occasioned_by", ""); occ != "" {
		d.Links["occasioned_by"] = occ
		fams := make([]readingitem.Family, 0, len(issueschema.SurpriseOccasionFamilies))
		for _, f := range issueschema.SurpriseOccasionFamilies {
			fams = append(fams, readingitem.Family(f))
		}
		if issueschema.ValidSurpriseOccasion(occ) {
			if opath, err := readingitem.ResolveOccasion(repoRoot, occ, fams...); err == nil {
				d.Links["occasion_path"] = filepath.ToSlash(relTo(repoRoot, opath))
			}
		}
	}
	return d, nil
}

// describeReframe renders a reframe record (spc-2609020626048705): its
// occasion and where that resolves, the three before fingerprints and, once
// complete, the three after fingerprints and the surfaces that moved. Its
// status is `open` while the after half is absent and `complete` once it is
// present; an open record's one next move is the completion.
func describeReframe(repoRoot, id string) (Description, error) {
	if !recordid.ValidReframeID(id) {
		return Description{}, fmt.Errorf("record: malformed rfm id %q", id)
	}
	issuesRoot := filepath.Join(repoRoot, filepath.FromSlash(capture.LedgerRelPath))
	dir := filepath.Join(issuesRoot, issueschema.ReframesDir)
	if err := readingitem.RefuseSymlinkedDir(dir); err != nil {
		return Description{}, fmt.Errorf("record: %s: %w", id, err)
	}
	path := filepath.Join(dir, id+".md")
	if fi, err := os.Lstat(path); err != nil || !fi.Mode().IsRegular() {
		return Description{}, fmt.Errorf("record: %s not found in %s/%s", id, capture.LedgerRelPath, issueschema.ReframesDir)
	}
	fields, _ := readRecordHead(path, "")
	occ := headValue(fields, "occasioned_by", "")
	d := Description{
		ID:     id,
		Family: "reframe",
		Title:  "reframe occasioned by " + occ,
		Status: "open",
		Path:   filepath.ToSlash(relTo(repoRoot, path)),
		Links:  map[string]string{},
	}
	if occ == "" {
		d.Title = "reframe"
	} else {
		d.Links["occasioned_by"] = occ
		if issueschema.ValidReframeOccasion(occ) {
			fams := make([]readingitem.Family, 0, len(issueschema.ReframeOccasionFamilies))
			for _, f := range issueschema.ReframeOccasionFamilies {
				fams = append(fams, readingitem.Family(f))
			}
			if opath, err := readingitem.ResolveOccasion(repoRoot, occ, fams...); err == nil {
				d.Links["occasion_path"] = filepath.ToSlash(relTo(repoRoot, opath))
			}
		}
	}
	for _, n := range issueschema.FrameSurfaceNames {
		if v := headValue(fields, n+"_before", ""); v != "" {
			d.Links[n+"_before"] = v
		}
	}
	if headValue(fields, "construal_after", "") != "" {
		d.Status = "complete"
		for _, n := range issueschema.FrameSurfaceNames {
			if v := headValue(fields, n+"_after", ""); v != "" {
				d.Links[n+"_after"] = v
			}
		}
		if v := inlineList(headValue(fields, "changed", "")); v != "" {
			d.Links["changed"] = v
		}
		return d, nil
	}
	d.NextMoves = []string{
		"commit the rewrite, then `abcd " + verbCaptureReframe + " --complete " + id + "`",
	}
	d.NextCommand = nextCommand(verbCaptureReframe+" --complete", id)
	return d, nil
}

// inlineList renders a one-line flow sequence (`["a", "b"]`) as `a, b`.
func inlineList(v string) string {
	v = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(v), "["), "]")
	var out []string
	for _, item := range strings.Split(v, ",") {
		if item = strings.Trim(strings.TrimSpace(item), `"'`); item != "" {
			out = append(out, item)
		}
	}
	return strings.Join(out, ", ")
}

// headValue reads one frontmatter value, unquoted, or fallback when it is absent
// or null.
func headValue(fields map[string]frontmatter.Field, key, fallback string) string {
	v := strings.Trim(strings.TrimSpace(fields[key].Value), `"'`)
	if v == "" || frontmatter.IsNull(v) {
		return fallback
	}
	return v
}

// relTo renders abs relative to repoRoot, or abs itself when it is not under it.
func relTo(repoRoot, abs string) string {
	if rel, err := filepath.Rel(repoRoot, abs); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return abs
}

// maxRecordHeadBytes bounds the head read (trust boundary, mirroring the
// stores' own caps).
const maxRecordHeadBytes = 256 * 1024

// readRecordHead reads a record file leniently: its frontmatter fields and its
// first H1 as the title (fallback when the file is refused or has no H1).
// Best-effort in what it renders, but never lenient at the trust boundary: it
// opens with O_NOFOLLOW|O_NONBLOCK (a symlinked or FIFO/device leaf in a
// hostile clone is refused, never followed or blocked on), validates the same
// descriptor (regular file, size cap BEFORE the read), and bounds the read —
// the guarded-read idiom of intent.readRepoFile and spec.readRepoFile, which
// vet the intent/spec paths before this function ever sees them; the adr path
// has no store of its own, so this is its only guard.
func readRecordHead(absPath, fallbackTitle string) (map[string]frontmatter.Field, string) {
	fields, lines, ok := readGuardedLines(absPath)
	if !ok {
		return fields, fallbackTitle
	}
	for _, ln := range lines {
		if strings.HasPrefix(ln, "# ") {
			return fields, strings.TrimSpace(strings.TrimPrefix(ln, "# "))
		}
	}
	return fields, fallbackTitle
}

// readRecordHeadAndBody reads a record file on readRecordHead's guarded terms
// and returns its frontmatter fields and the body after the closing delimiter.
// A refused file yields no fields and an empty body.
func readRecordHeadAndBody(absPath string) (map[string]frontmatter.Field, string) {
	fields, lines, ok := readGuardedLines(absPath)
	// The body starts where the block the fields came from closes: the same
	// walk, a BOM at line 0 included (iss-2608221126066379).
	closing := frontmatter.Close(lines)
	if !ok || closing < 0 {
		return fields, ""
	}
	return fields, strings.Join(lines[closing+1:], "\n")
}

// readGuardedLines is the guarded read both head readers share: O_NOFOLLOW and
// O_NONBLOCK on open, the same descriptor validated as a regular file under the
// size cap, and a bounded read.
func readGuardedLines(absPath string) (map[string]frontmatter.Field, []string, bool) {
	none := map[string]frontmatter.Field{}
	f, err := os.OpenFile(absPath, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return none, nil, false
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxRecordHeadBytes {
		return none, nil, false
	}
	data, err := io.ReadAll(io.LimitReader(f, maxRecordHeadBytes+1))
	if err != nil || len(data) > maxRecordHeadBytes {
		return none, nil, false
	}
	lines := strings.Split(string(data), "\n")
	return frontmatter.Fields(lines), lines, true
}

// firstLine returns the first non-blank line of body, whitespace-collapsed,
// or fallback.
func firstLine(body, fallback string) string {
	for _, ln := range strings.Split(body, "\n") {
		if f := strings.Fields(ln); len(f) > 0 {
			return strings.Join(f, " ")
		}
	}
	return fallback
}
