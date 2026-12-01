---
schema_version: 1
id: "iss-2610262031127666"
slug: "the-platform-page-says-an-mcp-server-is"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 100 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/02-constraints/01-platform.md:17"
remedy: "Edit 04-universal-patterns.md section 3 (the MCP bullet): mark abcd as an MCP server that interoperates with the companion harness as staged, since no MCP server ships (adr-23, a later front door)."
finding_ref: cfk-e253661dc49290e9
resolution: "Fixed by 263a40ff6, first released in v0.17.1; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.17.1
resolved_by:
  commit: "263a40ff66a758549264c6ee1e367fbf62a967f5"
---

The platform page says an MCP server is a later front door, but universal patterns says abcd interoperates with the companion harness as an MCP server

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/02-constraints/01-platform.md:17` — "An **MCP server** and a **markdown plugin surface that shells to the Go binary** are later front doors"
- End B: `.abcd/development/brief/05-internals/04-universal-patterns.md:73` — "when both are present, abcd and the companion harness interoperate as two independent MCP servers, each a front door over its own core (adr-23)"

The platform page says abcd's MCP server is a later front door, not one that exists now. Universal patterns states, in the present tense and with no staged marker, that MCP is the runtime contract. It says that when both tools are present, abcd and the companion harness interoperate as two independent MCP servers, each a front door over its own core. abcd cannot interoperate as an MCP server while that server is still a later front door.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 100.
