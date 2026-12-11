---
id: itd-2611150636498012
slug: the-autonomous-run-gets-a-refreshed
spec_id: spc-2611251808081374
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2611141610192096]
severity: minor
related_intents: [itd-2611141610197753, itd-2611141507299828, itd-2610030810370060, itd-2612111629101711]
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# The autonomous run gets a refreshed terminal interface and a headless mode

## Press Release

> **The autonomous run gets a refreshed command line and terminal interface, and a headless mode a native app can connect to.** While a drive runs at a terminal, the key bar under the lane card names the keys that work. `q` asks before it stops anything: after this issue, now, or not at all, and it says what each answer means for the issue being worked. `?` opens a window with every key, and `y` a window with every issue that is waiting for the person, each with its whole id, the request made of them and the command for it. `f` opens a full-screen view of the whole drive: every issue in a list grouped by what it needs, a quick view beside it, and Enter to go into an issue's timeline, a stage and a reviewer's finding; Esc comes back one level, and at the top returns to the inline view with the scrollback as it was. `a` changes the look between standard, high contrast and plain. The same run can be started with no terminal interface at all, in a headless mode that reports the same state and takes the same stops, so that a native macOS app can later connect to the command line.

> "I wanted to stop it after the issue it was on, and I did not want to learn a command for that. I press q, it asks, I press a." — Iris, a product thinker (they/them)

> "When I come back after an hour I press f and read what landed and what is mine, and I go into the one that failed to see what the reviewer said." — Nia, a technical facilitator (they/them)

## What It Looks Like

The mock-ups below are drawn for this record, with sample issues of its own. Every id in them is an invented sample and names no record. They restate the approved design, version 2 of the drive display mock (22 November 2026), which followed lab-261121165511-eb3da77; the mock and the lab are private design material and no file of either is in the repository. The words are illustrations, and the layout and the keys are the design. The card, the key bar and the status bar are those of itd-2611141610192096.

The inline view at rest, at 80 columns. The key bar names only what the view needs; `y yours` is there while anything is the person's:

```text
▸ 0412 A stale lock blocks the status line · lane-1 · 14m
✓ worktree, brief 19s
⠇ implement 12m · edited a file, 40s ago
then validate, preflight, land
q stop  y yours  ? help
 ▸ working 14m   4/9 · 1 landed · 1 in hand · 5 queued   ! 2 yours        09:43
```

After `q`, or Ctrl-C once. Nothing has changed yet, and `k` or Esc leaves the drive as it was:

```text
 a: 0412 runs to its end first · n: 0412 stops where it is, on its branch
 stop the drive?  a after this issue · n now · k keep going
 ▸ working 14m   4/9 · 1 landed · 1 in hand · 5 queued   ! 2 yours        09:43
```

After `a`. The bar says what is pending, and both ways out are still on the key bar:

```text
n stop now  k keep going  y yours  ? help
 ▸ working 15m · stops after 0412   4/9 · 1 landed   ! 2 yours            09:44
```

The yours window, opened with `y` over either view. The drive runs on underneath. Its two ids are invented samples and name no record:

```text
┌─ yours · 2 ──────────────────────────────────────────────────┐
│ ! iss-2611301204110007                                       │
│   The intake page loses its filter                           │
│   decide what the filter keeps, then queue the issue again   │
│   abcd decide "<what the filter keeps>"                      │
│                                                              │
│ ! iss-2611301339470266                                       │
│   The guard reads a linked folder                            │
│   fix the path the security reviewer found, then build it    │
│   abcd build iss-2611301339470266                            │
│                                                              │
│ RET open · w copy the command · esc close                    │
└──────────────────────────────────────────────────────────────┘
```

The full-screen view, opened with `f`, at 90 columns: a title bar with what has happened since the person last looked, the list and the quick view of the highlighted row, the key bar and the same status bar. Its ids are invented samples and name no record:

```text
 abcd drain                                          since 09:20: 1 landed, 1 handed back
┌─ runs 9 ───────────────────────────────┬─ 0007 ────────────────────────────────────────┐
│ needs you · 2, 1 new                   │ ! needs you: decide what the filter keeps,    │
│   ! The intake page loses its filter   │   then queue the issue again                  │
│     a decision on the filter           │   abcd decide "<what the filter keeps>"       │
│ ● ! The guard reads a linked folder    │                                               │
│     a look at a security finding       │ iss-2611301204110007                          │
│ running · 1                            │ The intake page loses its filter              │
│   ▸ 0412 A stale lock blo…  implement  │                                               │
│ queued · 5                             │ handed back before its lane opened: needs a   │
│   ◦ 0733 The dry run prints records    │ decision record                               │
│   ◦ 0951 The changelog skips a revert  │                                               │
│ done · 1, 1 new                        │ latest                                        │
│ ● ✓ The board cuts a long title mid-w… │ 09:29 ! handed back before its lane opened    │
│     PR #1811: landed in 28m, 1 retry   │                                               │
└────────────────────────────────────────┴───────────────────────────────────────────────┘
RET open  esc inline  TAB pane  C-s find  / filter  w copy  y yours  ? help
 ▸ working 14m   4/9 · 1 landed · 1 in hand · 5 queued   ! 2 yours                  09:43
```

A headless run, as the app that started it reads it, one JSON value a line (two of the messages, shortened; the id is an invented sample and names no record):

```text
{"type":"state","state":{"word":"working","since":"…","stop_after":null},"lanes":{…},"lane":{…}}
{"type":"event","at":"…","kind":"handed-back","issue":"iss-2611301204110007","ask":"…","command":"…"}
```

## Why This Matters

The drive's terminal today takes one answer at its start and an interrupt after that. An interrupt stops the drive at once and leaves a lane to take up, and the incident note records what a stop by signal cost a person (`.abcd/development/research/notes/drive-operations-2026-11.md`, events 7 to 9). A person who comes back to a long drive has only the scrollback to learn what landed, what failed and what is waiting for them.

The record first answered this with a list of options under a footer, moved through with Space and accepted with Enter (the rulings of 2026-11-15 and 2026-11-25). Between those two dates the product thinker looked at a working mock of the display in three terminals and approved its second version (2026-11-22). That mock was never cited by this record, and the planning of 2026-11-25 was run without it. The record is now written to it:

- The keys are named on the screen and each does one thing. There is no list to move through.
- A stop is asked about before it is made, and the question says what happens to the issue in hand.
- Everything waiting for the person is one key away, with the whole id and the command.
- The whole drive can be read in a full-screen view and left again without losing the scrollback.
- The look can be changed for a person who needs more contrast or no redrawing.

lab-261121165511-eb3da77 found two things this record had wrong or open. It said the repository has no code for reading single keys; since 3 October 2026 the tree has held everything needed (a raw terminal session, a decoder for key bytes, a redraw in place, a resolver for the colour mode, a reader of the window's size, and the masking of text abcd did not write), none of it used by the drive (F-2). And it found that redrawing a region does not survive a resize, and that a view taking the whole window is the only one that has to switch to a second screen, place the cursor by row and column, and hide it (F-6).

### Who it is for

- The product thinker (Iris), who starts a drive, looks in on it and sometimes wants it to finish what it is doing and stop.
- The technical facilitator (Nia), who watches the drive in a narrow pane, comes back to it after an hour, and who would build or use an app that shows the same state.

### What a person does

- Presses `q` and answers the question, to stop the drive after the issue in hand or now.
- Presses `y` to see what is waiting for them, and `w` to copy a command.
- Presses `f` to read the whole drive, moves with the arrows, goes in with Enter and back with Esc.
- Presses `a` to change the look, or `?` for every key.
- Starts the run headless when an app, and not a terminal, is to show it.

### What a person sees

- A key bar that names the keys that work where they are, and a question before any stop.
- Two windows, help and yours, over either view.
- A full-screen list of every issue of the drive, grouped as needs you, running, waiting, queued and done, with a quick view, a timeline, the stages and the findings.
- In an app connected to a headless run: the same state, the same lanes, the same events and the same stops.

### What a person never has to know

- A command or a signal for stopping after the issue in hand.
- An Emacs or a vi key: the arrows, Enter, Esc and the letters on the key bar are enough, and the other keys are in the help window for those who use them.
- Which process the app talks to, or how.

## Mechanism

We expect a person to stop a drive after its lane without a lane left to take up, because the stop is asked about on the screen, its two forms are one key apart, and a stray key changes nothing until the question is answered. Shown wrong if people still interrupt the drive twice when they mean to stop it after the lane, which the run's record of how each stop was set can count. We expect a person who returns to a drive to learn what happened without the log, because the full-screen view groups every issue by what it needs and marks what is new since they last looked. Shown wrong if they still open the log first. We expect one headless interface to serve both the terminal and an app, because both then read state the loop hands out as typed values and neither reads it back out of sentences. Shown wrong if the terminal interface needs something the headless interface cannot carry.

## Scope Conditions

- A terminal that can hand the drive single key presses. The repository has the pieces (`internal/term/raw.go`, the key decoder of the interviews), and the display of itd-2611141610192096 adds a key mode that leaves the terminal's signals and output processing alone; this intent reads keys through it. <!-- cond: cond-2611251808084722 -->
- Where input is not a terminal, no key is read and no key bar is drawn. The drive writes plain lines, and an interrupt or the headless mode carries the stop. <!-- cond: cond-2611251808084851 -->
- The card, the status bar and their words are those of itd-2611141610192096 and itd-2611141610197753. This intent adds the keys, the stop question, the two windows and the full-screen view. <!-- cond: cond-2611251808088680 -->
- A stop after the lane in hand is recorded state a person sets, as every stop is (adr-2611050740453233). Its place among the existing stops is settled by spc-2611251808081374: every other stop still wins. <!-- cond: cond-2611251808083254 -->
- The native app is not part of this intent. The headless mode is built so that one can connect later, on the same machine and for the same account. <!-- cond: cond-2611251808084304 -->
- The full-screen view needs a window of 40 columns and 10 rows; two panes need 90 columns. Ghostty is the first target, and iTerm2 and Terminal.app are checked. <!-- cond: cond-2612021752259387 -->
- A terminal feature beyond the redraw (frames written as one, a keyboard protocol, focus, links, a progress report, a notification, the window's title, a copy to the clipboard) is used only where the terminal answered: a feature with a question of its own waits for that answer, the link, the progress report and the window's title wait for an answer to any question, and the copy waits for the answer to the keyboard question. The drive works without each. <!-- cond: cond-2612021752252460 -->

## What's Out of Scope

- The native macOS app itself.
- A connection from another machine or another account.
- Answering a held issue from the yours window: picking an answer to a decision, letting the drain take an issue it held by rule, trying a lane again with an answer. The mock draws it and fakes its effect. It is the draft itd-2612021739206355, and the window built here lists, opens and copies.
- The state's words and stall rules (itd-2611141610197753).
- The host status line's row (itd-2611141507299828).
- The mouse. The wheel moves the selection where the terminal sends it as arrow keys.
- Keys a person can change, and themes beyond the three presets.

## Acceptance Criteria

- **Given** a drive drawing the board of runs at a terminal whose keys it reads, **when** it runs, **then** the board's key line names only keys that work in the view in hand, each by its key and a word, keeping the stop key (or back) whole where the window is too narrow for the rest, and a key the view does not take does nothing. (Restated against the board on 2026-12-11; the `?` window moved to itd-2612111629101711, decision 15.)
- **Given** that drive, **when** a person presses `q`, or Ctrl-C once, **then** nothing about the run changes, and the key bar's row asks whether to stop after this issue, now, or not at all, and the row above says what each answer means for the issue being worked; **when** they answer `k` or press Esc, **then** the drive is exactly as it was.
- **Given** the stop question, **when** a person answers `a`, **then** the lane in hand runs to its end, no further lane opens, the drive stops with exit 0, and the status bar, the state of itd-2611141610197753 and the run's record say that a person set the stop from the terminal; **and** until that lane ends the key bar offers `n` to stop now and `k` to keep going, and `k` withdraws the stop.
- **Given** the stop question, **when** a person answers `n`, or presses Ctrl-C a second time within two seconds of the first, **then** the drive stops now in order, as today's first interrupt does: an agent in a call finishes that call, the lane is left on its branch and its reservation released; **when** they interrupt once more, **then** the agent is killed at once.
- **Given** a drive that reads no key (a pipe, or headless), **when** it is interrupted once, **then** the lane in hand runs to its end, no further lane opens, and the drive says how to stop it now; a second interrupt stops it now in order; a third kills. A termination and a hang-up stop it now, as today. The start and the command's page say what an interrupt does in each case (decisions 6 and 9).
- **Given** a drive drawing the board, **when** a person presses `y`, **then** the yours view lists what is theirs in groups (what is stuck, what waits on their own session, and the decisions by kind), each kind with its count and the one command that shows its runs, or says that nothing is theirs; Enter opens the newest run of the group selected, Esc goes back to the board, the view acts on no issue, and the drive runs on meanwhile. (Restated against the board on 2026-12-11; the copy key and the `?` window moved to itd-2612111629101711, decision 15.)
- ~~The full-screen view~~ moved to itd-2612111629101711 on 2026-12-11 (decision 15, dcn-2612111606591165); the number is kept so the criteria after it keep theirs.
- ~~Search, filter and copy in the full-screen view~~ moved to itd-2612111629101711 on 2026-12-11 (decision 15, dcn-2612111606591165); the number is kept.
- ~~Side-by-side and one-pane layouts of the full-screen view~~ moved to itd-2612111629101711 on 2026-12-11 (decision 15, dcn-2612111606591165); the number is kept.
- **Given** a drive started with `--accessible high-contrast`, **then** it draws the board with no dim text, bright colours and a word beside every mark; **given** `--accessible plain`, **then** it writes plain lines with no colour, ASCII marks, no animation and no control code, and reads no key, so an interrupt acts as it does where no key is read. The look is chosen at the start, with no key to switch it (dcn-2612080930210919). **Given** `NO_COLOR`, **then** no colour code is written in any look and the keys still work. (Restated on 2026-12-11; the look key moved to itd-2612111629101711, decision 15.)
  - Evidence: itd-2610030810370060, criterion B4.
- **Given** output that is not a terminal, input that is not the output's terminal, or `TERM=dumb` or unset, **when** the drive runs, **then** no key is read, no key bar, no redrawn region and no control code is written, and the output is the plain lines of itd-2611141610192096. **Given** text pasted into the drive's terminal, in any look, **then** no stop is set and no window acts on it, but for the two residuals decision 14 names: an interrupt byte inside the text raises the signal as it does today, and a paste over a link slow enough to space its keys more than 100 milliseconds apart can pass where the terminal has not confirmed bracketed paste.
  - Evidence: itd-2610030810370060, criteria B3 and B4.
- ~~Asking the terminal what it can do~~ moved to itd-2612111629101711 on 2026-12-11 (decision 15, dcn-2612111606591165); the number is kept.
  - Evidence: lab-261121165511-eb3da77, F-6.
- **Given** an issue title or any other text the drive did not write, **when** it is drawn in a view or a window, put in the window's title, a notification or a link, copied, or sent over the headless interface, **then** it is made safe first, and what is copied is only an id or a command the drive composed.
  - Evidence: itd-2610030810370060, criterion B7.
- **Given** a run that an app started in headless mode as its own child process, **when** the app reads the run's standard output and writes to its standard input, one JSON value a line, **then** it can read the state, the progress of the lanes, the lane in hand and every event as typed values, and can set and withdraw the stop after the lane and stop the drive now, with the same effect and the same record as the keys. Nothing but that process's starter can reach the run: the drive opens no socket, writes no token and listens on nothing but its own pipes (decisions 1 and 2).
- **Given** a headless run and a terminal run of the same recorded fixture, **when** both are read, **then** the state, the lanes and the events agree in every value.
- **Given** a headless run whose client is slow or silent, **when** it runs, **then** the drive waits on no client and works as a drive with plain lines does; **given** a client that has gone, so that either pipe is closed, **then** the drive takes it as a hang-up and stops in order now, as a drive whose terminal closed does (decision 1).

## Open Questions

_All resolved on 2026-11-25: questions 1 and 3 to 6 by the product thinker, and question 2 by the technical facilitator as a consequence of question 1 (decisions 1 to 6). Each question is kept below as it was put, with the answers that could be defended, and the answer taken is marked. Three of those answers are changed in part by the mock the product thinker approved on 2026-11-22 (decision 7); the product thinker ruled on 2026-12-02 that the mock holds in each (dcn-2612022147121907), and the ruling stands under each decision._

1. **What is the headless interface?**
   - A local socket with a versioned message protocol. An app can connect to a run that is already going, and more than one client can read. Cost: a protocol to design, version and keep; a socket's place and lifetime to manage across a stop and a restart.
   - JSON lines on the standard input and output of one long-running process that the app starts. No address to find, and the process ends with the app. Cost: the app cannot join a drive a person started at a terminal, and only the starter can read it.
   - The existing `--json` outputs, polled. Nothing new to keep running, and every verb's output is already there. Cost: no event arrives until the next poll, each poll starts a process, and setting an option is a separate command with its own race against the loop.
   - Resolved (decision 1): JSON lines on the standard input and output of a process the app starts.

2. **How does the command line know that the app is the person's own, on the same machine?**
   - The interface is reachable only by the account that started the run, by where it is kept and who may open it. Cost: nothing tells two programs of the same account apart.
   - The run writes a one-time value where only the account can read it, and a client presents it. Cost: one more thing to create, store and clear, and an app has to find it.
   - The app starts the process itself and talks to its own child. Cost: this fits only the second answer to question 1.
   - Resolved (decision 2): the app talks to its own child, which follows from decision 1.

3. **What does the menu offer beyond stopping after the lane?**
   - Only the two options: carry on, and stop after this lane. Cost: every other wish still needs a second terminal.
   - Also showing detail: the full sentence of the last event that may need a person, and the log's path. Cost: the menu both shows and changes things, and a person has to read which.
   - Also acting on the run: stop now, set the lane in hand aside, open no new lane until told. Cost: each is a new recorded state with its own rules, and a longer list makes the option that does nothing harder to return to.
   - Resolved (decision 3): the two options and options that show detail; none that acts on the run.

4. **Does the refresh cover only the drive, or every interactive verb?**
   - Only the drive. Cost: the plain-terminal interviews and the build keep their own way of asking, and a person learns two.
   - The drive first, with the keys and the option line written so the other interactive verbs can take them. Cost: a shared piece designed before its second user exists.
   - Every interactive verb at once. Cost: a large change to verbs whose criteria on plain output and on answers from a file were confirmed separately (itd-2610030810370060).
   - Resolved (decision 4): the drive first, with the keys built as a shared piece.

5. **How do screen readers and piped output fare?** The plain-terminal interview intent's criteria on plain output apply.
   - The plain output is the accessible form: a person using a screen reader runs the drive with output that is not redrawn, and sets an option by a flag or a second command. Cost: that person has no option line and no single key.
   - A setting that keeps the keys and writes each change of option as a new plain line, with no redrawing. Cost: a third way of drawing to build and test.
   - The headless interface is the accessible form, and an app speaks for it. Cost: nothing until an app exists.
   - Resolved (decision 5): the future app is the accessible form, and the terminal keeps plain lines; nothing extra is built in the terminal.

6. **Does the first interrupt change its meaning?** The terminal-output draft's DQ-11 offered "stop after the current lane" as the first interrupt's meaning. The ruling puts it in the menu.
   - An interrupt keeps today's meaning and stops at once. Cost: the quickest key still leaves a lane to take up.
   - The first interrupt stops after the lane and a second stops at once. Cost: it changes what an interrupt does today, and there are then two ways to ask for the same stop.
   - Resolved (decision 6): the first interrupt stops after the lane and a second stops at once.

## Decisions

Decisions 1 and 3 to 6 are the product thinker's, given in the planning interview of 2026-11-25; decision 2 the technical facilitator settled the same day as a consequence of decision 1. Decision 7 is the product thinker's approval of 2026-11-22, recorded on 2026-12-02. Decisions 8 to 13 are the planning session's of 2026-12-02, for the technical facilitator's review, and decision 14 the coordinating session's of the same day. Decision 15 is the closing session's of 2026-12-11, under the technical facilitator on auto.

1. **The app starts the drive as its own child and speaks JSON lines over its pipes** (product thinker, 2026-11-25; formerly question 1).
   - Answer: the headless interface is one JSON value a line on the standard input and output of a drive the app starts itself. The app does not join a drive a person started at a terminal.
   - What it costs: only the app that started a run can read it, and a drive started at a terminal stays the terminal's. There is no address to find, and the process ends with the app.
   - How a client's going is read (settled by the spec's review, 2026-11-25): when either pipe closes, the drive takes it as a hang-up and stops in order now, as a drive whose terminal closed does. A client that is slow or silent is still never waited on.
2. **The drive trusts only its own parent, over its own pipes** (technical facilitator, 2026-11-25, as a consequence of decision 1; formerly question 2).
   - Answer: the program that started the drive and holds its standard input and output is the app, so the drive needs no token and opens no socket. Nothing else on the machine can reach it.
   - What it costs: nothing beyond decision 1's own cost; a second reader, or a client on another machine or account, has no way in, which is out of scope already.
3. **The menu also shows detail, and never acts on the run** (product thinker, 2026-11-25; formerly question 3).
   - Answer as given: besides carrying on and stopping after this lane, the list offers options that show detail (the full sentence of the last event that may need a person, and the log's path) and no option that acts on the run (stop now, set the lane aside, open no new lane).
   - **Ruled 2026-12-02 by the product thinker (dcn-2612022147121907): the mock holds.** The mock has no list. What shows detail is now the yours window, the help window and the full-screen view, which act on nothing, so that half of the answer of 2026-11-25 stands. The stop question offers stopping now beside stopping after this issue, and a stop after the issue can be withdrawn until the lane ends; both act on the run, and both are now allowed on a key. Setting a lane aside and holding new lanes stay off the keys.
4. **The drive first, with the keys as a shared piece** (product thinker, 2026-11-25; formerly question 4).
   - Answer: this intent builds the drive's interface, and the keys are built as a piece the other interactive verbs (the interviews, the build) adopt in a later release. Since decision 7 the shared piece is the key names, their decoder and the key bar, where it was the option line.
   - What it costs: a shared piece designed before its second user exists, and until that release a person meets two ways of asking.
5. **The future app is the accessible form; the terminal keeps plain lines** (product thinker, 2026-11-25; formerly question 5).
   - Answer as given: where output is piped or read by a screen reader, the terminal writes plain lines, as the plain-output criterion already says. Nothing extra is built in the terminal for it, and the native app, when it exists, is the accessible way to set a stop.
   - **Ruled 2026-12-02 by the product thinker (dcn-2612022147121907): the mock holds.** Two things are built in the terminal: a high-contrast look, and a plain look that keeps the keys and adds a line for each change with no redrawing. The second is the answer to question 5 that was not taken on 2026-11-25, at the cost named there, a third way of drawing to build and test. A drive started in the plain look at a terminal reads keys. A pipe still gets plain lines and no key.
6. **Ctrl-C takes two steps** (product thinker, 2026-11-25; formerly question 6).
   - Answer as given: the first interrupt stops the drive after the lane in hand and says so, with how to stop it now; a second interrupt stops it at once.
   - How "at once" is read (settled by the spec's review, 2026-11-25): it is the phrase this intent's question used for today's first interrupt, so the second press does today's orderly stop now (an agent in a call finishes that call, the lane is left on its branch and its reservation released), and today's hard kill moves to a third press.
   - **Ruled 2026-12-02 by the product thinker (dcn-2612022147121907): the mock holds.** The answer of 2026-11-25 holds unchanged wherever the drive reads no key: a pipe and the headless mode. Where the drive reads keys, the first Ctrl-C asks the stop question and sets nothing, and a second within two seconds stops now (decision 9). The difference is one case: a first Ctrl-C that nobody follows with an answer leaves the drive running, where the earlier answer would have stopped it after its lane.
   - What it costs and departs from: it changes what an interrupt means today. itd-2610222215485265's decision 13 is amended to match, in both cases.
7. **The keys, the stop question, the two windows and the full-screen view are those of mock version 2** (product thinker, 2026-11-22, as the handover of 2026-12-02 reports; recorded in dcn-2612021739008174).
   - Answer: the product thinker looked at version 1 of the drive display mock in Ghostty, iTerm2 and Terminal.app, asked for version 2 and approved it. It supersedes the option list of Space and Enter (decision 1 of itd-2611141610192096) and the footer it stood under.
   - Evidence: lab-261121165511-eb3da77, F-2 (the repository can read single keys), F-6 (what a full screen needs) and F-8 (the lab kept the full screen out of its own recommendation, as the record then ruled; the product thinker asked for it in version 2).
   - What it changes here: a full-screen view is in scope, the criteria are rewritten, and decisions 3, 5 and 6 differ from it in part; the product thinker ruled for the mock on each on 2026-12-02 (dcn-2612022147121907).
8. **The yours window lists, opens and copies; answering from it is a draft of its own** (planning session, 2026-12-02; dcn-2612021739432722). The mock lets a person pick an answer, let the drain take a held issue or keep it, and fakes the effect. Each of those writes to the shared ledger or releases what a rule held, on one key press, which is a trust rule this intent never weighed. It is filed as itd-2612021739206355.
9. **Where the drive reads keys, a stop is asked about first** (planning session, 2026-12-02). `q`, Ctrl-C and `C-x C-c` open the stop question and set nothing. `a` sets the stop after the lane in hand; `n`, or a second Ctrl-C within two seconds of the first, stops now in order; `k`, Esc or `C-g` keeps going. A stop after the lane can be withdrawn with `k` until that lane ends. Once the drive is stopping now, any interrupt kills, as today's second signal does. Ctrl-C is the same whether it arrives as the terminal's signal or as a key. Where no key is read, decision 6 stands as given.
10. **The spec is split at the headless mode** (planning session, 2026-12-02; dcn-2612021739062131). The terminal half lands as one pull request and closes the spec with a remainder; the headless half is the follow-on spec. The intent stays planned until both have landed.
11. **Control strings carry only what the drive composed or made safe** (planning session, 2026-12-02). A link is put on a pull request's number alone, to the forge the checkout's remote names, over https, its address rebuilt from the remote's host and path alone, so a user or a token the remote carries never reaches the terminal. A notification and the window's title carry the drive's own words, counts and whole ids, and a title only after it is masked and its separators removed. A copy carries a whole id or a command the drive composed, never text an agent or an issue wrote.
12. **F-2 is fixed in this record** (planning session, 2026-12-02). The earlier scope condition denied that the repository could put a terminal into a mode that delivers one key at a time. lab-261121165511-eb3da77 showed it has had one since 2026-10-03, with a key decoder beside it, and the condition now says so. The keys are built on those pieces and on the key mode the display adds, under the principle of one canonical primitive.
13. **A stopped drive exits with the mock's codes** (planning session, 2026-12-02; dcn-2612022147133051). 0 for a stop the person chose at the question, after the issue or now, and for a stop after the lane; 130 for an interrupt that stopped the drive now or killed it; 143 on a termination; 129 on a hang-up, a headless client that has gone included. Today every first signal exits 3. The override that exits 3 when the drive held issues back stays ahead of these.
14. **The plain look writes no escape byte, and a stop there takes the same key twice** (coordinating session, 2026-12-02; dcn-2612022215599599, refined by dcn-2612022238189428). A drive in the plain look reads keys and switches nothing on in the terminal, bracketed paste included. An answer that sets, makes or withdraws a stop counts there only on a second press of the same key, between 100 milliseconds and five seconds after the first. A press that comes sooner, or in the same read, counts with the first as one press and the drive asks again; a press that comes later is a new first press and the drive asks again, so no press is lost. The costs: a second key press for a person in that look, a very fast double tap that is asked again, and a first press that stays pending for five seconds. What remains: an interrupt byte inside pasted text raises the signal as it does today, and a paste over a very slow link could pass the guard. The same two remain in the looks that redraw wherever the terminal has not confirmed bracketed paste, since there a key that sets, makes or withdraws a stop counts only 100 milliseconds or more after the key before it (spc-2611251808081374).
15. **The terminal half closes against the board, and what the board dropped moves to a draft of its own** (closing session, 2026-12-11; dcn-2612111606591165). The board of runs (dcn-2612080855587672) replaced the inline key bar, the two windows and the full-screen view before any of them reached a person, and the probe of the terminal's features was deleted for want of a caller, so spc-2611251808081374 closed with steps 1 to 3 landed and steps 4 to 9 each saying what of it survives. Criteria 1, 6 and 10 are restated against the board as built: its key line, its yours view, and looks chosen at the start with no key to switch them (dcn-2612080930210919). Criteria 7, 8, 9 and 12, the look key of criterion 10, and the `?` window and the copy key of criteria 1 and 6 move to the draft itd-2612111629101711, which asks for them on top of the board if they are still wanted; they are struck in place so the other criteria keep their numbers. Since the plain look reads no key (0bcbcab4a), the twice-pressed answer of decision 14 has no key to apply to, and an interrupt there acts as criterion 5 says. What it costs: the full view, search, copy and the terminal's features wait on that draft's planning.

## Typed Links

- builds_on: itd-2611141610192096 (a drive's terminal output reads at a glance). This intent adds the keys to that display's key bar, and the windows and the full-screen view over it.
- related: itd-2612111629101711 (the board of runs gets a full view, search and terminal features, a draft). Criteria 7, 8, 9 and 12 and parts of criteria 1, 6 and 10 moved there on 2026-12-11 (decision 15, dcn-2612111606591165).
- built on by: itd-2612021739206355 (a person answers a held issue from the drive's terminal, a draft).
- refines: itd-2610222215485265 decision 13 (what the first interrupt does), in the case where the drive reads keys; that intent's interrupt criterion is amended to the case where it reads none.
- related: itd-2611141610197753 (a drive carries on from one command, and says in one line when it cannot). Its state is in the status bar, and a stop set from the keys is one more way a stop is set in the state it stores.
- related: itd-2611141507299828 (the status line shows the progress of the lanes). It shows the same stored state in the host's row, and a headless interface would hand out the values it reads.
- related: itd-2610030810370060 (a person can run abcd's interviews in a plain terminal). Its criteria B3, B4 and B7 on plain output, colour and text the program did not write are followed here, and its key decoder is the one extended.
- evidence: lab-261121165511-eb3da77 (findings F-2, F-6 and F-8); the drive display mock, version 2 (22 November 2026); `.abcd/development/research/notes/drive-operations-2026-11.md`, events 5 and 7 to 9; `.abcd/development/research/notes/autonomous-run-2026-11-14.md`; lab-261114145658-67e1f9b, F-11 and F-13, cited by the earlier text and held by neither computer.
- decisions: dcn-2612021739008174 (the mock replaces the option list), dcn-2612021739062131 (the split at headless), dcn-2612021739432722 (the routing), dcn-2612021739040334 (ids), dcn-2612021739058762 (width), dcn-2612022147121907 (the product thinker's ruling of 2026-12-02 on decisions 3, 5 and 6), dcn-2612022147133051 (exits), dcn-2612022215599599 (the plain look writes no escape byte, and a stop there takes the same key twice), dcn-2612022238189428 (no press is lost, and the second has five seconds), dcn-2612041848048371 (the drive's key decoding is `ask.KeyStream`, and `ask.DecodeKeys` stays as the interviews have it), dcn-2612111606591165 (the terminal half closes against the board; decision 15).

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
