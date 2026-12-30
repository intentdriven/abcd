---
schema_version: 1
id: "iss-2612281624101979"
slug: "release-docs-reviews-run-after-the"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "v0.19.3 release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/launch.md"
remedy: "Keep the reviews and their corrections before the roll and never refuse the reservation for an owed review; move only the cut's sign-off, which the launch page's step and the preview's row ask for once both docs receipts name the roll with PROMOTE"
resolution: "The preview's semantic-receipts row now repeats the answer of the local receipt check: the sign-off may be asked when every required review's receipt names the content commit with a passing result, and otherwise waits, naming each review owed, as it does on a version already tagged. The release-day page, the runbook and the checklist the emit step ends with give the sign-off its own step after the receipts. An owed review holds no reservation act back."
impact: fix
---

The docs reviews of a release can run after the release approval, and each correction then costs another full round. For v0.19.3 a first docs review ran about an hour before the approval, and its 23 points had been fixed and committed on the cut's branch by 13:09 UTC on 27 December, before the approval at 13:51, though not yet on the default branch; the docs-currency review and the brief-surface cross-check ran after the approval, and their corrections took several more commits on the release branch, each needing its reviewers again and, where one was already running, stopping the full test run. More than thirty sentences were corrected in all (reported). Of the 25 hours from the release approval to publication, about 3.5 went on corrections after the approval. abcd already says when these reviews are owed (the "docs owed:" line of launch --dry-run and of launch ship, and the board; iss-2612130843507901, dcn-2612130920522867, dcn-2612131008543286), but it is a report: nothing holds a release for it, and the release run's receipt gate refuses only at the end. To be built in the next release.

## What to build

The three points of the remedy are the technical facilitator's ruling.

- The release is still reserved first (abcd reserve rel-vX.Y.Z), because the reservation is what holds other merges. An owed review never refuses the reservation, nor a renewal, take-over, admission or release of it: at that point an owed review stays a report.
- The order of the reviews does not change. dcn-2612022235231317 has both docs reviews run before the roll, so that the roll happens once (the repair of iss-2612022218233502, where one cut rolled four times), and the ship checklist and commands/launch.md have their corrections committed before it too. Reviews also still run ahead of the cut (dcn-2612130920522867). The receipts are written on the roll that is to be tagged (abcd launch receipts write refuses a head that is not an untagged roll), and there only what changed since a review read it is read again.
- What changes is when the sign-off of the person who approves the cut is asked for: only once the receipts of both docs reviews name that very roll with a passing result. A commit after that makes them owed again, until receipts name the new head: the review reads again what the commit changed for it, or, where it changed nothing the review reads, launch receipts --carry moves the receipt.

Where the sign-off is today. No abcd command asks for it. commands/launch.md ("Release day") makes the merge of the release pull request the decision, the preview has a semantic-receipts row, launch ship ends its first step with a receipts checklist, abcd launch receipts runs the release job's receipt gate locally, and abcd mode queue --act release-signoff only keeps a step for a person who is away, checking no receipt. The release runbook (.abcd/development/release-gate/README.md) says nothing of a sign-off. So what a build can change is the page's step and the preview's row. Neither can stop the question being asked early.

- commands/launch.md gives the sign-off a step of its own, after the reviews and their receipts and before the merge, asked only when abcd launch receipts exits 0 on the head to be merged. The checklist launch ship prints (internal/core/release/protocol.go), which restates those steps, names it in the same place.
- The preview's semantic-receipts row says whether the receipts of both docs reviews name the head's content commit with a passing result, and where they do not, names the review still owed and that the sign-off waits. Today it lists only which receipts are recorded for HEAD or its parent and judges none of them (internal/surface/cli/receipts.go, internal/core/launch/receipts.go). Its new answer is taken from the check launch receipts runs, so no second judgement of a receipt is written.

The receipt writer's refusal between releases (iss-2612131807108248) no longer blocks this, since the receipts the sign-off waits for are written on the roll. It still matters for how much is left to review inside the held cut: until it is fixed, abcd has no command that writes the receipt of a review run ahead of the cut.

Done when: tests show the preview's row saying the sign-off may be asked when both docs receipts for the content commit pass; saying not yet, and naming the review, when one is missing, does not say PROMOTE, or a later commit changed what it reads; and saying it may again after a carry or a fresh read. A test of the ship checklist shows the sign-off named after the receipts. A reservation and its renewal, take-over, admission and release succeed with a docs review owed, as now.
