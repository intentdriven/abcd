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

With the technical facilitator on auto, `abcd land` arms a merge only for a head that a review receipt names (itd-2610150602547271), and a receipt is filed under one commit. Catching a reviewed branch up with the default branch, or joining two reviewed branches, produces a commit that no receipt names, although every file in it may be, byte for byte, one that reviewers were given or one the default branch already holds. An ordinary case: a branch passes both reviews in the morning, someone else's work lands first, the branch merges that work, and none of the files the reviewers saw is any different. Today the branch still needs two reviewers again, for a full pair on the new head or for a delta pair over the merge.

A rule that skips that pair has to rest on something abcd can work out for itself from what git stores. A session saying that nothing changed is no evidence, and neither is git saying that the merge was clean.

## Decision

We will let `abcd land`, with the facilitator on auto, arm a head made by merging without a new review pair, when abcd can show from git's stored objects that the merging wrote no file of its own. It applies only where the default branch is landed through a merge queue. abcd reads that a queue exists from the ruleset mirror. It cannot read what the queue tests, and takes it that the queue tests the merged result (adr-2611241456284353).

Every one of these conditions must hold.

1. **Only merges above the review.** Going from the head down its first parents, each commit is a merge until the walk reaches the commit at which the branch itself was reviewed.
2. **Every branch has its own reviews.** The branch being landed, and each branch merged into it, carries at its reviewed head the reviews the merge gate would take if that branch were landing alone: a full review pair, or a delta pair resting directly on a standing full pair. A receipt stands when the gate, asked at this moment, would count it. The function that judges a lone branch judges these, at the same moment as it judges the merged head. Once adr-2612231300046742 is enforced, those reviews must also be traced, by reviewers that were not altered, and no review among them may be a failing one. A branch that is merged in may have caught up with the default branch after it was reviewed, provided each such catch-up passes condition 3.
3. **Each merge adds nothing.** It has two parents and exactly one merge base. The second parent is either a commit that the freshly fetched default branch of origin holds, or the tip of a branch that meets condition 2. No path differs from the base on both sides, whether by change, addition or removal. Its tree is exactly the one abcd builds from the base and the two parents: a path that one side changed takes mode and content from that side, a path that side removed is absent, and every other path is as the base has it. abcd reads no merge setting and looks for no rename. It reads objects as git stores them, with replace refs, graft files and the commit graph switched off, and refuses a shallow checkout.
4. **At most one branch holds code.** A branch holds only record pages when everything it adds to the default branch is a Markdown file, of mode 100644 wherever it exists, lying directly in a listed folder under that folder's prefix:
   - `itd-`: the `drafts/`, `planned/`, `shipped/` and `superseded/` folders of `.abcd/development/intents/`;
   - `spc-`: the `open/` and `closed/` folders of `.abcd/development/specs/`;
   - `iss-`: the `open/`, `resolved/` and `wontfix/` folders of `.abcd/work/issues/`;
   - `dcn-`: `.abcd/work/decisions/`.

   Any other path makes the branch a code branch: research notes, disciplines, principles, ADRs, the brief, the roadmap and each folder's index page are all code here. Paths are compared byte for byte, so one that would fall in a listed folder only if capitals and small letters were treated alike is code. The list is closed and is part of the build of abcd that runs the gate. It names these four record families because planning, resolving and deciding write them in the same work as code, and without them the ordinary branch of records could not be joined to the code it goes with. Measured at 5c24e01cd1 over 200 landings, 69 touched nothing outside `.abcd/development/` and `.abcd/work/`, and 57 of those stay within the list.
5. **A failed review ends it.** The gate looks for one on every reviewed head, on the merged head and on each merge in between. Further merges stacked on top do not lift it, and neither does building the refused merge a second time, amending it, or basing it on a newer tip of the default branch. What lifts it is a standing full pair on a different commit of the history, one whose ancestors include all the parents the refused merge had. For this rule, a pair filed under the refused merge lifts nothing. A stored refusal that does not say what the parents were is taken to be about the merge in hand.
6. **Everything can be read.** A receipt, a stored refusal or an answer from git that cannot be read leaves the head unjudged, and nothing is armed.

**The record of a carry.** Before pushing, abcd writes a carried receipt. It lists the head to be armed; for every branch, the commit that branch was reviewed at and a digest of the receipt used for it; and every merge, with the tree abcd built. It states that no reviewer read the listed head, and it holds no verdict. It is worth something only if the proof, run again from the start, still succeeds on receipts that have those digests. Neither a delta nor a further carry may rest on it. Writing it never replaces recorded review results, a pair recorded afterwards replaces it, and abcd writes none for a head that some worktree's receipt already records a pair for. It is marked as its own kind, or takes the new rule number that adr-2612231300046742 brings, and every reader recognises it before counting reviews, since otherwise it would be taken for an outdated receipt or one with too few reviews. When the build loop adds its own reviews to a receipt that was used, that receipt's digest changes, so the carried one no longer counts and the head has to be proved anew.

**Where this departs from adr-2612231300046742.** That record asks two traced passing reviews of the very commit that merges. A carried head has none: the carried receipt stands in for them, in this case only.

**Who reads it.** `abcd land` alone: when it checks ahead of pushing, when it judges whether a merge armed earlier may be left armed, and when it arms. The loop's own arming, the re-arm after a release hold and drive lanes treat the head as if no receipt existed, and a carried receipt is never grounds for pushing over another account's arming. What the delta rule does with merges of the default branch stays as it is.

**Acceptance.** The person accepted this rule on 23 December 2026 at 18:57 GMT from a short summary. According to that summary, abcd would skip the second pair only after showing each file to be a version some review had covered; only one of the joined branches might hold code; a file both sides had touched would be reviewed again; no reviewer would read the combination as one piece; and the reviews already given would satisfy the ruling which forbids merging automatically without review. The summary did not say which programs are able to write a receipt, nor that the rule departs from adr-2612231300046742.

On 26 December 2026 one question was put to them in three forms, one after another, through the question tool of a development session. The first, at 09:38 GMT, told them that the two changes are never read as one, that reviewers answer only for the parts, that every session on the computer is able to write the file recording a carry, and that the rule departs from adr-2612231300046742. They asked what all this implies, and more than anything about one point: that any session is able to write that file, and what file is meant. The second, at 09:45, described the file as a local record of a kind abcd already trusts, so that the rule adds no risk of its own on that score, and said that sessions run under the person's account. It also said that the guard refuses commands that would forge the file, though a program could get round it. That was wrong: the guard keeps review receipts only from a drive's walled stage (`internal/core/guard/stagewrites.go`). The third, at 09:53, said that the tests run on the combined result, that a failing test keeps the change out, and that a conflict no test reaches gets through. At about 10:05 the person confirmed the acceptance and chose to rely on the tests. After 10:42 the session put the statement about the guard right to them in plain text, and their answer stood as given when this record was written.

Accepted is not built. No code enforces this rule, and none enforces adr-2612231300046742, which is still marked proposed at the commit this record was written on, although the person said yes to it on 26 December 2026 at 09:37 GMT. The carry is built by itd-2612231738137389, after itd-2612231258056955 has shipped.

## Alternatives Considered

- **Review every merged head as a whole, as today.** Nothing new is trusted. Each time the default branch moves under a reviewed branch, two reviewers are asked to look again at work that has not changed.
- **Let a receipt say that the head carries, and believe it.** Small to build. Rejected: every session on the computer is able to create such a file, and it would go on counting after the receipts beneath it had changed.
- **Run the proof at each arming and keep no receipt.** Rejected: the shipped gate arms a head that a receipt names, and a person would have nothing to look at afterwards.
- **Trust a merge that git calls clean.** Rejected: where `merge.directoryRenames` is `true`, git can move a file that one side added into the folder the other side renamed, giving a path neither side had (tried with git 2.52.0).
- **Refuse whenever either side removed or renamed anything.** Simple and safe, and it would refuse most of the cases the rule exists for. At 5c24e01cd1, comparing the default branch before and after a run of landings showed some path gone 34 times in 120 for a run of one, 75 in 118 for three, 94 in 116 for five and 106 in 111 for ten.
- **Carry two branches that both hold code.** Rejected: each can be right alone and wrong beside the other, and no pair would ever be asked about the two together.
- **Lean on the forge's approvals.** Several forges also tie an approval to content more than to one commit: Gerrit can be configured to copy a vote to a new patch set according to the kind of change, a merge whose first parent alone moved among them ([Gerrit, review labels](https://gerrit.googlesource.com/gerrit/+/refs/heads/master/Documentation/config-labels.txt)); GitHub's option to dismiss stale approvals acts when the pull request's diff changes or its merge base brings in new changes ([GitHub, about protected branches](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches)); and GitLab compares patch ids to decide whether to remove approvals ([GitLab, approval settings](https://docs.gitlab.com/user/project/merge_requests/approvals/settings/)). All three pages were read on 26 December 2026. That judgement is made on the forge, about the forge's approvals. abcd's review receipts are local files the forge never sees. Rejected.
- **Establish path by path that the merging wrote nothing, and keep a record that this was shown (chosen).**

## Consequences

- A reviewed branch that only caught up with the default branch, or caught up after a wording fix with its delta pair, or was joined to a reviewed branch of records, can land without two reviewers being asked again.
- The gain stops where both sides touched the same file. Of the last 120 landings at 5c24e01cd1, 109 started from behind the default branch, and for 34 of those (31%) at least one path had changed on each side.
- Unchanged files can still mean something different. A reviewed file may rely on one that the other side changed without the two sharing a path, and only what the queue runs on the combined tree could notice. A fault the tests miss lands.
- Nothing makes the reviewers of a branch of records read the code it will meet, although acceptance criteria and spec steps direct code as much as source does.
- A carry is worth no more than the receipts under it. They are local files: the guard keeps a drive's walled stage from writing them, and does not keep an ordinary session or a program running as the person from doing so (iss-2612170911461216).
- Reviewers never see the message written on a merge. The outbound message check still reads it; the trailer rule exempts merge commits.
- abcd remembers a failed review only where itd-2612231258056955 keeps one, which is for the reviewers the loop runs. One that a session ran by hand leaves no trace and blocks nothing.
- That store belongs to the account and serves every repository on it. A refusal there that names no parents, or one that cannot be read, can therefore end carries in repositories it has nothing to do with, until it is settled.
- adr-2612231300046742 sets aside an older installed plugin, one that cannot record which reviewers ran. Under such a plugin no head is carried.
- Today's check of whether an arming by another account may be pushed over asks only that a receipt file names the old head. The change that writes carried receipts has to change that check too, and an earlier build of abcd would still count one.
