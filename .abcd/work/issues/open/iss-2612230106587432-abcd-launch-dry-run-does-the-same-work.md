---
schema_version: 1
id: "iss-2612230106587432"
slug: "abcd-launch-dry-run-does-the-same-work"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/changelog/guard.go"
remedy: "Hand the records Derive has worked out to GuardSurface (changelog/guard.go), and let the dry run take what blocks the release from the findings the preview already holds (surface/cli/launch_blockers.go). Read the records with one git cat-file --batch only if the number still matters after that."
---

abcd launch --dry-run does the same work twice. It works out which records the release would hold two times, and judges the open findings two times, and each pass starts one git process or more per record. Late in a release cycle that is hundreds of extra processes, by count a few seconds. Few people type the command, and it does slower work besides.
