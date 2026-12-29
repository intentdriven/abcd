---
id: itd-2612231738137389
slug: a-merge-that-writes-nothing-of-its-own
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612231258056955]
blocked_by: [itd-2612231258056955]
refines: [itd-2610150602547271, iss-2612061036365952]
related_intents: [itd-2612100550191217]
related_adrs: [adr-2612261029461163, adr-2612231300046742, adr-2611241456284353]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A merge that writes nothing of its own needs no second review

## Press Release

> abcd no longer asks for a second review just because a reviewed branch caught up. With the facilitator on auto, a person whose branch passed both reviews can take in the default branch, or join a reviewed branch of records to it, and run `abcd land` once more. abcd checks each path to see that the merging wrote nothing: every file in the new head is one side's version or the one both started from, only one of the joined branches carries code, and no failed review of work it holds is left unanswered. It then arms the merge on the reviews already given, once the pull request says in one line that no reviewer read this exact head and which commits they did read. abcd writes that line into the body it composes for a pull request not yet opened; where one is already open, it prints the line and arms on the next run after the person has added it. Where it cannot show all of that, it says what stopped it and what to do.
>
> "Somebody else landed ten minutes before I did, and nothing of mine changed," said Alice, a solo founder. "abcd showed that, told me what it was relying on, and queued it once the pull request said so too. When the two of us had touched the same file, it named the file and asked for the pair."

## Why This Matters

With the facilitator on auto, a receipt for the exact head is what arms a merge. Every merge makes a new head, so the busier the default branch is, the more often two reviewers are asked to look at work they have already passed. That costs time and the person's usage, and the second pair finds nothing that was not there for the first.

The other side of the trade is real. No reviewer reads the combination, so whatever goes wrong only when two changes meet is caught, if at all, by what the queue runs on the combined tree (adr-2612261029461163 states the limits).

## Decomposition

| Part of the idea | Type | Home |
|---|---|---|
| `abcd land` proves a merged head and arms it on the reviews of its parts | capability | this intent |
| Which merged heads may be armed with no reviewer having read them | trust rule | adr-2612261029461163 and brief invariant 36 |
| The list of record folders, and the shape of the carried receipt | plumbing | the brief's surface chapter for `land`, with the steps that build them |
| What the bar on self-review means for a head with several authors | trust rule of another record | itd-2612100550191217, and the decision below |

Verdict: SPLIT. Typed links: refines itd-2610150602547271, the merge gate, and iss-2612061036365952; builds on and is blocked by itd-2612231258056955. No reversal: the delta rule and the traced-reviews rule stand, and the second gains the one exception its ADR names.

## Prior Art

- The delta review (`internal/core/landing/delta.go`) already lets a later head stand on reviews given to an earlier one. It passes over a clean merge of the default branch, and it still asks two reviewers to read the delta.
- iss-2611220942424500 (resolved) added that merge to the delta rule.
- itd-2610150602547271 gives the merge gate and the receipt that arms it.
- itd-2612231258056955 (planned) traces each review to its reviewer and keeps the loop's failing reviews. This intent reads both, and the record of reviewers' runs, and adds none of the three. It builds the one thing that plan leaves to it, the listing of stored failing reviews (dcn-2612231925286143). Placing failed reviews also means reading every receipt and every run record, where today's receipt reader is asked about one commit at a time. <!-- record-lint: forward-looking -->

## SOTA

Read on 26 December 2026. Three forges keep an approval through some changes that move a head: Gerrit copies a vote to a new patch set by the kind of change made ([review labels](https://gerrit.googlesource.com/gerrit/+/refs/heads/master/Documentation/config-labels.txt)), GitHub can dismiss an approval only when the diff or what the merge base brings has changed ([about protected branches](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches)), and GitLab compares patch ids ([approval settings](https://docs.gitlab.com/user/project/merge_requests/approvals/settings/)). All three are mature, and all three judge their own approvals on their own servers. None can read a receipt kept on the person's computer, so none can be adopted for this.

**Path 2** of prn-sota-per-intent: native, with no dependency. The gate asks one reader whether a head counts as reviewed, and the proof is one more answer behind it, so a signed statement from a forge or a runner could answer there later.

## Mechanism

We expect most merged heads made of reviewed parts to need no further pair, because catching up, or adding a branch of records, seldom touches a path the other side touched: at 5c24e01cd1, of the last 120 landings 109 started from behind the default branch, and 34 of those (31%) had a path changed on each side. The claim is wrong if, among the first 20 such heads to land, over half needed reviewers again, or if any carried one was afterwards repaired for a defect that only the combination had.

## Scope Conditions

- The facilitator is on auto and the landing is made by `abcd land`.
- The default branch is landed through a merge queue that tests the merged result. abcd reads the queue from the ruleset mirror and takes the testing as given.
- One account on one computer: the receipts, the stored refusals and the records of reviewers' runs are read where they were written.
- Failed reviews that abcd still holds, as a stored refusal, an entry in a receipt or a run's record inside its retention. A verdict by a reviewer abcd does not track is not seen, and a reviewer still at work has given none (open question 3).
- The refused commit, or what it was made from, is still here. After git drops it, a verdict kept in a receipt or a run's record holds nothing back; a stored refusal is placed by the parents it noted while all of them are here, stops every carry in a repository holding only some of them, and has no effect where none is.
- Commit names that survive. Rewriting every unlanded commit of a branch, by rebase or amendment, leaves nothing in common with what a reviewer turned down.
- A checkout that holds its history whole.
- adr-2612231300046742 is in force, and the installed plugin is not one it sets aside.
- Mistakes and shortcuts, not a program on the same account that writes receipts of its own (iss-2612170911461216).

## Acceptance Criteria

_Criteria proposed by the technical facilitator on auto on 26 December 2026. The person accepted the rule they serve and has not confirmed them one by one._

Where a criterion below withholds a carry, a head with reviews of its own is still judged on them, as it would be without this intent.

**Heads that carry**

- **Given** a branch with a full pair on its reviewed head that has since caught up with the default branch, no path having changed on both sides, **when** `abcd land` runs with the queue and auto, **then** it writes a carried receipt before the push, and arms the merge once the pull request's body holds the line for that head.
- **Given** a branch whose full pair was followed by a wording fix with its delta pair, and which then caught up with the default branch, **when** `abcd land` judges the head, **then** it carries, resting on the delta and the pair under it.
- **Given** a reviewed code branch and a reviewed branch of record pages, **when** either is merged into the other and the result is landed, **then** it carries, and the carried receipt names both reviewed heads.
- **Given** a reviewed branch of record pages that has since taken in the default branch by a merge that passes, **when** that caught-up tip is merged into a reviewed code branch and the result is landed, **then** it carries.
- **Given** several merges one above another since the reviewed head, each of them passing, **when** the head is landed, **then** it carries and each merge is named; **and given** that any one of them fails, **then** nothing is armed and the output names that merge.
- **Given** a file that one side removed or moved and the other side did not touch, **when** the head is landed, **then** it carries, the merged tree holding the removal or the move as that side made it.

**Heads that do not**

- **Given** `merge.directoryRenames` set to `true` and a merge in which git placed one side's new file in a folder the other side renamed, **when** the head is landed, **then** nothing is armed and the output names the merge and the path.
- **Given** that each side of a merge altered one and the same file, even in the same way, **when** `abcd land` reaches that head, **then** it declines to carry, prints which file the two sides share, and tells the person that this commit has to be reviewed in its own right.
- **Given** an ordinary commit on top of the reviewed one, or a merge abcd cannot account for (its tree differs from the one abcd builds, it has three or more parents, it has several bases or none, or what it merged in is neither part of origin's default branch as this landing fetched it, nor a branch's reviewed tip, nor such a tip followed only by passing catch-up merges), **when** `abcd land` comes to it, **then** the merge stays unarmed and the refusal points at that commit and at which of those faults it has.
- **Given** two sides that use one name differently, as a file in one and as a directory in the other, **when** their merge is judged, **then** the person is shown both paths and nothing is armed.
- **Given** a replace ref or a graft that would give git another tree or other parents, **when** the head is judged, **then** the stored objects decide; **and given** a shallow checkout, **then** nothing is armed and the output gives the command that completes the history.
- **Given** a branch meant as records that adds, alters, removes or moves anything off the list (a wrong prefix, a mode other than 100644, a subfolder or a folder spelt with other capitals each puts a file off it), **when** it is joined to a code branch, **then** nothing is armed and the output names the path that made it code.
- **Given** two branches that hold code, among them a branch meant for records but started from the code branch, **when** their merge is landed, **then** nothing is armed and the output names both.

**The reviews**

- **Given** a branch in the merge with no counting pair at its reviewed head, **when** the head is landed, **then** nothing is pushed or armed, and the output names the branch, that commit and the models that wrote it, and both ways on: record the pair there and run `abcd land` again, or have the new head itself reviewed.
- **Given** adr-2612231300046742 in force and a review under one of the parts that is not traced or whose reviewer was altered, **when** the head is landed, **then** it does not carry; **and given** an installed plugin that record sets aside, **then** nothing carries and the output says why.
- **Given** a failed review that reaches the head being landed under the fifth condition of adr-2612261029461163, the two still sharing unlanded work, with nothing to lift it, **when** `abcd land` judges the head, whether a receipt, the refusal store or the record of runs holds the verdict and whoever had the reviewer started, **then** it does not carry, and reports who refused what: the review, the verdict it gave and the commit it gave it on.
- **Given** a merged head that `abcd:security-reviewer`, dispatched by a session, failed, so that only the record of runs holds the verdict, **when** `abcd land` judges it, **then** it does not carry; **and given** that the same run later passed that commit, **then** the earlier verdict stops nothing, whereas a pass by another run leaves it standing.
- **Given** a refused commit, merge or not, repaired by a commit on top of it that has a full pair, **when** that branch catches up and is landed, **then** it carries. **Given** a repair that does not build on the refused commit yet still shares unlanded work with it, such as going back to the commit that passed and leaving a refused fix out, or mending a refused catch-up from the commit beneath it, **when** that branch is merged with anything and landed, **then** nothing carries, the first time or any time after while it waits, whatever pairs it has gathered that do not descend from the refused commit; **and given** a repair that shares none, as when an amended commit was the branch's only unlanded one, **then** the old failure does not reach it.
- **Given** a catch-up that was refused on a branch that had passed, **when** someone amends that merge, piles merges on it, or redoes it from the passing commit against an earlier or later default tip (one merge standing in for two counts as well), and lands what results with no review pair of its own and no full pair on any commit descending from the refused one, **then** nothing carries.
- **Given** reviewed branches A and B whose join was refused, **when** A reaches the default branch by squash or rebase and B catches up, **then** the refusal still reaches B, no pair of B's descends from the refused join to lift it, and until B has landed each of its merged heads needs reviewers, for a full pair or a delta pair the delta rule takes.
- **Given** a branch's first commit a0, passed by two reviewer runs and failed by a third, **when** it is caught up and landed, as it stands or with a wording repair a1 reviewed as a delta on top, **then** nothing carries, whatever pairs landed work holds; the same goes for any head resting a delta on a base whose failure nothing has lifted.
- **Given** a receipt, a stored refusal, a run's record or an answer from git that cannot be read, a store that cannot be listed, or a refusal about a commit this repository does not hold that cannot be placed, its parents unknown or only some of them here, **when** the head is judged, **then** nothing is armed; the offending file is identified on the terminal and nowhere else, while anything written or posted states no more than that a stored review could not be placed.
- **Given** a failed review that abcd can place and that has no unlanded work in common with the head, such as another repository's, or one whose work had landed before the branch was started, **when** the head is judged, **then** it stops nothing and no output mentions it.
- **Given** the facilitator on human, or a default branch with no merge queue, **when** a merged head is landed, **then** nothing carries and `abcd land` answers as it does today.
- **Given** a pull request body or a commit message that says a review carries, **when** the head is judged, **then** the words change nothing.

**Unchanged**

- **Given** that the delta rule would arm some head before this ships, **when** the same head is landed afterwards, **then** neither the receipt relied on nor the note printed differs.
- **Given** a carried receipt, **when** the build loop arms, the release hold re-arms or a drive's lane lands, **then** each treats the head as having no receipt, a held pull request is armed again by running `abcd land`, and an arming that another account made is not pushed over on the strength of it.

**Said and kept**

- **Given** a carry and no pull request yet, **when** `abcd land` composes the body that its `gh pr create` command names, **then** one of its lines records which commit is being armed, which commits reviewers actually read, and that this one was read by none; **and given** a request already open whose body has no such line for the current commit, as after any further catch-up, **then** arming waits, and `abcd land` prints the line to be added.
- **Given** a carried receipt, **when** the gate reads it again, **then** it is honoured only if every step of the proof still succeeds with the very receipts whose digests it lists; where the loop has since added its reviews to one of them, abcd works the proof out again.
- **Given** a carried receipt, **then** every reader knows it for a carry before it looks at a rule number or counts reviews, no delta and no further carry rests on it, writing it overwrites no recorded review result, a later pair replaces it, and a head that already has a pair gets none.
- **Given** an arming made by a carry, **when** the gate's record and the printed reason are read, **then** both say it was carried and on which commits' reviews.
- **Given** that `abcd land` has judged a head made of several branches, **when** it reports, **then** each branch is shown with who wrote it according to its commit trailers (`None` meaning a person, `abcd:` meaning abcd, a missing trailer meaning unknown) and with the models that reviewed it, under a sentence saying that neither was checked against the other.
- **Given** the check `abcd land` makes before it pushes, **when** it asks whether a head would carry, **then** it writes nothing beyond what its fetch brings, no receipt, gate record or announcement among them; the carried receipt is written only once that check has passed.

## What's Out of Scope

- Bundling two code branches, and reviewing a small code fix by itself: both stay with iss-2612061036365952.
- What size of code fix might one day need less than two full reviews, which iss-2611101319307663 holds open. Until then dcn-2611042205556221 and dcn-2611042205556688 stand: wording may follow on a delta, and every other edit made after review is reviewed in full.
- Arming by the build loop on a carried receipt.
- Any landing check of who may review what under the self-review rule.

## Decisions

- The person, 23 December 2026: accepted the rule from a short summary. On 26 December, asked again with what the summary had left out, they confirmed it and chose to rely on the tests. One thing said to them about the guard was wrong and was corrected afterwards (dcn-2612261032232007); adr-2612261029461163 sets out the sequence. The terms rewritten since that answer never reached them and rest on the technical facilitator acting on auto; set beside what they heard, they give nothing away (dcn-2612261032258758).
- The technical facilitator on auto, 26 December 2026: only `abcd land` uses a carry, it is built after itd-2612231258056955 ships, and this intent builds the listing of stored failing reviews (dcn-2612261032232883).
- The technical facilitator on auto, 26 December 2026: abcd builds each merge's tree itself; a failing review counts from the record of runs as well as from the stores, reaches every head that shares unlanded work with the commit it failed, and is lifted only by a full pair on a commit that descends from it (dcn-2612261032258758).
- The technical facilitator on auto, 26 December 2026: where itd-2612100550191217's self-review rule is on, whoever wrote a portion of a joined head reviews none of it; `abcd land` shows the writers and reviewers and checks neither (dcn-2612261032264373).

## Open Questions

For the technical facilitator, to settle at planning. None waits for the person.

1. **Should anything lift a refusal that cannot be placed, about a commit that is not here?** With its parents unknown it is taken to reach every head in any repository on the account; with only some of them present, every head in each repository that holds one. As with any commit that is gone, no pair can descend from it.
2. **May `abcd land` put the line into an open pull request itself?** As the criteria stand, a person edits the body after every catch-up of a branch whose pull request is already open. The project would rather abcd closed such a gap than leave a step to a person, and here it could be confined to a pull request opened by the same account that is running the landing. Against it, `abcd land` changes no pull request's body today.
3. **Should a review still under way hold a carry back?** The plan's record of a run is written when the reviewer stops, the launch ledger's entry names no commit, and a reviewer a session starts for itself gets no entry there. So `abcd land`, run before reviewers sent to a merged head have finished, can carry it. Holding it back needs something written when a reviewer starts that names the commit.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: a merge that wrote nothing of its own gives a second pair nothing new to read, so most caught-up heads can land on the reviews already given; shown wrong if over half of the first 20 such landings need reviewers again, or if a carried one has to be repaired for a defect only the combination had
