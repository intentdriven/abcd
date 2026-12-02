---
schema_version: 1
id: "iss-2610262035476004"
slug: "the-glossary-lists-corpus-as-a-forbidden"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 598 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/glossary/core/library.md:6"
remedy: "Ruled 2026-10-27, the recommended answer accepted (dcn-2610271112330536): Is 'corpus' a forbidden word for the library (glossary/core/library.md, status draft), or is 'sources corpus' the sanctioned name of the library's on-disk store, as the --corpus flag, commands/library.md and the library, banlist and surfaces chapters have it? Answers: (1) the glossary drops 'corpus' from forbidden_synonyms and names 'sources corpus' as the store beneath the library; (2) every chapter, command page and the flag are renamed. Recommend (1): the shipped flag and command pages already use the word, a rename is breaking, and glossary/core/ledger.md already says 'sources corpus'."
finding_ref: cfk-ce9bb6f857b48e7e
resolution: "Fixed by f2ff39dd9, first released in v0.17.1; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.17.1
resolved_by:
  commit: "f2ff39dd9c9b906c212f31f29410ef8c8626165e"
---

The glossary lists 'corpus' as a forbidden synonym for the library; the banlist chapter calls the library 'the sources corpus'

A terminology drift (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/glossary/core/library.md:6` — "forbidden_synonyms: ["corpus", "knowledge base"]"
- End B: `.abcd/development/brief/04-surfaces/20-banlist.md:129` — "The sources corpus derives patterns from its confidential entries"

library.md defines the library as the person's collection of outside material, each item marked confidential or public, and lists 'corpus' among its forbidden synonyms. The banlist chapter describes that same collection by its confidential entries and points to the library chapter, but names it 'the sources corpus', 'the corpus sync' and 'the corpus writer'. That is the forbidden substitution.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 598.
