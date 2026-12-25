---
schema_version: 1
id: "iss-2612231735554550"
slug: "the-prompt-hook-records-rules-and-memory"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "repair of the away block's one-line form"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "Save the ledger entries and mark the status notes shown in the deferred step that records the away mark, after the output is written and the transcript step is over."
---

The prompt hook records rules and memory notes as sent, and status notes as shown, before its transcript step has ended. A host that ends the hook during that step discards what it wrote, so the rules and notes stay unsent until a reset or the refresh backstop, and a status note is not shown again. The away block's own mark now waits for the step.

Added 24 December 2026: iss-2612240236295077 is one more way to get here. In a session from `abcd start` the host ends this hook after 30 seconds, not 120, and discards its output.
