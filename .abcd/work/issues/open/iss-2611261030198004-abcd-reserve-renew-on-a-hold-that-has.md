---
schema_version: 1
id: "iss-2611261030198004"
slug: "abcd-reserve-renew-on-a-hold-that-has"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "surge run hold renewal, 26/11"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim/crowd.go"
remedy: "Make a renew of a lapsed hold judge overlap the way a plain reserve does, so a path also held by the same holder warns rather than refuses; let --renew within a short grace after effective expiry renew the lapsed hold in place when no other holder took any of its paths meanwhile; say in the renew's output that the hold had lapsed and was taken again; and add a test for each."
---

abcd reserve --renew on a hold that has lapsed refuses with exit 3 when a path in its footprint is also in another live hold of the same holder, saying take other work, while a plain reserve of the same id and footprint from the same worktree succeeds with a warning that both holds are yours. Three surge holds lapsed this way: the renew refused, nothing was renewed, and a plain reserve with the full footprint restored each.

Two sites make the refusal. The renew request is built at internal/surface/cli/reserve.go:465 with Renew and AnyWorktree only, while the plain reserve built just above it sets WarnOwnOverlap. The overlap is then judged at internal/core/claim/crowd.go:166, where a path shared with the same holder's other copy goes ahead only with WarnOwnOverlap, or for a renew that names OwnOverlapOn and touches none of it; the renew from the command line carries neither, so it backs off as an automated reserve would.

Carried over from iss-2611270400385786 when it was closed as a duplicate: on 27/11 five reservations of one holder lapsed between 03:57:58Z and 03:58:19Z and their --renew ran moments later. Each was refused because a file of its footprint (commands/build.md, commands/drain.md, commands/land.md, internal/surface/cli/implement_load.go) is also in a sixth live reservation of the same holder, while a fresh reservation by that holder over other shared paths (the drain.json and land.json reference pages) only warned. The holder dropped the shared files from five footprints to get the reservations back, so those files stay fenced only while the sixth reservation lives. The split follows the call, not the paths: a fresh reservation passes WarnOwnOverlap (internal/surface/cli/reserve.go:469) and a renew does not. Beside judging overlap alike for every path, the fix lets a --renew within a short grace after effective expiry renew the lapsed reservation in place when no other holder took any of its paths meanwhile, with a test for each.
