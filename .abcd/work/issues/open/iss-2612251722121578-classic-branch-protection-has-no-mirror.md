---
schema_version: 1
id: "iss-2612251722121578"
slug: "classic-branch-protection-has-no-mirror"
severity: "minor"
category: "drift"
source: "agent-finding"
found_during: "preparing the release, 2026-12-25"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/work/rulesets/README.md"
remedy: "Mirror the classic protection in .abcd/work/rulesets with the command that refreshes it, or have the person remove it where the rulesets already require the same."
---

The default branch of this repository carries classic branch protection beside its rulesets: it requires seven status checks and applies to administrators. No file in the repository records it, since .abcd/work/rulesets holds rulesets and repository settings only, so a change to the classic protection shows in no diff and the committed mirror does not say all of what gates a merge.
