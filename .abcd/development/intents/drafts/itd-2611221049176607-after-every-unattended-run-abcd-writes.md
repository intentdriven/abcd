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
> The same reading happens before a spent worktree is cleared, whether a run or a person's own session made it. Removing a worktree deletes its local tier, and with it the lane's review receipts, logs and checklist, so abcd first keeps a short record of the lane: how many review rounds and whole prechecks it took, what it refused, which commands were cut off, what it handed back and how it ended. The lanes are read together, grouped by cause, and a group seen in more than one lane becomes one issue. Only a lane that went wrong, one handed back, stuck, abandoned, landed after many rounds or failed to land, gets a deeper read of its own, by a lane retrospective that weighs its history and says what one change would have saved it. A lane that merged cleanly costs one short record and nothing more.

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

- **Seven whole prechecks in one lane.** On 18 Dec 2026 one builder lane, the one-shot provider reviewer, ran seven whole prechecks in about three hours. Three failed on gates a narrow run finds in a minute, two followed review rounds, and one stopped on the disk floor. In-turn capture caught none of it; a person asking why seven was a lot found it (iss-2612181726256730).
- **A lane's evidence dies with its worktree.** Review receipts, run logs, the checklist and dry-run receipts live in the worktree's local tier, which removing the worktree deletes. A reading after removal has only commits and transcripts left.

## Mechanism

We expect grouping to find causes a lane-by-lane reading misses because a cause worth fixing shows up as the same refusal, reason or count across several lanes, and the records already carry those as fields (hand-back kind and reason, refusal code, review and precheck counts), so the binary can group them without judgement. We expect a deep read on signal lanes only to pay for itself because the lanes that merged cleanly were already audited on the way, and a reader obliged to find something in each would add noise to a ledger that is already large. It would be shown wrong if, over two drains, the groups that recur across lanes find no cause that a single lane's own hand-back had not already named, or if most issues the deep reads file are closed as noise.

## Scope Conditions

- An unattended run is a drain, a build loop or a drive; a person's session in away mode is not one, but its worktrees are read when they are swept like any other.
- A spent worktree is one `abcd sweep` would clear, or one abcd removes itself; a worktree removed by a raw `git worktree remove` is read only if a session cleared it through abcd.
- One machine, local stores only: the lane records and the postmortem live under abcd's home, owner-only, and nothing reaches a repository until a group becomes an issue.
- The grouping is the binary's, deterministic, over fields the records carry; a host judgement is used only for the deep read of a signal lane and never decides a group.
- The deep reader is a warm lane retrospective that reads the lane's history; it is not a cold reading, which stays blind to history.

## Acceptance Criteria

- **Given** a worktree `abcd sweep --apply` is about to clear, **when** it clears it, **then** abcd first writes a lane record under abcd's home (owner-only, capped in size) holding the lane's branch, how it ended (landed, handed back, stuck, abandoned, discarded), the count of review rounds and whole prechecks, the refusal codes met, the commands cut off and the hand-back reasons, and the worktree is not removed if the record cannot be written. *(Proposed.)*
- **Given** an unattended run ends, crashed or not, **when** its postmortem is written, **then** the run's lane records are grouped by cause on fields alone, each group names its lanes and the one change it points to, and the postmortem is shown at the run's close and kept under abcd's home. *(Proposed.)*
- **Given** a group seen in two or more lanes and no open issue already naming that cause, **when** the postmortem is written, **then** one issue is captured for the group, naming its lanes, and a group already captured is linked to the open issue rather than filed again. *(Proposed.)*
- **Given** a lane that was handed back, stuck, abandoned, failed to land, or took more review rounds than the repository's base or three or more whole prechecks, **when** it is swept or its run ends, **then** a lane retrospective reads its commits, review returns, owed findings, checklist and transcripts, bounded in time and tokens and admitted through the load gate, and returns at most three findings, each naming the one change that would have saved the lane. *(Proposed.)*
- **Given** a lane that landed cleanly under the signal thresholds, **when** it is swept, **then** it gets a lane record and no deep read. *(Proposed.)*
- **Given** a lane retrospective's findings, **when** they are kept, **then** they stay under abcd's home and reach the ledger only when the same cause recurs in another lane or the release retrospective's seed takes them up, and any text promoted from a transcript passes the redactor and the outbound checks first. *(Proposed.)*
- **Given** the postmortem, **when** it names a change, **then** abcd applies nothing destructive on its own: discarding a worktree stays the sweep's act on the person's yes. *(Proposed.)*

## Decisions

- Where the postmortem lives (the first open question, resolved 18 Dec 2026): the run's closing output and a file under abcd's home; the daily digest (itd-2611041549483696) links to it once it ships.
- How far it goes (the second, resolved): it groups and names causes and files one issue for a group seen in two or more lanes, linking rather than refiling a cause already open; it applies no act on its own, and discarding a worktree stays the sweep's, on the person's yes.
- Who groups (the third, resolved): the binary, deterministically, on the records' fields; a host judgement only in the deep read of a signal lane, never deciding a group.
- What counts as unattended (the fourth, resolved): the drain, the build loop and the drive; an away-mode session is not, but every spent worktree is read at its sweep whoever made it.
- Folding in the worktree retrospective (18 Dec 2026): the person asked that a retrospective be run on a worktree once it is no longer needed. Judged through the admission gauntlet, both reviewers kept the aim and rejected a thorough read of every worktree as the wrong unit and dose, and rejected naming the reader a cold reading. The person asked for the surviving shape to be added here, for Wednesday's batch: a mechanical lane record before every sweep, lanes read together, and a deep read only on a signal.

## Open Questions

_All resolved, 18 Dec 2026; see Decisions._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the person expects that what a finished lane went through teaches something a single turn never sees, such as a builder running seven whole prechecks in an afternoon; it would be shown wrong if two drains' grouped lane records name no cause the lanes' own hand-backs had not already named.
