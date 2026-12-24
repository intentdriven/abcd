---
id: dcn-2612241126373498
slug: the-block-abcd-writes-into-every-managed
date: 2026-12-24
door: two-way
risk: low
reverse: "Put the earlier text back in internal/core/ahoy/defaults/claude-md-marker-block.md and AGENTS.md; each managed repository takes it at its next setup run."
files: ["internal/core/ahoy/defaults/claude-md-marker-block.md", "AGENTS.md"]
on_auto: true
---
2026-12-24 — The block abcd writes into a managed repository's conventions file, where the repository asked for it, is shortened to what an agent needs when it starts: how rules reach it, how to print them and how to force one on. The reference detail on setting rules up leaves the block and stays readable elsewhere. This settles iss-2612241039112255 and makes it a priority. Grounds: the block is 7,845 bytes, read at the start of every session and after every compaction in each repository that has it (setup's default writes none; the ruling was given on a text that said every managed repository), and most of it helps a person setting rules up, not an agent starting work. Ruled by the product thinker on 24 Dec 2026, relayed by the coordinating session; where the detail goes is the technical facilitator's choice, recorded as D9 of itd-2612241024469494.
