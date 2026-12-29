---
schema_version: 1
id: "iss-2612251647043819"
slug: "a-raise-after-the-tag-holds-no-cut"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "raising three records from minor to major on 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/changelog/findings.go"
related_issues: ["iss-2612241040208363"]
remedy: "In GuardFindings and CutHold.Holds (internal/core/changelog/findings.go), treat an open record as standing backlog only if at the newest release tag it stood in open/ with a grade that already held a cut (major, critical or unreadable), looked up by id in the tag tree; every other open record whose grade at HEAD holds is judged like one recorded since the tag, so a raise from nitpick or minor holds, and so does a closed record reopened. A record major or critical and open at the tag stays out however its text was edited since, so the standing backlog does not refuse every cut. Read the tag only for records whose grade at HEAD holds. Reword the refusal, which says every record listed was captured this cycle, to name the raised or reopened ones as such; and state the rule in AGENTS.md, commands/launch.md, the launch brief (04-launch.md) and the principle pre-existing-is-not-a-defence. Tests, failing first, in internal/core/changelog: a minor at the tag raised to major, and one raised to critical, hold the cut; a record closed at the tag and reopened as major holds it; a record major and open at the tag with an unchanged grade and an edited body does not; a raised one with deferred_after naming the tag and a deferral_reason passes and is listed as deferred, as today. TestAFailedAuditDoesNotLinkToABacklogMinorRegradedToMajor (internal/core/capture/auditholds_test.go) pins the old answer of CutHold.Holds: change it so the failed audit links to the raised issue and files no second one."
resolution: "A release cut now leaves an open finding to the standing backlog only where the last release's tag already has its issue in open/, graded high enough to stop a cut, and the grade has not climbed from major to critical afterwards. A raise or a reopening after that tag makes the cut answer for the finding, and a failed intent audit judges by the same test."
impact: fix
resolved_by:
  commit: "840288df96"
---

Raising a finding to major or critical once the newest release is tagged leaves the next cut free to go. The cause is the order of two questions in GuardFindings (internal/core/changelog/findings.go): it asks first whether the tag's ledger held the id at all, under any status folder (CutHold.backlog), and if so drops the record with its grade never looked at. CutHold.Holds, the question a failed intent audit puts, drops it the same way. An issue graded minor at the tag and major today therefore gets neither a refusal nor a line in the report. Records removed from the ledger are all that the gate's other half examines, so it misses this too. No capture sub-verb raises a grade; a raise is an edit of the record.

Three records show it, as of 25 December 2026. A records branch still waiting to reach main raises iss-2611241109321287, iss-2611251828588773 and iss-2612111802085221, each graded minor in the v0.19.2 tree, to major; after that merge, the code described above would let a cut through while they stand open. Reopening is a second way in, since a record the tag held closed is skipped as well. This comes from reading code and trees, and no test was run for it.

iss-2612241040208363 is about the same skip for a finding that was deferred. Its remedy asks again only about an open finding whose deferral reason names an older release, so it would not reach a raised one, which carries no reason.

Graded major: the ledger names the four grades and their order but writes no meaning for each, and the release rule takes major or critical to be what its author called consequential. This fault lets such a finding ship unanswered and unreported, the same harm and grade as iss-2612241040208363. Not critical: nothing is destroyed and the record stays in open/.
