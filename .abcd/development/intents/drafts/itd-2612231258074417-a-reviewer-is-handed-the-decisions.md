---
id: itd-2612231258074417
slug: a-reviewer-is-handed-the-decisions
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2610240922461281]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A reviewer is handed the decisions behind the code

## Press Release

> abcd now tells a reviewer which decisions a change touches. Code written with abcd says beside it which decision, intent or issue it rests on. When a change is reviewed, abcd collects the ones cited in and around the changed lines and puts them at the top of the reviewer's brief: what each one is, whether it still holds, and where to read it. The reviewer checks the change against them, and a change that quietly breaks an earlier decision comes back with that decision named. When a decision has been replaced, abcd lists the one that replaced it, and its checks point at the code that still leans on the old one. Comments stay where they are.

> "The code looked fine. It just did the one thing we had decided in November never to do," said Bob, staff engineer. "The reviewer quoted the decision back at me."

## Why This Matters

A reviewer reads a change and the code around it, and seldom the reason the code is as it is. In abcd's own repository 81% of production files cite a record, and over 3,329 past reviews the middle reviewer met 9 to 15 cited records its brief had not named and looked up none (`.abcd/development/research/ideas/488a0aa96ac5de805348635b27036addf15cddc2/2026-12-23-ideate-records-beside-code-comments.md`, dcn-2612231256582262).

A trial on 23 Dec 2026 shows what that costs (`.abcd/development/research/notes/2026-12-23-traced-reviews-and-cited-records.md`). Six changes each broke a decision cited in the file they changed. Reviewers given only the change found none of the six, and passed two outright. Reviewers given the cited records found all six, still found the unrelated defects, and raised nothing on the sound changes. Each was run once on planted cases, so the direction is clear and the size is not.

The idea this comes from was to replace comments with references. Its review kept the link and dropped the replacement: a comment is read where it stands, a bare id is not, and most comments have no record to point at.

## What It Looks Like

The top of a reviewer's brief:

```
## Decisions this change touches

Read these before the diff. The change must hold to them. That the code cites one is no reason to pass it.

Cited in the changed lines
- dcn-2612070904135095  a job's log is read only once its trend is flagged   .abcd/work/decisions/dcn-2612070904135095-....md
Cited around them
- adr-2609021016286571  the scope operand is withdrawn (replaces adr-58, which the code cites)   .abcd/development/decisions/adrs/....md
- iss-2611281550014412  resolved   the checklist note names a field no command writes   .abcd/work/issues/resolved/....md

3 of 3 listed.
```

## SOTA

The state-of-the-art check is the public ideate verdict above. Giving a reviewing model the issue behind a change is known to help: one study raised average precision from 31.51 to 50.26. An assurance that code is correct is known to harm: one model's detection fell from 97.2% to 3.6%. Requirement-tracing tools that check annotations against a requirements file exist and are mature for regulated work, and need every requirement declared to them; itd-84 keeps them out of scope. The intent takes path 2: a small native reader over the ids already in the code, in one package both brief writers call, so another source of links can be added behind it.

## Mechanism

We expect reviewers to catch more broken decisions because the list reaches them without anyone having to go looking: past reviewers followed almost none of the ids they met, and in the trial every reviewer handed the records opened them. The claim is wrong if either of these holds after it ships: over the first 30 lanes whose brief lists at least one record, fewer than half the code reviewers open any listed record; or, on the trial's six breaches run again with abcd's own list in place of the hand-made one, reviewers name fewer than five.

## Scope Conditions

- Repositories that keep abcd's records and cite them by id in their code. With no citations the brief says so and nothing else changes.
- Reviews whose brief abcd writes: the build and drain lanes, and the brief `abcd land` prints for a review run by hand.
- Text files git can diff. "Around" the changed lines means the function or block git shows with them, which it finds for the languages it knows and approximates for others.
- A decision nobody cited near the code is not found by this; that is a limit, not a defect.

## Acceptance Criteria

_Criteria written by the technical facilitator on auto, on the product thinker's request of 23 Dec 2026 to plan this intent thoroughly; the product thinker has not confirmed them one by one._

- **Given** a lane whose changed lines cite one record and whose surrounding function cites another, **when** abcd writes the brief of a code or security reviewer, **then** the brief lists both, the one in the changed lines first, each with its id, title, state and path in the lane's worktree.
- **Given** a line the change deletes that cites a record, **when** the brief is written, **then** that record is listed among those cited in the changed lines.
- **Given** a branch reviewed by hand, **when** a person asks `abcd land` for its review brief, **then** the same list stands before the return the reviewer fills in, and the return's own first line and verdict form are unchanged.
- **Given** a change with nothing cited in or around it, **when** the brief is written, **then** it says that no record is cited there.
- **Given** more than 40 records cited, **when** the brief is written, **then** it lists 40, the changed lines' first and then the nearest, and says how many it left out and the command that lists them all.
- **Given** a cited record that has been superseded, **when** the brief is written, **then** the record that now holds is listed, naming the one the code cites; and **given** a chain of successors, **then** the last one is listed.
- **Given** a cited id that names no record, **when** the brief is written, **then** it is listed as naming none, and the brief is still written.
- **Given** a change that edits a record its own code cites, **when** the brief is written, **then** that record is marked as edited by this change, with the commit that holds its earlier text.
- **Given** a listed record, **when** the brief is written, **then** abcd gives its title and state as the record holds them and no summary of its own.
- **Given** the code and security reviewers' instructions, **when** a reviewer reads them, **then** they say that a listed record is something the change must meet, that a finding of a broken one names its id, that a citation or a comment's assurance is never a reason to pass, and that code which contradicts a record in force is a finding even when the change says why.
- **Given** production code that cites a superseded record and does not name the record that replaced it on that line or the lines of the same comment, **when** the repository's record checks run with this rule on, **then** they report the file, the line, the id and its successor.
- **Given** production or test code that cites an id naming no record, **when** the same checks run, **then** they report it, unless its line carries the marker that already exempts an example or a forward reference in prose.
- **Given** abcd's own repository, **when** the rule is switched on there, **then** it reports nothing: each stale citation known on 23 Dec 2026 has been corrected, or its comment names the successor.
- **Given** a repository that has not switched the rule on, **when** its checks run, **then** nothing about them changes.
- **Given** an implementer's brief, **when** abcd writes it, **then** it asks that a comment resting on a record says in one sentence what must hold and cites the id, and that a test proving a criterion or a fixed issue names it.
- **Given** the six planted breaches of the trial, **when** a reviewer is given each with the list abcd now writes, **then** the result is recorded beside the trial's, whichever way it falls.

## Decisions

- D1. The brief lists records with their paths and does not summarise them. In the trial the whole records did as well as whole records with extracts, and an extract cut by machine kept the broken rule in only 3 of 6. (Technical facilitator, 23 Dec 2026, dcn-2612231300037055.) Reversal: a trial arm holding extracts alone that does as well.
- D2. Order and a cap of 40 stand in for a word limit. A typical change has 12.5 records in or on the code it touches, so the cap is reached rarely, and the reviewer is told when it is.
- D3. The records are read in the lane's own tree, and a record the change edits is marked. A change may rightly replace a decision; it may not do so unseen.
- D4. "Around" is git's own function context, not a parser for each language, so it works in any repository abcd manages.
- D5. The check reports superseded and missing records only, not resolved, shipped or declined ones: code cites those rightly as history. A wider rule over prose was measured at three-quarters false alarms (iss-2609091820182387).
- D6. The check is off until a repository switches it on, and abcd's own switches it on with its stale citations corrected first, so no list of tolerated faults is needed.
- D7. The writing convention goes in the implementer's brief and not in the rules sent at every prompt, which have almost no room left (iss-2612091915563299).
- D8. Tests name what they prove, as an addition. They are not the only link, because a reviewer of production code may not open them, and abcd does not claim to know that a test proves what it names.

## Decomposition

| Part of the idea | Where it goes |
|---|---|
| The reviewer is handed the records cited near a change | this intent |
| Code that cites a replaced or missing record is reported | this intent, as a record check beside the one for prose |
| A cited record is a test for the code, never a reason to pass it | the two reviewers' instructions, in this intent |
| Marking a link suspect when its target's text changes | itd-78 (draft) |
| A comment that claims more than the code does | iss-2609120441199164 |
| Ids that reach a managed repository without their records | iss-2608210934566220 |
| References in place of comments; references in tests only | rejected by the verdict |

## Open Questions

_None._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: handing over the cited records found six of six planted breaches where the change alone found none
