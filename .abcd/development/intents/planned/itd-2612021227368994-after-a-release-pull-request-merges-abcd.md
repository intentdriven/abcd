---
id: itd-2612021227368994
slug: after-a-release-pull-request-merges-abcd
spec_id: spc-2612041635311901
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# abcd follows a release run to the published release

## Press Release

> After a release pull request merges, abcd follows the release run to the published release and the site, re-runs a job that never got a runner, and tells the person off the machine when the run fails, so no cut ends unseen between the merge and the tag. It reads the run job by job until the Release is published with its assets and the site is deployed. A job GitHub cancelled for want of a runner is re-run, and abcd counts each attempt. A run that fails raises a record in the ledger naming the run, the job and the failure, and the failure reaches the person away from the machine; it is never left for someone to find. A run that pauses for a required reviewer is reported the same way. The merge hold the cut took ends when the tag exists, and abcd checks that every pull request the hold withdrew was armed again. If the run cannot finish, abcd hands the hold back to the person with what failed and the ways on.
>
> Nia, a technical facilitator, merges the release pull request in the evening and goes home. Two macOS shards get no runner and are re-run and Nia does nothing for it. By morning the release is published, the site is up, and the pull requests the hold withdrew are armed again. On a week when a test fails in the run, the message reaches them on the way in, with the record already filed and the hold waiting on their word.

## Why This Matters

As far as abcd is concerned, a release cut ends when the release pull request merges. The release workflow then tags, publishes and deploys the site on its own, and nothing in abcd follows it. The launch page leaves the watching to the person: a run that pauses for a required reviewer waits for them, and abcd says nothing of it. The merge hold the cut took lasts until the tag exists, which waits for verify and the macOS suite, and the reservation behind it holds for 24 h with nothing renewing it by itself.

The v0.18.0 release run shows what happens in that stretch. Verify took 1 h 25 min. Two macOS shards were cancelled because GitHub gave them no runner within 15 min, one shard failed on a flaky test, and the shard that runs the implement loop's tests alone ran past 94 min against its usual 36 or so. The run was cancelled and its failed jobs re-run (dcn-2612021215430030). Each of these needed someone to look and act. The two cuts before took 30.4 h and 17.4 h from cut to tag.

Cuts are now weekly, starting at 01:00 GMT each Thursday (dcn-2612021215358635), and a schedule is meant to run them unattended (itd-2611301548189679), so often nobody is there to look. A run that fails at night and is found in the morning costs the hours between, and meanwhile the merge hold either keeps every other change out or lapses. The hold's own loop, withdrawn at the reservation and armed again after the tag, has also run only on fakes (iss-2610230816405438). A watch that checks the loop after each tag turns every cut into a live test of it.

## Mechanism

We expect no release run to end unseen, because the run's state is on the forge and can be read job by job, and a run stops in only a few ways: it publishes, a job never gets a runner, a job fails, or it pauses for a reviewer. A watch that names each of these, re-runs the one that needs no judgement, and hands the rest to the person covers every way a run stops. The re-run of a job with no runner builds on a workflow, landing separately, that re-runs such a job; abcd follows that workflow's attempts and counts them rather than re-running the job again itself. The claim is shown wrong if a release run stops in a state the watch does not name, or if a person learns of a failed or paused run from anywhere but the watch.

## Scope Conditions

- A repository whose release workflow tags and publishes from a merged release pull request on GitHub Actions, as abcd's own does. <!-- cond: cond-2612041635318628 -->
- A job is re-run without the person only when it never got a runner. A job that ran and failed calls for a judgement, and goes to the person. <!-- cond: cond-2612041635316634 -->
- The watch holds only while something runs it, from the merge to the site. Where it runs is open. <!-- cond: cond-2612041635310596 -->
- The person is reached off the machine through a channel they have set up. A post outward beyond the session's own pull request stays the person's act (dcn-2610181003477194). <!-- cond: cond-2612041635318827 -->

## Acceptance Criteria

- **Given** a release pull request that merged, **when** its release run starts, **then** abcd follows the run job by job until the Release is published with every asset and the site is deployed, and records the tag and the time each was reached.
- **Given** a job of the release run that GitHub cancelled because no runner took it, **when** the workflow that re-runs such jobs re-runs it, **then** abcd follows the new attempt and counts each attempt, and does not re-run the job a second time itself; a job still without a runner after that workflow's last attempt counts as a failed run.
- **Given** a release run with a job that failed, or with a job still without a runner after its re-runs, **when** the watch sees it, **then** abcd raises one record in the ledger naming the run, each failed job and its failure, and the failure reaches the person through a channel off the machine that ran the watch; no failed run ends as a line in a log or a terminal alone.
- **Given** a release run that pauses for a required reviewer, **when** the watch sees the pause, **then** abcd tells the person once through the same channel, naming the run and what waits for approval.
- **Given** a release run that reaches its tag, **when** the tag is on the shared remote, **then** the merge hold ends, and abcd checks that every pull request the hold withdrew was armed again or named for its owner, and names any that was neither.
- **Given** a release run that cannot finish, because a job failed or never got a runner after its re-runs, **when** the watch gives up on it, **then** abcd hands the hold back to the person: it says which jobs failed, when the hold lapses, and the ways on (re-run the failed jobs under the hold, or release the hold), and from then it neither renews nor releases the hold by itself.
- **Given** a watch that stopped before the site was deployed, because the session or machine running it ended, **when** the next abcd session or drive starts in that checkout, **then** it says the release run went unwatched from that time and reads the run's state from the forge.

## Open Questions

- Where the watch runs: in the session or drive that cut the release, or on the forge, as a workflow that runs when the release run ends and so reaches the person without any machine of theirs being up. A drive keeps a process up to its end time (adr-2611251746361324, proposed); a session's watch ends with the session.
- Which channel off the machine: a comment on the release pull request, which is the session's own and so not a person-only act (dcn-2610181003477194); the phone notice of itd-2610222029228127; or the medium of itd-167. The daily digest of itd-2611041549483696 sends no alert by design, so it cannot be the only one.
- Who answers a failed scheduled cut. It is the question iss-2611050840341934 asks of a refused findings gate, and one answer should serve both.
- What the hold does after the hand-back until the person answers. Keeping it holds every other change out. Releasing it lets a later merge's release run tag a different commit while the release's changelog is already on the default branch, as the grounds of dcn-2612021215430030 describe.
- Whether a job that failed on a test known to be flaky may be re-run once without the person, and what would show that a test is flaky.
- Whether the watch says when a job runs well past its usual length, as the implement loop's shard did in the v0.18.0 run, reading the usual length from the timeline of itd-2612021227269051.
- Whether the watch renews the release reservation while the run can still finish, since the hold lapses after 24 h and nothing renews it by itself.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
