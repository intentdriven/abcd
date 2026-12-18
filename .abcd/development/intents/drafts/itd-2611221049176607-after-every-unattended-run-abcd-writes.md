---
id: itd-2611221049176607
slug: after-every-unattended-run-abcd-writes
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2611041410025208, itd-2611041549483696]
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# Every unattended run ends with a postmortem the person can act on

## Press Release

> After every unattended run, abcd writes the run's postmortem itself: it groups what the run handed back, what failed and what stalled by cause, names the one change each group points to, and puts the result to the person as a short list of decisions. A person who comes back from a fortnight's drain no longer reads a thousand lines of hand-backs one by one; they read that two dozen lanes stopped for one reason, that one fix to how issues name their files would have let all of them through, and that the drafts it promoted only because a help text's wording would change can be accepted or closed together. The postmortem is derived from the run's own records, so it says only what the records show, and a run that crashed gets one too, saying what was in flight, what survived and what to pick up.
>
> The same reading happens before abcd removes a worktree, whether a run or a person's own session made it. A run's lanes are summed from the run's own state as it ends, and a worktree abcd removes outside a run is summed from the archive of its local tier that removal already keeps. Each lane gets a short record: how it ended, how many review and fix rounds it took, what it refused and what it handed back. The lanes are read together and grouped by cause, and each group is proposed to the person, or the technical facilitator acting for them, as one decision to take. Only a lane that went wrong, one handed back, held, discarded or landed after many rounds, is offered for a deeper read of its own, by a lane retrospective a session or a drive runs within limits the person set, which weighs the lane's history and says what one change would have saved it. A lane that merged cleanly costs one short record and nothing more.

## Why This Matters

An unattended run in any abcd-managed repository ends by printing what it did, lane by lane and hand-back by hand-back, and stops there. Every hand-back carries its own reason and its own home, which is right for one record, but nothing reads them together. A pattern shared by many hand-backs is found only by a person reading all of them. A person rarely does, so the same cause hands back the next run's lanes too. The run's other leftovers pile up the same way. Those are the worktrees kept for discarded lanes, the drafts and questions written into the checkout, and the run state of lanes that ended.

Nearby records each cover a part, and none does this. The stall and intervention roll-up (itd-2611041410025208) counts where runs stalled and when a person stepped in, across runs. The daily digest (itd-2611041549483696) lists what merged, stalled and spent each day. The spot-check (itd-2610301750162657) samples what went through with no person involved. abcd treating its own development as evidence (itd-2611150601474555) is the same loop read back for abcd's own process. This draft is the step after a run ends, in whatever repository it ran. It groups the run's outcomes by cause, names the change each group points to, and turns the groups into decisions the person takes, with an act for each that abcd already has.

## Evidence

From abcd's own repository, 22 Nov 2026, read from the drain's state file (`.abcd/.work.local/run/drain.json`) and its closing summary:

- **Scale.** One drain run, from 7 to 22 Nov, opened 189 lanes. 127 reached a pull request and 61 were handed back. The rule flagged 532 issues, the host made 310 judgements, and the run used 1,483 agent runs. Its closing summary is about 1,000 terminal lines, nearly all of them one hand-back each.
- **One cause behind 24 hand-backs.** 29 lanes came back as design findings. 24 of them say the same thing: the issue's `found_at` names the end of a drift the remedy does not edit, so the drive's stage-write guard refused the edit. One change, either capture naming the end the remedy edits or the drive declaring the file a remedy names, would have let all 24 through. Nothing said so; it took a person reading each one.
- **22 lanes stuck with no diagnosis.** 25 lanes came back stuck, 22 of them because an implementer or reviewer "failed 3 times in a row with the account alive". No hand-back says why it failed, and each keeps its worktree until a person discards it run by run.
- **7 hand-backs for a missing credential.** Seven lane hand-backs say a lane could not widen its hold, because the stage had no credential to push the reservation. That is a single setup gap, repeated.
- **4 lanes with nothing left to do.** Four lanes found their remedy already applied at the base by an earlier commit that carried no `Resolves:` trailer, so each issue stayed open with nothing to fix.
- **Hand-back drafts left uncommitted.** The run judged 89 issues user-visible, promoted 84 of them to drafts, and flagged 32 for a decision record. Its writes (84 new drafts and 111 issue edits, each adding a link or a question) sat uncommitted in the main checkout for eleven days before anyone noticed. Many of the promotions are only a help text's wording.
- **A crash nobody wrote up.** On the same morning the machine crashed while seven builders were mid-task. Working out what was lost took a session hand-reading transcripts, worktrees and run state for most of an hour. As it turned out, nothing on disk was damaged; only the processes and their context were gone. The drain's own sweep afterwards refused to prune a worktree over abcd's own binary reservation file, and timed out listing worktrees while the machine was under boot load. A postmortem would have stated what was in flight, what survived and where each piece of work picks up, from the records alone.

## Evidence, 18 December

- **Seven whole prechecks in one lane.** On 18 Dec 2026 one builder lane, the one-shot provider reviewer, ran seven whole prechecks in about three hours. Three failed on gates a narrow run finds in a minute, two followed review rounds, and one stopped on the disk floor. In-turn capture caught none of it; a person asking why seven was a lot found it (iss-2612181726256730). No record counts whole prechecks per lane today, so this draft cannot group on them; that count is iss-2612181726256730's to add.
- **Where a lane's evidence goes.** `abcd sweep --apply` and `ahoy worktree prune` already copy a worktree's local tier, redacted, to `~/.abcd.noindex/notes/<root-sha>/` before removing it, and keep the worktree when the copy fails. The loop's own removals do not: a landed lane is retired in its land step and a handed-back or discarded lane is removed with a forced `git worktree remove` in its receipt path, neither through that archive. A run's lane facts (hand-back kind and reason, validation rounds, fix rounds, refused steps) live in the run's own state file, not in the lane's worktree. Nothing reads either source together after the run.

## Mechanism

We expect grouping to find causes a lane-by-lane reading misses because a cause worth fixing shows up as the same hand-back kind and refusal code across several lanes, and the run state already carries those as fields, so the binary can group them without judgement: the November run's 24 design-finding hand-backs all came from one guard's refusal. We expect a deep read offered on signal lanes only to pay for itself because the lanes that merged cleanly were already reviewed on the way, and a reader obliged to find something in every lane would add noise to a ledger that is already large. It would be shown wrong if, over two drains, the groups find no cause that a single lane's own hand-back had not already named, or if most groups the facilitator is shown are dismissed as noise.

## Scope Conditions

- An unattended run is a drain, a build loop or a drive; a person's session in away mode is not one, but a worktree it made is summed when abcd removes it like any other.
- A lane is summed at every place abcd removes a worktree: the loop's land step, its discard and receipt removals, `ahoy worktree prune` and `abcd sweep --apply`; a worktree removed by a raw `git worktree remove` outside abcd is not.
- One machine, local stores only: lane records and postmortems live under abcd's home, made with abcd's shared owner-only maker and named by the validated worktree or lane name, never by a branch.
- The grouping is the binary's, deterministic, keyed on closed fields; a host judgement is used only in a deep read and never decides a group.
- The deep reader is a warm lane retrospective that reads the lane's history; it is not a cold reading, which stays blind to history.
- Hand-backs write no record on their own (dcn-2612161143490004): the postmortem proposes, and filing an issue or a decision from a group stays the facilitator's act.

## Acceptance Criteria

- **Given** a build or drain run that ends, **when** it ends, **then** abcd writes one lane record per lane from the run's state file (lane id, branch, end state among done, handed-back, held and discarded, the hand-back kind and its reason, the count of validation rounds and of fix rounds, and the refused steps' codes) under abcd's home, keyed on the run id. *(Proposed.)*
- **Given** a worktree that `ahoy worktree prune` or `abcd sweep --apply` removes outside a run, **when** it is removed, **then** abcd writes a lane record from git and the local-tier archive the removal already keeps (branch, merged or not, commit count, and the count of review returns in its archived reviews folder), and the worktree is kept, as today, when the archive or the record cannot be written. *(Proposed.)*
- **Given** the loop's land step or its discard and receipt removals, **when** they remove a lane's worktree, **then** the lane's local tier is archived through the same prune path first, so no abcd removal deletes a lane's local tier unarchived. *(Proposed.)*
- **Given** a lane record over its size bound (64 KiB), **when** it is written, **then** it is truncated, says so, and is written; only a write fault keeps the worktree, and the kept row names the fault. *(Proposed.)*
- **Given** a run's lane records, **when** its postmortem is written, **then** the lanes are grouped on the key of hand-back kind and refusal code (and the guard rule a refusal names), each group lists its lanes, a count, and at most three sample reasons, each redacted, failing closed, and cut to 200 characters, and the postmortem is printed at the run's close and kept under abcd's home. *(Proposed.)*
- **Given** a run whose state shows lanes in flight and no close, as after a crash, **when** the next `abcd build`, `abcd drain` or `implement resume` starts in that checkout, **then** it writes that run's postmortem first, naming what was in flight, what survived on disk and where each lane picks up, before it starts anything. *(Proposed.)*
- **Given** a postmortem, **when** it is written, **then** it files no issue, intent or decision itself: each group carries the `abcd capture` or `abcd decide` command a facilitator would run, composed only from the group's closed fields and lane ids, and a group whose key matches an open issue's says so instead. *(Proposed.)*
- **Given** a lane that was handed back, held or discarded, or took more validation rounds than the fix-round base (`pace.fix_rounds_base` once itd-2612181618027464 ships, three until then), **when** its postmortem is written, **then** it is listed as offered for a deep read with the command a host session runs to read it; the binary starts no agent for it, except a drive, which may run at most the number of deep reads the person's machine config allows per run (bundled default three, ten minutes each), a repository's setting only able to lower either. *(Proposed.)*
- **Given** a deep read, **when** it runs, **then** it reads the lane's commits, its archived review returns and checklist, the owed-findings entries filed from its checkout, and the redacted transcript records of the lane's own sessions only, never the staging files or another session's records, and returns at most three findings, each naming one change, kept under abcd's home. *(Proposed.)*
- **Given** a deep read's findings or a group's sample reasons, **when** a facilitator takes one into the ledger, **then** it goes through `abcd capture` or `abcd decide` in a linked worktree like any record, so the redactor and the outbound checks hold, and nothing reaches the ledger from the postmortem by any other path. *(Proposed.)*
- **Given** a lane that landed cleanly under the signal threshold, **when** it is summed, **then** it gets a lane record and is not offered for a deep read. *(Proposed.)*

## Decisions

- Where the postmortem lives (the first open question, resolved 18 Dec 2026): the run's closing output and a file under abcd's home; the daily digest (itd-2611041549483696) links to it once it ships.
- How far it goes (the second, resolved): it groups and names causes and proposes the command that would file each group; it files nothing itself, since dcn-2612161143490004 keeps what becomes of a hand-back the facilitator's, and it applies no act: discarding a worktree stays the sweep's, on the person's yes.
- Who groups (the third, resolved): the binary, deterministically, on closed fields (hand-back kind, refusal code, the guard rule a refusal names); reason text is shown as samples, never part of the key, and a host judgement appears only in a deep read.
- What counts as unattended (the fourth, resolved): the drain, the build loop and the drive; an away-mode session is not, but every worktree abcd removes is summed whoever made it.
- Who runs a deep read (18 Dec 2026): a host session, from the command the postmortem prints; the binary starts no agent for it outside a drive, the one written exception to host delegation, and a drive's deep reads are bounded by the person's machine config, which a repository may only lower.
- What is left out (18 Dec 2026): whole-precheck counts and commands cut off are not recorded per lane today, so no criterion groups on them; iss-2612181726256730 records the precheck count first. The release retrospective's seed is not changed here.
- Siblings (18 Dec 2026): the command-outcome record (itd-2612121118176341) and the stall roll-up (itd-2611041410025208) will feed the lane record when they ship; this draft owns only the per-lane summary at removal and the run's grouping, and defines no second outcome store.
- Folding in the worktree retrospective (18 Dec 2026): the person asked that a retrospective be run on a worktree once it is no longer needed. Judged through the admission gauntlet, both reviewers kept the aim and rejected a thorough read of every worktree as the wrong unit and dose, and rejected naming the reader a cold reading. The person asked for the surviving shape to be added here, for Wednesday's batch: a lane record at every removal, lanes read together, and a deep read offered only on a signal. The first review round (Opus and Fable, 18 Dec) moved the hook from the sweep alone to every abcd removal, dropped automatic filing for the hand-back ruling, and took the deep read's bounds from the person's config.

## Open Questions

_All resolved, 18 Dec 2026; see Decisions._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the person expects that what a finished lane went through teaches something a single turn never sees, such as a builder running seven whole prechecks in an afternoon; it would be shown wrong if two drains' grouped lane records name no cause the lanes' own hand-backs had not already named.
