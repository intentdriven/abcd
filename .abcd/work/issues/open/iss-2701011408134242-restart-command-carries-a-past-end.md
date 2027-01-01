---
schema_version: 1
id: "iss-2701011408134242"
slug: "restart-command-carries-a-past-end"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/update.go"
remedy: "Compose the command when it is said and leave the end off once it has passed, in both places; test first that a record whose end has passed gives a command that a start accepts."
---

The command printed for starting a drive again can carry an end time that has already passed, and a start refuses such an end. abcd update composes it from the record of the running drive (internal/surface/cli/update.go:456), and the line about a newer abcd composes it once when the drive starts (internal/surface/cli/drain_drive.go:1442). A person who updates while a drive is wrapping up types the printed command and is refused.
