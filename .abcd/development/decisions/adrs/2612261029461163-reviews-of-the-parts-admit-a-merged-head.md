---
id: adr-2612261029461163
slug: reviews-of-the-parts-admit-a-merged-head
status: accepted
accepted_by: "the person"
accepted_at: 2026-12-26T10:30:26Z
date: 2026-12-26
supersedes: null
superseded_by: null
related_intents: [itd-2612231738137389, itd-2610150602547271, itd-2612231258056955]
related_rfcs: []
related_adrs: [adr-2612231300046742, adr-2611241456284353]
---

# ADR-2612261029461163: Reviews of the parts admit a merged head when the merge wrote no file of its own

## Context

With the technical facilitator on auto, `abcd land` arms a merge only for a head that a review receipt names (itd-2610150602547271), and a receipt is filed under one commit. Taking the default branch into a reviewed branch, or joining two reviewed branches, makes a commit that no receipt names, although every file in it may be, byte for byte, one that reviewers were given or one the default branch already holds. An ordinary case: a branch passes both reviews in the morning, another change lands before it does, the branch takes that change in, and no reviewed file is different. Today the branch still needs two reviewers again, for a full pair on the new head or for a delta pair over the merge.

A rule that skips that pair has to rest on something abcd can work out for itself from what git stores. A session saying that nothing changed is no evidence, and neither is git saying that the merge was clean.

## Decision

We will let `abcd land`, with the facilitator on auto, arm a head made by merging without a new review pair, when abcd can show from git's stored objects that the merging wrote no file of its own. It applies only where the default branch is landed through a merge queue. abcd reads that a queue exists from the ruleset mirror. It cannot read what the queue tests, and takes it that the queue tests the merged result (adr-2611241456284353).

Every one of these conditions must hold.

1. **Only merges above the review.** Going from the head down its first parents, each commit is a merge until the walk reaches the head the branch itself was reviewed at.
2. **Every branch has its own reviews.** The branch being landed, and each branch merged into it, carries at its reviewed head the reviews the merge gate would take if that branch were landing alone: a full review pair, or a delta pair resting directly on a full pair that stands. A receipt stands when the gate, asked at this moment, would count it. The function that judges a lone branch judges these, at the same moment as it judges the merged head. Once adr-2612231300046742 is enforced, those reviews must also be traced, by reviewers that were not altered, with none failing. A merged-in branch may have taken in the default branch after its review, by merges that pass the next condition.
3. **Each merge adds nothing.** It has two parents and exactly one merge base. Its second parent is a commit on origin's default branch, as fetched for this landing, or belongs to a branch that meets condition 2. No path differs from the base on both sides, whether by change, addition or removal. Its tree is exactly the one abcd builds from the base and the two parents: a path that one side changed has that side's mode and content, a path that side removed is absent, and every other path is as the base has it. abcd reads no merge setting and looks for no rename. It reads objects as git stores them, with replace refs, graft files and the commit graph switched off, and refuses a shallow checkout.
4. **At most one branch holds code.** A branch holds only record pages when everything it adds to the default branch is a Markdown file, of mode 100644 on each side that has it, lying directly in one of these folders and named with that folder's prefix: `itd-` in `.abcd/development/intents/drafts/`, `planned/`, `shipped/` or `superseded/`; `spc-` in `.abcd/development/specs/open/` or `closed/`; `iss-` in `.abcd/work/issues/open/`, `resolved/` or `wontfix/`; `dcn-` in `.abcd/work/decisions/`. Any other path makes the branch a code branch, the brief, ADRs, principles, disciplines, research notes, the roadmap and each folder's index among them. Paths are compared byte for byte, so one that matches a folder only when letter case is ignored is code. The list is closed and is part of the build of abcd that runs the gate. It names these four record families because planning, resolving and deciding write them in the same work as code, and without them the ordinary branch of records could not be joined to the code it goes with. Over the last 200 landings at 5c24e01cd1, 69 changed nothing outside `.abcd/development/` and `.abcd/work/`, and 57 of those stay within the list.
5. **No review has failed.** A review that did not pass, wherever the gate can read it on a reviewed head, on the merged head or on a merge between them, ends the carry. Stacking further merges on top does not lift it, and neither does building the refused merge again, amending it, or building it against a later tip of the default branch. It is lifted only by a full pair that stands on some other commit of the history, one that has every parent of the refused merge among its ancestors. For this rule, a pair recorded on the refused commit itself lifts nothing. A stored refusal that does not say what the parents were is taken to be about the merge in hand.
6. **Everything can be read.** A receipt, a stored refusal or an answer from git that cannot be read leaves the head unjudged, and nothing is armed.

**What the gate leaves behind.** Before the push it writes a carried receipt. It names the merged head; each branch's reviewed head, with the digest of the receipt relied on; and each merge, with the tree abcd built. It states that no reviewer read the merged head, and it holds no verdict. It counts only while the whole proof, run again at that moment, passes on receipts with those same digests. It is never the base of a delta or of another carry, never overwrites a pair, a delta or a failed review, gives way to a pair recorded later, and is not written where a pair in any worktree already names the head. It is marked as its own kind, or carries the new rule number that adr-2612231300046742 brings, and is recognised before anything counts its reviews, since a reader would otherwise take it for an outdated receipt or one with too few reviews. When the build loop adds its own reviews to a receipt that was relied on, the digest changes, so the carried receipt no longer counts and the head is proven again.

**An exception to the traced-reviews rule.** adr-2612231300046742 asks two traced passing reviews of the commit that merges. A carried head has none: the carried receipt stands in for them, in this case only.

**Who reads it.** `abcd land` alone: in its question before the push, when it decides whether an earlier arming may stay, and when it arms. The build loop's arming, the release hold's re-arm and a drive's lanes treat a carried receipt as no receipt, and it never vouches for an arming that another account made. The delta rule for merges of the default branch is left as it is.

**Acceptance.** The person accepted this rule on 23 December 2026 at 18:57 GMT from a short summary. It said that no second pair would be asked where abcd could show each file to be a version some review had covered; that only one of the joined branches might hold code; that a file both sides had touched would be reviewed again; that no reviewer would read the combination as one piece; and that the earlier reviews count as enough under the ruling that automated merging is never unreviewed merging. The summary did not say who can write a receipt, nor that the rule is an exception to adr-2612231300046742. On 26 December 2026 at about 10:05 GMT, asked through the question tool of a development session, the person confirmed the acceptance after being told that the parts are never read together, that a clash no test covers gets in unseen, that the reviewers vouch for the parts and not for the combined version, which is that exception, and that the receipt is a local file that a program running as the person could forge despite the guard. The person chose to rely on the tests.

Accepted is not built. No code enforces this rule, and none enforces adr-2612231300046742, which is still marked proposed at the commit this record was written on, although the person said yes to it on 26 December 2026 at 09:37 GMT. The carry is built by itd-2612231738137389, after itd-2612231258056955 has shipped.

## Alternatives Considered

- **Review every merged head as a whole, as today.** Nothing new is trusted. Each time the default branch moves under a reviewed branch, two reviewers are asked to look again at work that has not changed.
- **Let a receipt say that the head carries, and believe it.** Small to build. Rejected: any session on the computer can write such a file, and it would go on counting after the receipts beneath it had changed.
- **Run the proof at each arming and keep no receipt.** Rejected: the shipped gate arms a head that a receipt names, and a person would have nothing to look at afterwards.
- **Trust a merge that git calls clean.** Rejected: where `merge.directoryRenames` is `true`, git can move a file that one side added into the folder the other side renamed, giving a path neither side had (tried with git 2.52.0).
- **Refuse whenever either side removed or renamed anything.** Simple and safe, and it would refuse most of the cases the rule exists for. At 5c24e01cd1, the default branch had removed some path in 34 of 120 stretches of one landing, 75 of 118 stretches of three, 94 of 116 of five and 106 of 111 of ten.
- **Carry two branches that both hold code.** Rejected: each can be right alone and wrong beside the other, and no pair would ever be asked about the two together.
- **Lean on the forge's approvals.** Several forges also tie an approval to content more than to one commit: Gerrit can be configured to copy a vote to a new patch set according to the kind of change, a merge whose first parent alone moved among them ([Gerrit, review labels](https://gerrit.googlesource.com/gerrit/+/refs/heads/master/Documentation/config-labels.txt)); GitHub's option to dismiss stale approvals acts when the pull request's diff changes or its merge base brings in new changes ([GitHub, about protected branches](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches)); and GitLab compares patch ids to decide whether to remove approvals ([GitLab, approval settings](https://docs.gitlab.com/user/project/merge_requests/approvals/settings/)). All three pages were read on 26 December 2026. That judgement is made on the forge, about the forge's approvals. abcd's review receipts are local files the forge never sees. Rejected.
- **Prove, file by file, that the merging wrote nothing, and record that it was proven (chosen).**

## Consequences

- A reviewed branch that only caught up with the default branch, or caught up after a wording fix with its delta pair, or was joined to a reviewed branch of records, can land without two reviewers being asked again.
- The gain stops where both sides touched one path. Of the last 120 landings at 5c24e01cd1, 109 were behind the default branch when they landed, and in 34 of them (31%) both sides had touched some path.
- Unchanged files can still mean something different. A reviewed file may rely on one that the other side changed without the two sharing a path, and nothing but the checks on the merged result would notice. A fault that no test covers gets in.
- Nothing makes the reviewers of a branch of records read the code it will meet, although acceptance criteria and spec steps direct code as much as source does.
- A carry is worth no more than the receipts under it. They are local files: the guard keeps a drive's walled stage from writing them, and does not keep an ordinary session or a program running as the person from doing so (iss-2612170911461216).
- The merge commit's own message is read by no reviewer. The outbound message check still reads it; the trailer rule exempts merge commits.
- Failed reviews are known only where itd-2612231258056955 keeps them, for the loop's own reviewers. A failed review run by hand is not kept and ends no carry.
- That store belongs to the account and serves every repository on it. A refusal there that names no parents, or one that cannot be read, can therefore end carries in repositories it has nothing to do with, until it is settled.
- Where the installed plugin is one that adr-2612231300046742 excepts from its rule, an older release whose hooks keep no reviewers' runs, nothing carries.
- Today's check of whether an arming by another account may be pushed over asks only that a receipt file names the old head. The change that writes carried receipts has to change that check too, and an earlier build of abcd would still count one.
