---
schema_version: 1
id: "iss-2612071609249001"
slug: "nine-short-report-verbs-still-print-the"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/agents.go"
remedy: "Draw each through the shared summary renderer: an empty line, the title with its grey mode, an empty line, facts number first with grey context, one Run line; rows behind --list, --json unchanged, hook and agent text byte for byte."
resolution: "The nine verbs draw through the shared summary renderer, with --list for the rows moved off the bare view and --json unchanged"
impact: fix
resolved_by:
  commit: "dc9679ee591d1e2ad047d1cdc81a809746f675a2"
---

Nine short-report verbs still print the old prose style: agents, memory, mode, dashboard, inbox, site, implement, reading and library each open with a prose line, carry timestamps, a full hash or prose hints, and draw no title frame, against the CLI output style approved on 4 Dec 2026.
