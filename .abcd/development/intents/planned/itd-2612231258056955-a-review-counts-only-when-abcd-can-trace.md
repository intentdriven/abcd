---
id: itd-2612231258056955
slug: a-review-counts-only-when-abcd-can-trace
spec_id: spc-2612231439181841
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2611031342011261, itd-2610150602547271, itd-2609090559376002]
related_intents: [itd-2612161234177016, itd-2612181318193433, itd-2612161516007424, itd-2612181424589163]
severity: minor
impact: breaking
related_adrs: [adr-2612231300046742, adr-2612181424594452, adr-2612161234535631]
origin: researcher-authored
production_mode: hand-written
refines: [iss-2612170911461216]
---

# A review counts only when abcd can trace it

## Press Release

> When abcd merges a change on its own, it now knows who reviewed it. Each review on record says which of abcd's reviewers gave it, which model ran, and how abcd knows: abcd started that reviewer itself, the coding host reported that it ran, or nothing shows that it ran at all. With the facilitator on auto, abcd arms a merge only when at least two reviews are traced and none of those reviewers was found altered. A review that cannot be traced is still kept, but abcd does not merge the change by itself: it says which review has no reviewer behind it, and the change lands once that review is run, or when a person merges it. If a reviewer's instructions differ from the ones abcd shipped, abcd names the file.

> "I let abcd merge overnight, and what I need to know in the morning is that a reviewer really looked," said Dave, security engineer. "Now the ones it could not trace are sitting there waiting, with the reason."

## Why This Matters

With the facilitator on auto, two passing reviews are what lets a change merge with nobody reading it. Today abcd checks the wording of the two review files and the commit they name, and takes no account of who wrote them. In a lab on 23 Dec 2026 two files typed by hand, each saying that no reviewer ran, were recorded as a passing pair (`.abcd/development/research/notes/2026-12-23-traced-reviews-and-cited-records.md`). It is not only a hostile case: when a guard refuses a reviewer's own write, the session writes the file for it (iss-2612170911461216), and of 186 reviews recorded by hand on one account, 59 match no reviewer's session at all and 46 were given by a general-purpose agent. Those 105 would not have counted under this intent; most of them would have been run again as one of abcd's own reviewers.

The same lab added a line to an installed reviewer's instructions. The reviewer received it and nothing said so.

The idea this comes from was to keep a hash of every agent and compare it before each run (`.abcd/development/research/ideas/488a0aa96ac5de805348635b27036addf15cddc2/2026-12-23-ideate-agents-cannot-be-spoofed.md`, dcn-2612231256562822). The review of that idea kept its aim and moved its target: a hash of the instructions says nothing about whether the reviewer wrote the verdict, and the verdict is what admits a change.

## What It Looks Like

A pair is recorded, and one of the two reviews has no reviewer behind it:

```
recorded 2 reviews of 4f1c2ab
  SHIP      ruthless-reviewer, claude-sonnet-5-6, reported by the host
  APPROVE   not traced: no reviewer of abcd's on this computer gave APPROVE on 4f1c2ab
abcd will not merge this by itself. Run abcd:security-reviewer on 4f1c2ab and record its return.
A person can also merge it on the pull request's page.
```

## What this adds to the records beside it

- itd-2612161234177016 (draft) makes abcd carry every role's instructions, hand them to each launch, record their digest per run and check the host's copy against them. This intent keeps both: it adds the link from a verdict to the run that gave it, and the merge gate that reads the link. Its table of digests is a stand-in for the text that draft carries, and gives way to it. Telling a session at the dispatch that a role file differs stays with that draft; here it is said when the return is recorded.
- itd-2610150602547271 (shipped) gives the merge gate its table. This intent changes one row of it, the one for auto, from a receipt that names the commit to a receipt that names it with at least two reviews that count. The land chapter of the brief changes with it.
- itd-2609090559376002 (shipped) keeps the transcript of every finished sub-agent through the host's stop event, and records as unverified whether that event comes before the transcript is complete. This intent uses the same event and meets the doubt with a second reading (D4).
- dcn-2612170910000611 directs that reviews move to one verb run through abcd's runner, which writes the receipt itself (iss-235). When that verb exists its reviews are recorded here as started by abcd.
- itd-2612181318193433 (planned) keeps a history of review rounds from what the author declares, and never decides a merge. The receipt and the history stay apart: what this intent traces is not written into the history.
- itd-2612161516007424 (draft) puts the reviewing models on the pull request; it can read each review's model from the receipt this intent writes. itd-2612181424589163 (draft) records where a finding came from when the host reviews too; that is a finding's source, and this is a review's trace, so they are two fields with two names.
- adr-2612181424594452 (proposed) would let only abcd's review roles give the verdict the gates read. This intent is how the gate can tell.

## SOTA

The state-of-the-art check is the public ideate verdict above. Signed build provenance (SLSA, Sigstore) is mature and binds an artefact to the process that made it; no published scheme binds a language-model reviewer's verdict to its run, and formats for signing agent definitions are still emerging. The alternatives weighed were a file-integrity baseline in the home folder, which the same account could rewrite, and signing each verdict with a key the session could also read. Of the three paths prn-sota-per-intent names, the intent takes the second: abcd's own record of the run now, with each review's source as a field, so a signed statement from a host or a runner can fill it later.

## Mechanism

We expect a traced review to show that a reviewer really ran, because the host tells abcd which agent finished and where its transcript is, and in ordinary use the session that wants to merge does not make that report. It could: a program on the same account can call the hook or write the store, which the guard refuses as a mistake and nothing prevents, as the scope conditions say. For reviews the loop recorded, the lab found the evidence already there: 112 of 114 match a session of the right role that wrote the same verdict on the same commit, read from finished transcripts. The claim is wrong if, over the first 40 reviews by abcd's own reviewer roles recorded by hand once this ships, more than 2 read as not traced although the reviewer did run: the gate would then be stopping honest work.

## Scope Conditions

- One account on one computer: the host's report and the receipt are both kept there, so a review made under another account or on another computer reads as not traced, and a refusal by the loop's reviewers there is not seen here. <!-- cond: cond-2612231439183889 -->
- A coding host that tells abcd when a sub-agent finishes and where its transcript is, as Claude Code does. On a host that does not, only reviewers abcd starts itself are traced. <!-- cond: cond-2612231439183171 -->
- Changes landed through abcd's own merge gate. On auto a session may still type the forge's own merge command, which abcd's guard allows; that way past is outside the claim and is worked as iss-2612231347466028 (dcn-2612231354318404). <!-- cond: cond-2612231439181065 -->
- Mistakes, shortcuts and altered files, not an attacker on the same account: a program running as the person can write whatever abcd can, and nothing holds that today. For agents abcd launches the planned sandbox will (itd-2610161621364075); for a session's own sub-agents no record does. So "reported by the host" says how abcd learned of a review, not that nothing else could have written it. <!-- cond: cond-2612231439185302 -->
- A trace shows that a reviewer gave that verdict on that commit. It does not show how well, or how much of the change, the reviewer read, what the session that started it told it, or how many reviewers a session asked by hand before one passed; only a refusal by the loop's own reviewers is kept, and only one whose verdict the loop takes in: a return it refuses for its form, one cut short, and one that stood unread when its lane was restarted, discarded or handed back leave none. Two passing runs of one role on one model count as two, as they do today: the gate does not ask for one of each role. The gate answers when it is asked, so a merge armed before a reviewer of the loop refused the commit is not taken back by the refusal. <!-- cond: cond-2612231439187514 -->
- Whether a reviewer was altered is judged from its file as abcd finds it when the reviewer finishes, not from the text the host loaded, and only where the installed plugin is the binary's own version. Otherwise the review reads as not compared, and counts. <!-- cond: cond-2612231440411427 -->
- The rule starts once the installed plugin's hooks keep reviewers' runs. Until then the gate judges as it did before, but for a review that fails, and says so. That exception holds only where abcd can read which plugin is installed and that it is an older release. <!-- cond: cond-2612231440416860 -->

## Acceptance Criteria

_Criteria written by the technical facilitator on auto, on the product thinker's request of 23 Dec 2026 to plan this intent thoroughly, and corrected the same day after three plan reviews; the product thinker has not confirmed them one by one._

**The reviewer's instructions**

- **Given** a change to a shipped role file with the table of digests not regenerated, **when** abcd's own checks run, **then** they fail naming the file and the command that regenerates the table.
- **Given** an installed plugin of the binary's own version whose reviewer file was altered, **when** abcd itself reads that file to send it to a reviewer, **then** nothing is sent, and the refusal names the file and how to restore it.
- **Given** the same altered file, **when** a session has dispatched that reviewer and records its return, **then** the review reads as altered, and the output names the file and how to restore it, unless the run of an unaltered reviewer fits the return as well.
- **Given** a plugin of another version than the binary, or a source checkout, **when** a shipped reviewer runs, **then** its review reads "instructions not compared", with the reason.
- **Given** a reviewer whose step abcd sent to a provider itself, **when** its review is recorded, **then** it reads as started by abcd, with whether the role file abcd sent matched.
- **Given** a reviewer started through a runner, which is handed no role file, **when** its review is recorded, **then** it reads "started by abcd, no role file handed over", and never that its instructions matched.

**The record of a run**

- **Given** a session that dispatches `abcd:ruthless-reviewer` or `abcd:security-reviewer`, **when** that agent finishes, **then** abcd keeps one record of it: the session, the agent, the role, the model its transcript names or "unknown", whether the role file matched, where the host said the transcript is, and for each commit it judged its latest verdict and whether that was on the whole change or on a later small one; and none of its words.
- **Given** a reviewer that states its verdict for one commit and mentions or quotes another in the same text, **when** its run is kept, **then** only the commit its one verdict heading names has a verdict, by the same reading a recorded return gets (dcn-2612231705577334).
- **Given** a stop report whose transcript lies outside the host's own project folder, or has no side file beside it naming the same agent type, **when** the hook reads it, **then** no reviewer's run is kept, and one line on the hook's output says why.
- **Given** a session, **when** it types the hook that reports a finished agent, or by a shell line or a file tool writes in the store of reviewers' runs or the store of refusals, removes or moves anything in either, a file or a folder, or removes or moves the store's own folder or one above it, **then** abcd's guard refuses it and says that the host makes that report, or that the loop keeps refusals (dcn-2612231758262671).
- **Given** a session that dispatches a bare `ruthless-reviewer`, a general-purpose agent, or a project's own agent, **when** it finishes, **then** no record of a shipped reviewer is kept for it.
- **Given** a transcript that cannot be read when the reviewer finishes, **when** the reviewer stops, **then** neither it nor its session is held up, and its record says that nothing was read.
- **Given** a store that cannot be written, **when** the reviewer stops, **then** neither it nor its session is held up, and one line on the hook's output says that no record was kept.
- **Given** a reviewer that finished after the commit a return names was made, and whose record has no verdict for that commit or says the transcript may have been incomplete, **when** the return matches no record, **then** abcd reads the transcripts of such reviewers once more before it answers, at most the five latest.

**Recording a review**

- **Given** two returns recorded with no declaration beside them, whose commits and verdicts match two reviewers' records, **when** they are recorded with `abcd land`, **then** the receipt gives each its role and model from the record and says that the host reported it.
- **Given** a return declared as one role and a record of another, **when** it is recorded, **then** it is matched only to a record of the declared role; and where the declared model differs from the record's, the receipt keeps the record's and the output says so.
- **Given** a return that matches no record, **when** it is recorded, **then** it is kept as not traced, and the output names its verdict, the commit and the reviewers that could be run.
- **Given** a return that matches no record in a session that has kept no reviewer's run, **when** it is recorded, **then** the output adds that a session begun before the plugin was updated keeps none, and that restarting it and running the reviewer again does.
- **Given** a reviewer whose latest verdict on a commit was FIX FIRST and a return giving the verdict SHIP, **when** the return is recorded, **then** it reads as not traced, naming both verdicts.
- **Given** a reviewer who judged only a later small change and a return that claims the whole change, **when** the return is recorded, **then** it reads as not traced, saying what the reviewer judged.
- **Given** one reviewer's run and two different returns that match it, **when** both are recorded in one receipt, **then** the first is traced and the second is not.
- **Given** a return already recorded and traced, **when** the same text is recorded again for the same commit, **then** it stays traced.
- **Given** a lane whose reviewers abcd started through a runner, **when** its receipt is written, **then** each review reads as started by abcd.
- **Given** a branch that `abcd land review` had a provider review, **when** its return is recorded, **then** it reads as started by abcd, naming the provider and the model, with no role file handed over; and a return that only carries such a header, with no record of the call, reads as not traced.
- **Given** a lane whose reviewers the host ran, **when** its receipt is written, **then** each is matched against the host's reports as a review recorded by hand is.

**The merge gate**

- **Given** auto and a receipt with at least two passing reviews that are traced and not altered, **when** the gate judges the change, **then** it arms the merge as it does today, however many other passing reviews the receipt holds that do not count, unless a review of that commit fails, as the next criteria say.
- **Given** a round of the loop in which the code reviewer or the security reviewer does not pass a commit, **when** the loop takes that review in, **then** abcd keeps the refusal for the commit, pushed or not, whatever the facilitator's mode and whether or not the round ever closes, where every checkout on the computer reads it, whatever history its branch holds and a shallow one too, and removing a worktree does not delete it; the refusal keeps the full names of the commit's parents, so it can still be placed once git has dropped the commit itself (dcn-2612231705571117, dcn-2612231758262671, dcn-2612231855599856).
- **Given** auto and a commit that holds such a refusal, or an entry that does not pass in its receipt in any worktree the gate reads, **when** the gate judges the change from any checkout, **then** it arms nothing, whatever else counts, and names the review, its verdict and the way on: a new commit with its own reviews, or a person merging on the forge's page.
- **Given** a commit that holds a refusal, **when** a passing pair or a review of a later small change is recorded by hand for it, **then** the output says that the gate stays shut and why, and the refusal stands; and on auto the gate does not let a later small change rest on that commit.
- **Given** a commit that holds a refusal, **when** a later round of the loop on the same commit ends with its code and security reviews all passing, every one of them traced, unaltered and resting on a reviewer's run that started after the refusal was written, **then** the refusal is gone; and **when** any of them is not traced, is altered, or rests on a run that started before it or whose start is not known, an earlier pass handed in again among them, **then** the refusal stands and the round's outcome says so (dcn-2612231758262671).
- **Given** a refusal that is there and cannot be read, **when** the gate judges the change on auto, **then** it arms nothing and names the file.
- **Given** a receipt for a later small change and the loop's own pair for the same commit, **when** the loop writes its receipt, **then** the two are not joined: the receipt holds the loop's pair alone, and the other is kept aside.
- **Given** two reviews of one commit that abcd had a provider make on one model, **when** they are recorded as a pair, with or without the header each return carried, **then** the pair is refused as one reviewer twice.
- **Given** auto and a receipt with fewer than two passing reviews that are traced and not altered, **when** the gate judges the change, **then** it arms nothing, names each review that does not count and why, and says that the change lands once the missing review is recorded or a person merges it on the forge's page.
- **Given** a review of a later small change resting on an earlier full pair, **when** the gate judges it on auto, **then** each of the two receipts must hold two reviews that count.
- **Given** a receipt written before this intent, **when** the gate reads it on auto, **then** it arms nothing and says to record the pair again, or to run the reviewers again where no run of theirs was kept; and where the installed plugin is an older one whose hooks keep no runs, it says only to record the pair again. A review that fails is judged first, then the age of the receipt, then the installed plugin.
- **Given** an installed plugin that abcd reads whole, of a release no newer than the last one whose hooks keep no reviewers' runs, and whose files do not say that they do, **when** the gate judges a change on auto and the receipt is not an older one, **then** it judges as before this intent but for a review that fails, and its note says that reviews are not traced yet and that updating the plugin starts it.
- **Given** host records of installed plugins that cannot be read, installs of abcd of different releases, or a newer release whose files lack that line, **when** the gate judges a change on auto, **then** the rule holds, and the note says which of these it found and how to repair it.
- **Given** a computer with no plugin installed, **when** the gate judges a change on auto, **then** a review counts only where abcd started the reviewer itself.
- **Given** the facilitator on human, **when** the gate judges a change, **then** its answer is the same as before this intent.
- **Given** the output of `abcd land`, the gate's note on a pull request or a review receipt that states where a review came from, **when** the host reported it, **then** it says "reported by the host" and never that the review is proven, verified or secure.

## Decisions

All were made by the technical facilitator on auto on 23 Dec 2026 while planning; the plan is where the product thinker can change them.

- D1. The table of expected digests is part of the binary, generated from the shipped role files and held by a check. No hash is kept in the home folder: the account that can alter a role file can alter a hash beside it, and the binary is already attested. No hash is fetched before a run: it would ask the same publisher twice and fail offline (dcn-2612231300033902). Reversal: the role text carried by the binary (itd-2612161234177016) replaces the comparison on abcd's own launches.
- D2. Only the plugin-qualified name counts as a shipped reviewer, because a project file can take the bare name and cannot take the qualified one (lab, one session per form). Reversal: one condition in the stop hook.
- D3. The records of reviewers' runs live in a small store of their own beside the launch ledger, under the same retention, and not in the ledger, whose rows are launches abcd made and are counted as such. A record holds no reviewer text. Its reading is of the transcript the host points to, not of abcd's transcript store, so invariant 15's list of that store's consumers is unchanged. Reversal: the store is disposable; without it every host-run review reads as not traced.
- D4. A return is matched on commit and verdict, and on the role where one is declared; role and model come from the record (dcn-2612231326173151). Everything the reviewer wrote is read and its latest verdict per commit kept, since the final message alone traces 65 of the 114 loop reviews. The transcript is read a second time when the return is recorded and the record has no verdict for it, since the stop event may come before the last line is written. A match on the return's exact bytes was set aside: sessions add a first line or a note, and the gate would refuse honest pairs.
- D5. An untraced review is recorded, not refused. The receipt then says what is true, and only the merge abcd arms by itself depends on it. Reversal: refuse at recording.
- D6. Only the auto row of the gate's table changes, and auto gains no approval path (dcn-2612231326182295): the way out is to run the review, or for a person to merge on the forge. In human mode an approval already admits the change. The rule itself is adr-2612231300046742, proposed.
- D7. "Not compared" counts and "altered" does not. A source checkout and a version in between never match a release's digest, and holding every change there would stop this repository's own work; the word stays on the receipt so a person can see it. A reviewer started through a runner counts, with its own words (dcn-2612231326190398). Reversal: one condition in the gate.
- D8. The gate waits for the hook: while the installed plugin is a release whose hooks keep no runs, it judges as before but for a review that fails, and says so (dcn-2612231354308709). The hooks run the installed release, so a gate that arrived first would stop every landing, the release's own included. The exception reads the installed plugin's own files, so it ends when the plugin is updated and never applies where there is none; it rests on a release read whole and known to be older, never on the missing line alone (dcn-2612231705577334).
- D9. This is the bridge, not the end. When the review verb of iss-235 exists and sessions are steered to it, whether a review the host reported still counts goes back to the product thinker.
- D10. The build ships as breaking, and the update names what to do with a receipt written before it (dcn-2612231439557594).
- D11. One run stands behind one return within a receipt and not across recordings, and an altered reviewer's file is not sent, for reviewers only (dcn-2612231439576576).
- D12. A review abcd had a provider make through `abcd land review` counts as started by abcd, from a record of the call and never from the header in the return (dcn-2612231446065138).
- D13. A failing review shuts the gate whatever else counts, the loop's own is kept for the commit in abcd's home, readable from every checkout, and receipts of two kinds are never joined (dcn-2612231705571117). It is kept at the moment the loop takes in the failing return, cleared only by a later round whose reviews are traced to runs that started after it, kept by the commit's name alone, and guarded as the store of runs is (dcn-2612231758262671).
- D14. A verdict is tied to a commit by the reading a recorded return gets, a run is kept only from the host's own project folder, and the guard refuses a session that writes the report itself, as a stop for mistakes (dcn-2612231705577334).

## Decomposition

| Part of the idea | Type | Home |
|---|---|---|
| A review is traced to the reviewer that gave it, and the merge gate reads that | capability | this intent |
| Only a traced review lets a change merge with nobody present | trust rule | adr-2612231300046742 (proposed); a brief invariant once accepted |
| Which file holds the digests, and which store the records | plumbing | the brief's internals chapter, with the steps that build them |
| Hashes in a home folder; a live fetch from GitHub | alternative | rejected (D1) |
| Agents on the same account cannot forge anything | capability | not claimed; for launched agents itd-2610161621364075 |

Outcome: SPLIT. Typed links: refines iss-2612170911461216; builds on itd-2611031342011261, itd-2610150602547271 and itd-2609090559376002; keeps both with itd-2612161234177016, itd-2612181318193433, itd-2612161516007424 and itd-2612181424589163. No reversal.

## Open Questions

_None._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: a merge with nobody present should rest on a review abcd can trace, and for reviews the loop recorded the lab traced 112 of 114
