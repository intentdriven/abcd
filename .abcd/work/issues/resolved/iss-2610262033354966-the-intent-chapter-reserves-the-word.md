---
schema_version: 1
id: "iss-2610262033354966"
slug: "the-intent-chapter-reserves-the-word"
severity: "nitpick"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 422 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/05-intent.md:534"
remedy: "In 04-universal-patterns.md (lines 130-137) replace 'registered review sub-verbs of /abcd:intent' with audit-bucket sub-verbs, since adr-40 reserves review for change-judgement and files audit and consistency under audit."
finding_ref: cfk-38353fa1648aa045
resolution: "universal patterns calls audit and consistency the audit sub-verbs, as adr-40 files them (ruling dcn-2612080923348322)"
impact: internal
resolved_by:
  commit: "3764ae11af36089601fa6711426a7ef5cfbd667e"
---

The intent chapter reserves the word review for change-judgement, while universal patterns calls the audit and consistency sub-verbs review sub-verbs.

A terminology drift (severity nitpick) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/04-surfaces/05-intent.md:534` — "the four-bucket vocabulary reserves *review* for family-1 change-judgement"
- End B: `.abcd/development/brief/05-internals/04-universal-patterns.md:130` — "registered review sub-verbs of /abcd:intent"

05-intent says the four-bucket vocabulary reserves review for family-1 change-judgement, and its table files audit and consistency under the audit bucket. 04-universal-patterns calls audit and consistency the registered review sub-verbs of /abcd:intent. It applies the reserved word to the promise-versus-reality verbs that the vocabulary keeps out of it.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 422.
