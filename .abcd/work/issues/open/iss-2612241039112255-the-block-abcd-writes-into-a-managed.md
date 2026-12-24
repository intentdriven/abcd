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
remedy: "Shorten the block in internal/core/ahoy/defaults/claude-md-marker-block.md to what an agent needs at a start (how rules arrive, how to print them, how to force one) and leave the rest to the configuration page it names; the product thinker rules on it first, since the change rewrites the conventions file of every managed repository."
decision_needed: "Should the block abcd writes into every managed repository's conventions file be shortened to what an agent needs at a start, with the reference text for people left to the configuration page it names?"
---

The block abcd writes into a managed repository's conventions file is 7,845 bytes, about 2,000 tokens in every session at its start and after every compaction, in every managed repository. Much of it is reference text for a person setting up rules (layer order, provenance, the kill switch, re-admitting a checkout another account owns) rather than anything an agent needs at each start.
