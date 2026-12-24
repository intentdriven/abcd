---
schema_version: 1
id: "iss-2609091256264547"
slug: "three-of-the-four-mandated-typed"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "adversarial-review"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/principles/decompose-before-filing.md"
remedy: "Waits on the remainder's planning question (every family at once, or family by family): add reverses beside duplicates and refines in issueschema.Known, the issuerecord validator and lint.recordRefFields, then carry all three to intent and ADR frontmatter; if at once, in one change with a round-trip test per family; if family by family, issues first, then intents, then ADRs. Prove it with a record-lint rule refusing a body that asserts a typed relation with no matching frontmatter edge."
deferred_after: v0.19.1
deferral_reason: "Still true in part: record-lint reads reverses, duplicates and refines as typed links, and filing an issue writes duplicates or refines. Not built: an issue record does not accept reverses, and neither the record view of one id nor the record site shows any of the three. It can wait one release: a relation a reader does not know is still written in prose, as the ruling of 23 September allows. It waits on an intent that carries the issue schema and the two readers; none is filed yet."
---

The decomposition discipline requires a cross-record link to be typed with one of four relations, supersedes or reverses or duplicates or refines, and never a vague related. Only the first of those four exists. supersedes is schema-known through recordHandleFields and is carried by fifty-eight decision records and three others, while reverses, duplicates and refines appear in no schema and in no committed record anywhere in the tree: the field list a record may carry is related_adrs, related_intents, builds_on and blocked_by, and a record carrying a key outside the known set is dropped by the reader rather than reported, so writing one of the three missing words would make the record invisible to every surface that reads it. The consequence is that an author following the rule literally either writes a link the tooling silently discards or writes the relation in prose and calls it typed, and the corpus shows the second: records assert a typed link in a heading and carry no frontmatter edge, which reads as done to a human and is invisible to every graph walker. That is the shape enforcement-claims-are-facts refuses, a convention naming a mechanism that does not exist, and it is load-bearing here because the decomposition protocol is the documented gate until its automated rung ships. Fix candidates, none chosen: implement the three missing relations as known fields so the rule can be followed; or narrow the rule to the vocabulary the schema implements and say what an author does with a relation the four words cannot express; or record that prose is the sanctioned form for the three and stop calling them typed. Detector: a record asserting a typed relation in its body carries a frontmatter edge naming the same target, and a relation the schema cannot express is refused at write time rather than dropped in silence.

## Deferral 2026-09-29

Deferred past v0.11.1: The product thinker's ruling M23 of 2026-09-23: support all four relations as typed fields on every record and every reader. Partly delivered: the filing-time match (itd-2609212137116617, shipped) writes duplicates and refines, and the lint resolves them; reverses exists in no schema, and the other families have not been planned. Owed: planning the remainder, which opens on one question: do the missing relations land on every record family at once, or family by family?

## Remedy grounds (2026-09-29)

- Ruling M23 (2026-09-23, [dcn-2609230000000010](../../decisions/dcn-2609230000000010-the-four-typed-relations.md)) chose to build all four relations; duplicates and refines are schema-known on issues (internal/core/issueschema/issueschema.go), and reverses appears in no schema.
- The body-edge lint is the record's own detector and stops the prose-called-typed shape from recurring.
- Rejected: narrowing the rule to the implemented words, which the ruling declined.

## Evidence 2026-10-04 (a downstream lab)

A downstream private project's lab reported that no frontmatter field links an intent to the ADR it carries out, only prose and the ADR's `related_intents`. Half of that is not so: intent frontmatter accepts `related_adrs` (record-lint's `recordRefFields`), and 62 intents in this repository carry it. The half that stands is this record's: `related_adrs` is the untyped related link the decomposition discipline refuses, no intent verb writes it, and "carries out" is not among the four typed relations of ruling M23, so the remainder's planning also meets the question of whether an intent-to-decision edge needs a relation of its own.

## Deferral lapsed 2026-10-23

The deferral past v0.11.1 lapsed long ago and is withdrawn, on the old-majors triage of 2026-10-23. It stays open as a still-real major; no intent carries it yet. The reason it carried stays in the body above.

## Checked at the default branch 2026-10-28

Partly met since: record-lint's reference fields now include reverses, duplicates and refines (internal/core/lint/schema.go), so the body's "reverses exists in no schema" is stale for the linter. The issue schema (internal/core/issueschema) still carries no reverses field.

## Deferral 2026-12-23

Deferred past v0.19.1: Still true in part: record-lint reads reverses, duplicates and refines as typed links, and filing an issue writes duplicates or refines. Not built: an issue record does not accept reverses, and neither the record view of one id nor the record site shows any of the three. It can wait one release: a relation a reader does not know is still written in prose, as the ruling of 23 September allows. It waits on an intent that carries the issue schema and the two readers; none is filed yet.
