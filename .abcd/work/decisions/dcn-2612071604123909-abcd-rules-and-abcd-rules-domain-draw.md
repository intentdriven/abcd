---
id: dcn-2612071604123909
slug: abcd-rules-and-abcd-rules-domain-draw
date: 2026-12-07
door: two-way
risk: low
on_auto: true
---
2026-12-07 — abcd rules and abcd rules <DOMAIN> draw the summary only when standard output is a terminal, and print rules.RenderListing byte for byte everywhere else and behind --full: the hook's shortened domain tells the agent to run abcd rules <DOMAIN> for the rest, and the agent reads it through a tool whose stdout is not a terminal, so the full text is the contract there. The flag is --full because the loader already calls the whole form of a domain full (the --prompt forms read full, shrunk, pointer) and abcd update uses --full for its whole summary; --prompt beside --full is refused. Reverse by switching rulesDrawSummary to ignore the terminal and teaching the hook pointer to say --full
