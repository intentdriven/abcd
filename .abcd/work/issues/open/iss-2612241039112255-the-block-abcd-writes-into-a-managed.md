---
schema_version: 1
id: "iss-2612241039112255"
slug: "the-block-abcd-writes-into-a-managed"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "planning itd-2612241024469494"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/defaults/claude-md-marker-block.md"
remedy: "Shorten the block in internal/core/ahoy/defaults/claude-md-marker-block.md to what an agent needs at a start (how rules arrive, how to print them, how to force one on), at most 2,000 bytes, and move the rest to topics of abcd explain rules, which every managed repository can read; ruled in dcn-2612241126373498 and planned as step 1 of itd-2612241024469494."
related_intents: [itd-2612241024469494]
---

The block abcd writes into a managed repository's conventions file is 7,845 bytes, about 2,000 tokens in every session at its start and after every compaction, in each managed repository that asked for the block (setup's default writes none). Much of it is reference text for a person setting up rules (layer order, provenance, the kill switch, re-admitting a checkout another account owns) rather than anything an agent needs at each start.

The block ends by naming a page of abcd's own design record, which no other managed repository has, so there the pointer leads nowhere and the detail cannot move to that page.

## Grounds

- pursued: the shorter block is expected to save about 1,450 tokens at each start and compaction in each repository that has the block, with no fact lost; it is shown wrong if an agent in such a repository misses a rule because it did not know how rules arrive or how to print them
