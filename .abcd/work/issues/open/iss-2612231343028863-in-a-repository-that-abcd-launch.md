---
schema_version: 1
id: "iss-2612231343028863"
slug: "in-a-repository-that-abcd-launch"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "walking a release cut in a project that is not abcd's own"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/receipts.go"
remedy: "Name the runbook in the row only where the file exists; elsewhere say that abcd launch scaffold writes it."
---

In a repository that abcd launch scaffold has not run in, the semantic-receipts row of abcd launch --dry-run sends the reader to .abcd/development/release-gate/README.md, a file that repository does not have.
