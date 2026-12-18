---
id: itd-2612181318193433
slug: after-an-autonomous-run-lands-a-change
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2610301850454860, itd-2610240922461281]
severity: minor
impact: additive
refines: [iss-2610140652230444]
origin: researcher-authored
production_mode: hand-written
---

# abcd keeps a fact sheet of how each change was reviewed

## Press Release

> After abcd lands a change, it keeps a fact sheet of how the change was reviewed: each review round and what started it, which reviewers judged it with which models and their verdicts, every finding with its severity and whether it was fixed in the change, filed as an issue, or left, and what a later check caught that the reviewers had passed. A person reads the sheets for a span of work and sees, for each builder and review set, how many changes it has and how often a head its reviewers passed was then caught out, with the uncertainty that count carries, and where two reviewers in the same role disagreed. abcd never ranks by rounds and never uses the sheets to choose a model; a person setting the review set reads them, and when two review sets differ by more than their uncertainty abcd names the model-matrix run that would compare them under control.

## Why This Matters

A person who runs abcd autonomously chooses which models build and which review, and wants to know whether a cheaper or a different pairing does as well. abcd already keeps parts of this: the loop's run state holds each round's validators, verdicts and the location of each finding (itd-2610240922461281 records findings per reviewer and whether each was acted on), the landings listing records how each change merged and whether it was later reverted (itd-2610301850454860). What is missing is the joined, lasting record: every round kept rather than the latest, each finding's severity, the later checks that caught what a review passed, hand-run lanes, and a record that survives the worktree it was made in. On 18 Dec 2026 that record was kept by hand for three changes, and it took a session's attention to keep.

The research behind this intent (the public ideate verdict of 18 Dec 2026, `.abcd/development/research/ideas/488a0aa96ac5de805348635b27036addf15cddc2/2026-12-18-ideate-record-fix-rounds-per-landing.md`, decision dcn-2612181317242864) found no published work that uses fix rounds to compare models, and found that on ordinary work the round and finding counts mostly measure the reviewer: a stricter reviewer makes more rounds whatever the builder did. Ordinary work is also not randomly assigned, so a pairing that got the easy changes looks better. A record of review on ordinary work is therefore useful for three honest jobs and not for a fourth:

- it can show how often a review set passed a head that a later check on that same head then failed, and where two reviewers in one role disagreed;
- it can show a review set doing worse over time, against its own past;
- it can say which review sets are worth a controlled comparison;
- it cannot say which builder model is better. That claim belongs to the model matrix (itd-2610161733316518), whose runs are paired and assigned on purpose.

Every summary states those limits beside its numbers.

## What It Looks Like

- One sheet per branch abcd reviews, kept under abcd's home in a store keyed on the repository's root commit (as the worktree store is), written as each review round closes, and joined to its landing (itd-2610301850454860) when it is read by the pull request that merged it: the pull request's branch is the sheet's branch, and its head is the sheet's last reviewed head or descends from it, so a records commit that took no review round still joins. A sheet closes when its branch lands, and a later review on the same branch name opens a new sheet. A branch that never lands keeps its sheet and is counted as not landed.
- For each round: its number, its cause (first review, a fix of the last round's findings, a re-review after merging the default branch, a fix of a failed full check, a fix of a failed CI run, a records review, a delta review, or unknown), whether it was a full round over the lane's own change, the head it judged, and for each reviewer its role, its model with the model's status (reported by the runner, asked of the host, declared by the author, or unknown) and its verdict.
- For each finding: the reviewer, the round, its location (file and line, a criterion id, or unknown), its severity as the reviewer gave it (one of abcd's four words, blocking or note, or unknown), and its disposition: fixed in the change, filed as an issue, left, struck by the judge, or unknown. No reviewer text is kept.
- Later checks, each classed as confirmed, unattributed or possible (D4). Only confirmed escapes enter a rate.
- A summary over a chosen span: for each builder and review set, the number of changes whose later checks were read and the number unread, the share of those changes with a confirmed escape with a Wilson interval, the median fix rounds beside the change count, findings by severity, and disagreements within each role. Its coverage line says how many of the span's landings have a sheet, and how many of its sheets have no landing, still in review or abandoned.

## SOTA

The state-of-the-art check is the public ideate verdict cited above: its leg 1 verified that model judges prefer their own output, that models' errors cluster, and that change size predicts review quality; its leg 3 reviewers set out the sample sizes a controlled comparison needs. The alternative weighed was exporting the same events as OpenTelemetry spans to an outside tracing store, set aside because the published span conventions define no field for a review round, a finding's severity or its disposition; the sheets keep those fields locally (D1) and can be exported later. The Wilson score interval is the usual interval for a small-sample proportion, where the normal approximation fails near zero.

## Mechanism

We expect a review set's confirmed-escape share to be informative on ordinary landings because a confirmed escape is a later check failing on a head that review set passed in a full round over the lane's own change, so it judges that review whatever the builder or task was (a failure counts only when the fix that cured it touched a file the change had touched), though larger changes will show more escapes. We expect builder comparisons from the same record to mislead, because changes are not assigned to builders at random and the round count follows the reviewer; so the sheet reports review sets with their uncertainty and ranks nothing by rounds. The claim is wrong if, for two comparable rows (the same builder and lane kind, review sets differing in a code reviewer's model) whose intervals in the record do not overlap, the review set the record shows caught out more often is not also caught out more often in a controlled model-matrix run of the same review sets.

## Scope Conditions

- Changes landed on one repository through abcd's own landing path: `abcd land`, a build lane or a drain lane; a model-matrix trial run, whose lanes never land, writes no sheet.
- Review rounds that the loop's run state records, or that a hand-run lane records through `abcd land`'s review recording.
- One machine: the sheets live under that machine's abcd home and are neither committed nor published.

## Acceptance Criteria

- Given a loop lane reviewed at three heads, the first two with a failing verdict, when its rounds close, then its sheet records three rounds caused by a first review and two fixes, a fix-round count of two, each round's reviewers with role, model, model status and verdict, and each finding with reviewer, round, location, severity and disposition.
- Given a loop lane under auto whose last round reviewed only its records commit, when its sheet is read, then that round's cause is a records review, it is not a full round, and it is not the round the lane's review set is taken from.
- Given a lane that passed review once, then merged the default branch and was reviewed again, when its sheet is read, then the second round's cause is a re-review after merging and its fix-round count is zero.
- Given a hand-run lane whose author records a passing pair through `abcd land`, when the pair is recorded, then the same act that writes the merge gate's receipt writes that round to the sheet.
- Given a hand-run lane whose author records a failing return through `abcd land`, when it is recorded, then it goes to the sheet alone, the merge gate reads none of it, and the verb exits 1 naming the gate's refusal.
- Given a hand-run lane, when its sheet is read, then its round count reads as the number of rounds recorded, a lower bound, and a lane whose gate receipt has no sheet round shows its rounds as unknown.
- Given a hand-run lane's author declares a reviewer's role, model and the round's cause, when the sheet is read, then those values carry the status declared.
- Given a return from a brief that asks for a bracketed severity tag, when its findings are recorded, then each finding's severity is its tag.
- Given a ruthless-reviewer return with a FIX FIRST list and a NOTES list and no tags, when its findings are recorded, then each finding reads as blocking or as a note by the list it sits in.
- Given a security finding, when it is recorded, then its security tag is kept beside its severity.
- Given a finding with neither a tag nor a place in a list, when the sheet is read, then its severity is unknown, never guessed.
- Given an agent whose model was not recorded, when the sheet is read, then its model is unknown, never guessed.
- Given a recorded return, when the sheet store is read, then it holds the round's cause and head, each reviewer's role, model and verdict, and each finding's location, severity and disposition, with the return's digest, and no text of the return.
- Given the full check failed on a head that a full round over the lane's own change had passed, or on the records commit above it, when the sheet is read, then the failure is a confirmed escape of the round that passed the failing head, or of the last full round before the records commit for a failure on the records commit, if the fix that cured it touched a file the change had touched; it is unattributed if a re-run or a fix elsewhere cured it, and unattributed while nothing has cured it.
- Given a CI job failed on a head a full round had passed, the build, vet and gate steps included, when the sheet is read, then the failure is a confirmed escape of that round's review set if the fix that cured it touched a file the change had touched, and unattributed if a re-run or a fix elsewhere cured it, or while nothing has cured it; the round that cured it has the cause fix of a failed CI run.
- Given the same return at the same head is recorded twice, when the sheet is read, then it holds one round for it.
- Given a loop lane, when its rounds are written, then a return its run state holds at a head is written from the run state alone and never again from the receipt the loop writes, and a return recorded by hand that the run state does not hold is a round on the same sheet, counted as a lower bound.
- Given a merge-group run failed and a re-run passed, when the sheet is read, then that failure is unattributed and enters no rate.
- Given a landed change that a later commit on the default branch reverts, when the sheet is read, then the revert is a possible escape and enters no rate, since a change can be reverted for a reason no review could catch.
- Given an issue captured after a change merged whose location names a line the change touched, and which was not filed from that change's own review, when the sheet is read, then it is a possible escape and enters no rate; where the line cannot be followed to the change, the link is shown as file-level.
- Given the forge could not be read for a change's CI runs, when its sheet is read, then its escapes are shown as unread, never as none.
- Given a span with eight read changes and four unread for one builder and review set, and three read for another, when the person asks for the summary, then each row shows its read and unread counts, its confirmed-escape share over the read changes with a Wilson interval, its median fix rounds over the lanes whose rounds are known, with that number beside it and a mark when it includes hand-run lower bounds, its findings by severity, and its disagreements within each role; rows are ordered by change count, most first; no row is ordered or ranked by rounds; and its coverage line says how many of the span's landings have a sheet and how many sheets have no landing.
- Given any summary, when it is shown, then one line says that rounds measure the reviewer as much as the builder and that only a controlled run compares builders.
- Given the same builder and review set over a span and the span of the same length before it, when the summary is shown, then the two spans' shares and intervals are shown side by side.
- Given two comparable rows (D4) whose intervals do not overlap, when the summary is shown, then it names the model-matrix run that would compare their review sets under control; and given two rows that are not comparable, such as a loop row and a hand-run row of one review set, then it names none.
- Given lanes in which a failed round moved a role up a tier, when the summary is shown, then those lanes are reported apart from lanes that kept their tiers.
- Given hand-run and loop lanes with the same builder and review set, when the summary is shown, then they are shown as separate rows, and a hand-run lane's full check is shown as unread.
- Given sheets exist for many changes, when abcd chooses a model or tier for a role, then nothing in that choice reads a sheet, and a test fails if a package that chooses models imports the package that reads sheets.
- Given sheets exist, when a change is committed, pushed or released, then no sheet is part of it.
- Given a worktree is removed, when the sheets are read, then every sheet written from it is still there.
- Given a loop lane in the human mode, whose records commit took no review round, when its landing is read, then its sheet joins that landing through the pull request that merged it.
- Given a hand-run branch name reused for a second change after the first landed, when the second change is reviewed, then its rounds open a new sheet and the first change's sheet is unchanged.
- Given a model-matrix trial run, when its lanes are reviewed, then no sheet is written, and none is counted among the sheets with no landing.
- Given a sheet older than 180 days, when the store is next written, then that sheet is pruned and the summary's coverage line counts the span it covered as without sheets.

## Decisions

- D1. The sheets live under abcd's home in a store keyed on the repository's root commit, as the worktree store is, never in a worktree's local tier or the repository: removing a worktree removes no sheet, and nothing is committed or published, because the sheets name the models and runners a person uses. Sheets are kept for 180 days and then pruned: long enough to compare two consecutive 90-day spans, counted from the day a sheet was last written, and bounded as other stores under abcd's home are (technical facilitator, 18 Dec 2026). Reversal: a later intent that publishes an aggregate states what it removes.
- D2. No automatic choice of model or tier reads the sheets: a learned router that picks lane models from tracked effectiveness was weighed and not adopted (itd-17, superseded by itd-2609221009495079 on the product thinker's ruling), and the ideate review found the signal confounded. A person may read the sheets when they set the review set (itd-2610240922461281, whose default is chosen from counted catches); that setting stays the person's act. The ban is held by a package seam with an import test, not by convention (technical facilitator, 18 Dec 2026). Advisory reversal flag: this narrows how itd-2610240922461281's counted catches may be used, to a person's reading. Reversal: a controlled model-matrix result showing that an automatic choice on these counts beats the person's would reopen it.
- D3. A round is one reviewed head and carries one cause: first review, fix of the last round's findings, re-review after merging the default branch, fix of a failed full check, fix of a failed CI run, records review, delta review, or unknown. A full round is one whose reviewers read the lane's own change; a records review and a delta review are not full rounds. The fix-round count is the number of rounds caused by a fix of the last round's findings; a fix of a failed full check or CI run is shown apart and is not in that count, as the loop's own preflight fix counts no fix round. The cause fix of a failed CI run is shown from the forge's runs when the sheet is read, over the cause stored at the round's close. Loop lanes write rounds from the run state as each round closes, which already tells these causes apart, and write each finding's disposition when that round's fix report is verified, before the next round opens. Hand-run lanes record through `abcd land`'s review recording: the act that writes the merge gate's receipt for a passing pair also writes that round to the sheet, and a failing return is recorded to the sheet alone, never read by the merge gate, which keeps reading the receipts alone. A hand-run author declares each reviewer's role and model and the round's cause; those values carry the status declared, and a hand-run round count is a lower bound. Recording is idempotent: the same return at the same head recorded twice is one round; a return a loop lane's run state holds is written from the run state alone, never again from the receipt the loop also writes, and a hand-recorded return the run state does not hold is a round on the same sheet, counted as a lower bound. The builder of a hand-run lane is read from its commits' Assisted-by trailer, or declared by the author, with its status. A failing return recorded through `abcd land` is kept on the sheet and the verb exits 1 naming the merge gate's refusal, where today it is refused with nothing written (advisory reversal flag) (technical facilitator, 18 Dec 2026). Reversal: a lane record that already holds every round may replace the recording as the source.
- D4. The summary's unit is the change, grouped by builder and review set: the builder is the lane's first writer model, and the review set is the sorted list of role and model, one entry per reviewer, of the lane's last full round before its records commit, and a change whose full rounds had different review sets is reported apart. A lane whose roles moved tier after a failed round is reported apart, and hand-run lanes are reported apart from loop lanes: a hand-run lane's reviewers are briefed after its checks passed and its failed preflights leave no record, so its full check is unread. Two rows are comparable when they have the same builder and the same lane kind, neither is reported apart for a tier move or for mixed review sets, and their review sets differ in the model of at least one code-review reviewer; only comparable rows are set against each other. A later failure is confirmed when a full check or a CI job failed on a head a full round passed, or on the records commit above it, and the lane's own commits between the failing head and the curing one changed a file the change had touched, leaving out what a merge of the default branch brought in: the rule needs only the run's conclusion and git, and is not tied to one language. It is unattributed when a re-run or a fix elsewhere cured it, when it is a merge-group run, or while nothing has cured it; a sheet whose lane was abandoned uncured is named in the count of sheets with no landing. It is possible when it is a later issue on a line or file the change touched, or a revert of the landing. The rate is the share of changes whose later checks were read that have a confirmed escape, with a Wilson score interval and its count at every size; no size is called enough to compare. Per-reviewer evidence is the count of disagreements within one role on the same head (one reviewer passed it, another reviewer of the same role raised a finding that was fixed in the change), never a per-reviewer escape rate, because reviewers of one head share every later judge (technical facilitator, 18 Dec 2026). Reversal: the classes, interval or grouping change only the summary.
- D5. A finding's severity is read as its reviewer gave it, and no review brief is changed to ask for more: from the bracketed tag in abcd's four words (critical, major, minor, nitpick) where a brief already asks for one, as the loop's review brief and `abcd land`'s review brief do, and otherwise from the finding's place in the return, a FIX FIRST finding reading as blocking and a NOTES finding as a note, the structural severity itd-81's binary verdicts set. A security tag is kept beside the severity, and an auditor's criterion not met is recorded at the criterion with the severity its return gives. Nothing is defaulted: a finding with neither a tag nor a place reads unknown (technical facilitator, 18 Dec 2026). Reversal: a brief that later asks for a tag is read through the same rule.
- D6. Time from build to merge is not in this intent: per-landing gate and queue time belong to itd-2611011325403127 and per-preflight waits to itd-2610262140595217 (technical facilitator, 18 Dec 2026). Reversal: either intent may take this record's rounds as a join key.
- D7. A sheet stores no reviewer text: a finding is its reviewer, round, location, severity and disposition, a reviewer's entry is its verdict, and a recorded return keeps only its digest, so the store carries nothing a return quoted from the code or a secret (technical facilitator, 18 Dec 2026). Reversal: a bounded, redacted title may be added with its own decision.
- D8. Overlap with itd-2611011325403127 (keep both): that draft reports what a landing cost; this intent reports how its review went. Both join to the same landing row, and neither writes the other's figures (technical facilitator, 18 Dec 2026). Reversal: if one is built first and the other's figures fit its row, the two may be bundled at planning.
- D9. A finding's disposition comes from the run state's fix report: applied is fixed in the change, rejected is left, struck by the judge is struck and leaves the severity counts, unknown or absent is unknown, and a finding that an issue filed during the change's review names is filed. A hand-run author declares it (technical facilitator, 18 Dec 2026). Reversal: a richer fix report may add values with a mapping.
- D10. Sheets and the summary are read through `abcd landings`, one sheet per landing row and a summary over a span, and the hand-run recording is part of `abcd land`'s review recording; no new top-level verb. CI runs are read from the forge when a sheet or summary is read and cached in the listing checkout's local tier with the landings listing's own forge cache, so `abcd landings` still writes nothing outside the local tier; a failed run that nothing has cured yet is not cached, and brief invariant 7's list of that verb's forge reads gains the CI-run read in the same change (technical facilitator, 18 Dec 2026). Reversal: a verb of its own if the landings surface grows too wide.

## Decomposition

Hand-run at filing on 18 Dec 2026 and again after each draft review (itd-84):

| Part | Type | Home |
| --- | --- | --- |
| A per-landing record of rounds, findings and later checks | capability | this intent |
| Recording every review round of a hand-run lane, the failing ones never read by the merge gate | capability | this intent (D3) |
| Sheets stay on the machine, never committed or published | stance | this intent's D1 (narrow to this record) |
| No automatic model choice reads the sheets | stance | this intent's D2, held by a package seam |
| Per-reviewer findings across rounds | capability | builds on itd-2610240922461281, which records them per round |
| Severity read as each review brief already gives it, no brief changed | plumbing | this intent's D5, under itd-81's binary verdicts |
| Time from build to merge | capability | itd-2611011325403127 and itd-2610262140595217 (D6) |
| Controlled comparison of review sets | capability | already itd-2610161733316518 |

Verdict: FILE-AS-IS. The person asked for the reframed idea to be filed as one draft intent on 18 Dec 2026.

Typed links: refines iss-2610140652230444 (this intent supplies the per-review-set record it asks for); builds on itd-2610240922461281, with D2's advisory reversal flag; D5 keeps itd-81's binary verdicts and changes no review brief; D3 carries one on `abcd land`'s review recording, which today writes nothing for a failing return.

## Open Questions

_None open: each question the draft raised is settled under Decisions._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the person expects a running record of fix rounds and findings for each change to show which builder and reviewer pairings do better; the ideate review expects it to show how often each review set passed a head that a later check on that same head failed, but not which builder is better. It is shown wrong if, for two comparable rows (the same builder and lane kind, review sets differing in a code reviewer's model) whose intervals in the record do not overlap, the review set the record shows caught out more often is not also caught out more often when the same review sets go through a controlled model-matrix run.
