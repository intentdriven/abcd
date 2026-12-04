---
id: spc-2611251805244246
slug: a-drive-s-terminal-output-reads-at-a
intent: itd-2611141610192096
origin: researcher-authored
production_mode: hand-written
---
# A drive's terminal output reads at a glance

## Summary

This spec delivers itd-2611141610192096. `abcd drain --drive` starts with at most seven short lines, and `?` at its question shows the full plan wrapped at word breaks. While the drive runs at a terminal, each issue it finishes, hands back or sets aside is two lines in the scrollback, and below them a live region is redrawn in place: a card of at most five lines for the lane in hand, a key bar, and a status bar on the window's last row that carries the state of itd-2611141610197753. Where the output is not a terminal, the input is not that terminal, or `TERM` is `dumb` or unset, the drive writes plain lines with whole ids and no control code. The log holds the full sentence of every event, its path is shown once after the yes, the closing summary lists what is the person's, and no line the drive writes quotes a command meant for a host session.

**The design is version 2 of the drive display mock (22 November 2026)**, which the product thinker approved on 2026-11-22 (dcn-2612021739008174; the intent's decision 6). The mock followed lab-261121165511-eb3da77, which drew five candidate displays from one fixture and recommended the lane card (F-8), because on the last screen the card names everything looked for and the footer loses the run and an earlier retry (F-7). The lab's other findings are answered here: F-1 (today's start is at least 37 rows at 50 columns) by the start; F-3 (four digits of an id collide in long drives) by dcn-2612021739040334; F-4 (no width rule was named) by dcn-2612021739058762; F-5 (colour) by colour as a second channel; F-6 (a redraw does not survive a resize) by the redraw after a resize.

**This supersedes the spec of 2026-11-25**, which built the footer of three live lines that the intent's decision 3 chose on 2026-11-15 from lab-261114145658-67e1f9b. Neither computer that works on this record holds that lab, and no finding of it is relied on here. dcn-2611141613199819 is not superseded: it holds the decisions of 2026-11-14 for itd-2611141610197753. The mock and the later lab are private design material; this spec restates what it needs from them, and no file of either is committed.

The intent carries no open question. One flag is added, `--accessible`. No verb and no dependency is added, and no step raises the run-state schema version. Reading keys, the stop question, the two windows, the full-screen view and the extra terminal features are spc-2611251808081374 and not here; until it lands the key bar names the one key that works, `C-c stop`.

Eleven steps, ten of about a day and step 10 nearer two, landed as one pull request that closes this spec. Steps 1, 3 and 8 wait on nothing. The directory fix salvaged from the paused branch, which step 2 uses for the log, is already on the default branch (95c6fe592, 2026-12-02).

## Approach

### What is on the default branch today

- **The start.** `driveConsent` (`internal/surface/cli/drain_drive.go`) prints a heading and a column of labelled lines, then `Start? [y/N] `, and reads one line. The program wraps nothing, so the terminal breaks the lines where the window ends (F-1). `--yes` prints the same lines and asks nothing.
- **The lines.** `driveLog` returns `say`, the one writer of the drive's lines: each goes to the output as it is and to the log with a time in front. The log is `.abcd/.work.local/logs/drain-drive-<stamp>.log`, opened by path with no exclusive create, and opened a second time when the live proof waits out a limit. No line names the log.
- **The loop's sentences.** `terminal.say` (`internal/core/implement/loop/terminal.go`) formats a sentence, masks it and hands it to `TerminalOptions.Say`, from about ninety call sites. A few carry structure: `sayMove`, `sayStep`, `sayWait`, `startCall`, `sayCallStill`. Several waits pass a step's `Next` as their reason, which tells a host session to run `abcd implement receipt`.
- **The state.** `loop.DriveState` (`drivestate.go`) is the drive's state as one value, handed to `TerminalOptions.State` and stored in `drive-state.json`; `loop.DriveLine` composes its one line. `driveStateLines` prints it as a `state:` line. This is spc-2611141617199772, closed.
- **What an agent is doing.** The loop does not know. The claude runner keeps its agent's stream of events as the run's transcript (`internal/core/runner/claude.go`) and reads it only after the call.
- **The second stream.** The drive's signal messages and diagnostics go to standard error (`sharedStderr` in `runDriveLocked`), written beside `say`'s with no shared lock.
- **What the repository already has for a terminal** (F-2). `internal/term`: the terminal check, the window's size, the colour-mode resolver, the locale check, and a raw session with hooks for a resize and a continue (`raw.go`). `internal/textwidth`: the one display-width measure and word wrap. `internal/termsafe`: the mask for control codes and hidden runes. `internal/livery` and `banner.go`: the logo. `internal/term/ptytest`: a pseudo-terminal for a test. `boardWidth` is the pattern for a width a test can pin.

### The paused branch, and what is kept of it

A branch built the spec of 2026-11-25 as far as its step 2 and was paused when the mock came to light (dcn-2612021739198635). It is salvaged, not continued.

| Part of the branch | What happens to it |
| --- | --- |
| `fsutil.OpenRealDirIn`, the same-file check in `OpenRealDir`, and the callers moved to the walk | Landed as a fix of its own, outside this spec (95c6fe592, on the default branch since 2026-12-02). Step 2 uses it for the log |
| The start in seven lines, the full plan on `?`, `driveWindow`, and the rewritten start tests | Kept in step 2, on step 1's frame |
| One log per drive, created exclusively without following a link, `-001` to `-099` on a clash | Kept in step 2 |
| `text.go`: mask, cut, wrap, clock, id shortening | Kept in step 1; its column count is replaced by `internal/textwidth` |
| `vt_test.go`, the test terminal | Kept in step 9, moved to a package of its own, `internal/term/vttest`, beside `ptytest`, so that tests of the drawing package and of the command can both import it, and extended |
| `live.go`: one write a frame, nothing for an unchanged frame, no region held to stand after a failed write (the uncommitted patch) | The shape is kept in step 9; the erase and the row count are rewritten |
| `footer.go`, `event.go`, `testdata/run-three-lanes.json` and the four golden files | Not kept |
| The uncommitted decision record on how far the live writer goes up | Not copied: step 9 counts rows by the width rule and finds the region by asking the terminal |

The builder listed twenty-two departures from the earlier spec. Those the mock leaves standing are settled so: the full plan shows every labelled line the start holds on the default branch when step 2 is cut, however many (2); the short `ends` line gives a local date and time and the full plan and the log give it in UTC with its zone (3); plan rows keep a fixed label column (4); below 50 columns the start and the log's path are written whole (5); a log that cannot be opened prints a notice and the full plan (6); the log's name takes a numbered suffix on a clash, and its path is one line at 80 columns and two below (7); a drive has one log for its process, a start tried again included (8); under the ASCII glyphs of a locale that is not UTF-8, a character past ASCII in text the drive did not write is drawn as `?` (11); the status bar's elapsed time is the one `loop.DriveLine` composes, and every other time reads `42s`, `5m` or `2h44m` (12, 15); between lanes there is no card (14); the typed event says whether a lane was taken over or taken up (16); `drain_drive_review_test.go` and `internal/README.md` are in the footprint (19, 20). Departures 1, 9, 10, 13, 17, 18, 21 and 22 are answered by the rewrite, the width rule, the live writer, the fix that landed first, and the plan's narrow runs.

### Where the code goes

1. **`internal/surface/cli/drivescreen/`, a new package that only draws.** It imports `internal/textwidth`, `internal/termsafe`, `internal/term` for the colour mode's type, and the standard library, and nothing of the loop. Its inputs are a model of the drive, a frame (the window's columns and rows, the look, the glyph set, whether colour is on) and a time. Its outputs are lines. It reads no environment, no clock and no file descriptor, so every test of it is a table of values and sizes.
2. **The typed event, in the loop.** `internal/core/implement/loop/driveevent.go` declares `DriveEvent`, and `TerminalOptions.Event` receives it. The loop decides what an event is and which of its words are a host session's. It formats nothing for a window.
3. **What an agent last did, in the runner.** `internal/core/runner/activity.go` turns an event of the agent's stream into a kind and a time, and nothing else.
4. **The key mode, in `internal/term`.** `StartKeys` lets the program read the terminal's answers, and later its keys, while it keeps writing and keeps its signals.
5. **The wiring, in the surface.** `internal/surface/cli/drain_drive_screen.go` holds `driveScreen`, the one writer: it applies each `loop.DriveEvent` and `loop.DriveState` to the model, writes the log, and chooses between the live region and plain lines. `drain_drive_term.go` holds the terminal session and the reader of its answers.

spc-2611251808081374 adds a second and a third consumer of the same model: the full-screen view and the headless messages. What is built here is the seam for both: nothing the terminal shows is computed from anything but the two typed values, the model keeps each run's stages, rounds and events, and the region is a slice of lines the live writer draws whatever its length.

### Measuring, looks and ids (criteria 2, 4 and 6)

- **Order.** Text the drive did not write (a title, a reason, a path) is masked with `termsafe.SanitizeLine` first, then measured, then cut.
- **Width** (dcn-2612021739058762). `textwidth.Columns`: a wide or fullwidth character is two columns, a nonspacing or enclosing mark none, every other one. Step 1 adds the nonspacing rule to `internal/textwidth`, which the board, the status line, the question limits, the rules prompt, the banner and the interviews' layout also measure with; each only gains by it, and step 1 runs their width tests. A redrawn line is cut to one column less than the window; the two bars fill it.
- **Glyph sets.** Unicode: the marks `✓ ✗ ↻ ⋯ ▸ ! ◦ –`, the ellipsis, the middle dot and a five-frame spinner. ASCII: `ok x r .. > ! - -`, `...` and ` - `, and no spinner. The ASCII set is taken when the locale is not UTF-8 (`term.UTF8Locale`), in the plain look, and when a caller says the terminal draws ambiguous characters wide, which spc-2611251808081374 learns by asking. Under it an ambiguous character in text the drive did not write counts two.
- **Looks.** `standard`: the sixteen colours, dim for secondary text. `high-contrast`: no dim anywhere, bright colours, bold marks, and a word beside every mark. `plain`: plain lines, as for a pipe. `--accessible standard|high-contrast|plain` chooses; any other value is refused with exit 2.
- **Colour** (F-5). Five colours, one for each kind of state: green for what is done, red for a failure, yellow for a wait or a retry, cyan for work in progress and magenta for what is the person's. The bars and a selected row are in reverse video. Colour is on when `term.ResolveColorMode` says so, so `NO_COLOR` set and not empty removes it in every look. Every state is a mark and a word in the same place with colour off; dim is never used for a state or for anything a person must read to act.
- **Ids** (dcn-2612021739040334). Outcome lines carry no id. The card shows the last four digits, and two ids of one drive that end alike are both lengthened to the shortest ending that differs. A yours entry, the closing summary, every printed command, plain output and the log carry the id whole.
- **Times.** A clock time with no zone is the machine's local time. Plain output and the log write UTC with its zone. An elapsed time reads `42s`, `5m`, `2h44m`.

### The start, the header and the log (criteria 1 and 5)

`StartLines` returns six lines and the question, written to fit 49 columns with the longest values the drive can give them; `PlanLines` is the full plan, each label in a column and its text wrapped at word breaks. `?` prints the plan and asks again from the same reader; any answer but `y` or `yes` is a no. `--yes` prints the six lines and no question. Every start writes the full plan at the head of the log. Where the output is not a terminal the six lines are written uncut. The `review` line names the reviewers only (the intent's decision 4).

After the yes, at a terminal: the logo the bare `abcd` prints (`bannerLines`), with `abcd drain` beside it, where the look, the locale and the window's width allow it; one header line, `abcd drain --drive · <n> issues · started <clock>`, where n is the issues the drain counted eligible; and the log's path, once. The log is opened once, straight after the yes, in a folder opened by `fsutil.OpenRealDirIn` from the checkout's root, created exclusively and without following a link, with a numbered suffix when the name is taken.

### What the loop hands the surface (criteria 2 and 5)

`DriveEvent` is what the loop hands over for each line it would have said:

| Field | What it holds |
| --- | --- |
| `At`, `Kind` | the time, and one of the kinds below |
| `Issue`, `Run`, `Lane`, `Stage`, `Round`, `Role` | what the event is about, each empty or zero where it has none |
| `Title` | the issue's title, on an opening and a take-over |
| `Over` | on a take-over, whether the lane was another's or this drive's own |
| `PR` | the pull request's number, on a landing and a merge |
| `Wait`, `Until` | how long a wait will last, and its named end where it has one |
| `Cause` | the clause the drive itself wrote, with whole ids |
| `Findings` | on a failed round, the reviewers' findings as the loop recorded them, each masked; the full-screen view of spc-2611251808081374 shows them |
| `Ask`, `Command` | on a hand-back or a hold: what is asked of the person, in one line, and the one command for it, composed from the route's kind and never from an agent's words |
| `Activity` | on an `activity` event, the kind of step the agent took |
| `Eligible`, `Opened` | the drain's counts, on a judgement and an opening |
| `Detail`, `Host` | what follows the cause in the sentence, and true where that is a step's `Next` or a refusal's `Remedy` written for a host session |
| `Acts`, `Quiet` | true where a person may have to act; true for an event that is no line of its own at a terminal |
| `Sentence` | the full sentence for the log |

The kinds are `judged`, `opened`, `took`, `stage-started`, `stage-done`, `round-failed`, `round-not-run`, `activity`, `still-running`, `wait`, `resumed`, `landed`, `merged`, `handed-back`, `held-back`, `passed-over`, `set-aside`, `stopping` and `note`.

- **One choke point.** `terminal.say` stays and becomes the `note` kind, so every call site emits an event with no edit, and only the sites whose event needs a field are rewritten: `sayMove`, `sayStep`, `sayWait`, `startCall`, `sayCallStill`, the set-aside, the take-over and take-up, the stop's lines, and the preflight's start.
- **Say or Event, never both.** Where `TerminalOptions.Event` is set the loop hands each line to it and not to `Say`. Where it is nil, `Say` gets the event's `Sentence`, so every existing caller and test of `Say` works as today.
- **A host session's words.** `Host` is set from the step's typed result, never from the words, by the function `drivestate.go` already uses to keep such a remedy out of the state line (`driveAct.shown`). `Sentence` is composed without a `Detail` marked `Host`, so neither the screen nor the log tells a reader to run `abcd implement receipt`.
- **Who may have to act.** `Acts` is set at the call site, and a test lists the sites, so a new line of that kind cannot be added without deciding.
- **What an agent last did** (the intent's decision 9). `runner.Request` gains `OnActivity`, called with an `Activity{At, Kind}` as the claude runner reads its agent's stream. `Kind` is one of a closed list composed from the event's type and its tool's name: `ran a command`, `edited a file`, `read a file`, `searched`, `started an agent`, `wrote a reply`, and `ran a tool` for a tool it does not know. No argument, path or text of the agent is carried. A runner with no such stream calls nothing, and the card then leaves that part of its line out. The loop passes each on as an `activity` event, which is `Quiet` and is not written to the log more than once a minute.

### The model, the outcomes and the plain lines (criteria 2, 4 and 5)

`Model` is the drive as the display knows it: the latest state, the counts, and one `Run` per issue the drive has touched, in order, each with its stages, each stage's rounds with their start, end and a failed round's reason, the lane's last activity, the run's events, and, where it is the person's, what is asked and the command. `Model.Apply` takes an event and `Model.Set` a state. It is the mock's state contract, restated as types.

- **An outcome** takes two lines. The first is the mark and the title; the second is indented to start beneath the title and says what became of the issue. Landed: `PR #<n>: landed in <time>`, with `, <k> retries` where rounds were repeated. Handed back or held: what is asked. Set aside: `set aside: <cause>`. Where the window is narrow each line is cut at the right, and the second gives up its retry count before its time. In the high-contrast look the second line is not dimmed.
- **Plain lines.** One line per event, quiet ones included: the UTC time, the whole id, and the event's short form composed from its fields (`lane-1 opened, run-…`; `implement round 2 started`; `validate round 1 failed: <cause>`; `implement paused: <cause>; resumes about <clock>`; `landed: pull request #<n> queued to merge`). An outcome follows as its two lines with the ASCII mark and its word. A `state: <line>` line follows each change of the state word, its `on` part or its act. No short form is made by cutting or matching a sentence, except the `note` kind, which is its sentence.
- **The closing summary.** The state and how long the drive ran; the counts; every issue as its outcome; then `yours, to decide or to fix:` with, for each, the mark, the whole id, what is asked and the command, wrapped at word breaks and never cut. What `renderDriveEnd` prints goes below it, and a command a person is to type stands whole on a line of its own.

### The card, the bars and the region (criterion 2)

- **The card**, for the lane in hand, five lines at most. The header: the running or waiting mark, the short id, the title, the lane and how long it has been open; the title is cut first, then the lane is dropped. One line for the stages done, with their summed time. One line, in red, for the latest round that failed, with its stage, the round and the reason, and a count of earlier failed rounds where there are more, so the card keeps to five lines; the full-screen view of spc-2611251808081374 lists them all. The stage running: the spinner, the stage and its round where past the first, how long it has run, and the last activity with its age, which turns yellow and says `quiet` after four minutes without one; or, in a wait, the waiting mark, when it resumes where the wait names an end, and the reason. One dim line for what follows. Where a bundle's lane carries several issues the header names the lead and says how many more.
- **The key bar** lists a key only if pressing it does something in the current view. In this spec that is `C-c stop`. spc-2611251808081374 fills it.
- **The status bar**, one reverse-video line the width of the window. Left: the state's mark, word and elapsed time as `loop.DriveLine` composes them, with `resumes about <clock>` in a wait that names an end and `you: <act>` where the state names an act. Middle: `<taken>/<total>`, then `<n> landed`, `<n> in hand`, `<n> queued`. Then `! <n> yours` when any. Right: the wall clock. When narrow it sheds from the middle; the state and the yours count go last. Working takes the running mark, waiting the waiting mark, and stalled or a stop that names an act the yours mark.
- **The region** is the card, the key bar and the status bar. It is never taller than the window less one row: it sheds what follows, then the failed round's line, then the stages done, then the card, then the key bar, and keeps the status bar.

### Redrawing in place, and a resize (criteria 2 and 3)

`Live` holds the lines printed above the region with their widths, and the region standing with its widths. One draw is one write: go to the region's first row (carriage return, cursor up by the rows the standing lines take at the window's width), delete those rows (`CSI n M`), write the new outcome lines and the region. It never erases below the cursor from the region's top, which some terminals save into the scrollback, and never erases a line in place, which leaves a soft-wrap mark that a later widening joins.

- **When.** On every event and every change of the state; five times a second while a stage runs and the look animates; otherwise once a minute. A frame equal to the one standing is not written. At most one write every 100 milliseconds.
- **The last row.** On the first draw the drive asks the terminal where its cursor is (`CSI 6 n`) and pads with blank lines above its header, enough to push the status bar down to the bottom row of the window. A terminal that does not answer within 200 milliseconds gets no blank lines, and the region follows the text down until the window is full. A cursor report is taken only within 200 milliseconds of its question, only in the form asked for, and only with a row and a column inside the window, after a resize as at the start; anything else is not an answer.
- **A resize.** `StartKeys` hands the drive the window-change signal through its hook; the drive installs no handler of its own for it. Nothing is drawn until the size has held for 350 milliseconds. Then the drive asks where the cursor is, works out the region's first row from the standing widths at the new width, addresses the cursor directly, writes again the last of the printed lines that are still on screen and then the region, and so leaves exactly one card and one status bar. Where the old region ran off the top into the scrollback it starts one row down and remembers what is up there. This assumes a terminal that reflows its lines, as the intent's scope says. Lines already in the scrollback keep the width they were printed at.
- **A failed write** leaves no region held to stand, so the next draw goes up over nothing.
- **The second stream.** While a region stands, the drive's standard error goes through the same writer when it is the same terminal as its output: a line written there is printed above the region and the region is drawn again.
- **A writer the drive does not own.** While the drive reads its terminal, no child is started with that terminal as its standard input: each gets the null device or a pipe of the drive's. A child's standard output and standard error reach the terminal only through the one writer, `driveScreen`, which masks each line and prints it above the region; the live proof's child, which today is handed the drive's output, is handed that writer instead. A child that must keep the terminal would be named here as an exception, and none is. Outside the rule stays a child that opens the terminal device itself: it runs in a process group of its own, as the agents and the preflight do, so its read fails at once under the ignored SIGTTIN it inherits from the key mode, and what it writes lands inside the region and costs one stale copy in the scrollback. Step 10 checks every child the drive starts against the rule and lists them in its pull request.
- **Every way out.** The terminal's mode is restored on a return, a panic, before the kill's exit, before `driveReexec` (the new process enters key mode itself) and around a suspend, after which the region is drawn afresh below what the shell wrote.

### The key mode (criteria 2 and 3)

`term.StartKeys(f, hooks)` (`internal/term/keymode.go`) is a second session beside `StartRaw`, in the same package, so no call site touches the terminal's modes. It clears line buffering and echo only: keys still raise signals, so Ctrl-C is the interrupt it is today, and output processing stays on, so every writer of the drive is unaffected. It relays no signal, since the drive's own handling owns the interrupt, the termination and the hang-up. It watches the stop and the continue: on Ctrl-Z it restores the terminal, stops the process, and on the continue enters key mode again and calls `Continued`. It calls `Resized` on a window change. It enters only when the process group is the terminal's foreground group, and a drive moved to the background gets an error from its read and not a stop. It uses `syscall.Termios` with per-platform constants, as `isterminal_darwin.go` does, so no dependency is added; where a platform has neither it reports that it cannot, and the drive draws without pinning its bar.

In this spec the reader (`drain_drive_term.go`) takes the terminal's answers on where its cursor is, under the bounds of "The last row", and discards every other byte, so a key typed during a drive changes nothing and is not echoed into the region. spc-2611251808081374 puts its key decoder on the same reader.

### Terminal or plain (criterion 4)

One function decides, behind a package variable tests pin, in the pattern of `boardWidth`:

```go
// driveWindow reports the window the drive's lines are drawn for, whether it
// is a terminal the drive may read, and whether a region may be redrawn in it.
var driveWindow = func(out io.Writer, in io.Reader, look string, getenv func(string) string) (cols, rows int, terminal, region bool)
```

`terminal` is true only when the output is a terminal, the input is that same terminal (`os.SameFile`), `TERM` is set and is not `dumb`, and the window is 20 columns or more. `region` is true when `terminal` is and the look is not `plain`. `NO_COLOR` is read for neither. Where `region` is false the drive writes the plain lines. In this spec the key mode is entered only for the region, which needs the terminal's answers. spc-2611251808081374 reads keys wherever `terminal` is true, the plain look included (dcn-2612022147121907), and its step 4 moves this spec's pin on the plain look to match. Under `--json` the lines go to standard error, as today, and the same decision is made on that writer.

### One step away (criterion 5)

Until the yours window of spc-2611251808081374 exists, the intent's scope says one step away is the closing summary, `abcd implement status` in a second terminal, and the log's path. The writer keeps `.abcd/.work.local/logs/drive-yours.json`, written whole by rename each time what is the person's changes, from a temporary file created exclusively and without following a link in the folder the log's walk opened: a version of its own, the log's path, and for each such issue its id, title, what is asked, the command, the full sentence of its event and the time. `abcd implement status` (`internal/surface/cli/build.go`) masks every string it reads from the file before it prints it, since the file may have been changed since the drive wrote it, and prints, under the state line, the log's path and each entry with its whole id, wrapped at word breaks; `--json` carries the same fields, masked the same way. A missing, unreadable or newer-version file prints nothing and names why on standard error, as the state file's reader does. It is the surface's file and not a field of the state value, which the status line and the board read and which wants no paragraph.

### Coordination

- **The loop package.** Steps 3 and 4 are the only ones that edit `internal/core/runner` and `internal/core/implement/loop`. `terminal.go` is the most contended file of the loop: another lane holds it and `drain.go` today, and spc-2611201455051897 has steps open on both. Step 4 is cut from the default branch as it then stands, reserves the two files, and keeps its edits to the functions named above.
- **`drain_drive.go`.** Steps 2 and 10 edit it. Each reserves it.
- **The pages.** `commands/drain.md` and `.abcd/development/brief/04-surfaces/35-drain.md` are edited by steps 2, 10 and 11; each edits only the paragraphs it names.
- **The fixture.** `testdata/drive-ten-runs.json` is written for the repository, with titles and ids of its own: ten issues that between them land at the first try, land after a round that did not run, land after a failed review, wait out a limit with a named end, wait a long time, are handed back before a lane opens for a decision, handed back after two failed reviews, handed back with a question, held as a major issue, and set aside. It is the lab's question as a test: a retry, a failure and a success of one lane on one screen.

## How the Acceptance Criteria are met

The criteria are numbered in the order the intent lists them. The fourth and fifth each hold several clauses, lettered here.

1. **The start is at most seven lines, none wraps, and `?` shows the full plan.** `StartLines`, `PlanLines` and `driveConsent`'s loop on `?` (step 2). Proved by `start_test.go` and `drain_drive_start_test.go` with the window pinned at 50 and at 80.
2. **Two lines an issue, the card, the key bar and the status bar on the last row; nothing wraps; no redraw adds to the scrollback; the region sheds.** The model (step 5), the card and the outcomes (step 6), the bars and the region (step 7), `Live` (step 9), fed by the typed event and the activity (steps 3 and 4) and wired by `driveScreen` (step 10). Proved by the golden screens of the fixture at 50, 80 and 120 columns through the test terminal, which counts wrapped rows and scrollback lines; by `region_test.go` at every height from 1 to 30; by `drain_drive_screen_test.go`, which compares the status bar's state with `loop.DriveLine` for the same value; and by one pseudo-terminal test.
3. **After a resize exactly one card and one status bar stand.** `Live`'s settled repaint (step 9) on the session's hook (steps 8 and 10). Proved by `live_test.go`, which narrows, widens, shortens and lengthens the test terminal between frames at every size from 20 by 6 to 120 by 40, and by the pseudo-terminal test.
4. a. **Not a terminal, or `TERM=dumb`: plain lines, no control code, whole ids, a `state:` line.** `driveWindow` and the plain lines (steps 5 and 10). Proved by `drain_drive_plain_test.go` for a pipe, `TERM=dumb`, `TERM` unset and an input that is not the output's terminal.
   b. **`NO_COLOR`: no colour code, and the region is still redrawn.** Step 1's paint and step 10. Proved by `drain_drive_screen_test.go`.
   c. **`--accessible high-contrast` and `plain`.** Step 1's looks and step 10's flag. Proved by `style_test.go` (no dim code, a word beside every mark) and by `drain_drive_plain_test.go`.
   d. **Every state a mark and a word; nothing by colour alone.** Proved by `style_test.go`: with colour stripped, every pair of states still differs.
   e. **A title carrying control codes is masked before it is measured or drawn.** Proved by `text_test.go` and the hostile titles of `card_test.go` and `outcome_test.go`.
5. a. **The full sentence is in the log.** `DriveEvent.Sentence`, written by `driveScreen` for every event (steps 4 and 10).
   b. **The log's path is shown once at the start.** Step 2.
   c. **The full sentence is one step away.** The yours file and `abcd implement status` (step 11).
   d. **The closing summary lists what is the person's, with whole ids and commands.** Step 7's closing lines, printed by step 10.
   e. **No line quotes a command meant for a host session.** `DriveEvent.Host` and the composed `Sentence` (step 4), and short forms that take only `Cause` (step 5). Proved by `driveevent_test.go` and by `drain_drive_plain_test.go` and `drain_drive_screen_test.go`: no line of the screen, the plain output or the log names `abcd implement receipt` or `abcd implement step`.
6. **Two ids ending alike are told apart, and an id a person acts on is whole.** Step 1's `IDs` and steps 5 to 7. Proved by `text_test.go` and by the fixture, two of whose ids end in the same four digits.

## Open Questions

_All resolved: no question is open, and the checks below are kept for the reader, each with the rule its step follows._

None for the product thinker. The mock's approval is recorded (dcn-2612021739008174), and the two findings that needed a ruling have one (dcn-2612021739040334, dcn-2612021739058762).

Three things a step checks on the default branch when it is cut, each with the rule it follows whichever way the check comes out:

- Whether the loop holds an issue's title where a lane opens. If it does not, step 4 reads it from the issue's record through the reader the judgement already uses, and an opening whose title cannot be read carries none; the card then shows the id.
- Which events of the claude runner's stream name a tool. Step 3 maps the ones it finds to the closed list and every other event to no activity; it never passes text through.
- Which children of the drive inherit its terminal. Whatever step 10 finds, the rule of "A writer the drive does not own" holds: no child takes the terminal as its standard input while the drive reads it, and a child's output reaches the terminal only through the one writer, masked.

## Footprint

- packages: internal/textwidth/textwidth.go, internal/surface/cli/drivescreen/text.go, internal/surface/cli/drivescreen/style.go, internal/surface/cli/drivescreen/start.go, internal/surface/cli/drivescreen/model.go, internal/surface/cli/drivescreen/plain.go, internal/surface/cli/drivescreen/card.go, internal/surface/cli/drivescreen/outcome.go, internal/surface/cli/drivescreen/bars.go, internal/surface/cli/drivescreen/region.go, internal/surface/cli/drivescreen/closing.go, internal/surface/cli/drivescreen/live.go, internal/term/vttest/vttest.go, internal/core/runner/activity.go, internal/core/runner/claude.go, internal/core/runner/proc.go, internal/core/runner/runner.go, internal/core/implement/loop/driveevent.go, internal/core/implement/loop/terminal.go, internal/core/implement/loop/preflightcheckout.go, internal/term/keymode.go, internal/term/keymode_darwin.go, internal/term/keymode_linux.go, internal/term/keymode_other.go, internal/surface/cli/drain_drive.go, internal/surface/cli/drain.go, internal/surface/cli/drain_drive_screen.go, internal/surface/cli/drain_drive_term.go, internal/surface/cli/drain_drive_update.go, internal/surface/cli/build.go, internal/README.md, commands/drain.md, docs/reference/cli/commands.md, docs/reference/cli/commands/drain.json, .abcd/development/brief/04-surfaces/35-drain.md, .abcd/development/brief/04-surfaces/27-implement.md
- tests: internal/textwidth/textwidth_test.go, internal/surface/cli/drivescreen/text_test.go, internal/surface/cli/drivescreen/style_test.go, internal/surface/cli/drivescreen/start_test.go, internal/surface/cli/drivescreen/model_test.go, internal/surface/cli/drivescreen/plain_test.go, internal/surface/cli/drivescreen/card_test.go, internal/surface/cli/drivescreen/outcome_test.go, internal/surface/cli/drivescreen/bars_test.go, internal/surface/cli/drivescreen/region_test.go, internal/surface/cli/drivescreen/closing_test.go, internal/surface/cli/drivescreen/live_test.go, internal/term/vttest/vttest_test.go, internal/surface/cli/drivescreen/testdata/drive-ten-runs.json, internal/surface/cli/drivescreen/testdata/plain.txt, internal/surface/cli/drivescreen/testdata/inline-50.txt, internal/surface/cli/drivescreen/testdata/inline-80.txt, internal/surface/cli/drivescreen/testdata/inline-120.txt, internal/surface/cli/drivescreen/testdata/inline-80-high-contrast.txt, internal/core/runner/activity_test.go, internal/core/implement/loop/driveevent_test.go, internal/term/keymode_test.go, internal/term/keymode_child_test.go, internal/surface/cli/drain_drive_start_test.go, internal/surface/cli/drain_drive_screen_test.go, internal/surface/cli/drain_drive_plain_test.go, internal/surface/cli/drain_drive_yours_test.go, internal/surface/cli/drain_drive_test.go, internal/surface/cli/drain_drive_review_test.go, internal/surface/cli/drain_drive_reviewset_test.go, internal/surface/cli/drain_drive_until_test.go, internal/surface/cli/drain_drive_update_test.go, internal/surface/cli/drain_drive_reprove_test.go, internal/surface/cli/drain_drive_stage_test.go

## Steps

1. Text, width, looks and ids
   - criteria: 4b, 4c, 4d, 4e, 6
   - needs: none
   - packages: internal/textwidth/textwidth.go, internal/surface/cli/drivescreen/text.go, internal/surface/cli/drivescreen/style.go
   - tests: internal/textwidth/textwidth_test.go, internal/surface/cli/drivescreen/text_test.go, internal/surface/cli/drivescreen/style_test.go
   - reuses: `text.go` and `text_test.go` of the paused branch, with `Columns` and `runeColumns` removed for `textwidth.Columns`, and its uncommitted test of a foreign plan label.
   - proves: `textwidth.Columns` counts a nonspacing or enclosing mark as none and a wide character as two, and the width tests of its other callers still pass (the board's, the status line's, the question rows', the interviews' layout and paint, and the banner's); the cut never returns a line wider than asked, ends a cut line with the glyph set's ellipsis, and leaves a line that fits alone; a title carrying an erase-screen code, a cursor move, a bidirectional override and a zero-width run is masked before it is measured, with no control byte in the result; a title of one letter and fifty joining marks is one column; under the ASCII set an ambiguous character in foreign text counts two; the wrap breaks only at spaces; two ids sharing their last four digits get short forms that differ, and three sharing five get six; each look paints each style with the codes it should and no other, high contrast writes no dim code, plain and colour-off write no escape byte, and with colour stripped every two states differ in mark and word. Watched failing first: the package does not exist, and `textwidth.Columns` counts a joining mark as one.
2. The start in seven lines, the header and one log
   - criteria: 1, 5b
   - needs: 1
   - packages: internal/surface/cli/drivescreen/start.go, internal/surface/cli/drain_drive.go, internal/surface/cli/drain.go, internal/surface/cli/drain_drive_update.go, commands/drain.md, docs/reference/cli/commands.md, .abcd/development/brief/04-surfaces/35-drain.md
   - tests: internal/surface/cli/drivescreen/start_test.go, internal/surface/cli/drain_drive_start_test.go, internal/surface/cli/drain_drive_test.go, internal/surface/cli/drain_drive_review_test.go, internal/surface/cli/drain_drive_reviewset_test.go, internal/surface/cli/drain_drive_until_test.go, internal/surface/cli/drain_drive_update_test.go, internal/surface/cli/drain_drive_reprove_test.go, internal/surface/cli/drain_drive_stage_test.go
   - reuses: the first two commits of the paused branch and the log half of its last, nearly whole: `start.go`, `start_test.go`, `drain_drive_start_test.go`, the `driveConsent` loop, `driveWindow`, the one log, and the seven test files rewritten to pin the labelled lines on `?` and in the log. Among them `TestTheConsentNamesTheReviewPair` in `drain_drive_reviewset_test.go` keeps its name (dcn-2612030747504322) and is rewritten to pin the reviewers the drive will run, one per role at the research class with nothing configured (iss-2612021707229946), on `?` and in the log.
   - proves: the start is seven lines, each under 50 columns with a cap of 999, 99,999 runs, a bound under `--until` and a profile name of 64 characters; the plan at 50, 80 and 120 holds every label of the start and no line over the window; `?` prints the plan and asks again, and `y` after it starts; `--yes` prints six lines and no question; the plan is in the log whichever way the drive started; the header names the count of eligible issues and the start's clock; the log's path is said once, in two lines under 50 columns and one at 80, and a drive whose proof waited out a limit has one log file; a log name already taken, by a file or by a link, is passed over for the next free one and nothing is written through the link; a log that cannot be opened prints a notice and the plan; a pipe gets the six lines uncut and no logo. Watched failing first: on the default branch the start is a page and `?` is a no. The command page, the brief page and the verb's help say what the start shows and that `?` shows the rest, and the CLI reference is generated again.
3. The runner says what its agent last did
   - criteria: 2
   - needs: none
   - packages: internal/core/runner/activity.go, internal/core/runner/claude.go, internal/core/runner/proc.go, internal/core/runner/runner.go
   - tests: internal/core/runner/activity_test.go
   - reuses: nothing of the paused branch.
   - proves: over a recorded stream, each assistant message yields at most one activity, with its time and a kind from the closed list: the kind of the last tool it names, or `wrote a reply` where it holds text and names no tool; every other event yields none; the tap on the agent's standard output lives in `proc.go` and with no callback passes the same bytes as before; a stream whose tool name, argument or text carries control codes, a path or a secret-shaped string yields only words of the closed list, checked byte for byte; an unknown tool yields `ran a tool`; with `OnActivity` nil the runner behaves as today and its existing tests pass; a callback that blocks does not hold the read of the stream past a bound. Watched failing first: `runner.Request` has no `OnActivity`.
4. The loop hands the surface a typed event
   - criteria: 2, 5a, 5e
   - needs: 3
   - packages: internal/core/implement/loop/driveevent.go, internal/core/implement/loop/terminal.go, internal/core/implement/loop/preflightcheckout.go
   - tests: internal/core/implement/loop/driveevent_test.go
   - reuses: nothing of the paused branch, which never reached this step; its `Event.Over` is taken as a field.
   - proves: on the package's fixture worlds, a drive with `Event` set gets one event per line and `Say` gets none, and a drive with `Event` nil gets on `Say` each event's `Sentence`; a judgement, an opening, a take-over and a take-up, each stage's start and end with its round, a failed round with its reason, a round that did not run, a wait with its named end, a landing and a merge with the pull request's number, a hand-back with what is asked and its command for each route kind, a hold, a set-aside and the stop each carry their kind and fields; a wait at a lane that awaits an agent's receipt carries `Host`, a `Cause` in the drive's own words, and a `Sentence` that names neither `abcd implement receipt` nor `abcd implement step`, while the run's record still holds the step's `Next`; the sites that set `Acts` are held by a table; an activity is `Quiet`; every field the loop did not write is masked; no command is composed from text an agent or an issue wrote. Watched failing first: on the default branch the wait's line quotes the receipt command and `TerminalOptions` has no `Event`. Narrow runs name the changed tests with `-run`, since this package's whole suite is the slowest in the repository.
5. The drive's model and its plain lines
   - criteria: 4a, 5e, 6
   - needs: 1
   - packages: internal/surface/cli/drivescreen/model.go, internal/surface/cli/drivescreen/plain.go
   - tests: internal/surface/cli/drivescreen/model_test.go, internal/surface/cli/drivescreen/plain_test.go, internal/surface/cli/drivescreen/testdata/drive-ten-runs.json, internal/surface/cli/drivescreen/testdata/plain.txt
   - reuses: nothing of the paused branch; its `event.go` and fixture are not kept.
   - proves: the fixture applied event by event gives, at each of twelve named moments, the runs, stages, rounds, counts and yours entries the test lists; an event for an unknown run opens one and none is dropped; the same events in two orders of quiet events give the same model; the whole fixture in plain lines equals `plain.txt`, with every id whole, UTC times, no byte below 0x20 but the newline, a `state:` line per change and no line naming a host session's command. Watched failing first: the files do not exist.
6. The card and the outcome lines
   - criteria: 2, 4e
   - needs: 5
   - packages: internal/surface/cli/drivescreen/card.go, internal/surface/cli/drivescreen/outcome.go
   - tests: internal/surface/cli/drivescreen/card_test.go, internal/surface/cli/drivescreen/outcome_test.go
   - reuses: nothing of the paused branch.
   - proves: at each of the fixture's moments and at every width from 20 to 200 the card is five lines at most and none is wider than the window less one; the latest failed round stays on the card while its lane is in hand, with a count of the earlier ones where a lane has failed more than once, and the card is still five lines at most; the running line shows the activity and its age, turns yellow and says quiet after four minutes, and leaves the part out where there is none; a wait shows its mark, its named end and its reason; the title is cut before the lane is dropped; each outcome kind is its two lines, the second under the title's first letter, shedding the retries and then the time when narrow; hostile titles and a title of wide characters draw with no control byte and no line over the window. Watched failing first: the files do not exist.
7. The bars, the region and the closing summary
   - criteria: 2, 5d
   - needs: 5
   - packages: internal/surface/cli/drivescreen/bars.go, internal/surface/cli/drivescreen/region.go, internal/surface/cli/drivescreen/closing.go
   - tests: internal/surface/cli/drivescreen/bars_test.go, internal/surface/cli/drivescreen/region_test.go, internal/surface/cli/drivescreen/closing_test.go
   - reuses: nothing of the paused branch.
   - proves: the status bar is exactly the window's width at every width from 20 to 200, sheds from the middle, and keeps the state and the yours count last; its state part equals what `loop.DriveLine` gives for the same value where the window is wide enough; each state takes the mark the spec names; the key bar holds only the cells it is given and sheds from the left; the region is never taller than the window less one at every height from 1 to 30 and sheds in the order named; the closing summary lists every issue's outcome and every yours entry with its whole id and its command uncut, wrapped at 50, 80 and 120. The region takes lines and knows nothing of the card, so this step shares no file with step 6. Watched failing first: the files do not exist.
8. A key mode for a terminal the program keeps writing to
   - criteria: 2, 3
   - needs: none
   - packages: internal/term/keymode.go, internal/term/keymode_darwin.go, internal/term/keymode_linux.go, internal/term/keymode_other.go
   - tests: internal/term/keymode_test.go, internal/term/keymode_child_test.go
   - reuses: nothing of the paused branch; the pattern of `raw.go` and `raw_child_test.go` on the default branch.
   - proves: on a pseudo-terminal, `StartKeys` refuses a descriptor that is not a terminal and leaves no signal registration and no goroutine; in key mode a typed key is read at once with no newline and is not echoed; the attributes differ from the ones found only in line buffering and echo, with signal keys and output processing still on; `Restore` puts the attributes back exactly, is safe to call twice, and a deferred guard restores on a panic; in a child that leads its own session, Ctrl-C reaches the child as an interrupt signal and not as a byte, and the session neither restores nor ends the process on it; Ctrl-Z restores the attributes, stops the child, and on the continue key mode is entered again and `Continued` runs once; a window change calls `Resized`; a child that is not the terminal's foreground group is refused; a child moved to the background gets an error from its read and is not stopped. Watched failing first: `StartKeys` does not exist.
9. The live writer, and the redraw after a resize
   - criteria: 2, 3
   - needs: 1
   - packages: internal/surface/cli/drivescreen/live.go, internal/term/vttest/vttest.go
   - tests: internal/surface/cli/drivescreen/live_test.go, internal/term/vttest/vttest_test.go
   - reuses: `vt_test.go` of the paused branch with its uncommitted patch, moved to the importable package `internal/term/vttest` and extended to interpret the deletion of lines, cursor addressing, colour codes and the cursor-position question, and to keep a scrollback; the shape of `live.go` with the patch's rule that a failed write leaves no region standing. The erase to the end of the screen and the one-row-a-line count are not kept.
   - proves: through the test terminal, a draw is one write; a frame equal to the one standing writes nothing; printed lines land above the region and the region is whole after them; no draw adds a line to the scrollback but a printed one; the first draw with an answer on the cursor's row leaves the last region line on the window's last row, and with no answer draws below the text; after the window narrows, widens, shortens and lengthens between frames, at every size from 20 by 6 to 120 by 40, exactly one region stands and the printed lines above it are whole; a region that ran off the top is started one row down; a failed or short write leaves nothing held to stand; a region of any length is drawn as cleanly as one of three; any escape the writer is not meant to send fails the test. Watched failing first: the file does not exist.
10. The drive draws through one writer: the region at a terminal, plain lines elsewhere
   - criteria: 2, 3, 4a, 4b, 4c, 5a, 5d, 5e
   - needs: 2, 4, 6, 7, 8, 9
   - packages: internal/surface/cli/drain_drive_screen.go, internal/surface/cli/drain_drive_term.go, internal/surface/cli/drain_drive.go, internal/surface/cli/drain.go, internal/surface/cli/drain_drive_update.go, internal/README.md, commands/drain.md, docs/reference/cli/commands.md, docs/reference/cli/commands/drain.json, .abcd/development/brief/04-surfaces/35-drain.md
   - tests: internal/surface/cli/drain_drive_screen_test.go, internal/surface/cli/drain_drive_plain_test.go, internal/surface/cli/drivescreen/testdata/inline-50.txt, internal/surface/cli/drivescreen/testdata/inline-80.txt, internal/surface/cli/drivescreen/testdata/inline-120.txt, internal/surface/cli/drivescreen/testdata/inline-80-high-contrast.txt
   - reuses: nothing of the paused branch, which never wired its drawing.
   - proves: with `driveTerminal` standing in a loop that replays the fixture's events and states, the window pinned and the output read through the test terminal, the screen at each named moment equals the golden file for 50, 80 and 120 columns and for high contrast at 80; no row is wrapped; the status bar's state is `loop.DriveLine`'s for the same value; a tick with nothing changed writes nothing; a line written to standard error while the region stands lands above it; with `NO_COLOR=1` the output holds cursor movement and no colour code; `--accessible plain`, a pipe, `TERM=dumb`, `TERM` unset and an input that is another terminal each give the plain fixture byte for byte; a pipe, `TERM=dumb`, `TERM` unset and an input that is another terminal read no input and enter no key mode, checked through a counting seam, and so does `--accessible plain` until step 4 of spc-2611251808081374 gives that look its keys; `--accessible` with any other word is refused with exit 2; a key typed during the drive changes nothing and is not echoed; a cursor report outside the window, late or out of form is not taken; no child the drive starts is given the terminal as its standard input, and the live proof's child writes through the one writer, masked, each checked through a recording seam; the log holds every event's full sentence and a `state:` line per change; no line of the screen or the log names a host session's command; after the end the closing summary is below the last region with the resume command whole on its own line; the terminal's attributes are restored at the end, on a panic, before the kill's exit and before `driveReexec`, each through a recording seam. One test opens a pseudo-terminal of 50 columns and asserts the same of the real writer, a resize included. Watched failing first: on the default branch the screen at 50 columns wraps and nothing is redrawn. The command page and the brief page say what the card, the bars and the outcomes hold, what `--accessible` does and when the drive writes plain lines; `internal/README.md` lists the package; the command facts and the CLI reference are generated again for the flag.
11. What is the person's is one step away
   - criteria: 5c
   - needs: 10
   - packages: internal/surface/cli/drain_drive_screen.go, internal/surface/cli/build.go, commands/drain.md, .abcd/development/brief/04-surfaces/27-implement.md
   - tests: internal/surface/cli/drain_drive_yours_test.go
   - reuses: nothing of the paused branch.
   - proves: an event with `Acts` set that makes an issue the person's writes the yours file whole, with its own version, the log's path and the entry's id, title, ask, command and full sentence, and an event without leaves the file as it was; `abcd implement status` prints the log's path and each entry under the state line with its whole id, wrapped at word breaks at 50 and at 80 columns, and `--json` carries the same fields; a title carrying control codes is masked in both, and so are a title, an ask and a command carrying control codes that were written into the file after the drive wrote it; the temporary file is created exclusively, and a link planted at its name is not followed and nothing is written through it; a missing, unreadable or newer-version file prints nothing and names why on standard error; the next drive's first such event replaces the file. Watched failing first: on the default branch `abcd implement status` names no log and nothing that is the person's.

## Size

Eleven steps and one pull request. Steps 1 and 2 are mostly the paused branch's work re-based, about a day together. Step 4 is the smallest in new lines and the one most exposed to other lanes. Steps 5 to 7 and 9 are new drawing code with tests that are tables and golden files; step 9's resize repaint is the hardest single piece. Step 10 is the wiring, with the one pseudo-terminal test, and is nearer two days than one. Steps 3 and 8 are leaves. Steps 1, 3 and 8 can start today in three worktrees; after step 1, steps 5 and 9 can run beside each other, and after step 5, steps 6 and 7.
