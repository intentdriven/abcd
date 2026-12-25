---
schema_version: 1
id: "iss-2612241233375655"
slug: "every-lane-brief-of-abcd-s-own-builds"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "second token audit, 24 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/brief.go"
remedy: "Once itd-2612241024469494 has shortened AGENTS.md and its managed block, measure what is left, and mark the working conventions if the rest is still worth leaving out; a test holds every section outside the managed block, and the block's two safety rules, inside the mark, because a bare runner reads no other conventions."
---

Every lane brief of abcd's own builds quotes the whole of AGENTS.md, 32.7 KB, though the brief can quote a marked section only: abcd's file marks none.
