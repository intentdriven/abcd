---
id: itd-2611141610192096
slug: a-drive-s-terminal-output-reads-at-a
spec_id: spc-2611251805244246
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2611141610197753]
severity: minor
related_intents: [itd-2610222215485265, itd-2610030810370060, itd-2611141610201875]
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A drive's terminal output reads at a glance

## Press Release

> **A drive's terminal output reads at a glance.** A person types `abcd drain --drive` and reads at most seven short lines before they answer: how many lanes and agent runs, when it ends, what it runs on, the review, the first check, and the question. None of the lines wraps in a narrow window, and `?` at the question shows the full plan. While the drive runs at a terminal, each issue it finishes, hands back or sets aside is two lines: a mark and the title, then what happened. Below them a card of at most five lines shows the lane in hand: the issue, the stages done, the stage running with the last thing known of it, a round that failed and why, and what follows. Under the card a key bar names the keys that work, and a status bar on the window's last row says the drive's state, how far it is, and how many issues are the person's. Marks and words carry every state, and colour repeats them. Where the output is not a terminal, the drive writes plain lines with whole ids and no control codes. The full sentence of anything a person may have to act on is in the log, the log's path is shown once at the start, and no line shown to a person quotes a command meant for a host session.

> "The start used to be a page I skimmed and answered yes to. Now it is six lines and a question, and I read them." — Iris, a product thinker (they/them)

> "I look at the card and the bar under it. They tell me the state, which issue is in hand, which stage it is at and that its first review failed, in a window fifty columns wide." — Nia, a technical facilitator (they/them)

## What It Looks Like

The mock-ups below are drawn for this record, with sample issues of its own. Every id in them, issue, run and pull request alike, is an invented sample and names no record. They restate the approved design, version 2 of the drive display mock (22 November 2026), which followed lab-261121165511-eb3da77; the mock and the lab are private design material and no file of either is in the repository. The words are illustrations, and the layout is the design.

The state in the status bar is the one itd-2611141610197753 defines and stores: the same word, the same elapsed time and the same act. This intent draws it and defines none of its words or rules.

The start screen, the same at 50 and 80 columns:

```text
abcd drain --drive: works through the issues
  lanes    up to 8, about 40 agent runs
  ends     8h on any one wait (--until: a time)
  runs on  claude, login walled
  review   ruthless and security reviewers
  first    one short live check of the login
Start? [y/N, ? shows the full plan]
```

After the yes, at 50 columns, 43 minutes into the drive. The lines down to the second hand-back are scrollback; the card, the key bar and the status bar are redrawn in place, and the status bar is the window's last row:

```text
abcd drain --drive · 9 issues · started 09:00
log .abcd/.work.local/logs/
    drain-drive-20261202T090000Z.log
✓ The board cuts a long title mid-word
  PR #1811: landed in 28m, 1 retry
! The intake page loses its filter
  a decision on what the filter keeps
▸ 0412 A stale lock blocks the stat… · 14m
✓ worktree, brief 19s
✗ validate round 1 failed: the path is not…
⠇ implement round 2 3m · edited a file, 40s ago
then validate, preflight, land
C-c stop
 ▸ working 14m   3/9   ! 1 yours            09:43
```

The same moment at 80 columns:

```text
abcd drain --drive · 9 issues · started 09:00
log .abcd/.work.local/logs/drain-drive-20261202T090000Z.log
✓ The board cuts a long title mid-word
  PR #1811: landed in 28m, 1 retry
! The intake page loses its filter
  a decision on what the filter keeps
▸ 0412 A stale lock blocks the status line · lane-1 · 14m
✓ worktree, brief 19s
✗ validate round 1 failed: the reviewer refused: the path is not checked
⠇ implement round 2 3m · edited a file, 40s ago
then validate, preflight, land
C-c stop
 ▸ working 14m   3/9 · 1 landed · 1 in hand · 6 queued   ! 1 yours        09:43
```

A wait, at 80 columns. The spinner gives way to the waiting mark, the reason and when the lane resumes:

```text
⋯ 0412 A stale lock blocks the status line · lane-1 · 31m
✓ worktree, brief 19s
⋯ implement 22m · resumes about 10:14 · the subscription has met its rate limit
then validate, preflight, land
C-c stop
 ⋯ waiting 9m · resumes about 10:14   3/9 · 1 landed · 1 in hand          09:52
```

After the drive has ended, the closing summary, with one pair of lines for each issue (two shown) and every issue that is the person's listed with its whole id and its command (the id is an invented sample and names no record):

```text
✓ stopped after 4h53m
  5 landed, 3 handed back, 1 set aside
  ✓ The board cuts a long title mid-word
    PR #1811: landed in 28m, 1 retry
  ! The intake page loses its filter
    a decision on what the filter keeps
yours, to decide or to fix:
  ! iss-2611301204110007
    decide what the filter keeps, then queue the issue again
    abcd decide "<what the filter keeps>"
```

Output that is not a terminal: one plain line per change, whole ids, UTC times, ASCII marks beside their words, and a `state:` line when the state changes (the ids are invented samples and name no record):

```text
abcd drain --drive - 9 issues - started 2026-12-02T09:00:00Z
log .abcd/.work.local/logs/drain-drive-20261202T090000Z.log
2026-12-02T09:00:25Z iss-2611301150020398 lane-1 opened, run-2612020900251483
2026-12-02T09:03:47Z iss-2611301150020398 implement round 1 did not run; retrying
2026-12-02T09:28:40Z iss-2611301150020398 landed: pull request #1811 queued to merge
ok done The board cuts a long title mid-word
        PR #1811: landed in 28m, 1 retry
state: working 28m · nothing to do
```

The marks, each with the word that stands beside it in the high-contrast and plain presets: `✓` done, `✗` failed, `↻` retried, `⋯` waiting, `▸` running, `!` yours, `◦` not started, `–` set aside. In the plain preset they are `ok`, `x`, `r`, `..`, `>`, `!`, `-` and `-`.

## Why This Matters

The drive's output today is written as full sentences, one per step, and a terminal breaks them wherever the window ends. Two labs measured it. The first, lab-261114145658-67e1f9b of 14 November, counted a start of fourteen lines of which ten wrap at 50 columns, and is held by neither computer that works on this record. The second, lab-261121165511-eb3da77 of 21 November, reproduced the counts at its own pin and compared five ways of drawing one made-up drive: the footer again, this time with marks and colour; one card that follows whichever lane is being worked; a grid of lanes against stages; a time chart with a stripe for each lane; and a display that takes the whole window.

| At 50 columns (lab-261121165511-eb3da77) | Rows |
| --- | --- |
| Today's start screen (F-1) | at least 37 |
| The whole fixture in today's sentences (F-1) | 87 |
| The same fixture as the footer (F-7) | 35 |
| As lane cards (F-7) | 20 |
| As the stage rail, the timeline, the full screen (F-7) | 17, 18, 24 |

- The bottom 24 rows of today's output identify a run and its lane and nothing more: not whether it is moving, retrying, failing, landing or handed back. A wait is repeated only every half hour, and the screen is still in between (F-1).
- Read from the final screen alone, the card answered every question the lab put to it. The footer could not say which run it was or that an earlier attempt had been retried, since a retry there is a line of history that has scrolled off (F-7). The card is the lab's recommendation (F-8).
- An id cut to four digits identifies an issue over a few lanes and stops doing so over a drive of days (F-3), and the earlier mock-ups fit 50 columns only under one of two width rules (F-4). Both now have a ruling (decisions 7 and 8).
- Colour used with intention, in the terminal's own sixteen colours and never alone, is current practice, and an open issue and the person both asked for it (F-5). The earlier record put colour out of scope.
- Three control sequences redraw a region and do not survive a resize (F-6).

Nine wait lines of the earlier fixture told the reader to start an agent by hand and run `abcd implement receipt`, which is a host session's command: a person who followed it would hand a receipt to a run the drive is driving. The drive never said where its log is. During the three days the incident note records, learning the drive's state took reading roughly forty thousand log lines.

### Who it is for

- The product thinker (Iris), who starts a drive and leaves. They read the start before they answer, and on return they read the bottom of the screen and the outcomes above it.
- The technical facilitator (Nia), who is asked "is it working?" and looks at the drive's terminal, often in a narrow pane beside other work.

### What a person does

- Types `abcd drain --drive`, reads at most seven short lines, and answers y, or `?` for the full plan.
- Looks at the terminal and reads the card and the status bar.
- Passes `--accessible high-contrast` or `--accessible plain` where the standard look does not suit them.

### What a person sees

- At the start: lanes and agent runs, when it ends, what it runs on, the review, the first check, and the question. The full plan on `?`.
- While it runs, at a terminal: two lines for each issue finished or handed back, the card of the lane in hand, the key bar and the status bar.
- Where output is not a terminal: one plain line per change, and a `state:` line when the state changes.
- Once, at the start: where the log is. At the end: a summary, and every issue that is theirs with its whole id and its command.

### What a person never has to know

- The difference between the loop's kinds of wait.
- A command meant for a host session.
- An id, while watching: the title leads. Wherever they may act, the id is whole.

## Mechanism

We expect a person to learn the drive's state from the screen without scrolling, because the lane in hand, its stage, a failed round and the drive's state stand in the same rows at the bottom of the window, and each finished issue is two lines that say what happened; the fixture that takes 87 rows today takes 20 as lane cards (F-7). Shown wrong if the short forms lose something a person needs to act: the earlier lab found that short forms drop the question of a hand-back, every command, the cause after its first clause and the log's place. The claim stands only while the full sentence of the last event that may need a person, the whole id and the log's path are one step away. Shown wrong too if a person returning after a day cannot tell what happened from the outcomes in the scrollback, which nothing has measured yet (F-8's refutation).

## Scope Conditions

- A terminal of 50 columns or more, measured by the rule of decision 8. The labs drew 50, 80 and 120; below 50 the same cuts apply and the live region sheds lines, and below 20 columns the drive writes plain lines. <!-- cond: cond-2611251805245558 -->
- A terminal that honours cursor movement, the deletion of lines and the sixteen colours, and that answers when asked where its cursor is. Where output is not a terminal, input is not that same terminal, or `TERM` is `dumb` or unset, the drive writes plain lines. `NO_COLOR` switches off colour and nothing else: the region is still redrawn. <!-- cond: cond-2611251805240700 -->
- The state in the status bar is the one itd-2611141610197753 defines and stores. This intent draws it and defines none of its words or rules. <!-- cond: cond-2611251805245053 -->
- The labs and the mock drew a made-up drive. Nothing has wired a display into `abcd drain --drive`, and the loop does not yet hand the surface a typed event or the last thing an agent did; each is part of building this. <!-- cond: cond-2611251805240775 -->
- Until the yours window of itd-2611150636498012 is built, "one step away" means the closing summary, `abcd implement status` in a second terminal, and the log's path. <!-- cond: cond-2611251805247450 -->
- The last thing known of a running stage is what the runner reports of its agent: the kind of step it took and when, never the agent's own words. A runner that reports nothing leaves that part of the line out. <!-- cond: cond-2612021752253911 -->
- The redraw after a resize assumes a terminal that reflows its lines, as Ghostty, iTerm2, Terminal.app and tmux do. Ghostty is the first target. <!-- cond: cond-2612021752250112 -->

## What's Out of Scope

- The state's words, its stall rules and where it is stored. That is itd-2611141610197753.
- Reading keys, the stop question, the help and yours windows, the full-screen view, and the headless mode. They are itd-2611150636498012. Until it lands the key bar names the one key that works, the interrupt, and the display reads the terminal only for its answers.
- A terminal library. The display writes its own control sequences and the repository's own key mode reads the answers.
- Extra terminal features (frames written as one, links, a progress report, notifications, the window's title). They are asked for and used in itd-2611150636498012.
- Reading the drive's state back out of its sentences. The earlier prototype did and read it wrong twice; the product hands the surface a typed event from the loop.
- The host status line's row (itd-2611141507299828).
- Re-arming pull requests and fast-forwarding the checkout (itd-2611141610201875).

## Acceptance Criteria

- **Given** a terminal of 50 columns or more, **when** the drive starts, **then** the start is at most seven lines and none wraps, and `?` at the question shows the full plan, wrapped at word breaks.
  - Evidence: lab-261121165511-eb3da77, F-1; lab-261114145658-67e1f9b, F-13 and F-20 (not held; reproduced by F-1).
- **Given** output that is a terminal and input that is that same terminal, **when** the drive runs, **then** each issue finished, handed back, held or set aside is two lines in the scrollback, a mark and its title and then what happened; below them stand a card of at most five lines for the lane in hand (the issue, its lane and time; the stages done; the latest round that failed, with its reason; the stage running, with the last thing known of it and its age, or the wait's reason and when it resumes; what follows), the key bar, and the status bar on the window's last row, whose state is the state of itd-2611141610197753; no line wraps at 50, 80 or 120 columns; no redraw adds a line to the scrollback; and the live region is never taller than the window, shedding what follows, then the failed round, then the stages done, then the card, and keeping the status bar.
  - Evidence: lab-261121165511-eb3da77, F-7 and F-8; the drive display mock, version 2 (22 November 2026).
- **Given** a drive whose window changes size, **when** the size has settled, **then** exactly one card and one status bar stand on the screen, and the outcome lines above them are whole.
  - Evidence: lab-261121165511-eb3da77, F-6.
- **Given** output that is not a terminal, or `TERM=dumb`, **when** the drive runs, **then** it writes plain lines with no control code, whole ids and a `state:` line when the state changes. **Given** `NO_COLOR` at a terminal, **then** the output carries no colour code and the region is still redrawn in place. **Given** `--accessible high-contrast`, **then** nothing is dimmed and every mark has its word beside it; **given** `--accessible plain`, **then** the output is the plain lines. **Given** any output, **then** every state is a mark and a word, and nothing is conveyed by colour alone. **Given** an issue title carrying control codes, **then** it is masked before it is measured or drawn.
  - Evidence: lab-261121165511-eb3da77, F-5; itd-2610030810370060, criteria B3, B4 and B7.
- **Given** an event a person may have to act on, **when** the drive reports it, **then** its full sentence is in the log, the log's path is shown once at the start, the full sentence is one step away at the terminal, the closing summary lists every issue that is the person's with its whole id and its command, and no line shown to a person quotes a command meant for a host session.
  - Evidence: lab-261114145658-67e1f9b, F-13 (its condition) and F-21 (not held; the receipt command is in the pin's source).
- **Given** two issues of one drive whose ids end in the same four digits, **when** either is shown short, **then** both are shown with the shortest ending that tells them apart; and **given** any line a person may act on, **then** the id on it is whole.
  - Evidence: lab-261121165511-eb3da77, F-3.

## Open Questions

All resolved. The product thinker ruled on 2026-11-15 (decisions 1 to 3) and 2026-11-25 (decision 4), and approved version 2 of the drive display mock on 2026-11-22 (decision 6), which replaces decisions 1 and 3. The three points where that mock departs from later rulings on itd-2611150636498012 were ruled for the mock by the product thinker on 2026-12-02 (dcn-2612022147121907).

## Decisions

1. **The drive offers options that a person cycles through with Space and accepts with Enter** (product thinker, 2026-11-15; formerly DQ-10, "Should the drive read keys?"). **Superseded 2026-12-02 by decision 6:** the drive reads keys, and the keys are those of the key bar in itd-2611150636498012, with no list to cycle through.
   - Answer as it was: the drive offers options. A person cycles through them with Space and accepts the one shown with Enter. The default option does nothing, so an accidental Enter changes nothing.
2. **Stop after the current lane is wanted** (product thinker, 2026-11-15; formerly DQ-11).
   - Answer: yes. **Changed 2026-12-02:** it is reached from the stop question of itd-2611150636498012 and no longer from a list of options. What an interrupt does is that intent's decision 6 and decision 9.
3. **The terminal shows the footer, not the table** (product thinker, 2026-11-15; formerly DQ-12). **Superseded 2026-12-02 by decision 6.**
   - Answer as it was: the footer, three live lines with every event a line above. The table it was preferred to had neither marks nor colour, and the run both were drawn from held no retry and no failed review (lab-261114145658-67e1f9b, held by neither computer).
4. **The start's `review` line names the reviewers only** (product thinker, 2026-11-25; the planning's product question on what that line holds).
   - Question: today's start names the review pair with each class's model and effort on one line of about 190 characters, which a shipped criterion of itd-2611101419006280 asks for before the yes, and a test pins those models before the question; this intent's first criterion asks for a start of at most seven lines, none wrapping at 50 columns. The line cannot be both.
   - Answer: the line names the reviewers and nothing more, as the draft draws it (`review   ruthless and security reviewers`). The models and efforts are in the full plan that `?` shows and in the log, where every start writes the full plan. The start keeps at most seven lines. The shipped test that pins the models before the question is rewritten to pin them on `?` and in the log. The shipped criterion's letter still holds: the pair is named before the yes, and no class name is shown alone.
   - Alternatives and what each costs: one line per review role with its class, model and effort, which the product thinker first chose and then set aside for this answer; it shows what a round runs on before the yes, makes the start nine lines and amends the first criterion, and still cuts a long model name at 50 columns. The reviewers' names with what a round costs in agent runs, which keeps seven lines but shows a count in place of a model and adds a figure the estimate must keep right.
   - What it costs: a person who answers `y` without pressing `?` has not seen which models a review round runs on. The full plan is one key away, and the `lanes` line already carries the agent runs the drive is expected to spend.
   - Since the ruling: the bundled review set is now one reviewer per role at the research class, and two only where `review.reviewers` names them (iss-2612021707229946, resolved). The `review` line and the full plan name whichever reviewers the drive will run, a pair or one per role, and the shipped test keeps its name (dcn-2612030747504322).
5. **The live region needs input from the same terminal as well as output to it** (technical facilitator, 2026-11-25, at the planning of itd-2611150636498012). Where the input is not the output's terminal, the drive writes plain lines and no region. Since decision 6 the display also reads that input, for the terminal's answer on where its cursor is. The cost is that a drive whose input is redirected at a terminal loses its redrawn region.
6. **The display is the lane card, the key bar and the status bar of mock version 2** (product thinker, 2026-11-22, as the handover of 2026-12-02 reports; recorded in dcn-2612021739008174).
   - Answer: the product thinker looked at version 1 of the drive display mock in Ghostty, iTerm2 and Terminal.app, asked for version 2 and approved it. The inline view is two lines for each finished or held issue, a card for the lane in hand, a key bar and a status bar. It supersedes decisions 1 and 3 above. dcn-2611141613199819 is not superseded: it holds the decisions of 2026-11-14 for itd-2611141610197753, and its third is the stuck bound.
   - Evidence: lab-261121165511-eb3da77, F-7 and F-8.
   - What it changes here: colour is in scope as a second channel beside marks and words (F-5), the three presets are a flag, and the display redraws on a resize (F-6). The routing of every part is dcn-2612021739432722.
   - What it costs: the footer built on the paused branch is written again (dcn-2612021739198635), and more of the terminal is used than three control sequences.
7. **A short id is never the only handle a person acts on** (planning session, 2026-12-02, for the technical facilitator's review; dcn-2612021739040334; F-3). Outcome lines carry no id. The card shows four digits, lengthened on a clash. Wherever a person may act, in plain output and in the log, the id is whole. No short id is taken as input.
8. **One width rule, the repository's own** (planning session, 2026-12-02, for the technical facilitator's review; dcn-2612021739058762, amended on 2026-12-03 by dcn-2612030049365587; F-4). A wide character is two columns. A nonspacing or enclosing mark is none while it is one of the first two marks on the rune before it; a third mark on a rune and each after it are one, and so is a mark with no rune before it. U+FE0F after a narrow rune that can be an emoji adds the column its picture adds. Every other character is one. The rule over-counts in three known places, each of which cuts a line early and never lets it wrap: a flag of two regional indicators, decomposed Hangul vowel and trailing jamo, and a format rune such as the zero-width joiner, which the drive masks before it measures. The drive measures, cuts and fills with the repository's one measure in `internal/textwidth` and holds none of its own. A terminal that draws ambiguous characters wide gets the ASCII marks and glyphs.
9. **The last thing known of a running stage is the kind of step its agent took, never the agent's words** (planning session, 2026-12-02). The mock draws a line such as an agent having run tests 40 seconds ago. The loop does not see inside an agent's call today; the runner does, as a stream of events it already keeps. The card shows a kind (`ran a command`, `edited a file`, `read a file`) composed by abcd from the event's type, and its age, and turns it yellow after four quiet minutes. The cost is a less telling line than the mock's; what it buys is that nothing an agent wrote, and no argument of a command, reaches the person's terminal unread.

## Typed Links

- builds_on: itd-2611141610197753 (a drive carries on from one command, and says in one line when it cannot). The status bar's state is that intent's state, which is on the default branch as a value the loop hands the surface.
- built on by: itd-2611150636498012 (the keys, the full-screen view and a headless mode), which adds the keys to this key bar, the two windows and the full screen.
- refines: itd-2610222215485265 (the drive whose output this is; its criterion that the drive prints one line per step stands for plain output and the log, and this intent says what a terminal shows in its place).
- related: itd-2610030810370060 (the plain-terminal interviews, whose criteria B3, B4 and B7 on plain output, colour and untrusted text this intent follows). itd-2611141610201875 (the merge queue and the checkout, whose reports appear as the `merged` change of an outcome).
- evidence: lab-261121165511-eb3da77 (findings F-1 and F-3 to F-8), the lab that chose the design; the drive display mock, version 2 (22 November 2026); lab-261114145658-67e1f9b (findings F-13, F-20 and F-21), cited by the earlier text and held by neither computer; `.abcd/development/research/notes/drive-operations-2026-11.md`, event 5.
- decisions: dcn-2612021739008174 (the mock replaces the footer), dcn-2612021739040334 (ids), dcn-2612021739058762 (width), dcn-2612030049365587 (the width rule amended for marks and the emoji selector, and one measure, cut and fill), dcn-2612021739198635 (what is kept of the paused branch), dcn-2612021739432722 (the routing).

## Audit Notes

<!-- abcd-review: INGESTED receipt=rcp-764082425a2b -->
Fidelity review — receipt rcp-764082425a2b (verifier intent-auditor claude-fable-5-2).

Provenance: intent-auditor@claude-fable-5-2 · rubric_hash sha256:effa65b3e9e88ff29433b443ec2be159522a8b0b71cf1434526514aa61edb13e · prompt_hash sha256:3e3cc88b97071740a67c2cf3a94663acfc150905b4106d38dc9b9f6382c522d7
Input attestations: diff:162661b43..d7c59a07a@-; tree:git-archive copy of d7c59a07a7baaebd01fad2e27ed2d1e73a4f4517 (read only; no test or build was run)@-;

Acceptance rollup: MET 4 · MET_WITH_CONCERNS 2 · NOT_MET 0 · INCONCLUSIVE 0

Per-criterion verdicts:
- ac-1 — MET: StartLines returns a heading, five labelled lines and the question, each fitted to 49 columns at a terminal of 50 or more; driveConsent answers `?` with PlanLines, folded at word breaks to the window, and asks again; tests pin seven lines under 50 columns at 50, 80 and 120 and the plan's lines under the window. Judged by reading the code and its tests; nothing was run.
  evidence: internal/surface/cli/drivescreen/start.go:26 — "const startWidth = 49"
  evidence: internal/surface/cli/drivescreen/start.go:19 — "const Question = "Start? [y/N, ? shows the full plan]""
  evidence: internal/surface/cli/drivescreen/start.go:125 — "return head + f.Cut(text, startWidth-f.Columns(head))"
  evidence: internal/surface/cli/drain_drive.go:598 — "for _, l := range drivescreen.PlanLines(plan, frame) {"
  evidence: internal/surface/cli/drivescreen/start.go:182 — "for i, l := range f.Fold(r.Text, f.Room()-f.Columns(label)) {"
  evidence: internal/surface/cli/drain_drive_start_test.go:94 — "func TestDriveStartIsAtMostSevenLinesAndNoneWraps(t *testing.T) {"
  evidence: internal/surface/cli/drivescreen/start_test.go:206 — "func TestPlanLinesHoldEveryLabelAndNoLineOverTheWindow(t *testing.T) {"
- ac-2 — MET_WITH_CONCERNS: Outcome draws two lines (mark and title, then what happened) for landed, handed back, held, set aside and passed over; Card is at most five lines (header with id, lane and time; stages done; latest failed round with reason; running stage with activity and age, or the wait's end and reason; what follows); KeyBar and StatusBar follow, the first draw pads so the region's last line is on the window's last row, the state is mapped field for field from loop.DriveState and compared with loop.DriveLine in a test; every redrawn line is cut to one column less than the window; a draw deletes and rewrites the region's rows so only printed lines scroll; Region sheds what follows, the failed round, the stages done, then the card. Concern: the region is held to the window less one row, so in a window of one row nothing stands and the status bar is not kept, which the region test pins; the criterion says the status bar is kept.
  evidence: internal/surface/cli/drivescreen/outcome.go:46 — "return []Line{first, f.FitLine(second, room)}"
  evidence: internal/surface/cli/drivescreen/card.go:62 — "out := []RegionLine{{f.cardHeader(m, r, now, room), DropWithCard}}"
  evidence: internal/surface/cli/drivescreen/card.go:162 — "return f.squeeze(before, Span{a.Kind, style}, []Line{{{tail, style}}}, room)"
  evidence: internal/surface/cli/drivescreen/card_test.go:104 — "func TestCardAtEveryMomentAndWidthIsFiveLinesAtMostAndFitsTheRoom(t *testing.T) {"
  evidence: internal/surface/cli/drivescreen/live.go:199 — "blanks = max(0, f.Rows-(anchor-1)-len(newP)-len(newR))"
  evidence: internal/surface/cli/drivescreen/live_test.go:187 — "func TestLiveFirstDrawPutsTheStatusBarOnTheLastRow(t *testing.T) {"
  evidence: internal/surface/cli/drivescreen/live_test.go:161 — "func TestLivePrintsLinesAboveTheRegionAndOnlyThoseScroll(t *testing.T) {"
  evidence: internal/surface/cli/drain_drive_screen.go:156 — "st := drivescreen.State{Word: s.State, Since: s.Since, On: s.On, Do: s.Do, Written: s.Written,"
  evidence: internal/surface/cli/drain_drive_screen_test.go:376 — "want := loop.DriveLine(s, r.now)"
  evidence: internal/surface/cli/drain_drive_screen_test.go:302 — "if n := r.vt.wrapped(); n != 0 {"
  evidence: internal/surface/cli/drivescreen/region.go:87 — "for d := DropNext; count > rows && d > DropWithCard; d-- {"
  evidence: internal/surface/cli/drivescreen/region.go:57 — "if budget >= 1 && r.Status != nil {"
  evidence: internal/surface/cli/drivescreen/region_test.go:54 — "// No row is left beside the cursor's."
- ac-3 — MET: The key session's resize hook only notes the change; nothing is drawn until the size has held for ResizeSettle (350 ms); then the drive asks where the cursor is and Live.Repaint deletes from the region's top at the new width, writes again the remembered printed lines still on screen and one region. Tests repaint at every size from 20 by 6 to 120 by 40 and back and check one region and whole printed lines, and a pseudo-terminal test repaints after a window-size signal. Read, not run; the reflow assumption is a scope condition.
  evidence: internal/surface/cli/drivescreen/live.go:31 — "ResizeSettle = 350 * time.Millisecond"
  evidence: internal/surface/cli/drain_drive_screen.go:505 — "s.scheduleLocked(drivescreen.ResizeSettle)"
  evidence: internal/surface/cli/drain_drive_screen.go:531 — "_ = s.live.Repaint(f, row, s.printed, s.regionLines(now))"
  evidence: internal/surface/cli/drivescreen/live.go:297 — "b.WriteString("\x1b[" + strconv.Itoa(addr) + ";1H")"
  evidence: internal/surface/cli/drivescreen/live_test.go:260 — "func TestLiveRepaintsOneRegionAfterEveryResize(t *testing.T) {"
  evidence: internal/surface/cli/drain_drive_plain_test.go:204 — "func TestDriveRegionAtFiftyColumnsInAPseudoTerminalRepaintsOnAResize(t *testing.T) {"
- ac-4 — MET: driveWindow gives a region only where output is a terminal, input is that same terminal, TERM is set and not dumb and the look is not plain, and reads NO_COLOR for neither; plain lines are masked whole, carry the whole issue id and a `state:` line per change; colour off (term.Mono) drops only the hue code; high contrast writes no dim code and a word beside every mark; the plain look takes the plain lines; every mark has a glyph and a word and a test strips colour and checks every two states differ; every cut masks before it measures. Tests pin a pipe, TERM=dumb, TERM unset, another terminal as input and `--accessible plain` to one golden byte for byte.
  evidence: internal/surface/cli/drain_drive_term.go:78 — "terminal = ok && term.IsTerminal(i) && sameTerminal(o, i) && t != "" && t != "dumb" && cols >= drivescreen.MinWidth"
  evidence: internal/surface/cli/drain_drive_term.go:79 — "return cols, rows, terminal, terminal && look != drivescreen.LookPlain.String()"
  evidence: internal/surface/cli/drivescreen/plain.go:81 — "return f.Mask(line + f.shortForm(e))"
  evidence: internal/surface/cli/drivescreen/plain.go:248 — "return f.Mask(f.Clock(s.Written) + " state: " + f.StateLine(s, s.Written))"
  evidence: internal/surface/cli/drivescreen/style.go:237 — "if s.hue != noHue && f.Color != term.Mono {"
  evidence: internal/term/term.go:40 — "if getenv("NO_COLOR") != "" {"
  evidence: internal/surface/cli/drain_drive_screen_test.go:405 — "func TestDriveScreenWithNoColourMovesTheCursorAndPaintsNoColour(t *testing.T) {"
  evidence: internal/surface/cli/drivescreen/style.go:228 — "if !hc && s.has(dim) && !s.has(bold) {"
  evidence: internal/surface/cli/drivescreen/style.go:348 — "func (f Frame) Wordy() bool { return f.Look != LookStandard || f.ASCII() }"
  evidence: internal/surface/cli/drivescreen/style_test.go:190 — "func TestEveryTwoStatesDifferWithColourStripped(t *testing.T) {"
  evidence: internal/surface/cli/drivescreen/text.go:103 — "s = f.Mask(s)"
  evidence: internal/surface/cli/drivescreen/text_test.go:160 — "func TestAHostileTitleIsMaskedBeforeItIsMeasured(t *testing.T) {"
  evidence: internal/surface/cli/drain_drive_plain_test.go:74 — "func TestDrivePlainLinesWhereNoRegionMayBeDrawn(t *testing.T) {"
- ac-5 — MET_WITH_CONCERNS: Every event's Sentence goes to the log; the log's path is written once after the yes; the yours file and `abcd implement status` put what is the person's, with its whole id and a command composed from a validated id, one step away; the closing summary lists each yours entry with its whole id and its command on a line of its own; a wait's, hand-back's, set-aside's, pass-over's and stop's host-session words are kept as a Host detail and left out of the sentence. Concern: the filter covers the typed sites only. The `note` kind is said as written, and three note lines of the loop still quote `abcd implement step --run <id>`, a verb the loop's own hostOnlyVerbs names as a host session's, so they reach the screen, the plain output and the log; the range does not touch them and the tests that scan for the command replay a fixture that does not reach them. The receipt command the criterion's evidence names is gone from every line read.
  evidence: internal/surface/cli/drain_drive_screen.go:293 — "s.logLine(e.At, e.Sentence)"
  evidence: internal/surface/cli/drain_drive.go:1258 — "for _, l := range drivescreen.LogLines(frame, rel) {"
  evidence: internal/surface/cli/drain_drive_start_test.go:223 — "func TestDriveLogPathIsSaidOnceInTwoLinesAtFiftyAndOneAtEighty(t *testing.T) {"
  evidence: internal/surface/cli/build.go:909 — "renderDriveYours(w, yours)"
  evidence: internal/surface/cli/drivescreen/closing.go:98 — "add(append(lead, Span{r.Issue, Bold}))"
  evidence: internal/surface/cli/drivescreen/closing.go:107 — "add(Line{{indent + r.Command, Bold}})"
  evidence: internal/core/implement/loop/driveevent.go:275 — "p.Detail, p.Host = res.Next, true"
  evidence: internal/core/implement/loop/drivestate.go:110 — "var hostOnlyVerbs = []string{"implement receipt", "implement step"}"
  evidence: internal/core/implement/loop/terminal.go:773 — "t.emit(DriveEvent{Kind: EventNote, Sentence: fmt.Sprintf(format, args...)})"
  evidence: internal/core/implement/loop/terminal.go:5162 — "again = "step the run on with `abcd implement step --run " + termsafe.Sanitize(l.runID) + "`""
  evidence: internal/core/implement/loop/terminal.go:5228 — "or `abcd implement step --run " + runID + "` claims it and steps it on""
  evidence: internal/core/implement/loop/terminal.go:2336 — "acts := "a person steps it (`abcd implement step --run " + id + "`) or takes it over (`abcd implement resume --take " + id + "`)""
- ac-6 — MET: IDs.short lengthens an id's ending one digit at a time from four until no other id of the drive shares it, and the card shows that form; plain lines, the closing summary's yours entries and the yours list of `abcd implement status` carry the id whole, and outcome lines carry no id. Tests pin two ids sharing four digits and three sharing five.
  evidence: internal/surface/cli/drivescreen/text.go:222 — "for n := shortDigits; n < len(d); n++ {"
  evidence: internal/surface/cli/drivescreen/card.go:82 — "before = append(before, Span{f.ShortID(&m.IDs, r.Issue), Bold}, Span{" ", Style{}})"
  evidence: internal/surface/cli/drivescreen/text.go:241 — "if f.Plain() {"
  evidence: internal/surface/cli/drivescreen/closing.go:97 — "// The whole id stands on its line: an id is never cut."
  evidence: internal/surface/cli/drivescreen/text_test.go:296 — "func TestTwoIdsSharingTheirLastFourDigitsGetShortFormsThatDiffer(t *testing.T) {"
  evidence: internal/surface/cli/drivescreen/text_test.go:328 — "func TestThreeIdsSharingFiveDigitsGetSix(t *testing.T) {"

Gap audit:
- honoured:
  - A start of at most seven short lines, none wrapping at 50 columns, with the full plan on `?`.
    evidence: internal/surface/cli/drivescreen/start.go:26 — "const startWidth = 49"
    evidence: internal/surface/cli/drain_drive.go:598 — "for _, l := range drivescreen.PlanLines(plan, frame) {"
  - Two lines an issue above a card of at most five lines, a key bar and a status bar redrawn in place, with the status bar on the window's last row.
    evidence: internal/surface/cli/drain_drive_screen.go:428 — "return s.frame.Region(drivescreen.Region{"
    evidence: internal/surface/cli/drivescreen/live.go:199 — "blanks = max(0, f.Rows-(anchor-1)-len(newP)-len(newR))"
  - Marks and words carry every state and colour repeats them; `--accessible` chooses standard, high-contrast or plain.
    evidence: internal/surface/cli/drivescreen/style.go:311 — "MarkDone: {"✓", "ok", "done", Green},"
    evidence: internal/surface/cli/drain.go:406 — "return driveRefusal("--accessible takes %s (the value given is not repeated here)", driveLookChoices())"
  - Where output is not a terminal the drive writes plain lines with whole ids and no control codes.
    evidence: internal/surface/cli/drivescreen/plain.go:81 — "return f.Mask(line + f.shortForm(e))"
    evidence: internal/surface/cli/drivescreen/plain_test.go:85 — "func TestPlainLinesHoldNoControlByteAndEveryIDWhole(t *testing.T) {"
  - The loop hands the surface a typed event and the runner the kind of step its agent took, never the agent's words.
    evidence: internal/surface/cli/drain_drive.go:1095 — "Event: scr.event,"
    evidence: internal/core/runner/activity.go:24 — "ActivityCommand ActivityKind = "ran a command""
  - The full sentence is in the log, the log's path is shown once at the start, and the closing summary lists what is the person's with whole ids and commands.
    evidence: internal/surface/cli/drain_drive_screen.go:293 — "s.logLine(e.At, e.Sentence)"
    evidence: internal/surface/cli/drivescreen/closing.go:93 — "add(cut(Line{{"yours, to decide or to fix:", Bold.And(Magenta)}}))"
  - The wait lines no longer tell the reader to run `abcd implement receipt`: a step's Next written for a host session is kept as a Host detail and left out of the sentence.
    evidence: internal/core/implement/loop/driveevent.go:275 — "p.Detail, p.Host = res.Next, true"
    evidence: internal/core/implement/loop/driveevent_test.go:690 — "func TestDriveEventAReceiptWaitOnADrive(t *testing.T) {"
- diverged:
  - "No line shown to a person quotes a command meant for a host session" is delivered for the typed events only: three note lines of the loop still quote `abcd implement step --run <id>`, which the loop's own list names as a host session's verb, and a note is said as written on the screen, in plain output and in the log.
    evidence: internal/core/implement/loop/terminal.go:5162 — "again = "step the run on with `abcd implement step --run " + termsafe.Sanitize(l.runID) + "`""
    evidence: internal/core/implement/loop/terminal.go:5228 — "or `abcd implement step --run " + runID + "` claims it and steps it on""
    evidence: internal/core/implement/loop/terminal.go:2336 — "acts := "a person steps it (`abcd implement step --run " + id + "`) or takes it over (`abcd implement resume --take " + id + "`)""
    evidence: internal/surface/cli/drain_drive_screen.go:317 — "s.printed = append(s.printed, drivescreen.Line{{Text: ev.Sentence}})"
  - The live region keeps the status bar at every height but one: it is held to the window less one row, so a window of one row shows no status bar.
    evidence: internal/surface/cli/drivescreen/region.go:54 — "budget = f.Rows - 1"
    evidence: internal/surface/cli/drivescreen/region_test.go:54 — "// No row is left beside the cursor's."
  - The intent's legend gives a set-aside issue the `–` mark with the words set aside; the delivery draws a lane set aside with the waiting mark and names the `–` mark kept, by a recorded decision (dcn-2612030318174277).
    evidence: internal/surface/cli/drivescreen/model.go:367 — "return MarkWaiting"
    evidence: internal/surface/cli/drivescreen/style.go:318 — "MarkKept: {"–", "-", "kept", Style{}},"
  - "One step away at the terminal" is delivered as the scope's fallback: the closing summary, `abcd implement status` in a second terminal and the log's path. The yours window is the sibling intent's and is not built here; the key bar names the interrupt alone.
    evidence: internal/surface/cli/drivescreen/bars.go:33 — "func DriveKeys() []Key { return []Key{{"C-c", "stop"}} }"
    evidence: internal/surface/cli/drain_drive_yours.go:372 — "func renderDriveYours(w io.Writer, y *driveYours) {"
  - Below 50 columns the start's lines and the log's path are written whole and left to the terminal to wrap, where the scope says the same cuts apply below 50.
    evidence: internal/surface/cli/drivescreen/start.go:101 — "if f.Cols <= startWidth {"
- missing:
  - A window narrowed below 20 columns during a drive gets neither plain lines nor a redrawn region: the repaint waits for the window to widen, and until then the drive's lines reach only the log.
    evidence: internal/surface/cli/drain_drive_screen.go:522 — "// Too narrow for a region: it waits for the window to widen."
  - No test in the range drives the three note lines that quote `abcd implement step --run`; the scans for a host session's command run over the replayed fixture.
    evidence: internal/surface/cli/drain_drive_screen_test.go:466 — "for _, host := range []string{"abcd implement receipt", "abcd implement step"} {"
  - The mechanism's own refutation is still unmeasured: nothing in the tree shows whether a person returning after a day can tell what happened from the outcomes in the scrollback.
    evidence: .abcd/development/intents/shipped/itd-2611141610192096-a-drive-s-terminal-output-reads-at-a.md:168 — "which nothing has measured yet (F-8's refutation)"

Scope-condition dispositions:
- cond-2611251805245558 — narrowed: Width is measured by internal/textwidth's one rule and lines are cut from 20 columns up, with the region shedding lines; below 20 the drive writes plain lines, but that is decided once, from the window at the start, and the start's own lines are not cut below 50.
  narrowing: Holds for the window's size when the drive starts and for the region's lines: a window narrowed below 20 columns during a drive gets no plain lines and no redraw until it widens, and below 50 columns the start's lines and the log's path are written whole, not cut.
  evidence: internal/surface/cli/drivescreen/text.go:40 — "const MinWidth = 20"
  evidence: internal/surface/cli/drivescreen/text.go:84 — "return textwidth.Measure{AmbiguousWide: f.ASCII()}"
  evidence: internal/surface/cli/drain_drive_screen.go:522 — "// Too narrow for a region: it waits for the window to widen."
  evidence: internal/surface/cli/drivescreen/start.go:101 — "if f.Cols <= startWidth {"
- cond-2611251805240700 — survived: The live writer sends cursor up, line deletion, cursor addressing, the cursor-position question and sixteen-colour styles and no other escape; a terminal that does not answer in time gets a region that follows the text down; no terminal, another terminal as input, or TERM dumb or unset gives plain lines; NO_COLOR removes the hue code alone.
  evidence: internal/surface/cli/drivescreen/live.go:42 — "const askCursor = "\x1b[6n""
  evidence: internal/surface/cli/drain_drive_term.go:78 — "terminal = ok && term.IsTerminal(i) && sameTerminal(o, i) && t != "" && t != "dumb" && cols >= drivescreen.MinWidth"
  evidence: internal/surface/cli/drain_drive_term.go:328 — "case <-deadline.C:"
  evidence: internal/surface/cli/drivescreen/style.go:237 — "if s.hue != noHue && f.Color != term.Mono {"
- cond-2611251805245053 — survived: The status bar's state is loop.DriveState mapped field for field; the drawing package recomposes its line in the loop's form and a test holds it equal to loop.DriveLine for the same value, so no word or rule of the state is defined here.
  evidence: internal/surface/cli/drain_drive_screen.go:156 — "st := drivescreen.State{Word: s.State, Since: s.Since, On: s.On, Do: s.Do, Written: s.Written,"
  evidence: internal/surface/cli/drain_drive_screen_test.go:376 — "want := loop.DriveLine(s, r.now)"
  evidence: internal/surface/cli/drivescreen/bars_test.go:136 — "func TestStatusBarStatePartIsTheStateLine(t *testing.T) {"
- cond-2611251805240775 — survived: What the condition said was still to build is built in this range: the drive hands the loop's typed event and state to one screen writer, and the runner reports each step its agent takes to the loop.
  evidence: internal/surface/cli/drain_drive.go:1095 — "Event: scr.event,"
  evidence: internal/core/implement/loop/driveevent.go:86 — "type DriveEvent struct {"
  evidence: internal/core/implement/loop/driveevent.go:551 — "req.OnActivity = func(a runner.Activity) { on(run, lane, role, a) }"
- cond-2611251805247450 — survived: The yours window is not built in this range (the key bar names the interrupt alone), and the fallback the condition names is what was delivered: the closing summary, the yours list under `abcd implement status`, and the log's path said once.
  evidence: internal/surface/cli/drivescreen/bars.go:33 — "func DriveKeys() []Key { return []Key{{"C-c", "stop"}} }"
  evidence: internal/surface/cli/build.go:909 — "renderDriveYours(w, yours)"
  evidence: internal/surface/cli/drivescreen/closing.go:93 — "add(cut(Line{{"yours, to decide or to fix:", Bold.And(Magenta)}}))"
- cond-2612021752253911 — survived: The runner maps an event of its agent's stream to one of a closed list of kinds and its own clock's time, carrying no argument, path or text; the card leaves the part out where no activity of the round is known.
  evidence: internal/core/runner/activity.go:34 — "var ActivityKinds = []ActivityKind{ActivityCommand, ActivityEdit, ActivityRead, ActivitySearch, ActivityAgent,"
  evidence: internal/core/runner/activity.go:85 — "if k, known := claudeToolKinds[b.Name]; known {"
  evidence: internal/surface/cli/drivescreen/card.go:151 — "if a.At.IsZero() || a.At.Before(rd.Start) || a.Stage != "" && a.Stage != st.Name {"
- cond-2612021752250112 — survived: The repaint counts the rows a line takes as a terminal that lays its lines out again at the new width would, which is the assumption as stated; it is exercised on the test terminal and a pseudo-terminal only, and no artefact in the tree shows a run in Ghostty, iTerm2, Terminal.app or tmux.
  evidence: internal/surface/cli/drivescreen/live.go:73 — "// rowsOf is how many rows text takes in a window of f's columns that lays a"
  evidence: internal/surface/cli/drivescreen/live_test.go:260 — "func TestLiveRepaintsOneRegionAfterEveryResize(t *testing.T) {"
<!-- abcd-review-end receipt=rcp-764082425a2b -->

Note, 2026-12-05: the audit above read d7c59a07a, and the fixes that followed it, read at fe6c074d5, closed these of its entries. The audit itself stands as ingested.

- missing, a window narrowed below 20 columns during a drive waits for it to widen: closed. `driveScreen.plainFromLocked` (internal/surface/cli/drain_drive_screen.go:577 at fe6c074d5) ends the region, writes what was owed and goes on in plain lines, pinned by `TestDriveScreenNarrowedBelowTwentyColumnsGoesOnInPlainLines` and `TestDriveScreenFinishedInANarrowedWindowDrawsNoWideRegion`. This also closes the first half of cond-2611251805245558's narrowing; its second half, the start's lines and the log's path written whole below 50 columns, stands.
- diverged, three note lines quote `abcd implement step --run`, and ac-5's concern on the same lines: closed. `hostFreeNoteEvent` (internal/core/implement/loop/driveevent.go:213 at fe6c074d5) takes every event the terminal says and leaves the parts naming a host session's command out of a note's sentence, keeping them as the Host detail and the whole note in Full for the log.
- missing, no test drives those note lines: closed by internal/core/implement/loop/terminal_hostfree_test.go, `TestEveryNoteTheTerminalSaysNamesNoHostVerb` among its tests.
- diverged, a set-aside lane drawn with the waiting mark and the `–` mark named kept: half closed. `MarkKept` is removed from internal/surface/cli/drivescreen/style.go; a lane set aside is still drawn with the waiting mark by dcn-2612030318174277, so the departure from the legend stands.
