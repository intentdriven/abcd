---
schema_version: 1
id: "iss-2612231150313227"
slug: "after-the-default-branch-is-merged-into"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/validate.go"
remedy: "Use diffBase(lane) in both briefs, or recordsBase in a records round, as reviewRequest does. When it differs from BaseSHA, say in both: the default branch was merged in at that commit, so judge the lane's own changes as they sit on the merged tree; a resolution that drops or reverses a default-branch change is a finding; git diff <previous round's head>...<merged> lists what came in, to read where the lane touches it. Change the sentence in the brief chapter 34-build.md that gives the range as base to head. Test, failing first: in TestASiblingLandingSyncsTheLaneBeforeItArms, lane-2's second round names merged..head and not base..head; the same for a judge's brief over a sync. A preflight's fix round still names base..head."
---

After the default branch is merged into a lane, the briefs for the reviewers and the judge name a diff range that also holds everything that came in with the merge. writeValidatorBrief (internal/core/implement/loop/validate.go) and writeJudgeBrief (judge.go) print BaseSHA..HeadSHA, and a sync never moves BaseSHA. diffBase gives the right start, and the audit request, the review sheet and the MCP review request use it; in a records round that request takes recordsBase. So after a sync two reviewers of one round can read different diffs, one from the brief's range and one from the request's. The second plan review of itd-2612231258074417 met the same defect. The reviewer's brief also says that a file left out is unread. In the saved runs of this repository, 73 rounds that judged a merge named 219,835 changed lines against 5,982 of the lanes' own; the median was 236 against 60. Reviewers mostly found the right part themselves: of 267 returns, 132 name the merged commit, which the brief does not give, and many others say they compared with the default branch. No finding was on a file from outside the lane, and no fix round was spent on such a finding. A reviewer in those rounds cost about 15 per cent more than in the round before, not all of it certainly from the range. Older than the reviewed commits. Related: iss-2611221728067059.
