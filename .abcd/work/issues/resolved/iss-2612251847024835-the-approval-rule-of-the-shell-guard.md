---
schema_version: 1
id: "iss-2612251847024835"
slug: "the-approval-rule-of-the-shell-guard"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "building the GitHub settings guard rule, 2026-12-25"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/merge.go"
remedy: "The guard reads -a in a single-dash cluster where it stands before any flag that takes a value."
resolution: "The guard walks the words of gh pr review as gh's flag parser does: it reads -a in a short cluster and --approve by the start of the word the line fixes, and never reads a flag's value as a flag."
impact: fix
---

The approval rule of the shell guard reads the words of gh pr review as gh's flag parser does. An approving review is refused in every mode, whether the approve flag is written alone, long, or in a short cluster. A review that comments or requests changes is allowed, and so is a body whose text reads like a flag.
