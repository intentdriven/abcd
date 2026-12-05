---
id: itd-2611141610201875
slug: a-drive-keeps-its-own-pull-requests-and
spec_id: spc-2611251808377435
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2611141610197753]
severity: minor
related_intents: [itd-2610222215485265, itd-2611062149308723, itd-2611141610192096]
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A drive keeps its own pull requests and its own checkout moving

## Press Release

> **A drive keeps its own pull requests and its own checkout moving.** A person starts a drive and leaves. When the merge queue removes one of the drive's pull requests, the drive arms it again, a few times at most at one head, and says so on one line. When the pull request is removed again after those few times, the drive hands the lane back and names the check and the command that re-runs it. At its start and between lanes the drive brings its own checkout up to the default branch whenever that is safe, and when it is not, the drive says what blocks it. Nobody watches the forge for the drive, and nobody moves a file aside so that its checkout can catch up.

> "Four of its pull requests fell out of the queue on a test that fails now and then. I found out from the line that said it had armed each one again." — Iris, a product thinker (they/them)

> "I used to keep a second session open to re-run checks and arm pull requests for the drive. Now I open the forge only when the drive hands a lane back and names the check." — Nia, a technical facilitator (they/them)

## Why This Matters

Over three days of one unattended drive (`.abcd/development/research/notes/drive-operations-2026-11.md`), a second session re-ran four forge checks and re-armed four pull requests by hand (event 3). The drive read each removal correctly, printed what a person should do, and did none of it. Its checkout fell 692 commits behind the default branch, one record missing from it stopped every lane for 23 hours (event 4), and bringing it up to date took setting one of the drive's own uncommitted files aside (event 6).

The lab on drive operations (lab-261114145658-67e1f9b) reproduced both on the pinned build:

- A pull request removed from the merge queue is reported and never re-armed, whatever failed: 0 re-arm, enqueue or re-run calls in four kinds of removal. The report spells the re-arming and gives no command for the re-run (F-6, F-18).
- The drive's own uncommitted records, its draft intents and back-link edits, block its checkout's fast-forward, even when origin holds the same file byte for byte (F-19). A fast-forward never loses a record the drive wrote, because git refuses the whole merge when an incoming commit touches a dirty path (F-12).

The note makes a third point that the lab did not probe. Two fixes reached the default branch while the drive ran, and the drive kept failing the same way, on eleven lanes and then on eight, until a person rebuilt it (events 1 and 2). Nothing tells a person that the drive they started is behind a fix it needs.

### Who it is for

- The product thinker (Iris), who starts a drive and leaves. A check that fails now and then is not their manual step.
- The technical facilitator (Nia), who is asked "is it working?" and should not need to compare the drive's checkout with the default branch to answer.

### What a person does

- Nothing, for a removal that is not the change's own and for a checkout that can catch up.
- For a lane handed back on a real failure: reads the check's name and runs the one command given.

### What a person sees

- One line when a pull request is armed again, saying which and how many times so far.
- A hand-back that names the failed check and the command that re-runs it.
- What blocks the checkout from catching up, when something does: one line among the events when the fast-forward is declined, named again by `abcd implement status` and in the view by login across machines (decision 5).

### What a person never has to know

- That the drive's checkout is behind, or that its own drafts block a fast-forward.
- Which check failed in the merge queue, until the drive hands the lane back.

## Mechanism

We expect flaky checks to stop being manual steps, because the drive already reads each removal and already holds everything it needs to arm the pull request again. Shown wrong if the drive re-arms a pull request at one head more often than the stated number of times, or if people still re-arm the drive's pull requests by hand.

We expect the drive's checkout to stay near the default branch, because the drive writes its own records outside the checkout (decision 2) and git refuses any fast-forward that would touch a dirty path. Shown wrong if a fast-forward loses or rewrites a record the drive wrote or a person's edit, changes what a lane in flight reads, or if the checkout still falls behind until a person moves a file.

## Scope Conditions

- The forge data the code parses today cannot tell a failure that is the change's from one that is not. For a removal it reads the reason, the merge group's workflow runs (name, branch, commit, conclusion) and that commit's check runs (name, conclusion); none names a file, a path or a test. Two removals that differ only in whether the failed check tests the change's files read identically, byte for byte (F-10). The drive therefore does not try to tell them apart: it re-arms a removal always, up to a few times at one head (decision 1), and a real failure spends those few merge-queue cycles before it is handed back. <!-- cond: cond-2611251808376685 -->
- A checkout whose HEAD is the default branch and an ancestor of origin's, with no merge, rebase or stash in progress and nothing staged (F-12). <!-- cond: cond-2611251808376820 -->
- The records the drive writes are outside the checkout (decision 2), so a dirty path in the checkout is never one of the drive's own records, and the drive needs no list to tell its records from a person's edit (F-12, case D). <!-- cond: cond-2611251808376388 -->
- No lane in progress at the moment of a fast-forward. A lane parked on its pull request already re-reads the default branch at each move. <!-- cond: cond-2611251808374463 -->
- A source build never updates itself (adr-2611062149324491). A fast-forwarded checkout is newer records and source, and the running binary is unchanged. <!-- cond: cond-2611251808377425 -->
- The lab measured the drain's move on fixtures, not a drive on a live forge, and wired neither re-arming rule into the loop. <!-- cond: cond-2611251808376133 -->

## What's Out of Scope

- The drive rebuilding itself from source. The lab did not probe it, and decision 4 rules that the drive does nothing new for a fix it lacks.
- Re-running a forge check the forge refuses to re-run (the incident's fifth pull request, whose workflow runs were created and never started).
- A surface for what the drive's reservations cover, and a way to clear many handed-back lanes at once (the note's event 10).
- The state line itself, the set-aside of a blocked lane and the claim at the start. Those are itd-2611141610197753, which this intent builds on: its one-line reports follow that intent's state line, and where a blocked fast-forward is shown is the fifth open question.
- The terminal's drawing of these lines (itd-2611141610192096).
- Any new command, any flag a person must remember, and any stored state a person must clear.

## Acceptance Criteria

- **Given** a pull request the merge queue removed, **when** it has been re-armed fewer times at that head than the stated number, **then** the drive re-arms it and says so on one line; otherwise it hands the lane back naming the check and the command that re-runs it (decision 1). The number is three re-arms at one head (decision 7).
  - Evidence: lab-261114145658-67e1f9b, F-6, F-10 and F-18.
- **Given** a drive's checkout behind origin's default branch, with no dirty path that an incoming commit changes and no lane in progress, **when** the drive starts or a lane ends, **then** the checkout is fast-forwarded, including over a commit that changes a hook or a setting the drive holds, after which the drive reads its hold again (decisions 3 and 6); **given** a dirty path that an incoming commit changes, **then** it is not, and the drive writes one event line that says what blocks it, which `abcd implement status` names and the view by login across machines carries, while the state line keeps its one `on` field (decision 5). The records the drive writes are outside the checkout (decision 2).
  - Evidence: lab-261114145658-67e1f9b, F-12 and F-19.

## Open Questions

_All resolved: questions 1 to 4 by the product thinker on 2026-11-15 (decisions 1 to 4), and question 5 by the technical facilitator on 2026-11-25 (decision 5), which is kept below as it was put._

5. **"Where does a person see that the checkout's fast-forward is blocked?"** (F-12; the lab's brief put it on the state line)
   - What is known: the state line of itd-2611141610197753 has one `on` field, for what the drive is working or waiting on, and one act. A drive whose fast-forward is declined is usually working on a lane, so the block is not what the line is on. The lab's brief says "the state line says what blocks it" and its state-line design has no field for it.
   - Resolved (decision 5): one event line when the fast-forward is declined, named in `abcd implement status` and carried in the view by login; not on the state line.

## Decisions

1. **The drive always re-arms a pull request the merge queue removed, up to a few times at one head** (product thinker, 2026-11-15; formerly DQ-6).
   - Answer: always, with no new read of the forge. A real failure of the change spends those few merge-queue cycles before it is handed back. The exact number was the run's to propose when the step was planned; it is decision 7.
   - What it costs: the merge-queue cycles a real failure spends, which is the price of reading no more of the forge than the code parses today (F-10).
2. **The records a drive writes are kept outside the checkout until a person takes them** (product thinker, 2026-11-15; formerly DQ-8).
   - Answer: the hand-back notes and the other records the drive writes go in each account's own abcd folder on that machine, and not in the checkout, until a person takes them in.
   - What it costs, which the product thinker accepted: another account's sessions and the forge do not see those records until they are moved in.
3. **A running drive may fast-forward over a commit that changes a hook or a setting it holds** (product thinker, 2026-11-15; formerly DQ-9).
   - Answer: yes, and it re-reads its hold at that boundary, as it already re-executes for a new release.
   - What it costs: the hold's guarantee, that nothing the drive's git runs changed since the start, becomes that nothing changed since the last boundary.
4. **When the default branch carries a fix the drive lacks, the drive does nothing new and relies on releases** (product thinker, 2026-11-15; formerly the fourth question).
   - Answer: a release build already takes each new release at a lane boundary (itd-2611062149308723), and a source build never updates itself (adr-2611062149324491). Nothing is added.
   - What it costs: a fix reaches a drive only when a release is cut, and a drive on a source build is not covered.
5. **A declined fast-forward is one event line, not part of the state line** (technical facilitator, 2026-11-25, on delegation; formerly the fifth question).
   - Answer: when the fast-forward is declined, the drive writes one event line that says what blocks it. `abcd implement status` names the block, and the view by login across machines carries it, so a person need not be at the drive's terminal to learn it. The state line keeps its one `on` field, for what the drive is working or waiting on.
   - Why: a drive whose fast-forward is declined is usually working on a lane, so the block is not what the state line is on, and a second field there would cost the line its one-glance reading.
   - What it costs: the block is not on the line a person reads first; it is one command away, and it scrolls up among the events at the terminal.
6. **The drive fast-forwards at its start as well as between lanes** (technical facilitator, 2026-11-25, on delegation).
   - Answer: the second criterion is widened to the drive's start. A start is a boundary like the end of a lane, so it fast-forwards under the same conditions and reads its hold after, in place of refusing a checkout that is behind a tip whose hooks have changed and naming a hand-typed `git pull --ff-only`.
   - Why: decision 3 already lets a running drive fast-forward over a hooks change at a boundary, and with several machines landing work a checkout behind origin at the start is the normal state each morning.
   - What it costs: a start may now move the checkout before its first move, which a person who left a deliberate older checkout would not expect; the same safety conditions as at a lane's end apply, so a dirty path an incoming commit changes still stops it.
7. **Three re-arms at one head** (technical facilitator, 2026-11-25, at planning; decision 1 left the number to the run).
   - Answer: the loop arms a pull request the merge queue removed again at most three times at one head, a constant beside the watch's own bound of three toggles per head (`maxToggles`). The count and the forge time of the removal last re-armed for are new fields of the lane's landing, which takes run-state schema 32 (spc-2611251808377435, step 1).
   - Why: a real failure then costs at most three merge-queue cycles before a person hears of it, the same bound the watch already keeps.
   - What it costs: a pull request whose flaky check fails four times at one head is handed back though one more cycle might have landed it.

## Typed Links

- builds_on: itd-2611141610197753 (a drive carries on from one command, and says in one line when it cannot). The one-line reports of both criteria follow that intent's state line, and its set-aside is what keeps a lane that cannot land from holding the others while this intent is unbuilt.
- related: itd-2610222215485265 (the drive itself). itd-2611062149308723 (a drive takes each release itself) and adr-2611062149324491, which bound decision 4. itd-2611141610192096 (the terminal output).
- context: dcn-2611062201286033 (a merge-queue entry dropped with no failing test is re-armed until it lands, and a real failure gets fixed).
- evidence: lab-261114145658-67e1f9b (findings F-6, F-10, F-12, F-18 and F-19) and `.abcd/development/research/notes/drive-operations-2026-11.md`, events 1 to 4 and 6.

## Audit Notes

<!-- abcd-review: INGESTED receipt=rcp-f2d7fb6ae00c -->
Fidelity review — receipt rcp-f2d7fb6ae00c (verifier intent-auditor claude-fable-5-2).

Provenance: intent-auditor@claude-fable-5-2 · rubric_hash sha256:effa65b3e9e88ff29433b443ec2be159522a8b0b71cf1434526514aa61edb13e · prompt_hash sha256:5ddd6692633858e3c058ec84c239ce95165ae45482839ebc90470456a88cbb0e
Input attestations: commit:a929f6a7a3f69feb70dd3a3a3268fdc6e4c93eda@-; commit-list:.abcd/.work.local/scratch/drivekeep/delivered-commits.txt (32 commits, each an ancestor of or equal to the head; the code was read as the head tree holds it, not commit by commit)@-; intent:.abcd/development/intents/shipped/itd-2611141610201875-a-drive-keeps-its-own-pull-requests-and.md@a929f6a7a3f6@-; spec:.abcd/development/specs/closed/spc-2611251808377435-a-drive-keeps-its-own-pull-requests-and.md@a929f6a7a3f6@-; request:.abcd/.work.local/scratch/drivekeep/rcp-f2d7fb6ae00c.request.md@-;

Acceptance rollup: MET 1 · MET_WITH_CONCERNS 1 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: rearmDropped arms a pull request the merge queue removed while Rearms is under maxRearms (3) at the pushed head and returns a one-sentence note counting it; past the bound droppedReport refuses naming the failed check, `gh run rerun <id> --failed` and the arming command; a resync clears the count for a new head; the drive says the note once per change. Tests that count exactly three arming calls and the hand-back's wording were read, not run.
  evidence: internal/core/implement/loop/queue.go:112 — "const maxRearms = 3"
  evidence: internal/core/implement/loop/queue.go:724 — "case ld.Rearms >= maxRearms:"
  evidence: internal/core/implement/loop/queue.go:667 — "and is armed again, %d of %d at this head, by %s pinned to %s"
  evidence: internal/core/implement/loop/queue.go:734 — "; the loop armed it again %d times at this head, the most it does"
  evidence: internal/core/implement/loop/queue.go:794 — "cmds[i] = "`gh run rerun " + id + " --failed`""
  evidence: internal/core/implement/loop/sync.go:381 — "ld.Armed, ld.Toggles, ld.Rearms = "", "", nil, "", false, 0, 0"
  evidence: internal/core/implement/loop/terminal.go:2461 — "if p.Note == "" || (!p.acted && p.State != ParkedDropped) || t.notedParked[p.RunID] == p.Note {"
  evidence: internal/core/implement/loop/queue_rearm_test.go:193 — "func TestAFourthRemovalAtOneHeadIsHandedBackAfterThreeArmings(t *testing.T) {"
  evidence: internal/core/implement/loop/terminal_parked_test.go:54 — "func TestADriveSaysAPullRequestArmedAgainOnceAndItsHandBackOnce(t *testing.T) {"
- ac-2 — MET_WITH_CONCERNS: The start (startHold, startFastForward) and each boundary with nothing in hand (boundaryFastForward) fast-forward the checkout to the tip origin reports by one `git merge --ff-only`, and read the hold again after a move (readRemoteIdentity at the start, holdAgain at a boundary); a dirty path the range changes and a lane in progress each decline with nothing run; the decline is said once while its reason stands, stored as DriveState.Checkout, printed by `abcd implement status` on a line of its own under the state line, and DriveLine does not read it; a drive's hand-back records go to a note outside the checkout. Concerns: (1) the view by login across machines is not built, and only the field it will carry exists, which the spec states and a separate intent owns; (2) the fast-forward is also declined in cases the criterion does not name (staged changes, a path in the way, hidden-change, submodule, a mergeOptions setting, replaced objects, a range past the bound); (3) a lane-in-progress decline is said as one line plus one line per run that holds it, and a start with no tip or unreadable runs says a shorter line that sets no checkout block; (4) a drive in a checkout with no origin still writes its hand-back in the checkout. Tests were read, not run.
  evidence: internal/core/implement/loop/terminal.go:1742 — "func (t *terminal) startHold() (*remoteIdentity, error) {"
  evidence: internal/core/implement/loop/terminal.go:1413 — "if t.ffDue && !t.inHand {"
  evidence: internal/core/implement/loop/checkoutff.go:175 — ""merge", "--ff-only", "--no-overwrite-ignore", "--no-autostash", "--no-stat"},"
  evidence: internal/core/implement/loop/checkoutff.go:357 — "return decline(ffDirtyPath, "a file with uncommitted changes is one the incoming commits change", dirtyIn)"
  evidence: internal/core/implement/loop/checkoutff.go:268 — "return decline(ffLaneInProgress, s, nil)"
  evidence: internal/core/implement/loop/terminal.go:2106 — "func (t *terminal) holdAgain(ctx context.Context, st startTip, from string) (string, error) {"
  evidence: internal/core/implement/loop/terminal_ff_boundary_test.go:1023 — "func TestABoundaryOverAChangeTheHoldReadsTakesTheNewHold(t *testing.T) {"
  evidence: internal/core/implement/loop/terminal_ff_start_test.go:160 — "func TestAStartBehindATipWithOtherHooksFastForwardsAndStarts(t *testing.T) {"
  evidence: internal/core/implement/loop/terminal.go:2158 — "func (t *terminal) sayFF(key string, lines ...string) {"
  evidence: internal/core/implement/loop/checkoutff.go:1115 — "this checkout is %s behind origin/%s and was not fast-forwarded: %s"
  evidence: internal/surface/cli/drive_checkout.go:19 — "func driveCheckoutLine(c *loop.DriveCheckout, now time.Time, loc *time.Location) string {"
  evidence: internal/surface/cli/drain_drive_state_test.go:268 — "func TestTheStatusCommandNamesADeclinedFastForward(t *testing.T) {"
  evidence: internal/core/implement/loop/drivestate_test.go:1012 — "func TestTheDriveLineIsTheSameWithTheCheckoutBlock(t *testing.T) {"
  evidence: internal/surface/cli/drain_drive.go:849 — "d.RecordsOutside = true"
  evidence: internal/core/implement/loop/drivestate_checkout.go:7 — "and where the view by login will carry it. The drive sets it when a"

Gap audit:
- honoured:
  - A pull request the merge queue removed is armed again at most three times at one head, and the count is kept only once the forge took the arming.
    evidence: internal/core/implement/loop/queue.go:659 — "ld.Rearms++"
    evidence: internal/core/implement/loop/queue_rearm_test.go:193 — "func TestAFourthRemovalAtOneHeadIsHandedBackAfterThreeArmings(t *testing.T) {"
  - The drive says the arming made again on one line, once, and the hand-back once as one paragraph naming the check and both commands.
    evidence: internal/core/implement/loop/terminal.go:2459 — "func (t *terminal) sayParked(parked []DrainParked) {"
    evidence: internal/core/implement/loop/terminal_parked_test.go:54 — "func TestADriveSaysAPullRequestArmedAgainOnceAndItsHandBackOnce(t *testing.T) {"
  - The checkout is fast-forwarded at the drive's start and between lanes, to the tip origin itself reports, by a merge that runs no hook and discards no work.
    evidence: internal/core/implement/loop/checkoutff.go:173 — "ffMerge: {"-c", "core.hooksPath=" + os.DevNull, "-c", "merge.autoStash=false", "-c", "submodule.recurse=false","
    evidence: internal/core/implement/loop/terminal_ff_boundary_test.go:185 — "func TestABoundaryFastForwardsTheCheckoutBeforeTheNextLaneOpens(t *testing.T) {"
    evidence: internal/core/implement/loop/checkoutff_test.go:676 — "func TestTheTipIsOriginsAnswer(t *testing.T) {"
  - A fast-forward over a commit that changes a hook or a setting the drive holds is made, and the drive reads its hold again before anything else runs.
    evidence: internal/core/implement/loop/terminal.go:2106 — "func (t *terminal) holdAgain(ctx context.Context, st startTip, from string) (string, error) {"
    evidence: internal/core/implement/loop/terminal_ff_boundary_test.go:1857 — "func TestNoAgentStartsBetweenTheComparisonAndTheNewReading(t *testing.T) {"
  - A dirty path an incoming commit changes declines the fast-forward, and the drive says what blocks it once while the reason stands.
    evidence: internal/core/implement/loop/checkoutff.go:357 — "return decline(ffDirtyPath, "a file with uncommitted changes is one the incoming commits change", dirtyIn)"
    evidence: internal/core/implement/loop/terminal_ff_boundary_test.go:979 — "func TestADirtyPathDeclinesTheBoundaryUntilThePersonCommitsIt(t *testing.T) {"
  - `abcd implement status` names the declined fast-forward on a line of its own, `--json` carries the block, and the state line is unchanged by it.
    evidence: internal/surface/cli/board_drive.go:96 — "checkout: driveCheckoutLine(s.Checkout, now, time.Local)}"
    evidence: internal/core/implement/loop/drivestate_test.go:1012 — "func TestTheDriveLineIsTheSameWithTheCheckoutBlock(t *testing.T) {"
  - A drive's hand-back records are kept as notes in the account's abcd folder and not written in the checkout.
    evidence: internal/core/implement/loop/drain_notes.go:82 — "const handBackNoteWrote = "a note in the account's abcd folder; nothing in this checkout""
    evidence: internal/surface/cli/drain_drive_records_test.go:120 — "func TestAWholeDriveLeavesTheCheckoutsStatusAsItFoundIt(t *testing.T) {"
- diverged:
  - Decision 1 says the drive always re-arms a removal; the delivery re-arms only a removal whose actor is the forge's own merge queue, whose reason is not manual, that is later than the loop's own arming, the last re-armed removal and the last arming or withdrawal on the forge, and only past the fence and the merge gate.
    evidence: internal/core/implement/loop/queue.go:120 — "mergeQueueActorLogin = "github-merge-queue""
    evidence: internal/core/implement/loop/queue.go:716 — "case ld.ArmedAt == nil:"
  - The hand-back names the command that re-runs the check only where the forge lists a failed workflow run with an all-digit id; otherwise it says the forge names no failed run and gives the arming command alone.
    evidence: internal/core/implement/loop/queue.go:791 — "if len(g.reruns) > 0 {"
    evidence: internal/core/implement/loop/queue_rearm_test.go:560 — "func TestTheHandBacksReRunIsNamedOnlyByADigitRunID(t *testing.T) {"
  - The criterion names a dirty path and a lane in progress as what stops the fast-forward; the delivery also declines on staged changes, a path in the way, a hidden change, a submodule, a mergeOptions setting on the default branch, replaced objects and a range past the bound. The spec planned to empty mergeOptions for the one command; the delivery declines instead.
    evidence: internal/core/implement/loop/checkoutff.go:389 — "return decline(ffMergeOptions, set, nil)"
    evidence: internal/core/implement/loop/checkoutff.go:324 — "return decline(ffStaged, "the index holds staged changes", staged)"
  - One event line says what blocks the fast-forward: a lane-in-progress decline is said as that line followed by one line per run that holds it, and a run nothing holds is let go so that the fast-forward is made.
    evidence: internal/core/implement/loop/terminal.go:1943 — "func (t *terminal) sayFFDeclined(branch string, res ffResult, frees []string) ffHold {"
    evidence: internal/core/implement/loop/terminal.go:1925 — "func (t *terminal) letGoAllForFF(gone []ffRun) {"
  - The records the drive writes are outside the checkout: a drive in a checkout with no remote named origin still writes its hand-back in the checkout.
    evidence: internal/core/implement/loop/drain_notes_test.go:1178 — "func TestADriveWithNoOriginWritesItsHandBackInThePlace(t *testing.T) {"
- missing:
  - The view by login across machines carries the block. No such view exists at the head; only the stored field it will carry was shaped (the kind and the count kept apart from the sentence and the paths). The spec says the view is an intent of its own and is not built here.
    evidence: internal/core/implement/loop/drivestate_checkout.go:7 — "and where the view by login will carry it. The drive sets it when a"
    evidence: .abcd/development/specs/closed/spc-2611251808377435-a-drive-keeps-its-own-pull-requests-and.md:155 — "**The view by login.** Not built here."

Scope-condition dispositions:
- cond-2611251808376685 — narrowed: The reason for a removal chooses nothing but the refusal of a manual one, as assumed, but the delivery reads more of the forge than the condition lists (the removal's actor and the last arming or withdrawal event) and does not re-arm every removal.
  narrowing: holds for a removal the forge's own merge queue made, with a reason other than manual, later than the loop's own arming of the head and than any arming or withdrawal on the forge since, and where the fence and the merge gate pass; every other removal is handed back without a re-arm
  evidence: internal/core/implement/loop/queue.go:603 — "func rearmDropped(c Context, lane *Lane, def string, rule landing.MergeRule, v queueView) (*Outcome, string, error) {"
  evidence: internal/core/implement/loop/queue_rearm_test.go:177 — "func TestTheRemovalsReasonChangesNothing(t *testing.T) {"
  evidence: internal/core/implement/loop/queue_rearm_test.go:241 — "func TestARemovalNotTheQueuesOwnIsNotArmedAgain(t *testing.T) {"
- cond-2611251808376820 — narrowed: Each state the condition names is judged and declines the fast-forward (another branch, detached, diverged, an operation in progress, staged changes), but the delivery needs more to hold than the condition lists.
  narrowing: holds only where, besides the listed states, no path the range adds is in the way, no index entry on a changed path is marked assume-unchanged or skip-worktree, no checked-out submodule is moved, the default branch has no mergeOptions set, no replaced object stands in, and the range's path list is within the read's bound
  evidence: internal/core/implement/loop/checkoutff.go:320 — "return decline(ffDiverged, "this checkout's "+branch+" holds commits origin's does not", nil)"
  evidence: internal/core/implement/loop/checkoutff.go:324 — "return decline(ffStaged, "the index holds staged changes", staged)"
  evidence: internal/core/implement/loop/checkoutff.go:389 — "return decline(ffMergeOptions, set, nil)"
  evidence: internal/core/implement/loop/checkoutff_test.go:477 — "func TestAnOperationInProgressDeclines(t *testing.T) {"
- cond-2611251808376388 — narrowed: The drive's front door sets RecordsOutside and the two hand-back kinds that wrote in the checkout become notes outside it, but a move with no view of origin routes as before and writes in the checkout.
  narrowing: holds for a drive whose move has a view of origin's default branch; a drive in a checkout with no remote named origin still promotes or marks in the checkout, where no fast-forward can come either, and drafts an earlier drive left uncommitted stay as a person's dirty paths
  evidence: internal/core/implement/loop/drain_notes.go:758 — "// handBackRouter routes a move's hand-backs (DrainOptions.RecordsOutside):"
  evidence: internal/core/implement/loop/drain_notes_test.go:1178 — "func TestADriveWithNoOriginWritesItsHandBackInThePlace(t *testing.T) {"
  evidence: internal/surface/cli/drain_drive.go:849 — "d.RecordsOutside = true"
- cond-2611251808374463 — narrowed: The fast-forward is called only with nothing in hand and declines on a lane in progress in any run of the checkout, and a lane parked on its pull request does not count, as assumed; but a run with a lane in progress that nothing holds is let go just before the merge and the fast-forward is made.
  narrowing: holds for a lane whose run something still holds; a run with a lane in progress that no live driver holds and that has not moved within its lease is let go and does not stop the fast-forward
  evidence: internal/core/implement/loop/checkoutff.go:268 — "return decline(ffLaneInProgress, s, nil)"
  evidence: internal/core/implement/loop/terminal.go:1925 — "func (t *terminal) letGoAllForFF(gone []ffRun) {"
  evidence: internal/core/implement/loop/terminal_ff_boundary_test.go:442 — "func TestALaneParkedOnItsPullRequestDoesNotHoldTheBoundaryBack(t *testing.T) {"
  evidence: internal/core/implement/loop/terminal_ff_boundary_test.go:491 — "func TestARunNoDriverHasMovedForDaysDoesNotHoldTheBoundaryBack(t *testing.T) {"
- cond-2611251808377425 — survived: The fast-forward is one merge with no build or restart of its own; it is made whether or not a release hook is set and before a release is looked for, so only a release build's existing boundary hook starts the drive again.
  evidence: internal/core/implement/loop/terminal.go:1423 — "if t.boundaryDue && t.o.AtBoundary != nil && !t.boundaryHeld() {"
  evidence: internal/core/implement/loop/checkoutff.go:175 — ""merge", "--ff-only", "--no-overwrite-ignore", "--no-autostash", "--no-stat"},"
- cond-2611251808376133 — survived: The delivery wires the re-arming rule into the loop, which the lab did not, and its evidence is still fixture forges and repositories made in the tests' own directories, with captured answers of real removals; nothing read exercises a drive on a live forge.
  evidence: internal/core/implement/loop/queue.go:323 — "return rearmDropped(c, lane, def, rule, v)"
  evidence: internal/core/implement/loop/queue_rearm_test.go:646 — "func TestTheForgesRealRemovalsAreArmedAgainOnlyWhereTheQueueMadeThem(t *testing.T) {"
<!-- abcd-review-end receipt=rcp-f2d7fb6ae00c -->
