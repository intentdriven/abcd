---
schema_version: 1
id: "iss-2612021256509107"
slug: "ahoy-remote-apply-sets-three-rulesets-in"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "person interview on the spot-check ruleset, 2 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/ahoy.md"
remedy: "ahoy remote apply adds abcd-owned rulesets for abcd-spotcheck, the reservations branch and the status branches (block deletion and non-fast-forward, no bypass), found again by name and never loosened, the same way it handles its three rulesets today; the audit lists each as owed until applied."
---

ahoy remote apply sets three rulesets in a managed repository (abcd: default branch, abcd: code-owner review, abcd: release tags) but none for the branches abcd itself writes there: abcd-spotcheck (the spot-check draw record), the reservations branch and the status branches. In abcd's own repository those protections were added by hand from mirror files, and the spot-check one is still waiting on a person; in any other managed repository nothing offers them, so the only guard against deleting or rewriting the spot-check record is a machine-local mark that a fresh machine does not have.
