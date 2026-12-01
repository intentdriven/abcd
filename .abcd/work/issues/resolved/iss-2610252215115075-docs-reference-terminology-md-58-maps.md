---
schema_version: 1
id: "iss-2610252215115075"
slug: "docs-reference-terminology-md-58-maps"
severity: "minor"
category: "drift"
source: "agent-finding"
found_during: "brief single-source study, 2026-10-25, reader S11"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/reference/terminology.md"
remedy: "Map Memory onto memory notes (recall on prompt match) with the library pages as the consulted store; reword the MCP row to say which MCP surface ships."
resolution: "Fixed by 5c842acd4, first released in v0.17.1; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.17.1
resolved_by:
  commit: "5c842acd425a2c772409bcab818a803ebc5203a2"
---

docs/reference/terminology.md:58 maps 'Memory' onto the library's distilled pages, but the glossary makes 'memory' an alias of memory-note (glossary/core/memory-note.md:5) and sends agent-learned lessons there (core/library.md:26); the shipped memory notes (commands/memory.md) are not mentioned. Line 59 also says 'No MCP server ships today', while abcd guard approve speaks MCP on stdio (internal/surface/cli/guard_approve.go:48-50).
