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
remedy: "Move abcd's own branches into one folder (dcn-2612021307051685): abcd-spotcheck to abcd/spotcheck, abcd-reserved/** to abcd/reserve/**, abcd-status/** to abcd/status/**; the release that ships it writes the new names and reads both, copies the kept-for-ever branches with their history, and a later release drops the old read. In the same change, ahoy remote apply adds three rulesets found again by name and never loosened (dcn-2612021307052202): abcd: spotcheck branch, abcd: reserve branches and abcd: status branches, each blocking deletion and forced pushes; the reserve rule's one bypass is the repository's declared abcd App, and with none declared the audit lists it as owed. The spot-check ruleset was applied by hand in abcd's own repository on 2 December 2026; the three hand-made rulesets there are deleted by the person after apply writes the abcd: ones."
resolution: "abcd's own forge branches moved into one abcd/ folder (abcd/reserve/, abcd/status/, abcd/spotcheck): this release writes only the new names and reads both, the sweep, guard and pre-push hook cover both, a branch named abcd is refused, and ahoy remote audits and applies abcd: spotcheck branch, abcd: reserve branches and abcd: status branches, the reserve one bypassed by the App declared in github.app_id"
impact: additive
---

ahoy remote apply sets three rulesets in a managed repository (abcd: default branch, abcd: code-owner review, abcd: release tags) but none for the branches abcd itself writes there: abcd-spotcheck (the spot-check draw record), the reservations branch and the status branches. In abcd's own repository those protections were added by hand from mirror files, and the spot-check one was applied on 2 December 2026 (id 28567016); in any other managed repository nothing offers them, so the only guard against deleting or rewriting the spot-check record is a machine-local mark that a fresh machine does not have.

Scope widened on 2 December 2026: the person ruled that abcd's branch names are made consistent now, in one abcd/ folder, while abcd runs only in two accounts on one machine, and that the guided App creation is a separate change.
