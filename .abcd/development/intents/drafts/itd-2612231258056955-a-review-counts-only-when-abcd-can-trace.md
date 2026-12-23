---
id: itd-2612231258056955
slug: a-review-counts-only-when-abcd-can-trace
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2611031342011261, itd-2610150602547271]
severity: minor
impact: additive
related_adrs: [adr-2612231300046742, adr-2612181424594452, adr-2612161234535631]
origin: researcher-authored
production_mode: hand-written
refines: [iss-2612170911461216]
---

# A review counts only when abcd can trace it

## Press Release

> When abcd merges a change on its own, it now knows who reviewed it. Each review on record says which of abcd's reviewers gave it, which model ran, and how abcd knows: abcd started that reviewer itself, the coding host reported that it ran, or nothing shows that it ran at all. With the facilitator on auto, abcd merges only when at least two reviews are traced and none of those reviewers had been altered. A review that cannot be traced is still kept, but the change waits for a person, and abcd says which review is missing its reviewer and how to run it again. If a reviewer's instructions differ from the ones abcd shipped, abcd names the file.

> "I let abcd merge overnight, and what I need to know in the morning is that a reviewer really looked," said Dave, security engineer. "Now the ones it could not trace are sitting there waiting for me, with the reason."

## Why This Matters

With the facilitator on auto, two passing reviews are what lets a change merge with nobody reading it. Today abcd checks the wording of the two review files and the commit they name, and takes no account of who wrote them. In a lab on 23 Dec 2026 two files typed by hand, each saying that no reviewer ran, were recorded as a passing pair (`.abcd/development/research/notes/2026-12-23-traced-reviews-and-cited-records.md`). It is not only a hostile case: when a guard refuses a reviewer's own write, the session writes the file for it (iss-2612170911461216), and of 186 reviews recorded by hand on one account, 59 match no reviewer's session at all.

The same lab added a line to an installed reviewer's instructions. The reviewer received it and nothing said so.

The idea this comes from was to keep a hash of every agent and compare it before each run (`.abcd/development/research/ideas/488a0aa96ac5de805348635b27036addf15cddc2/2026-12-23-ideate-agents-cannot-be-spoofed.md`, dcn-2612231256562822). The review of that idea kept its aim and moved its target: a hash of the instructions says nothing about whether the reviewer wrote the verdict, and the verdict is what admits a change.

## What It Looks Like

A pair is recorded, and one of the two reviews has no reviewer behind it:

```
recorded 2 reviews of 4f1c2ab
  ruthless-reviewer   SHIP      reported by the host, claude-sonnet-5-6
  security-reviewer   APPROVE   not traced: no security-reviewer on this computer gave a verdict on 4f1c2ab
On auto this change waits for a person. To let it merge by itself, run abcd:security-reviewer on 4f1c2ab and record its return.
```

## What this adds to the records beside it

- itd-2612161234177016 (draft) makes abcd carry every role's instructions and record their digest per run, and has the sub-agent hook name a project file that takes a shipped role's name. This intent does not repeat either. It adds the link from a verdict to the run that gave it, and makes the merge gate read that link. Its table of digests is the smaller piece that draft can later replace with the text itself.
- dcn-2612170910000611 directs that reviews move to one verb run through abcd's runner, which writes the receipt itself (iss-235). When that verb exists its reviews are recorded here as started by abcd. Until then, and for sessions that dispatch a reviewer themselves, the host's report is the evidence.
- itd-2612181318193433 keeps a history of review rounds and never decides a merge. This intent changes the receipt the gate reads and leaves the history alone.
- adr-2612181424594452 (proposed) lets only abcd's review roles give the verdict the gates read. This intent is how the gate can tell.

## SOTA

The state-of-the-art check is the public ideate verdict above. Signed build provenance (SLSA, Sigstore) is mature and binds an artefact to the process that made it; no published scheme binds a language-model reviewer's verdict to its run, and formats for signing agent definitions are still emerging. The alternatives weighed were a file-integrity baseline in the home folder, which the same account could rewrite, and signing each verdict with a key the session could also read. The intent takes path 2: abcd's own record of the run now, with each review's source as a field, so a signed statement from a host or a runner can fill it later.

## Mechanism

We expect a traced review to show that a reviewer really ran, because the host tells abcd which agent finished and hands over its transcript, and that report is made by the host and not by the session that wants to merge. The lab found the evidence already there: 112 of 114 reviews the loop recorded match a session of the right role that wrote the same verdict on the same commit. The claim is wrong if, over the first 40 reviews by abcd's own reviewer roles recorded by hand once this ships, more than 2 read as not traced although the reviewer did run: the gate would then be stopping honest work.

## Scope Conditions

- One account on one computer: the host's report and the receipt are both kept there, so a review made under another account or on another computer reads as not traced.
- A coding host that tells abcd when a sub-agent finishes and hands over its transcript, as Claude Code does. On a host that does not, only reviewers abcd starts itself are traced.
- Changes landed through abcd's own merge gate. A change merged by other means is outside the claim.
- Mistakes, shortcuts and altered files, not an attacker on the same account: a program running as the person can write whatever abcd can. That is held by the operating-system sandbox (itd-2610161621364075) and by reading a reviewer's instructions from the merge base (adr-2612161234535631), and abcd's words claim no more.

## Acceptance Criteria

_Criteria written by the technical facilitator on auto, on the product thinker's request of 23 Dec 2026 to plan this intent thoroughly; the product thinker has not confirmed them one by one._

- **Given** a change to a shipped role file with the table of digests not regenerated, **when** abcd's own checks run, **then** they fail naming the file and the command that regenerates the table.
- **Given** an installed plugin of the binary's own version whose reviewer file was altered, **when** abcd starts that reviewer itself, **then** nothing starts, and the refusal names the file and how to restore it.
- **Given** a plugin of another version than the binary, or a source checkout, **when** abcd starts a reviewer itself, **then** the reviewer runs and its review reads "instructions not compared", with the reason.
- **Given** a session that dispatches `abcd:ruthless-reviewer` or `abcd:security-reviewer`, **when** that agent finishes, **then** abcd keeps one record of it: the session, the agent, the role, the model the host reported, whether the role file matched, and for each commit it judged its latest verdict, and none of its words.
- **Given** a session that dispatches a bare `ruthless-reviewer`, a general-purpose agent, or a project's own agent, **when** it finishes, **then** no record of a shipped reviewer is kept for it.
- **Given** a transcript that cannot be read, or a record that cannot be written, **when** the reviewer finishes, **then** the reviewer and its session are not held up, and a review recorded from it reads as not traced with that reason.
- **Given** two returns whose role, commit and verdict each match a different reviewer's record, **when** they are recorded with `abcd land`, **then** the receipt gives for each its role, its model and that the host reported it.
- **Given** a return that matches no reviewer's record, **when** it is recorded, **then** it is kept as not traced, and the output says why and names the reviewer to run.
- **Given** a reviewer whose latest verdict on a commit was FIX FIRST and a return giving the verdict SHIP, **when** the return is recorded, **then** it reads as not traced, naming both verdicts.
- **Given** one reviewer's run and two returns written from it, **when** both are recorded, **then** one is traced and the other is not.
- **Given** a build or drain lane whose reviewers abcd started through a runner, **when** its receipt is written, **then** each review reads as started by abcd; and **given** a lane whose reviewers the host ran, **then** each reads as reported by the host on the same evidence as a review recorded by hand.
- **Given** the facilitator on auto and a receipt with at least two traced, passing reviews by reviewers whose files matched or were not compared, **when** the merge gate judges the change, **then** it arms the merge as it does today.
- **Given** the facilitator on auto and a receipt with fewer than two such reviews, a reviewer whose file was altered not counting, **when** the merge gate judges the change, **then** it arms nothing, names each review that does not count and why, and an approval of that commit by a person lets it merge.
- **Given** the facilitator on human, **when** the merge gate judges a change, **then** its answer is the same as before this intent, and the receipt's sources are shown beside it.
- **Given** a review of a small later change that rests on an earlier full pair, **when** either receipt holds an untraced review, **then** the gate treats the whole as it treats an untraced pair.
- **Given** a receipt written before this intent, **when** the gate reads it on auto, **then** it arms nothing and says to record the pair again.
- **Given** any output, page or pull request that states where a review came from, **when** the host reported it, **then** it says "reported by the host" and never that the review is proven, verified or secure.

## Decisions

- D1. The table of expected digests is part of the binary, generated from the shipped role files and held by a check, as the embedded release digests are. No hash is kept in the home folder: the account that can alter a role file can alter a hash beside it, and the binary is already attested. No hash is fetched before a run: it would ask the same publisher twice and fail offline. (Technical facilitator, 23 Dec 2026, dcn-2612231300033902.) Reversal: carrying the role text itself in the binary (itd-2612161234177016) replaces the comparison on abcd's own launches.
- D2. Only the plugin-qualified name counts as a shipped reviewer, because a project file can take the bare name and cannot take the qualified one (lab, one session per form).
- D3. The host's reports live in a small store of their own beside the launch ledger, under the same retention, and not in the ledger, whose rows are launches abcd made and are counted as such. A record holds no reviewer text.
- D4. A return is matched on role, commit and verdict, reading everything the reviewer wrote and keeping its latest verdict per commit. The final message alone would have missed 49 of 114 honest loop reviews. A match on the return's exact bytes was set aside: sessions add a first line or a note, and the gate would refuse honest pairs.
- D5. An untraced review is recorded, not refused. The receipt then says what is true, and only the merge without a person depends on it. Refusing would push people to stop recording.
- D6. The gate changes on auto only. In human mode a person's approval already admits the change. (Technical facilitator, 23 Dec 2026, dcn-2612231300033902; the rule itself is adr-2612231300046742, proposed.) Reversal: one condition in the merge gate; receipts keep their sources either way.
- D7. "Not compared" counts and "altered" does not. A source checkout and a version in between never match a release's digest, and holding every change there would stop this repository's own work; the word stays on the receipt so a person can see it.

## Decomposition

| Part of the idea | Where it goes |
|---|---|
| A review is traced to the reviewer that gave it, and the merge gate reads that | this intent |
| Only a traced review lets a change merge with nobody present | adr-2612231300046742 (proposed); a brief invariant once accepted |
| Which file holds the digests, and which store the reports | the brief's internals chapter, with the steps that build them |
| Hashes in a home folder; a live fetch from GitHub | rejected (D1) |
| Agents on the same account cannot forge anything | not claimed; itd-2610161621364075 and adr-2612161234535631 |

## Open Questions

_None._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: a merge with nobody present should rest on a review abcd can trace, and the lab shows the evidence is already there
