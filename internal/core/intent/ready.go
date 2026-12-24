package intent

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/frontmatter"
	"github.com/intentdriven/abcd/internal/core/grounds"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// Check names, in the fixed order Ready always reports them.
const (
	CheckBucket             = "bucket"
	CheckAcceptanceCriteria = "acceptance_criteria"
	CheckMechanismClaim     = "mechanism_claim"
	CheckScopeConditions    = "scope_conditions"
	CheckSpecLink           = "spec_link"
	CheckSpecBody           = "spec_body"
	CheckSteps              = "steps"
	CheckGrounds            = "grounds"
)

// ReadyCheck is one finding of the implement-readiness gate.
type ReadyCheck struct {
	Name string `json:"name"` // bucket | acceptance_criteria | mechanism_claim | scope_conditions | spec_link | spec_body | steps | grounds
	OK   bool   `json:"ok"`
	// Advisory marks a check that REPORTS and never gates: its verdict and its
	// remedy are shown, and Ready ignores it. The two claim checks and the
	// grounds check are advisory until the rethink of the reading work settles
	// what a human is asked for at this gate (iss-2609091009111294), and the
	// steps check is advisory by design (a spec with no steps is one step); the
	// four structural checks are not.
	Advisory bool   `json:"advisory,omitempty"`
	Detail   string `json:"detail"`           // why it passed or failed
	Remedy   string `json:"remedy,omitempty"` // the exact next command/action when !OK
}

// ReadyResult is the structured readiness verdict for one intent: may this
// intent be implemented now? Every check is always evaluated and reported, so a
// surface presents the full picture rather than the first failure.
type ReadyResult struct {
	IntentID string `json:"intent_id"`
	Path     string `json:"path"`   // repo-relative intent path
	Bucket   string `json:"bucket"` // directory-as-truth state
	// SpecID is the spec this gate judged: the intent's own spec_id, or — when
	// the intent owns more than one spec and the spec_id names a closed one — the
	// open spec that realises the remainder (adr-2609151513118583).
	SpecID string       `json:"spec_id"`
	Ready  bool         `json:"ready"`
	Checks []ReadyCheck `json:"checks"` // always exactly 8 from Ready, fixed order; ReadyWithQuestions appends a 9th, open_questions, and a 10th, kept_decisions
	// Conditions is the record's scope conditions with their minted identities —
	// the observable surface the identity criteria assert against. Empty for a
	// record whose conditions are absent, or recorded as the nullity token.
	Conditions []ScopeCondition `json:"conditions"`
}

// Ready reports whether an intent is ready to implement: planned
// (directory-as-truth), carrying enumerable Acceptance Criteria, linked
// bidirectionally to a spec, and that spec's body written past its minted stub.
// It is a read-only reporter — the machine-checkable form of the run protocol's
// "is this item ready?" question — and never mutates the store. The mechanism,
// scope-condition and grounds checks are evaluated and reported beside the four
// structural ones but are advisory: a failing one never withholds readiness.
//
// "Not ready" is a result, never an error: error is reserved for structural
// faults (malformed id, unknown intent, unreadable record, store load failure),
// so a surface can map result vs error to distinct exit codes.
func Ready(repoRoot, intentID string) (ReadyResult, error) {
	if !recordid.ValidIntentID(intentID) {
		return ReadyResult{}, fmt.Errorf("intent: id %q must match ^itd-[0-9]+$", intentID)
	}
	corpus, err := Load(repoRoot)
	if err != nil {
		return ReadyResult{}, err
	}
	it, ok := corpus.Lookup(intentID)
	if !ok {
		return ReadyResult{}, unknownIntent("intent: %s not found in any bucket", intentID)
	}
	store, err := spec.Load(repoRoot)
	if err != nil {
		return ReadyResult{}, err
	}
	return ReadyIn(repoRoot, store, it)
}

// ReadyIn is Ready for an intent the caller has already looked up, judged
// against a spec store the caller has already loaded: the same eight checks
// and the same verdict, without reloading either store. A caller judging every
// planned intent (the Now / Next / Later block) loads each store once rather
// than once per intent. store must be spec.Load's for repoRoot.
func ReadyIn(repoRoot string, store spec.Store, it Intent) (ReadyResult, error) {
	data, err := readRepoFile(filepath.Join(repoRoot, it.Path), it.Path)
	if err != nil {
		return ReadyResult{}, err
	}
	content := string(data)
	acCount := countAcceptanceCriteria(content)
	claims := parseClaims(content)

	res := ReadyResult{
		IntentID: it.ID,
		Path:     it.Path,
		Bucket:   it.Bucket,
		SpecID:   it.SpecID,

		Conditions: claims.Conditions,
	}
	res.Checks = append(res.Checks, bucketCheck(it, acCount, content))
	res.Checks = append(res.Checks, acCheck(acCount))
	res.Checks = append(res.Checks, mechanismCheck(it, claims))
	res.Checks = append(res.Checks, scopeConditionsCheck(it, claims))
	linkOK, linked := specLinkCheck(it, store)
	res.Checks = append(res.Checks, linkOK)
	// The spec this gate JUDGED, which for an intent owning more than one spec is
	// the open one rather than the spec_id the record was planned with — so a
	// surface that prints "when done, `abcd spec close <SpecID>`" names the spec
	// the reader is about to finish (adr-2609151513118583).
	if linked.ID != "" {
		res.SpecID = linked.ID
	}
	bodyCheck, err := specBodyCheck(repoRoot, it, linked, linkOK.OK)
	if err != nil {
		return ReadyResult{}, err
	}
	res.Checks = append(res.Checks, bodyCheck)
	stepsRow, err := stepsCheck(repoRoot, linked, linkOK.OK)
	if err != nil {
		return ReadyResult{}, err
	}
	res.Checks = append(res.Checks, stepsRow)
	res.Checks = append(res.Checks, groundsCheck(it, content))

	res.Ready = true
	for _, c := range res.Checks {
		if !c.OK && !c.Advisory {
			res.Ready = false
			break
		}
	}
	return res, nil
}

// CheckOpenQuestions names the row ReadyWithQuestions reports after Ready's
// eight: the build's own open-questions check, under the build's name for it.
const CheckOpenQuestions = StartCheckOpenQuestions

// ReadyWithQuestions is the verdict `abcd intent ready` reports: Ready's eight
// checks, then the open-questions check the build runs before it starts
// (startOpenQuestionsRow, the one statement of it StartChecksIn also reads),
// reported last and GATING. Without it the verb called a record READY that the
// build then refused at check (open_questions), so READY did not mean the build
// would start (iss-2610101610446956). Ready itself is unchanged: the status
// board and the build read its eight rows and apply the open-questions check
// among their own pre-start checks.
//
// A shipped, superseded or discipline record is never built, so the row reports
// not applicable there rather than name a planning interview nobody may hold;
// the bucket check has already settled its verdict. Errors are Ready's.
func ReadyWithQuestions(repoRoot, intentID string) (ReadyResult, error) {
	res, err := Ready(repoRoot, intentID)
	if err != nil {
		return ReadyResult{}, err
	}
	data, err := readRepoFile(filepath.Join(repoRoot, filepath.FromSlash(res.Path)), res.Path)
	if err != nil {
		return ReadyResult{}, err
	}
	c := openQuestionsCheck(res, string(data))
	res.Checks = append(res.Checks, c)
	if !c.OK {
		res.Ready = false
	}
	// The build's kept-decisions check, reported tenth and gating for the same
	// reason: a plan that still relies on a decision the person kept is not
	// one the build will start (iss-2612162232239900).
	store, err := spec.Load(repoRoot)
	if err != nil {
		return ReadyResult{}, err
	}
	k, err := keptCheck(repoRoot, store, res, string(data))
	if err != nil {
		return ReadyResult{}, err
	}
	res.Checks = append(res.Checks, k)
	if !k.OK {
		res.Ready = false
	}
	return res, nil
}

// openQuestionsCheck renders the build's open-questions row as a readiness
// check, exempting the buckets that are never built.
func openQuestionsCheck(r ReadyResult, content string) ReadyCheck {
	c := ReadyCheck{Name: CheckOpenQuestions}
	switch r.Bucket {
	case BucketShipped, BucketSuperseded, BucketDisciplines:
		c.OK = true
		c.Detail = "not applicable — a " + r.Bucket + " record is never built"
		return c
	}
	row := startOpenQuestionsRow(r.IntentID, content)
	c.OK, c.Detail, c.Remedy = row.OK, row.Detail, row.Remedy
	return c
}

// bucketCheck reports the lifecycle-state gate: only a planned intent may be
// implemented. For a draft the remedy names the exact route to planned —
// through the product thinker's sign-off, via the planning interview when the
// Acceptance Criteria are not yet enumerable. Terminal buckets carry no remedy:
// there is nothing to fix, the answer is simply no.
func bucketCheck(it Intent, acCount int, content string) ReadyCheck {
	c := ReadyCheck{Name: CheckBucket}
	switch it.Bucket {
	case BucketPlanned:
		c.OK = true
		c.Detail = fmt.Sprintf("%s is planned", it.ID)
	case BucketDrafts:
		c.Detail = fmt.Sprintf("%s is a draft — an intent that is not planned cannot be implemented", it.ID)
		if acCount > 0 {
			c.Remedy = fmt.Sprintf("confirm the Acceptance Criteria with the product thinker, then run `abcd intent plan %s`", it.ID)
		} else {
			c.Remedy = fmt.Sprintf("run the planning interview (/abcd:intent) to write and confirm Acceptance Criteria, then run `abcd intent plan %s`", it.ID)
		}
	case BucketShipped:
		c.Detail = fmt.Sprintf("%s is already shipped — nothing left to implement", it.ID)
	case BucketDisciplines:
		c.Detail = fmt.Sprintf("%s is a discipline — it imposes gates on other work and is never implemented via a spec of its own", it.ID)
	case BucketSuperseded:
		c.Detail = fmt.Sprintf("%s is superseded — implement the successor instead", it.ID)
		if by := frontmatter.Fields(strings.Split(content, "\n"))["superseded_by"].Value; !frontmatter.IsNull(by) {
			c.Detail += " (superseded_by: " + by + ")"
		}
	default:
		c.Detail = fmt.Sprintf("%s is in unknown bucket %q", it.ID, it.Bucket)
	}
	return c
}

// acCheck reports the itd-1 discipline through the same parser Plan and the
// fidelity review use (countAcceptanceCriteria), so the three gates can never
// disagree about what counts as a criterion.
func acCheck(acCount int) ReadyCheck {
	c := ReadyCheck{Name: CheckAcceptanceCriteria}
	if acCount > 0 {
		c.OK = true
		c.Detail = fmt.Sprintf("%d top-level bullet(s) in '## Acceptance Criteria'", acCount)
	} else {
		c.Detail = "no top-level bullets in '## Acceptance Criteria' (itd-1 discipline)"
		c.Remedy = "add at least one Given-When-Then bullet — the planning interview walks this with the product thinker"
	}
	return c
}

// mechanismCheck reports the mechanism claim: prompted and nullable, so an
// absent section passes (the claim was never carried) and the exact nullity
// token passes as a claim considered and declined. A heading with nothing under
// it is neither, and is the section's one fault.
func mechanismCheck(it Intent, claims Claims) ReadyCheck {
	c := ReadyCheck{Name: CheckMechanismClaim, OK: true, Advisory: true}
	if detail, exempt := claimCheckExemption(it); exempt {
		c.Detail = detail
		return c
	}
	if claims.MechanismPrompt {
		c.Detail = "the '## Mechanism' prompt is unanswered — no claim recorded (prompted, not required)"
		return c
	}
	switch claims.Mechanism {
	case ClaimNullity:
		c.Detail = "mechanism claim declined (nullity recorded)"
	case ClaimStated:
		c.Detail = "mechanism claim stated"
	case ClaimEmpty:
		c.OK = false
		c.Detail = "'## Mechanism' is present but empty — neither a claim nor a recorded decline"
		c.Remedy = "write the falsifiable claim (\"we expect X because Y\") under '## Mechanism', or record the exact token `" + NullityToken + "` alone on its line to decline it"
	default:
		c.Detail = "no '## Mechanism' section — the mechanism claim is prompted, not required"
	}
	return c
}

// scopeConditionsCheck reports the context claim: mandatory, with the nullity
// token as the explicit "none stated", and never left blank. A stated section
// must enumerate its conditions as top-level bullets, because a bullet is what
// carries an identity — the same rule acCheck already holds the criteria to.
// Each condition must carry exactly one identity, and no two may share one.
func scopeConditionsCheck(it Intent, claims Claims) ReadyCheck {
	c := ReadyCheck{Name: CheckScopeConditions, OK: true, Advisory: true}
	if detail, exempt := claimCheckExemption(it); exempt {
		c.Detail = detail
		return c
	}
	// The structural faults first — BEFORE the claim-state switch. Each is a thing
	// the STAMP refuses, so the gate has to name it rather than fall through to a
	// remedy that cannot run; and judging them after the switch let a first
	// section reading `None stated.` return OK while a second heading below it
	// carried real, unidentified bullets (iss-2608300259321329).
	if claims.ConditionsDuplicated {
		c.OK = false
		c.Detail = "more than one '## Scope Conditions' heading — which one is the section is undecidable"
		c.Remedy = "merge the duplicated '## Scope Conditions' sections into one"
		return c
	}
	if claims.ConditionsFenced {
		c.OK = false
		c.Detail = "'## Scope Conditions' contains a fenced block — a bullet inside it is an example, not a condition"
		c.Remedy = "move the fenced example out of '## Scope Conditions'"
		return c
	}
	if claims.ConditionsCommented {
		c.OK = false
		c.Detail = "'## Scope Conditions' contains an HTML comment — a bullet parked inside one is not a live condition"
		c.Remedy = "delete the commented-out block from '## Scope Conditions', or move it out of the section"
		return c
	}
	if claims.ConditionsPrompt {
		c.OK = false
		c.Detail = "the '## Scope Conditions' prompt is unanswered — the context claim is unrecorded"
		c.Remedy = scopeConditionsRemedy
		return c
	}
	switch claims.ConditionsState {
	case ClaimNullity:
		c.Detail = "scope conditions declined (nullity recorded)"
		return c
	case ClaimEmpty:
		c.OK = false
		c.Detail = "'## Scope Conditions' is present but empty — write the conditions or the nullity token"
		c.Remedy = scopeConditionsRemedy
		return c
	case ClaimAbsent:
		c.OK = false
		c.Detail = "no '## Scope Conditions' section — the context claim is unrecorded"
		c.Remedy = scopeConditionsRemedy
		return c
	}
	if len(claims.Conditions) == 0 {
		c.OK = false
		c.Detail = "'## Scope Conditions' carries prose but no top-level bullet — a condition without a bullet has nothing to identify"
		c.Remedy = scopeConditionsRemedy
		return c
	}
	if bad := MalformedMarkerOrdinals(claims.Conditions); len(bad) > 0 {
		c.OK = false
		c.Detail = fmt.Sprintf("condition(s) %s carry a malformed identity marker", joinInts(bad))
		c.Remedy = "delete the malformed `<!-- cond: … -->` text; a real identity is minted by `abcd intent plan`, never hand-typed"
		return c
	}
	if multi := MultiplyMarkedConditions(claims.Conditions); len(multi) > 0 {
		c.OK = false
		c.Detail = fmt.Sprintf("condition(s) %s carry more than one identity", joinInts(multi))
		c.Remedy = "delete the surplus `<!-- cond: … -->` marker(s), leaving each condition exactly one"
		return c
	}
	if unmarked := UnmarkedConditionOrdinals(claims.Conditions); len(unmarked) > 0 {
		c.OK = false
		c.Detail = fmt.Sprintf("condition(s) %s carry no identity marker", joinInts(unmarked))
		c.Remedy = fmt.Sprintf("run `abcd intent plan %s` — the write-capable verb stamps every unmarked condition; markers are never hand-typed", it.ID)
		return c
	}
	if dupes := DuplicateConditionIDs(claims.Conditions); len(dupes) > 0 {
		c.OK = false
		c.Detail = fmt.Sprintf("identity %s is carried by more than one condition", strings.Join(dupes, ", "))
		c.Remedy = "delete the duplicated marker from the condition that copied it, then re-stamp it with `abcd intent plan`"
		return c
	}
	c.Detail = fmt.Sprintf("%d scope condition(s), each identified", len(claims.Conditions))
	return c
}

// groundsCheck reports the record's recorded grounds — the reasoning behind
// what is being pursued, at the conjecture granularity the ADR family's
// Alternatives Considered does not reach (spc-57). It is reported LAST, because
// it is the only check about why the work is being done at all rather than about
// whether the record is well formed.
//
// It REFUSES, forward-only, and the flip is not free: measured at the branch
// tip, 10 of the 66 planned/ records carry an entry, 56 fail this check, and 36
// of those were READY before the promotion and are NOT READY after it. Records
// planned before the argument existed fail it, and that is the finding, not a
// defect: an unrecorded conjecture is exactly what this reports, and each of the
// 36 records its grounds when it is next picked up — the moment the conjecture
// is still known, which is the only moment it can be recorded honestly.
//
// Only a well-formed entry counts. Prose under the heading is prose: putting a
// gate verdict on a sentence somebody wrote for a human is a judgement no parser
// can make, and the substance floor is deliberately the whole of the machine's
// claim.
func groundsCheck(it Intent, content string) ReadyCheck {
	c := ReadyCheck{Name: CheckGrounds, OK: true, Advisory: true}
	if detail, exempt := groundsCheckExemption(it); exempt {
		c.Detail = detail
		return c
	}
	entries := ParseGrounds(content)
	if len(entries) == 0 {
		c.OK = false
		c.Detail = "no recorded grounds — the conjecture behind pursuing " + it.ID + " is unrecorded"
		c.Remedy = groundsRemedy(it.ID)
		return c
	}
	// A run's pick writes its reason as an entry of its own
	// (itd-2609211116005482); it is counted, but the most recent conjecture
	// the row names is a person's, so the pick never displaces it.
	var human []grounds.Grounds
	for _, g := range entries {
		if !isRunPick(g) {
			human = append(human, g)
		}
	}
	picks := len(entries) - len(human)
	if len(human) == 0 {
		c.Detail = fmt.Sprintf("%d recorded ground(s), every one a run pick entry; no person's conjecture is recorded", len(entries))
		return c
	}
	last := human[len(human)-1]
	c.Detail = fmt.Sprintf("%d recorded ground(s), most recent %s: %q", len(entries), last.Token, clip(last.Text, groundsDetailRunes))
	if picks > 0 {
		c.Detail += fmt.Sprintf(" (%d run pick entry(ies) skipped: a run's reason for a pick, not the conjecture)", picks)
	}
	return c
}

// groundsDetailRunes caps the conjecture the grounds row quotes.
const groundsDetailRunes = 120

// clip shortens s to at most n runes, marking a cut with an ellipsis.
func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// groundsRemedy is the one spelling of how a ground is recorded, so the gate and
// the surfaces name the same command and the same closed vocabulary. It asks for
// the expectation AND its falsifier, because that is the difference between a
// conjecture and a restatement of the decision — the part no parser can check.
func groundsRemedy(intentID string) string {
	return "run `abcd intent ready " + intentID +
		" --grounds \"" + string(grounds.Pursued) + ": <what is expected, and what would show it wrong>\"` " +
		"(vocabulary: " + grounds.ProseList() + ") — name the conjecture being acted on, not the route taken"
}

// claimCheckExemption reports the buckets where a claim check has nothing to
// ask for, and the detail that says why. Discipline records carry no claim
// sections at all; a shipped or superseded record is never backfilled (spc-55
// rules retro-fitting out of scope — an absent stamp is information), so
// printing a write-the-section remedy at one would name work nobody may do
// (iss-2608300210588414). In every case the bucket check has already settled
// the verdict.
func claimCheckExemption(it Intent) (string, bool) {
	switch it.Bucket {
	case BucketDisciplines:
		return disciplineClaimExemption, true
	case BucketShipped, BucketSuperseded:
		return "not applicable — a " + it.Bucket + " record's claims are never backfilled", true
	}
	return "", false
}

// groundsCheckExemption reports the buckets where the GROUNDS check has nothing
// to ask for. The buckets are claimCheckExemption's, and for the same reasons,
// but the detail names grounds rather than claims: reusing the claim string made
// the grounds row of a shipped record report "a shipped record's CLAIMS are
// never backfilled", which is a true sentence about a check that is not the one
// reporting it (iss-2608301657350399, the detail-string class of the resolved
// iss-2608300210588414).
func groundsCheckExemption(it Intent) (string, bool) {
	switch it.Bucket {
	case BucketDisciplines:
		return disciplineGroundsExemption, true
	case BucketShipped, BucketSuperseded:
		return "not applicable — a " + it.Bucket + " record's grounds are never backfilled", true
	}
	return "", false
}

// The strings the claim checks and the grounds check share, so an exemption and
// a remedy read identically wherever they are reported.
const (
	disciplineClaimExemption = "not applicable — discipline records carry no claim sections"
	// A discipline record is exempt for a different reason than a terminal one:
	// it has no conjecture of its own to record, rather than a window that has
	// closed. The two exemption strings say the two different things.
	disciplineGroundsExemption = "not applicable — a discipline record carries no conjecture of its own"
	scopeConditionsRemedy      = "write the conditions this claim holds under as top-level bullets under '## Scope Conditions', or record the exact token `None stated.` alone on its line"
)

// joinInts renders condition ordinals for a finding.
func joinInts(ns []int) string {
	parts := make([]string, len(ns))
	for i, n := range ns {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ", ")
}

// specLinkCheck reports the bidirectional intent↔spec link (the same agreement
// Reconcile enforces, here as a report instead of a refusal). It returns the
// linked spec when, and only when, the link holds, so specBodyCheck never reads
// a file the link did not vouch for.
func specLinkCheck(it Intent, store spec.Store) (ReadyCheck, spec.Spec) {
	c := ReadyCheck{Name: CheckSpecLink}
	if frontmatter.IsNull(it.SpecID) {
		if claimer, ok := store.ByIntent(it.ID); ok {
			c.Detail = fmt.Sprintf("spec_id is null but %s claims %s (one-sided link)", claimer.ID, it.ID)
			c.Remedy = fmt.Sprintf("run `abcd intent link %s %s`", it.ID, claimer.ID)
			return c, spec.Spec{}
		}
		c.Detail = "spec_id is null — no spec realises this intent"
		if it.Bucket == BucketDrafts {
			c.Remedy = fmt.Sprintf("planning (`abcd intent plan %s`) mints and links the spec", it.ID)
		} else if it.Bucket == BucketPlanned {
			c.Remedy = fmt.Sprintf("run `abcd intent plan %s` — on a planned record with no spec it mints and links one in place, moving nothing", it.ID)
		} else {
			c.Remedy = fmt.Sprintf("hand-author %s/open/spc-N-<slug>.md with `intent: %s`, then run `abcd intent link`", spec.SpecsRelDir, it.ID)
		}
		return c, spec.Spec{}
	}
	sp, ok := store.Lookup(it.SpecID)
	if !ok {
		c.Detail = fmt.Sprintf("spec_id is %s but no such spec exists in the store", it.SpecID)
		c.Remedy = fmt.Sprintf("restore %s or correct spec_id via `abcd intent link`", it.SpecID)
		return c, spec.Spec{}
	}
	// A bundle's shared spec realises every member it lists, not only the one
	// its `intent:` names (itd-34).
	if !sp.Names(it.ID) {
		c.Detail = fmt.Sprintf("bidirectional link disagrees: %s names %s, but %s claims %s", it.ID, it.SpecID, sp.ID, sp.Intent)
		c.Remedy = "correct the spec's `intent:` field or the intent's spec_id so both sides agree"
		return c, spec.Spec{}
	}
	c.OK = true
	// An intent owns one or more specs (adr-2609151513118583). The gate reports on
	// the spec that is still being built — the OPEN one — because that is the
	// design record the implementation it is gating builds against; the spec_id
	// names the spec the intent was planned with, which after a partial delivery
	// is the closed one.
	if sp.Status == spec.StatusClosed {
		if open := store.OpenSpecsForIntent(it.ID); len(open) > 0 {
			c.Detail = fmt.Sprintf("linked to %s (bidirectional); %s is closed and %s is the open spec realising %s",
				open[0].ID, sp.ID, open[0].ID, it.ID)
			return c, open[0]
		}
		if it.Bucket == BucketPlanned {
			c.Detail = fmt.Sprintf("linked to %s (bidirectional); note: the spec is closed while the intent is still planned (drift)", sp.ID)
			return c, sp
		}
	}
	c.Detail = fmt.Sprintf("linked to %s (bidirectional)", sp.ID)
	return c, sp
}

// specBodyCheck reports whether the linked spec's body has been written past
// the minted stub — the spec is the design record implementation builds
// against, so an untouched placeholder means there is nothing to build from. A
// read failure on the linked spec is a structural fault, not a finding.
func specBodyCheck(repoRoot string, it Intent, sp spec.Spec, linkOK bool) (ReadyCheck, error) {
	c := ReadyCheck{Name: CheckSpecBody}
	if !linkOK {
		c.Detail = "unchecked — no linked spec"
		return c, nil
	}
	data, err := readRepoFile(filepath.Join(repoRoot, sp.Path), sp.Path)
	if err != nil {
		return ReadyCheck{}, err
	}
	content := string(data)
	if spec.BodyIsStub(content) {
		c.Detail = fmt.Sprintf("%s still carries the minted _Draft: placeholder — the design record is unwritten", sp.ID)
		c.Remedy = fmt.Sprintf("write the spec body at %s, then re-run `abcd intent ready %s`", sp.Path, it.ID)
		return c, nil
	}
	// A record that is never built again, or a spec already closed, is
	// history: what it says about its readiness binds nothing, and a remedy to
	// edit it could not run (as openQuestionsCheck and claimCheckExemption).
	exempt := sp.Status == spec.StatusClosed
	switch it.Bucket {
	case BucketShipped, BucketSuperseded, BucketDisciplines:
		exempt = true
	}
	if why := specUnsettled(content); why != "" && !exempt {
		c.Detail = sp.ID + " says it is not ready to build: " + why
		c.Remedy = "settle it in " + sp.Path + ": " + spec.UnsettledRemedy
		return c, nil
	}
	c.OK = true
	c.Detail = fmt.Sprintf("spec body at %s is written", sp.Path)
	return c, nil
}

// maxUnsettledShown caps how many of a spec's unsettled statements, or of a
// record's open questions, a row names; the rest are counted.
const maxUnsettledShown = 3

// maxQuestionRunes caps the text one open question quotes.
const maxQuestionRunes = 160

// specUnsettled is what a written spec's own text says against its being built
// (iss-2611101318042398), or "" when it says nothing: each open item under its
// `## Open Questions`, read as an intent's are (openQuestions), then each
// statement spec.Unsettled finds — a sentence opening "Not READY", a bold
// "Open:" label on any line but the one an open question's item opens on, a
// fence or comment left open, fences or comments whose extent turns on the
// layout around them. The spec is the design record a lane builds from, so a
// question it still asks holds the build as one the intent asks does.
func specUnsettled(content string) string {
	var parts []string
	if qs := openQuestions(content); len(qs) > 0 {
		parts = append(parts, fmt.Sprintf("it asks %d open question(s) under ## Open Questions: %s", len(qs), questionList(qs)))
	}
	stmts := spec.Unsettled(content)
	for i, st := range stmts {
		if i == maxUnsettledShown {
			parts = append(parts, fmt.Sprintf("and %d more", len(stmts)-i))
			break
		}
		parts = append(parts, st.Describe())
	}
	return strings.Join(parts, "; ")
}

// questionList renders a record's open questions for a row: each sanitised for
// a terminal, its whitespace collapsed and clipped, at most maxUnsettledShown
// of them and the rest counted. The questions are record text agents and
// people write, so none reaches a surface raw.
func questionList(qs []string) string {
	shown := qs
	if len(shown) > maxUnsettledShown {
		shown = shown[:maxUnsettledShown]
	}
	out := make([]string, len(shown))
	for i, q := range shown {
		out[i] = shownText(q, maxQuestionRunes)
	}
	list := strings.Join(out, " | ")
	if n := len(qs) - len(shown); n > 0 {
		list += fmt.Sprintf(" | and %d more", n)
	}
	return list
}

// shownText is record text as a row quotes it: terminal controls masked,
// whitespace collapsed, clipped to n runes.
func shownText(s string, n int) string {
	return clip(strings.Join(strings.Fields(termsafe.Sanitize(s)), " "), n)
}

// stepsCheck reports the shape of the linked spec's `## Steps` section
// (itd-2609212103565953, spec scope 1): a numbered list of steps, or none — in
// which case the spec is built as one step. It is ADVISORY by design: a spec
// with no steps is a complete spec, so the row informs and never gates, and a
// section the parser cannot read is named with the list shape it expects. A
// spec of two or more steps where no step declares `needs:` draws a warning
// (spec.SerialByDefault). A read failure on the linked spec is a structural
// fault, as in specBodyCheck.
func stepsCheck(repoRoot string, sp spec.Spec, linkOK bool) (ReadyCheck, error) {
	c := ReadyCheck{Name: CheckSteps, Advisory: true}
	if !linkOK {
		c.Detail = "unchecked — no linked spec"
		return c, nil
	}
	data, err := readRepoFile(filepath.Join(repoRoot, sp.Path), sp.Path)
	if err != nil {
		return ReadyCheck{}, err
	}
	steps, perr := spec.ParseSteps(string(data))
	if perr != nil {
		c.Detail = perr.Error()
		if errors.Is(perr, spec.ErrUnclosedSpan) {
			c.Remedy = fmt.Sprintf("close or remove the unclosed opener the detail names in %s, then re-run", sp.Path)
			return c, nil
		}
		c.Remedy = fmt.Sprintf("rewrite %s in %s as a numbered list — `1. <title>`, with `- packages:`, `- tests:` and, once it lands, `- landed:` indented beneath each step — or empty it to build the spec as one step",
			spec.StepsHeading, sp.Path)
		return c, nil
	}
	c.OK = true
	if len(steps) == 0 {
		c.Detail = fmt.Sprintf("%s lists no steps — it is built as one step", sp.ID)
		return c, nil
	}
	c.Detail = fmt.Sprintf("%s: %d step(s) listed, %d landed", sp.ID, len(steps), len(steps)-len(spec.Unlanded(steps)))
	// Two or more steps with no `needs:` line anywhere run fully serial (ruling
	// DR6b). The row warns rather than passes, and being advisory it never
	// withholds readiness (dcn-2610230857411093).
	if spec.SerialByDefault(steps) {
		c.OK = false
		c.Detail += " — " + spec.SerialByDefaultWarning
		c.Remedy = spec.SerialByDefaultRemedy(sp.Path)
	}
	return c, nil
}
