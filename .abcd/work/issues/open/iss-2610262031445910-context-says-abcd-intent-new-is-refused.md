---
schema_version: 1
id: "iss-2610262031445910"
slug: "context-says-abcd-intent-new-is-refused"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 171 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/01-product/02-context.md:11"
remedy: "In itd-30 replace '/abcd:intent new --format=fiction' and the fiction-shaped interview inside new with the quoted create plus a format flag; the create seeds a skeleton with no interview, so the fiction prompts become the seeded skeleton and the planning interview's prompts (the 'new' sub-verb was removed by itd-2609212130136102)."
related_intents: [itd-30]
finding_ref: cfk-1191f7fe212f41fc
---

Context says `abcd intent new` is refused, but itd-30's format chooser runs on `/abcd:intent new --format=fiction`.

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/01-product/02-context.md:11` — "`new` is not a sub-verb: `abcd intent new` is refused and names the quoted create."
- End B: `.abcd/development/intents/drafts/itd-30-design-fictions-as-intent-format.md:18` — "`/abcd:intent new --format=fiction` opens a fiction-shaped interview"

02-context says `new` is not a sub-verb, that `abcd intent new` is refused, and that the refusal names the quoted create as canonical. itd-30 puts its format flag on `/abcd:intent new --format=fiction` and its fiction-shaped interview inside `/abcd:intent new`, a sub-verb the brief says is refused.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 171.

Carried over from iss-2610262044170732 when it was closed as a duplicate: itd-2609212130136102 removes intent new outright (shipped/itd-2609212130136102-abcd-s-verbs-consolidate-ahoy-s-three.md:40), so itd-30's main surface does not exist and the draft as written cannot be built; the duplicate rated the finding major for that reason. The quoted create seeds a skeleton and runs no interview, so the re-base also moves the fiction-shaped interview: its prompts become the seeded skeleton and the planning interview's prompts. itd-30 still names `/abcd:intent new --format=fiction` at line 41 at 6f268a0, and the refine --switch-format flow it also replaces is iss-2610262041080508's. The consistency pass of 2026-10-26 filed it as finding 1196 (cfk-646b79de779e109e). iss-2610262034212278, iss-2610262039090204 and iss-2610262044430202, closed earlier as duplicates of iss-2610262044170732, rest on this record now.
