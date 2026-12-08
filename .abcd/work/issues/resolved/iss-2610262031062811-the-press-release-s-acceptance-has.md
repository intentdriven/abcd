---
schema_version: 1
id: "iss-2610262031062811"
slug: "the-press-release-s-acceptance-has"
severity: "nitpick"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 87 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/01-product/01-press-release.md:43"
remedy: "Reword 04-universal-patterns.md section 5 (line 100 at 6f268a0) to say these verbs write no report file of their own, and split the list by what each verb writes: capture, intent, spec and identity write records and banlist's add, remove and migrate write the banned-names layers, while only the verbs that write nothing stay read-only renders."
finding_ref: cfk-aba87e37c6230e40
resolution: "dd1b7f645 split the read-only list; universal patterns now also says banlist add, remove and migrate write the banned-names layers (ruling dcn-2612080923437783)"
impact: internal
resolved_by:
  commit: "3764ae11af36089601fa6711426a7ef5cfbd667e"
---

The press release's acceptance has capture write an issue file, but universal patterns calls capture (and intent and spec) a read-only render

A premise contradiction (severity nitpick) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/01-product/01-press-release.md:43` — "a structured issue at `.abcd/work/issues/open/iss-N-<slug>.md` exists with frontmatter populated and source provenance recorded"
- End B: `.abcd/development/brief/05-internals/04-universal-patterns.md:90` — "`capture`, `intent`, `guard`, `--version`, `rules`, `spec`, `identity` and `banlist` are read-only renders"

The press release's acceptance criterion says `/abcd:capture "<text>"` leaves a structured issue file under `.abcd/work/issues/open/`. Universal patterns lists `capture`, `intent` and `spec` with `lint`, `guard` and `banlist` as read-only renders. A verb that writes a record into the ledger is not a read-only render.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 87.

Carried over from iss-2610262038188161 when it was closed as a duplicate: the verification matrix's capture-write row (06-delivery/02-verification-matrix.md:63) has abcd capture write an issue into the open ledger with its frontmatter populated, and spec close and intent creation write records too. The duplicate counts banlist among the verbs that write, and the command page bears it out: banlist add, remove and migrate write the banned-names layers (commands/banlist.md:72-124), so banlist does not belong in the read-only half of the split. The list sits at 04-universal-patterns.md:100 at 6f268a0. The consistency pass of 2026-10-26 filed it as finding 786 (cfk-a815a4948e5a9509).
