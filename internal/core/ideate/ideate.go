// Package ideate is the deterministic frame around abcd's idea-admission
// protocol (itd-104, spc-18): the three-leg gauntlet an idea may be put through
// before it is allowed to become a record entry.
//
// DIVISION OF LABOUR. Ideate follows the pattern the disembark synthesis family
// proved. The HOST runs the judgement — primary-source research, a grill against
// the existing record, and an independent adversarial review — as agents. This
// package is the frame: it validates what those legs produced, proves every
// citation names a real record, and writes the durable verdict. It never fetches
// a source, never calls a model, and never decides whether an idea is any good.
//
// WHY A RECORD EITHER WAY. The verdict is written whether the idea survives or
// dies, and it must carry the alternatives that were rejected. A killed idea with
// no recorded reason is an idea that gets re-proposed in six months; the research
// directory is where a session looks before re-proposing one. That is why an empty
// rejected-alternatives list is admissible only behind an explicit marker —
// silence by omission is exactly the failure the record exists to prevent.
//
// NEVER A GATE. Nothing here is reachable from capture or intent-create. Ideate is
// an optional verb the routing help names for big, unproven ideas; skipping it is
// never warned about, and no other verb requires it.
package ideate

import (
	"regexp"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// SchemaVersion stamps the verdict payload. It is versioned independently of
// every other abcd artifact, so a future breaking change to the shape is
// detectable rather than silently misread by a host composing against the old one.
const SchemaVersion = 2

// MaxPayloadBytes caps the untrusted verdict document, mirroring the synthesis and
// release-ingest ceilings. It is exported so a front door can bound its READ at
// the same ceiling the core enforces — the front-door bound is a convenience, this
// one is the guarantee.
const MaxPayloadBytes = 1 << 20 // 1 MiB

// MaxSlugLen bounds the idea slug, which reaches a filename. Paired with slugRe it
// is the lexical half of the write-containment defence.
const MaxSlugLen = 64

// ResearchRelDir is the one directory a PUBLIC verdict record is ever written
// under. It is a constant rather than a parameter: a configurable target would
// let a verdict land somewhere no future session looks. A public verdict's
// pointer is a decision record, written through decisions.RecordWith into the
// decisions folder (spc-2610110931381316, step 3), so ideate names no log path
// of its own.
//
// A public verdict lands in ResearchRelDir/<root-sha>/, beside a private one's
// ~/.abcd.noindex/ideas/<root-sha>/ (PrivateRel), so the two stores share one
// layout and a verdict moved from one to the other keeps its name. The product
// thinker's ruling of 2026-10-14 (iss-2610090740139804) set both paths, and the
// ruling of 2026-10-30 (iss-2610300838089246) made private the default: only a
// verdict the person says is public reaches the repository.
const ResearchRelDir = ".abcd/development/research/ideas"

// PrivateRel is the private store's folder under abcd's home, in slash form
// relative to the person's home directory: ~/.abcd.noindex/ideas. A private
// verdict lands in PrivateRel/<root-sha>/, owner-only, and records no
// decision pointing at it, because the decisions folder is committed.
var PrivateRel = abcdhome.Rel("ideas")

// Visibility names the store a verdict is written to. The front door defaults
// it to private; Record itself still refuses a store without one, because a
// caller that names no store has not chosen, and the core never picks for it.
type Visibility string

const (
	// VisibilityPrivate keeps the verdict in the person's home store.
	VisibilityPrivate Visibility = "private"
	// VisibilityPublic writes the verdict into the repository's research store,
	// for the person to commit; the verb itself commits nothing.
	VisibilityPublic Visibility = "public"
)

// Store names where one verdict is written. RootSHA keys both stores on the
// repository's root commit, so verdicts about different repositories never
// share a folder; Home is the person's home directory and is read only for a
// private verdict.
type Store struct {
	Visibility Visibility
	RootSHA    string
	Home       string
	// SourcesDir is the sources corpus a `source:<key>` citation is resolved
	// against (internal/core/source). It is passed in rather than found, so a
	// test never reads the machine's own corpus; empty, or a directory where no
	// corpus exists, means there is nothing to resolve against, and a well-formed
	// key is accepted on its shape alone.
	SourcesDir string
}

const (
	// maxClaims caps the research leg's claims table.
	maxClaims = 200
	// maxHits caps the record grill's hits.
	maxHits = 200
	// maxSearches caps the record grill's search record.
	maxSearches = 200
	// maxSearchTerms and maxSearchPlaces cap one search's terms and places.
	maxSearchTerms  = 50
	maxSearchPlaces = 50
	// maxKillAttempts caps one reviewer's attempts.
	maxKillAttempts = 200
	// maxReviewers caps the adversarial leg's reviewers.
	maxReviewers = 16
	// maxImpliesBuilding caps the gaps one reviewer lists as what the idea
	// implies building.
	maxImpliesBuilding = 50
	// maxReviewerSources caps the sources one reviewer names.
	maxReviewerSources = 50
	// maxOriginSources caps the sources the idea came from.
	maxOriginSources = 50
	// maxLabelBytes caps a reviewer's label and a ruling's "by", which name a
	// reviewer or a person rather than say anything.
	maxLabelBytes = 128
	// maxRejected caps the rejected-alternatives list.
	maxRejected = 200
	// maxProseBytes caps one prose field after cleaning (mirrors the synthesis
	// prose ceiling).
	maxProseBytes = 4096
	// maxIdeaBytes caps the idea text — a longer-form field than a single claim.
	maxIdeaBytes = 8192
	// maxSourceBytes caps a source reference (an address, a filed source key or a
	// record id, never a document), and one search term or place.
	maxSourceBytes = 1024
	// maxRecordIDBytes bounds a cited id BEFORE it is matched or reported. The id
	// grammar admits unbounded digits, so without a cap "itd-" followed by a
	// megabyte of zeros is legal, fails resolution, and is echoed whole into the
	// operator's terminal.
	maxRecordIDBytes = 32
)

var (
	// slugRe is the idea slug's grammar: lower-case kebab-case, no leading or
	// trailing hyphen, no doubled hyphen. It admits no separator, no dot segment,
	// and no absolute form, so a slug can never build a path outside the research
	// directory — the lexical layer of the two-layer containment (os.Root is the
	// other).
	slugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	// promptVersionRe validates the composing agents' prompt_version (itd-5), so a
	// verdict record can be traced to the prompts that produced it.
	promptVersionRe = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
)

// Verdict is the admission outcome. The set is CLOSED: an unregistered verdict is
// a whole-document refusal, never a coercion, because the verdict is the one line
// of the record a later session reads first.
type Verdict string

const (
	// VerdictSurvives: the idea cleared all three legs and may graduate to a draft
	// intent through the existing quoted-text create. Ideate mints no intent itself.
	VerdictSurvives Verdict = "survives"
	// VerdictKilled: a leg was fatal. The record is the reason it stays dead.
	VerdictKilled Verdict = "killed"
	// VerdictReframed: the idea as posed does not survive, but a reframing of it
	// does; the record carries both.
	VerdictReframed Verdict = "reframed"
)

var verdictEnum = map[Verdict]bool{VerdictSurvives: true, VerdictKilled: true, VerdictReframed: true}

// Valid reports whether v is a registered verdict.
func (v Verdict) Valid() bool { return verdictEnum[v] }

// LegKind identifies one leg of the gauntlet. The three values are also the
// REQUIRED ORDER: research grounds the idea, the grill checks it against what is
// already written, and only then does an evaluator who did none of that work try
// to kill it. Running them in any other order changes what each leg is looking at,
// so the order is validated rather than assumed.
type LegKind string

const (
	// LegResearch: every load-bearing claim checked against its primary source.
	LegResearch LegKind = "research"
	// LegRecordGrill: does the existing record cover, contradict, or supersede
	// this? Every hit is cited by record id.
	LegRecordGrill LegKind = "record-grill"
	// LegAdversarialReview: a fresh-context, off-policy evaluator that did not
	// conduct the research, receiving the idea as an artefact of unknown
	// authorship, trying to kill it.
	LegAdversarialReview LegKind = "adversarial-review"
)

// legOrder is both the membership set and the required order, written once so the
// two can never disagree.
var legOrder = []LegKind{LegResearch, LegRecordGrill, LegAdversarialReview}

// ClaimStatus is what checking a claim against its primary source established.
type ClaimStatus string

const (
	// ClaimVerified: the primary source supports the claim, and it is not one of
	// the sources the idea came from.
	ClaimVerified ClaimStatus = "verified"
	// ClaimQuoted: the claim was checked against the idea's own source and
	// found to say what the idea says it says. That proves the quotation, not
	// the claim, so it is never verified.
	ClaimQuoted ClaimStatus = "quoted"
	// ClaimFalsified: the primary source contradicts it. Three of these killed an
	// idea in the proven manual run.
	ClaimFalsified ClaimStatus = "falsified"
	// ClaimUnverifiable: no primary source settles it either way. This is an
	// honest outcome, not a pass.
	ClaimUnverifiable ClaimStatus = "unverifiable"
)

var claimStatusEnum = map[ClaimStatus]bool{ClaimVerified: true, ClaimQuoted: true, ClaimFalsified: true, ClaimUnverifiable: true}

// Relation is how an existing record entry bears on the idea.
type Relation string

const (
	// RelationCovered: the entry already says this.
	RelationCovered Relation = "covered"
	// RelationContradicted: the entry rules this out.
	RelationContradicted Relation = "contradicted"
	// RelationSuperseded: the entry has moved past this.
	RelationSuperseded Relation = "superseded"
)

var relationEnum = map[Relation]bool{RelationCovered: true, RelationContradicted: true, RelationSuperseded: true}

// KillOutcome is what one adversarial kill attempt achieved.
type KillOutcome string

const (
	// KillSurvived: the idea withstood the attempt.
	KillSurvived KillOutcome = "survived"
	// KillPartial: the attempt landed but is not on its own fatal.
	KillPartial KillOutcome = "partial"
	// KillFatal: the attempt is fatal to the idea as posed.
	KillFatal KillOutcome = "fatal"
)

var killOutcomeEnum = map[KillOutcome]bool{KillSurvived: true, KillPartial: true, KillFatal: true}

// CurrentState is the product thinker's choice of whether the adversarial leg
// may judge the idea against what the repository's product ships today
// (iss-2610310815034547). The set is CLOSED and the field is REQUIRED: the two
// modes ask the reviewers different questions, so a record that cannot say
// which one they answered cannot be read.
type CurrentState string

const (
	// CurrentStateIgnore, the default the command page applies when the person
	// names neither: the reviewers judge the idea as an ambition for the
	// product the repository builds. A gap between the idea and what the
	// product ships today is not a kill attempt; it is what the idea implies
	// building.
	CurrentStateIgnore CurrentState = "ignore"
	// CurrentStateConsider: what the product ships today is in scope, and a
	// delivery gap may be a kill attempt.
	CurrentStateConsider CurrentState = "consider"
)

var currentStateEnum = map[CurrentState]bool{CurrentStateIgnore: true, CurrentStateConsider: true}

// Valid reports whether c is a registered current-state mode.
func (c CurrentState) Valid() bool { return currentStateEnum[c] }

// Claim is one load-bearing claim and the primary source it was checked against.
//
// The binary cannot judge whether a source is PRIMARY — that is the researching
// agent's obligation, stated in its prompt. What the binary enforces is that a
// source is named at all, for every claim including an unverifiable one: a claims
// table row with no source is indistinguishable from an unchecked assertion.
type Claim struct {
	Claim         string      `json:"claim"`
	PrimarySource string      `json:"primary_source"`
	Status        ClaimStatus `json:"status"`
}

// GrillHit is one existing record entry that bears on the idea. Record is a cited
// id and MUST resolve in the repository; Note is optional prose, and is where a
// reference to a brief section or a principle lives, since neither carries a
// per-entry id that could be cited.
type GrillHit struct {
	Record   string   `json:"record"`
	Relation Relation `json:"relation"`
	Note     string   `json:"note,omitempty"`
}

// KillAttempt is one adversarial attempt on the idea and what it achieved.
type KillAttempt struct {
	Attempt string      `json:"attempt"`
	Outcome KillOutcome `json:"outcome"`
}

// Leg is one leg of the gauntlet. It is a union over the three kinds: each kind
// populates exactly its own evidence field, and a leg carrying another kind's
// field is a refusal — a payload that smuggles grill hits into the research leg is
// not a leg abcd knows how to read.
type Leg struct {
	Kind     LegKind    `json:"kind"`
	Claims   []Claim    `json:"claims,omitempty"`
	Hits     []GrillHit `json:"hits,omitempty"`
	Searches []Search   `json:"searches,omitempty"`
	// Reviewers and Ruling are the adversarial leg's evidence. Kill attempts
	// live under the reviewer that made them, never on the leg itself, so a
	// record of two reviewers cannot blur into one.
	Reviewers []Reviewer `json:"reviewers,omitempty"`
	Ruling    *Ruling    `json:"ruling,omitempty"`
}

// Search is one search the record grill ran: the terms it searched for, the
// places it searched, and how many entries came back. It is what lets an empty
// grill be told from a broken one — "searched these places for these terms and
// found nothing" is a finding, and a grill that cannot say so recorded nothing.
// Count is a pointer so an omitted count is refused rather than read as zero.
type Search struct {
	Terms  []string `json:"terms"`
	Places []string `json:"places"`
	Count  *int     `json:"count"`
}

// Reviewer is one adversarial evaluator's whole contribution, kept under its
// own label: what it tried, what it concluded, and what it consulted.
type Reviewer struct {
	Label        string        `json:"label"`
	KillAttempts []KillAttempt `json:"kill_attempts"`
	Verdict      Verdict       `json:"verdict"`
	Sources      []string      `json:"sources"`
	// ImpliesBuilding is optional: the gaps between the idea and what the
	// product ships today that the reviewer named as what the idea implies
	// building. Under the ignore mode such a gap is never a kill attempt, and
	// this is where it is kept, because it is the roadmap the exercise exists
	// to find (iss-2610310815034547).
	ImpliesBuilding []string `json:"implies_building,omitempty"`
}

// Ruling settles a split between reviewers: who ruled, what they ruled, and
// why. It is required exactly when the reviewers' verdicts differ, because a
// record that shows a split and no ruling leaves a later reader to guess which
// reviewer the verdict followed.
type Ruling struct {
	By      string  `json:"by"`
	Verdict Verdict `json:"verdict"`
	Reason  string  `json:"reason"`
}

// RejectedAlternative is one option considered and turned down, with the reason.
// Both fields are required: an alternative with no reason records that a choice
// existed without recording why it was not taken, which is the half of the entry
// that stops the re-litigation.
type RejectedAlternative struct {
	Alternative string `json:"alternative"`
	WhyRejected string `json:"why_rejected"`
}

// Payload is the whole untrusted host-composed verdict document.
type Payload struct {
	// SchemaVersion must equal SchemaVersion.
	SchemaVersion int `json:"schema_version"`
	// PromptVersion is the orchestrating prompt's semver (itd-5).
	PromptVersion string `json:"prompt_version"`
	// Idea is the idea as captured, in the words it entered the gauntlet with.
	Idea string `json:"idea"`
	// OriginSources are the sources the idea came from. The list is REQUIRED
	// and may be empty: a claim checked only against one of these is quoted,
	// not verified, and a verdict that left them out would skip that check by
	// omission. An empty list says the idea has no source behind it.
	OriginSources []string `json:"origin_sources"`
	// CurrentState is whether the adversarial leg judged the idea against what
	// the product ships today. Required; see CurrentState.
	CurrentState CurrentState `json:"current_state"`
	// Legs are the three legs, IN ORDER. An array rather than three named fields
	// precisely so the order is a property of the document the binary can check.
	Legs []Leg `json:"legs"`
	// Verdict is the admission outcome.
	Verdict Verdict `json:"verdict"`
	// RejectedAlternatives are the options turned down on the way to the verdict.
	RejectedAlternatives []RejectedAlternative `json:"rejected_alternatives"`
	// NoRejectedAlternatives is the EXPLICIT empty marker. An empty list is
	// admissible only with this set; omission is not, and setting it beside a
	// populated list is a contradiction the document is refused for.
	NoRejectedAlternatives bool `json:"no_rejected_alternatives,omitempty"`
	// Reframing is the shape of the idea that survives a reframed verdict. It is
	// required for that verdict and refused beside any other, so what graduates
	// from a reframed idea is a field of the record, not a reading of its legs.
	Reframing string `json:"reframing,omitempty"`
}

// ClaimTally counts the research leg's outcomes, so a reader of the result knows
// what the claims table found without re-reading the record.
type ClaimTally struct {
	Verified     int `json:"verified"`
	Quoted       int `json:"quoted"`
	Falsified    int `json:"falsified"`
	Unverifiable int `json:"unverifiable"`
}

// Total reports how many claims the research leg carried.
func (t ClaimTally) Total() int { return t.Verified + t.Quoted + t.Falsified + t.Unverifiable }

// Result is the transport-agnostic outcome of `ideate record`. It is returned only
// when the record was written; every refusal is an error, so a caller holding a
// Result knows a durable record exists.
type Result struct {
	Slug    string  `json:"slug"`
	Idea    string  `json:"idea"`
	Verdict Verdict `json:"verdict"`
	// CurrentState is the mode the adversarial leg ran under.
	CurrentState CurrentState `json:"current_state"`
	// Graduates reports whether this verdict admits the idea to a draft intent.
	// Ideate mints nothing itself; this is the signal the surface relays.
	Graduates bool `json:"graduates"`
	// Reframing is a reframed verdict's reframing, as recorded: what a
	// graduation carries in place of the idea. Empty for any other verdict.
	Reframing string `json:"reframing,omitempty"`
	// Visibility is the store the verdict was written to.
	Visibility Visibility `json:"visibility"`
	// Path is the verdict record: repo-relative for a public verdict, and
	// ~/-relative for a private one, so no absolute home path is ever echoed.
	Path string `json:"path"`
	// DecisionPath is the decision record that points at a public verdict,
	// repo-relative under the decisions folder; empty for a private verdict,
	// which records no decision.
	DecisionPath string `json:"decision_path"`
	// Claims tallies the research leg.
	Claims ClaimTally `json:"claims"`
	// GrillHits counts the record-grill hits.
	GrillHits int `json:"grill_hits"`
	// CitedRecords is the sorted set of record ids the grill cited, every one of
	// them proved to resolve — the citation gate's proof, so a reviewer can check
	// the record without re-running the resolution.
	CitedRecords []string `json:"cited_records"`
	// Searches counts the record grill's searches.
	Searches int `json:"searches"`
	// Reviewers counts the adversarial leg's reviewers.
	Reviewers int `json:"reviewers"`
	// KillAttempts counts the adversarial leg's attempts, across every reviewer.
	KillAttempts int `json:"kill_attempts"`
	// RejectedAlternatives counts the recorded alternatives.
	RejectedAlternatives int `json:"rejected_alternatives"`
	// Redactions counts the secret/PII spans the store-before-commit redactor
	// rewrote out of the verdict's free text on the way to the record. It is
	// reported rather than kept quiet because redacting in silence is how a
	// composer learns nothing about the credential it just pasted (loud-staging).
	Redactions int `json:"redactions"`
}

// recordDate renders the date a verdict record is filed under. UTC so the same
// run files the same record everywhere.
func recordDate(at time.Time) string { return at.UTC().Format("2006-01-02") }
