---
schema_version: 1
id: "iss-2610252215164307"
slug: "02-context-md-47-calls-abcd-corpus-json"
severity: "minor"
category: "drift"
source: "agent-finding"
found_during: "brief single-source study, 2026-10-25, reader S12"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/01-product/02-context.md"
remedy: "Mark the corpus list at 02-context.md:47 as staged, a reserved name not yet in the tree with the three repos as its intended seed, so the SSOT the platform page names agrees with naming.md:80, and give the summary in 01-platform.md's Validation corpus section the same note."
---

02-context.md:47 calls .abcd/corpus.json the 'user-maintained' validation-corpus list, and 01-platform.md:41 makes that page its SSOT. The file is absent, and 04-naming.md:80 says the name is reserved and 'not yet in the tree'.

Carried over from iss-2610262030315186 when it was closed as a duplicate: the Validation corpus section of 02-constraints/01-platform.md (line 41) does more than point at the context page; it restates the three repositories as a summary of the list. So the note that .abcd/corpus.json is a reserved name not yet in the tree, with the three repositories as its intended seed, goes there as well, as 04-naming.md and 02-disembark.md already say. The consistency pass of 2026-10-26 filed it as finding 11 (cfk-a3a3697cecc0f7aa).
