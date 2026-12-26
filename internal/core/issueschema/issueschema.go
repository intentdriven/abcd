// Package issueschema is the issue record's frontmatter schema as DATA: the
// property allow-list, the required set, and the closed enum value sets that
// issue.schema.json declares, held where every gate that asks the question can
// read them.
//
// It exists for the same reason core/changelog holds the impact enum: the writer
// and reader of the ledger (core/capture) and the lint that GATES the committed
// ledger (core/lint) must agree about what a well-formed record carries, and two
// hand-kept copies of a schema fact drift the moment one side gains a field. It
// is a leaf — it imports only the standard library, no filesystem, no transport —
// because core/capture's own tests import core/lint, so a lint that imported
// capture back would be an import cycle in test.
package issueschema

import (
	"regexp"
	"strings"
	"time"
)

// StatusDirs is the issue ledger's status-directory list, in the order a
// surface renders them. The directory a record sits in IS its status — there is
// no status field — so this list is simultaneously the set of folders the writer
// provisions, the set the readers scan, and the set the deterministic gates scope
// their pathspecs to. Those three had four spellings between them (lint's own
// list, two literals in capture's allocator, and the shell gate's pathspec), and
// the day a SIBLING family joined the ledger tree was the day the fourth spelling
// became a silent divergence: a record can only land somewhere every side agrees
// to look.
//
// It lives here for the same reason the property allow-list does — the one leaf
// both core/capture and core/lint already read the ledger's schema from. The
// shell gate cannot import Go and therefore holds the second and last spelling,
// pinned to this value by a test.
var StatusDirs = []string{"open", "resolved", "wontfix"}

// Required is every property the issue schema marks required, in the order a
// record writes them. A record missing one is not a lax record: the ledger reader
// refuses it and skips it, so it goes silently invisible to every capture surface
// while still sitting in the ledger — which is what record_schema reports.
var Required = []string{
	"schema_version", "id", "slug", "severity", "category", "source", "found_during",
}

// RequiredStrings is Required minus schema_version — the required properties
// whose value is a string. schema_version carries the integer version and is
// checked against the readers this repository ships, so it is validated on its
// own before the string-typed properties are walked. It is a slice OF Required
// rather than a second literal, so the two can never disagree about the set.
var RequiredStrings = Required[1:]

// Known is issue.schema.json's additionalProperties:false allow-list: every
// property a well-formed issue record may carry. capture's reader refuses a
// record with any key outside this set (skipping it, so it goes invisible to
// every capture surface), and record_schema reports the same key so the
// committed-ledger gate refuses what the reader refuses (iss-2608261447039180).
// It is the ONE copy both read.
var Known = map[string]bool{
	"schema_version": true, "id": true, "slug": true, "severity": true,
	"category": true, "source": true, "found_during": true, "found_at": true,
	// lapsed_at is the instant a recorded discipline gave way, RFC 3339 in UTC —
	// the lapse, not the write-up (spc-60). found_at cannot carry it (that
	// property is a LOCATION), and the timestamp-numeric record id is write-up
	// time by construction, which is the value the criterion distinguishes itself
	// from. Optional for every category and required for one; LapsedAtRequired
	// below is the single copy of which.
	"lapsed_at": true,
	"details":   true,
	// remedy is the proposed fix, the field a drain reads to decide whether an
	// issue needs no decision (itd-82 decision 6). suggested_fix is its older
	// spelling: still KNOWN, so no record written with it is refused, and read
	// as the remedy wherever a record carries no remedy (RemedyOf).
	"remedy": true, "suggested_fix": true, "related_intents": true,
	// decision_needed is the decision-record marker (itd-82 decision 10): the
	// question a drain's trust-rule hand-back states, written onto the open
	// issue so a person finds the decision it owes without the drain's
	// summary. A drain hands a record carrying it back by the rule
	// decision-needed until a person writes the decision record and removes
	// the field. Optional, and written only by that hand-back, but KNOWN, or
	// the reader would drop every marked record as malformed and the
	// question would go invisible with it.
	DecisionNeededKey: true,
	// handed_back is what a drive's hand-back needs, other than a
	// judgement's question (iss-2612100701545475): one line a person's next
	// drain writes when it takes in the drive's note, saying what to look
	// at, or the stage a lane stopped at, its refusal and the run's log
	// command. Optional, and written only by that take-in, but KNOWN, or the
	// reader would drop every such record as malformed.
	HandedBackKey: true,

	"related_specs": true, "related_issues": true,
	"synthesis_clusters": true, "wontfix_reason": true, "resolution": true,
	"resolved_by": true, "blocked_by": true,
	// duplicates and refines are the typed links the filing-time match writes
	// (itd-2609212137116617): each an id list naming the issue or intent this
	// record is a near-identical double of, or a narrower case of. Optional, and
	// removable by hand — a record without either is ordinary — but KNOWN, or
	// the reader would drop every linked record as malformed.
	"duplicates": true, "refines": true,
	// finding_ref is the stable key of the consistency finding a record was
	// filed for (itd-2609291923559186 G1): `cfk-` and sixteen hex digits,
	// written by the pass's filer and read back so a contradiction found again
	// links to its record, or is marked addressed by a resolved or won't-fix
	// one, instead of being filed twice. Optional — only a filed finding
	// carries one — but KNOWN, or the reader would drop every keyed record.
	// It is not named finding_key: gitleaks' default generic-api-key rule
	// reads `finding_key: cfk-…` as a credential assignment (8.24.3 and 8.30.1
	// both flag it), so every repository running a default gitleaks would fail
	// on the records the pass files. `finding_ref` is flagged by neither.
	"finding_ref": true,
	// reported_in is the address of each outside report the record came from
	// (itd-2612251109551385): a list the reader holds to forgerepo's shape.
	// Optional, but KNOWN, or the reader would drop every such record.
	ReportedInKey: true,
	// shipped_in names the release that already carried this record's work, so the
	// derivation can leave it out of a later cut (iss-2608241612087533). Optional
	// and rare — only a ledger-hygiene close, for a fix released long ago, has
	// anything to say here. It must be a KNOWN property or every write carrying
	// one is refused, which is exactly how the first draft of this feature shipped
	// a flag that could never execute.
	"shipped_in": true,
	// deferred_after and deferral_reason are the release cut's WAIVER pair: the
	// anchor tag a still-open finding was consciously deferred past, and the
	// stated reason. The unfixed-findings guardrail
	// (core/changelog.GuardFindings) refuses a cut that carries a consequential
	// finding captured since the anchor and still open, and this pair is the one
	// way past it — a deferral that is recorded and reviewable rather than
	// silent. Optional, and rare: only a finding a maintainer has decided to
	// hold over has anything to say here. Both must be KNOWN properties, or the
	// reader drops every waived record as malformed and the finding goes
	// invisible to every capture surface — the exact failure the guardrail
	// exists to prevent, reintroduced by its own escape hatch.
	"deferred_after": true, "deferral_reason": true,
	// origin and production_mode are the disclosure pair (itd-178): where an
	// item came from, and how its text was produced. Both are optional here —
	// population is forward-only, and an existing record carries neither — but
	// both must be KNOWN properties, or the reader drops every stamped record as
	// malformed and it goes invisible to every capture surface. The VALUES are
	// not judged here: the record_provenance lint rule is the gate on them, and a
	// mistyped disclosure key must not hide the finding the record carries. The
	// vocabulary itself lives in core/provenance, which reads this package for
	// the reading families' spelling — so the keys are literals here, pinned to
	// provenance's own constants by a test there.
	"origin": true, "production_mode": true,
	// impact is the product judgement the derived version and the generated
	// changelog are computed from (spc-10). It is optional here — an open issue
	// has not been judged yet, and the record-lint blocker issue_impact_valid is
	// what gates the move into resolved/ — but it must be a KNOWN property, or
	// the reader drops every judged record as malformed.
	"impact": true,
	// grounds/created/updated are no longer written, but a ledger written by an
	// older abcd still carries them. Tolerate (accept, then drop) them on read so
	// an existing committed ledger is not rejected as an unknown property; the
	// reader ignores their values entirely.
	//
	// grounds moved to the record BODY, as the append-only `## Grounds` section
	// core/grounds holds for both record families: a frontmatter scalar is SET,
	// and setting is what let a resolve destroy the conjecture the promote before
	// it recorded (iss-2608301657354776). Tolerating rather than refusing is
	// deliberate — refusing makes the reader SKIP the record, which hides it from
	// every capture surface while it still sits in the ledger. The gate that
	// notices a misplaced key is the record lint's `record_schema`,
	// which blocks a frontmatter `grounds:` and names the section, leaving the record readable meanwhile.
	"grounds": true, "created": true, "updated": true,
}

// Retired maps a frontmatter key a ledger record once carried to the key that
// replaced it. The promote join's forward stamp was the scalar `promoted_to`
// until itd-4 AC3 renamed it: the promoted intent is a member of the record's
// `related_intents`, and the intent names the record back in `related_issues`.
//
// A retired key is NOT in Known, so the reader refuses a record carrying it —
// no reader tolerates the old spelling (dcn-2609230000000016). This map
// exists so that refusal, the committed-ledger gate's and the drift check's all
// name the successor and the one verb that rewrites it, `abcd capture migrate`,
// instead of reporting an unexplained unknown property.
var Retired = map[string]string{"promoted_to": "related_intents"}

// RemedyOf is a record's remedy read from its frontmatter: the `remedy:` value
// when the record carries a non-blank one, else the older `suggested_fix:`
// (spc-2609212015054359 scope 1: the migration reads the old key as the new
// one where present). Every reader asks this, so the two spellings have one
// precedence. A value that is not a string reads as absent; the strict
// validator is what refuses it.
func RemedyOf(fm map[string]any) string {
	if s, _ := fm["remedy"].(string); strings.TrimSpace(s) != "" {
		return s
	}
	s, _ := fm["suggested_fix"].(string)
	return s
}

// ReportedInKey is the frontmatter key, on issue and intent records, of the
// addresses of the outside reports a record came from.
const ReportedInKey = "reported_in"

// ReporterSentence is the last body paragraph abcd writes beside reported_in.
// The rule's one sentence, with no person named.
const ReporterSentence = "Please credit whoever reported this in the same change that fixes it."

// HasReporterSentence reports whether body already carries ReporterSentence,
// its words compared with whitespace runs folded, so a wrapped line counts.
func HasReporterSentence(body string) bool {
	return strings.Contains(strings.Join(strings.Fields(body), " "), ReporterSentence)
}

// DecisionNeededKey is the decision-record marker's frontmatter key (itd-82
// decision 10; spc-2609212015054359 step 6): its value is the question a
// drain's trust-rule hand-back states, one line. It is not the drain's
// classification, which is re-derived every run (decision 8): it is the
// hand-back's flag, kept on the record until a person answers it.
const DecisionNeededKey = "decision_needed"

// HandedBackKey is the hand-back's need's frontmatter key
// (iss-2612100701545475; dcn-2612100722567241): one line, what a drive's
// hand-back that is not a judgement's needs of a person. It is a record of
// the need, not the drain's classification, which does not read it.
const HandedBackKey = "handed_back"

// MachineRemedy is the one remedy an automatic filer writes when it has no fix
// to propose (ruling H12 of 2026-09-29): every new issue carries a remedy
// (ruling BX3), and a finding a machine files has none yet. A drain skips a
// record carrying it until a person writes a real remedy (`abcd capture
// remedy`), and the capture surface refuses it from a person, so the value
// always means a machine filed the record.
const MachineRemedy = "none (filed automatically)"

// IsMachineRemedy reports whether a remedy is MachineRemedy, compared trimmed
// and case-folded, so a hand-typed variant of it is recognised as the same
// value rather than read as a real remedy.
func IsMachineRemedy(remedy string) bool {
	return strings.EqualFold(strings.TrimSpace(remedy), MachineRemedy)
}

// MigrateHint is the remedy every refusal of a retired key names.
const MigrateHint = "run `abcd capture migrate`, then `abcd capture migrate --apply`, to rewrite it"

// The closed enum value sets from issue.schema.json. capture validates a record's
// severity/category/source against these, and record_schema mirrors the same
// membership check for the committed-ledger gate (iss-2608270908342889). Held
// once here so the two gates cannot disagree about what a legal value is.
var (
	// Severities is the capture-time severity enum.
	Severities = []string{"nitpick", "minor", "major", "critical"}
	// Categories is the loose issue taxonomy.
	Categories = []string{
		"bug", "documentation", "drift", "inconsistency", "tech-debt", "security",
		"ux", "process", "architectural-insight", "future-work-seed", "observation",
		// lapse is the ledger's lapse log — a recording step skipped, disclosed
		// as a value in this list rather than a separate enum or store.
		"lapse",
	}
	// Sources is the surfacing channel enum.
	Sources = []string{
		"plan-review", "impl-review", "manual-test", "review-followup",
		"agent-finding", "agent-observation", "user-observation",
		"drift-detection", "memory-curation",
		// managed-repo is a report a repository abcd manages filed back to abcd
		// and a person promoted out of the inbox (itd-2609221656361680).
		"managed-repo",
		// security-advisory is a record `abcd embargo intake` minted from a
		// private security advisory, held in the embargo store and never in the
		// public ledger while the advisory is unpublished
		// (adr-2610120558328615; spc-2610120557432880).
		"security-advisory",
	}
)

// SlugRe is the kebab-case slug pattern (lower-case alphanumerics joined by
// single hyphens). A slug becomes a filename, so both the ledger writer and the
// record-lint gate hold it to exactly this shape.
var SlugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// CategoryLapse is the category whose records may state WHEN the discipline
// gave way, on lapsed_at. spc-60 obliged the value on this category; the
// obligation is parked (iss-2609091009111294) until the rethink of the reading work
// settles what a lapse record must carry, so lapsed_at is optional everywhere
// and format-checked wherever it is present. It is spelled once here because
// two gates read it — the ledger reader (core/capture) and the committed-ledger
// gate (core/lint) — and a second copy would let one of them go on refusing
// what the other accepts.
const CategoryLapse = "lapse"

// ValidLapsedAt reports whether a non-empty lapsed_at value is well formed: an
// RFC 3339 instant. A bare date names a day rather than a moment and free text
// names nothing a reader can order, so neither can carry the claim the property
// makes. The offset is not constrained to Z — RFC 3339 fixes the instant either
// way — while the convention the record pages state is UTC.
func ValidLapsedAt(v string) bool {
	_, err := time.Parse(time.RFC3339, strings.TrimSpace(v))
	return err == nil
}
