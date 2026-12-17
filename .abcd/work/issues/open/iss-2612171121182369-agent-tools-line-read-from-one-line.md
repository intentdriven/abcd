---
schema_version: 1
id: "iss-2612171121182369"
slug: "agent-tools-line-read-from-one-line"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/agentlessons_test.go"
remedy: "Read a definition as shell-capable when the line after its tools line is indented, or when any other frontmatter line's key, trimmed and unquoted, is tools; add both shapes to the classifier's table test."
---

The test that decides which agent definitions must carry the probe-safety and guard-lessons blocks reads the tools key from one line beginning with tools:. A YAML reader can see a longer value: an indented continuation line after it, or a second spelling of the key (quoted, or with a space before the colon). So a definition the host grants a shell could read as shell-free and ship without the blocks. No definition in the tree has that shape. Found by the security review of probesafety-1217 at 372a0c83a3.
