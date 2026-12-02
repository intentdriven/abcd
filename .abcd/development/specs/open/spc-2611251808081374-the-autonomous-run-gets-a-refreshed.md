---
id: spc-2611251808081374
slug: the-autonomous-run-gets-a-refreshed
intent: itd-2611150636498012
origin: researcher-authored
production_mode: hand-written
---
# The autonomous run gets a refreshed terminal interface and a headless mode

## Summary

This spec delivers itd-2611150636498012. A drive running at a terminal reads keys. The key bar under the lane card of itd-2611141610192096 names the keys that work: `q` asks whether to stop after this issue, now, or not at all; `?` opens a window with every key; `y` opens a window with every issue that is waiting for the person; `f` opens a full-screen view of the whole drive, with a list, a quick view, each issue's timeline, its stages and its findings, a search, a filter and a copy; `a` changes the look. The drive asks its terminal what it can do and uses only what was answered. The same drive can be started with `--headless` by a program that reads and writes JSON lines on the drive's own standard input and output, which is how a native app will later show the same state and set the same stops.

**The design is version 2 of the drive display mock (22 November 2026)**, which the product thinker approved on 2026-11-22 (dcn-2612021739008174; the intent's decision 7). The mock followed lab-261121165511-eb3da77. Three of its findings bear on this spec: F-2, the repository can already read single keys, so the keys are built on what it has; F-6, a view taking the whole window is the only one that has to switch to a second screen, place the cursor by row and column, and hide it, and a redrawn region does not survive a resize; F-8, the lab kept a full screen out of its own recommendation because the record then ruled it out, and the product thinker asked for one in version 2.

**This supersedes the spec of 2026-11-25**, which built a list of options under the footer, moved through with Space and accepted with Enter. That design rested on decisions 1 and 3 of itd-2611141610192096 (2026-11-15) and on lab-261114145658-67e1f9b, which neither computer holds. The mock and the later lab are private design material; this spec restates what it needs from them, and no file of either is committed.

The rulings of 2026-11-25 stand as follows, restated: (1) the headless interface is JSON lines on the standard input and output of a drive the app starts as its own child; (2) the drive trusts only its own parent, over its own pipes; (4) the drive comes first, with the keys built as a shared piece; and, as the product thinker ruled on 2026-12-02 where the mock differs (dcn-2612022147121907), (3) what shows detail acts on nothing, while the stop question offers stopping now and a stop can be withdrawn; (5) a pipe keeps plain lines, while the terminal has a high-contrast look and a plain look that keeps the keys; (6) an interrupt takes two steps wherever no key is read, while where keys are read the first asks.

Twelve steps, most of about a day and steps 4 and 9 nearer two, **split at the headless mode** (dcn-2612021739062131). Steps 1 to 9 are the terminal and land as one pull request, which closes this spec with `abcd spec close spc-2611251808081374 --remainder the-drive-s-headless-mode`. That mints the follow-on spec, which carries steps 10 to 12, and the intent stays planned until it closes.

Three flags are added: `--headless`, `--no-progress` and `--no-notify`. No verb and no dependency is added. No step raises the run-state schema version or the drain state's. The drive-state file gains one field and its own version rises by one. Answering a held issue from the yours window is not here: it is the draft itd-2612021739206355.

## Approach

### What this spec stands on

- **The display** (spc-2611251805244246): the drawing package `internal/surface/cli/drivescreen` with its model of the drive, its frame, looks, glyph sets and width rule, the card, the bars, the region and the live writer; the typed `loop.DriveEvent`; `term.StartKeys` and the reader of the terminal's answers in `drain_drive_term.go`; `driveScreen`, the one writer; `driveWindow`, the one decision between a live region and plain lines. Every step here but 1 and 10 waits on that spec being on the default branch.
- **The interrupt today.** `watchDriveSignals` (`internal/surface/cli/drain_drive_signal.go`) treats the first interrupt, hang-up or termination as a stop: it closes `stop`, the loop finishes the agent's call in flight, saves the lane's work aside, releases its reservation and ends `TerminalStopped` with exit 3. The second signal ends the context, kills the agent's process group and exits 130 after five seconds at most.
- **A stop is recorded state** (adr-2611050740453233). `haltOnSignal` writes a stop on each lane in progress with who set it, through `haltRun`.
- **When lanes stop opening.** A drain move opens no lane past the drive's cap and goes on driving the lanes in progress. `DrainOptions.PassedLanes` is the precedent for a rule held in the drive's memory and handed to every move, never written.
- **The drive replaces itself** on a new release with `syscall.Exec` (`driveReexec`), at a boundary between moves. The process id, the terminal and the standard streams carry over.
- **Keys** (F-2). `ask.DecodeKeys` (`internal/surface/cli/ask/keys.go`) decodes what a read holds into keys, for the interviews. `internal/term/ptytest` types into a pseudo-terminal for a test.
- **Text the drive did not write.** `termsafe.SanitizeLine` masks control codes and hidden runes. `encoding/json` escapes only the C0 range and two separators, so the C1 range, bidirectional overrides and zero-width runes pass through a JSON string raw.

### The layers

1. **`internal/surface/cli/drivekeys/`, the shared piece (ruling 4).** Key names, the reader that turns decoded keys into names, and nothing of the drive, the loop or the interviews, so `ask` can adopt it later without a cycle.
2. **The loop.** `AfterLane` is the ask to stop after the lane in hand, and its withdrawal.
3. **`drivescreen`, more views of the same model.** The stop question, the windows and the full-screen view are pure: a key name in, lines out.
4. **The wiring, in `internal/surface/cli`.** The signal levels and the one function that applies a stop (`drain_drive_stop.go`), the key handling (`drain_drive_keys.go`), the windows and the full screen (`drain_drive_full.go`), the questions to the terminal (`drain_drive_probe.go`).
5. **`internal/surface/cli/driveproto/`, the headless messages**, and the channel (`drain_drive_headless.go`). The keys and the channel call the same function to apply a stop, which is what makes the same effect and the same record true by construction.

### Key names and reading them (criteria 1 and 11)

The views take key names and never bytes. The names are: a control chord (`C-a` to `C-z`); the four Meta keys the full screen uses (`M-v`, `M-w`, `M-<`, `M->`); `RET`, `TAB`, `ESC` and `DEL`; the arrows and the paging keys (`up`, `down`, `left`, `right`, `pgup`, `pgdn`, `home`, `end`); and any printing character, named by itself.

- **Decoding.** `ask.DecodeKeys` stays the byte decoder and gains two forms it lacks: a key the keyboard protocol sends as `CSI <code> ; <modifiers> u`, and a key prefixed by Esc as Meta where the terminal sends the two together. `drivekeys` maps a decoded key to its name and holds the little state there is: the `C-x` prefix, and a lone Esc.
- **Esc goes back one level, everywhere.** It is not a Meta prefix typed by hand. With the keyboard protocol on it arrives as its own sequence; without it, an Esc byte that arrives alone is held for 50 milliseconds in case it is the first byte of an arrow or function key. Meta by Option or Alt is recognised when both bytes come in a single read, and the paging keys do the work of the Meta ones for a person whose terminal sends neither.
- **Ctrl-C is one thing.** With the terminal's signals on it arrives as the interrupt signal; with the keyboard protocol on it arrives as a key. Both take the one path of "The interrupt" below.
- **The key mode.** `term.StartKeys` gains an option that also switches off output flow control and the extended input characters, so `C-s`, `C-q`, `C-v` and `C-o` reach the drive. Signals and output processing stay on.
- **A paste never acts.** Where a region is redrawn, the drive switches on bracketed paste; a paste then arrives marked, and is dropped whole outside the search and filter prompts, which take its printable characters. In every look, a read that holds more than one key never opens or answers the stop question and never withdraws a stop; movement keys in it are taken, so a held arrow still scrolls.
- **The plain look writes no escape byte, so it guards a stop by a second press** (dcn-2612022215599599, refined by dcn-2612022238189428). Bracketed paste and the questions to the terminal belong to the redrawn region, not to reading keys, and the plain look has neither. There `q`, or one Ctrl-C, still only asks, in a printed line. An answer that sets, makes or withdraws a stop (`a`, `n`, or `k` while a stop is set) counts only when the same key is pressed a second time, no other key between the two, the second no sooner than 100 milliseconds and no later than five seconds after the first. After the first press the drive prints a line saying to press the key again. No press is lost. A second press that comes sooner than 100 milliseconds after the first, or in the same read as it, counts with it as one press: the first stays pending from its own time and the line is printed. A press after the five seconds is a new first press, and the line is printed again. A read of several different keys is refused, clears a pending press, and prints a line saying the keys were ignored; any other single key clears a pending press. Five seconds, and not the two a second Ctrl-C has, because the person this look is for may hear the printed line out before answering. A second Ctrl-C within two seconds stops the drive now as in the other looks. Pasted text therefore does not set a stop: bytes that arrive together, or within 100 milliseconds of each other, are at most one press. Two things remain and are named: an interrupt byte inside pasted text raises the terminal's signal as a key would, in every look, on a terminal that does not filter it, as it does today; and a paste over a link slow enough to deliver the question's key and the same answer twice in reads more than 100 milliseconds apart would pass.
- **When keys are read.** Wherever `driveWindow` reports a terminal the drive may read and `StartKeys` succeeded, whatever the look (dcn-2612022147121907). The look decides only whether a region is redrawn. Step 4 enters the key mode on `terminal`, where the display's spec entered it on `region`, and moves that spec's pin in `drain_drive_plain_test.go`: `--accessible plain` at a terminal now reads keys. A pipe, an input that is not the output's terminal, `TERM=dumb` or unset: no key is read, no key bar is drawn, and the output is the plain lines. In the plain look at a terminal each change adds a line, a key's effect is said in a line of its own, and `f` says that plain has no full screen.

### Stopping after the lane in hand (criterion 3)

`loop.AfterLane` (`afterlane.go`) holds one ask: who set it, from where and when. `Ask(source, at)` sets it; a second ask changes nothing and reports that. `Withdraw(source, at)` clears it. The sources are a closed list: `keys`, `interrupt` and `app`. `TerminalOptions.AfterLane` hands it to the loop, and nil means no one can ask.

While it is set:

- **It is recorded.** The loop appends one line to the record of each lane in progress, stage `stop-after-lane`, naming the source and the time, through `saveRecord`, and on a withdrawal one line of stage `stop-after-lane-withdrawn`. A lane the drive passed over gets no line. The drive's state value carries the ask, and one event of kind `stopping` goes to the surface, or `note` on a withdrawal. Today's stop keeps its own record, so the run's records can count how each stop was set, which is the measure the intent's mechanism names.
- **No further lane opens.** Each move is given `DrainOptions.NoNewLanes`, held in the drive's memory as `PassedLanes` is. The move then opens no lane, asks no new judgement, takes up no earlier run and gives a set-aside lane no further try. The drain's own state is not changed and the drain is not ended, so the next `abcd drain --drive` carries on with it.
- **The lane in hand runs to its end.** Its waits are kept. A wait that only precedes a lane that will now never open, the pace window among them, ends at once.
- **The drive ends** when no lane is left that it is driving. It ends `TerminalAfterLane` with exit 0, as for `--until`: a bound the person set, with nothing left on a branch. Where no lane was in hand when the ask came, the drive ends on its next pass.
- **No new release is taken.** `AtBoundary` is not called while the ask is set, so the ask never has to cross a re-execution.
- **It can be withdrawn** until the lane in hand has ended. After a withdrawal the next move opens lanes again and the boundary is called again.
- **Every other stop still wins.** A stop now, a person's stop file and `--until` end the drive as they do today.

`DriveState` gains `StopAfter`, absent or the source and the time, and the file's own version rises by one. `loop.DriveLine` puts it in the line: `stops after this lane, set at the keys 09:17`. The status bar reads `stops after <short id>`; the plain `state:` line, the log and the JSON carry the whole.

### The interrupt, and the one way a stop is applied (criteria 2 to 5)

`applyDriveStop(kind, source)` (`drain_drive_stop.go`) is the one function that sets, withdraws or makes a stop, called by the keys, the signal handling and the headless channel. Its kinds are `after`, `keep-going` and `now`.

Where no key is read (a pipe, headless), the drive has three levels and each interrupt raises it, as ruling 6 gave them:

| Level | What it does | Reached by |
| --- | --- | --- |
| 1, after the lane | `applyDriveStop(after, interrupt)`, which changes nothing where the ask is already set | the first interrupt |
| 2, now | today's first signal: `stop` is closed | a second interrupt; a termination or a hang-up from any level below 2 |
| 3, kill | today's second signal | any signal at level 2 |

Where keys are read (the intent's decision 9):

- `q`, `C-x C-c`, or an interrupt, opens the stop question and sets nothing. The question takes over the key bar's row, and the row over it spells out the consequence of each answer for the issue being worked: `a` after this issue, `n` now, `k` keep going.
- `a` applies `after` with the source `keys`. `n` applies `now`. `k`, Esc or `C-g` closes the question.
- A second interrupt within two seconds of the first applies `now`, whatever the question shows. A later one opens the question again.
- While a stop after the lane is set, the key bar offers `n stop now` and `k keep going`; `k` applies `keep-going`.
- Once the drive is stopping now, any interrupt kills, as today's second signal does.
- A termination and a hang-up are unchanged: stop now, then kill.
- Before the loop's first move there is no lane in hand, so an interrupt during the start or the live proof is the stop it is today.

The exits are the mock's (dcn-2612022147133051): 0 when the person chose the stop at the question, `a` or `n`, and when the drive stopped after its lane; 130 when an interrupt stopped it now, in either case above, or killed it; 143 on a termination; 129 on a hang-up. Today every first signal exits 3. A start that is declined exits as it does today, and the override that exits 3 when the drive held issues back stays ahead of all of these. The closing lines still say what was left on a branch and the command that resumes it.

The start keeps its seven lines. One line follows the yes, with the log's path, and its wording turns on whether keys are read, never on the look. Where keys are read: `q asks before it stops; Ctrl-C twice stops now`, and in the plain look `q asks, answer twice; Ctrl-C twice stops now`. Each of the three is under 50 columns. Where none is read (a pipe, an input that is not the output's terminal, `TERM=dumb` or unset, headless): `Ctrl-C: stop after this lane; twice: stop now`. So a drive started in the plain look at a terminal is never told that one Ctrl-C stops after the lane. The full plan on `?` gains a `stop` line with both cases, the same line is written to the log at every start, and the headless `hello` carries it. `commands/drain.md`, the brief page and the command's long help are rewritten where they describe the signals.

### The inline keys and the look (criteria 1, 2 and 10)

The inline key bar is kept short: `q stop` and `? help` always, `y yours` once an issue is the person's, and `n stop now` with `k keep going` after a stop has been set. The help window carries the rest: `f` the full screen, `a` the look, `C-l` repaint, `C-z` suspend. A key on neither does nothing.

`a` moves the look through standard, high contrast and plain, and the status bar names the look for two seconds. Where the person started the drive with `--accessible plain`, the key says that plain was asked for and changes nothing; a pipe and `TERM=dumb` read no key at all. `a` works in the full-screen view too, where `Commander.Key` returns `look`; a change to plain there leaves the full screen for the inline view, since plain has none. Changing to plain clears the region once and appends from then on; changing back draws it afresh.

### The two windows (criterion 6)

A window is a framed panel in the middle of the screen. Its top border carries its name and its bottom row the keys that dismiss it, and under the ASCII glyph set the frame is drawn in ASCII. Opening one pauses nothing: events keep arriving and the status bar keeps changing. Opened from the inline view, a window goes to the alternate screen, which is what guarantees that closing it returns the scrollback untouched; opened from the full-screen view, it is painted on top of that view. It is centred again whenever the window's size changes. When the terminal is smaller than the panel, the body is clipped and scrolled by the movement keys, and no line is ever wrapped. The plain look has no panel and writes the window's content out once as text. While a window is open it receives all keys, with three exceptions that dismiss it and then act: suspend, repaint and the stop keys.

- **Help** (`?`, and `C-h` in the full screen): every key that works in the view, the marks with their words, and, dim, what the terminal answered for. `?`, Esc, `q`, `C-g` or Enter closes it.
- **Yours** (`y`): one entry per issue that is the person's, from the model: its mark, whole id, title, what is asked and the command, or a line saying nothing is theirs. An entry is chosen with the movement keys and expanded with Enter. Expanded, it shows the whole id, the title, the reason the drive is not working it, any question the lane asked, the event's full sentence and the command. `w` copies the command. From an expanded entry Esc returns to the entries; the window itself closes on `q`, `C-g` or a second `y`. The window acts on no issue (the intent's decision 8).

### The full-screen view (criteria 7 to 9)

`Commander` (`drivescreen/commander.go`) is pure: `Key(name)` returns nothing, `leave`, `ask-stop`, `help`, `yours` or `look`; `Draw(model, cols, rows)` returns exactly that many lines, none wider than the window. The screen is four bands: a title bar at the top, the panes, then the key bar and the status bar at the bottom.

- **The title bar**, in reverse: a breadcrumb on the left (`drive`, then the issue's short id, the stage, the round), and on the right what has happened since the person last had this view open (`since 09:20: 1 landed, 1 handed back`).
- **The list.** Every issue of the drive, grouped in this order, each group with a heading, its count and how many are new: needs you, running, waiting, queued, done. A row starts with a dot if the issue is new since the last look, then its state's mark, its short id while it is still moving and its title, with its stage or state and a time at the right. An issue that is the person's or done is its two outcome lines. The selection is shown by reversing the whole row. The queued group lists the issues the drain last counted eligible, in the order it would take them, and is headed as an estimate, since the ledger moves under a drive.
- **The quick view** of the highlighted row: what is asked and the command where the issue is the person's; the whole id and the title; the outcome; the stages, each with its mark and time and how often it failed; the newest events. It follows the selection. `TAB` moves the focus to it so it can be scrolled.
- **One cursor.** The arrows, `C-n`/`C-p` and `n`/`p` move; the page keys and `C-v`/`M-v` a page; home, end and `M-<`/`M->` first and last.
- **Enter goes in, Esc goes back one level** (`q` and `C-g` too): the drive, then an issue's timeline (every stage, round and event with its clock time, and a divider where the last look falls), then a stage (its rounds and their findings), then one finding whole. At the top Esc returns to the inline view, and `f` returns from any level. No key here stops the drive; `C-x C-c` and an interrupt ask, as inline.
- **Search and filter.** `C-s` and `C-r` search the focused pane as the person types, with the prompt in the key bar's row: Enter keeps the match, Esc restores, `DEL` steps back. `/` narrows the list. Both match the text shown, after masking; neither resolves an id (dcn-2612021739040334).
- **Copy.** `w` or `M-w` copies the highlighted issue's whole id, or the command where one is shown, and the bar says what was copied. The clipboard sequence is written only where the terminal allows it (below); otherwise the bar shows the text to select.
- **Sizes.** From 90 columns up both panes show, with a little under half the width given to the list. Narrower than that only one pane shows, and Enter swaps the list for the detail. Under 40 columns or 10 rows nothing is left but the two bars and a notice that the window is too small. Resizing loses nothing: the selected issue, the depth and the scroll offset all survive. The selection stays on the same issue, not the same row, as the drive moves issues between groups.
- **The screen.** The full-screen view uses the alternate screen with the cursor hidden, so the inline view's scrollback is untouched, and the inline region is drawn afresh on leaving. Mouse reporting stays off. Entering and leaving set the time of the last look.

### What the terminal is asked (criterion 12)

At the start, where a region is redrawn, the drive asks the terminal which modes it has (synchronised frames, in-band size reports, focus events), whether it speaks the keyboard protocol, and how wide it drew one ambiguous character, with the device-attributes question last so an old terminal answers at once. The wait for answers is capped at 200 milliseconds, and a feature with no answer stays off. What ended up on is listed at the foot of the help window.

| Feature | Used when | Off with |
| --- | --- | --- |
| Frames written as one | the terminal answered for it | the plain look |
| In-band size reports, beside the window-change signal | answered | the plain look |
| The keyboard protocol, disambiguating flag only, pushed and popped | answered | the plain look |
| Focus events | answered | the plain look |
| A link on a pull request's number | any of the above answered | the plain look |
| A progress report: working, paused in a wait, an error while something new is the person's | any answered | `--no-progress` |
| A notification, once per issue that becomes the person's, only while the window is unfocused | focus events on | `--no-notify` |
| The window's title, pushed and popped | always at a live terminal | the plain look |
| A copy to the clipboard | the keyboard question answered | the plain look |
| The ASCII glyph set | the ambiguous character was drawn two columns wide (dcn-2612021739058762) | never |

Everything switched on is switched off on every way out: the end, a stop, a signal, a panic, before the kill's exit, before `driveReexec`, and around a suspend. One function holds the list of what is on and undoes it, and a test walks every exit.

### The terminal is a trust boundary (criterion 13)

The drive writes control strings to a terminal that also shows text an issue or an agent wrote. The intent's decision 11 gives the rule, and each point has a test of its own.

- **Nothing the drive did not write reaches the terminal unmasked.** Every title, reason, finding and path passes `termsafe.SanitizeLine` in the model, before any view measures or draws it. A finding shown whole is wrapped after masking.
- **A control string is composed by one function per kind**, in `drivescreen/control.go`, from typed values: a number, an id checked against the record-id shape, a count, a word of a closed list. A title goes into a notification only after masking and with the separator of that string removed. No function takes a ready-made string.
- **A link** is put on a pull request's number alone, and its address is composed from the checkout's own remote when that is an https forge address, and from nothing else. An id carries no link.
- **A copy** carries a whole id or a command the loop composed from a route's kind, never a title, a finding or anything an agent wrote.
- **What the terminal answers is parsed as hostile.** An answer is taken only in the 200 milliseconds after its question, only in the form asked for, and bounded in length; anything else is a key or is dropped.
- **The plain look writes no escape byte at all**: no bracketed paste, no question to the terminal, no keyboard protocol and none of the features above, whether it was chosen at the start or with `a`. A test holds it over the whole fixture with every key pressed.

### The headless mode (criteria 14 to 16; rulings 1 and 2)

These are steps 10 to 12, carried by the follow-on spec. They are written in full here so the remainder is a move and not a redesign.

`abcd drain --drive --headless` is started by a program, which writes commands to the drive's standard input and reads messages from its standard output, one JSON object a line. `--headless` without `--drive`, with `--json`, or with a terminal on the standard input or output is refused with exit 2.

**Messages from the drive.** Each has a `type`. Times are RFC 3339 in UTC and durations whole seconds.

```text
{"type":"hello","protocol":1,"abcd":"…","pid":4242,"interrupt":"…"}
{"type":"plan","lanes":8,"runs":40,"ends":{…},"runs_on":"…","review":["…"],"full":[{"label":"…","text":"…"}],"awaiting":"start"}
{"type":"log","path":"…"}
{"type":"state","state":{"word":"working","since":"…","until":null,"on":"…","do":"","stop_after":null,"line":"…"},"lanes":{…},"lane":{…}}
{"type":"event","at":"…","kind":"wait","issue":"…","run":"…","lane":"…","stage":"…","round":1,"title":"…","pr":0,"wait":30,"until":null,"cause":"…","ask":"…","command":"…","activity":"…","acts":false,"quiet":false,"sentence":"…"}
{"type":"reply","id":"7","ok":true,"result":{…}}
{"type":"dropped","events":12}
{"type":"end","ended":"after-lane","exit":0,"message":"…","counts":{…},"resume":"abcd drain --drive"}
```

`state` is the state value, the counts and the lane in hand as typed values, sent on every change and never on a tick. `event` is the loop's typed event, less a detail written for a host session. `end` is the last message of every run, a refused start included. A change that removes or renames a field or a type raises `protocol`; an added field does not.

**Commands to the drive.** A closed set of five: `start` and `decline` answer the plan, as `y` and anything else do at a terminal; `stop-after`, `keep-going` and `stop-now` call `applyDriveStop` with the source `app`. Each carries an `id` and is answered by a `reply`. No command names a path, a program, a record or free text.

**The channel is a trust boundary.**

- **What comes in is parsed as hostile, though the parent is trusted.** A line is at most 4096 bytes; a longer one is discarded up to its newline without being held in memory. A line is one JSON object decoded with `jsonstrict.Decode`: a duplicate key, an unknown field, an unknown type, trailing data and text that is not valid UTF-8 are each refused with a `reply` carrying a fixed code and no text taken from the input. An `id` is at most 64 characters of letters, digits, `.`, `_` and `-`, and any other is refused and not echoed. After 100 refused lines in a row the drive takes no further command, says so once, and runs on, still reading its input so that it sees the input's end. Replies wait in a queue of their own of 64; while it is full the reader takes no further line.
- **What goes out is made safe for a reader that will draw it.** Every string the drive did not compose passes `termsafe.SanitizeLine` before it is encoded. One message is one line whatever the text holds.
- **Nothing but the drive writes to the channel, and nothing but the drive reads it.** Before it starts any process, a headless drive moves the two pipes to descriptors of its own that close on exec, points descriptor 0 at the null device and descriptor 1 at its standard error. Before `driveReexec` the two pipes are put back on 0 and 1 under `syscall.ForkLock`, and the new process moves them away again at its start.
- **The drive opens nothing a third process could find.** No socket, no named pipe, no token and no file that carries a command. A drive started without `--headless` decodes no line of its input as a command.
- **The start is still the person's.** `--headless` changes none of `drivePreconditions`. A `start` message is as strong as `--yes` and no stronger.

**A client that is slow, silent or gone.** Messages go through a queue of 256 with one writer goroutine; when it is full a newer `state` replaces the unsent one, events are dropped and counted, and the next message written is `dropped`. A `reply` and the `end` are never dropped. A client that reads or sends nothing changes nothing. An input at its end, or an output whose write fails as closed, means the app has gone, and the drive takes it exactly as a hang-up: stop now, in order. A program that wants a drive to outlive it does not use `--headless`.

### Coordination

- **`internal/core/implement/loop`.** Only step 2 edits it: `terminal.go`, `drain.go`, `drivestate.go` and the new `afterlane.go`. It is cut after step 4 of spc-2611251805244246 is on the default branch, and reserves the files, which other lanes hold today. Step 5 of the spec of itd-2611141507299828 also adds fields to `DriveState`; whichever lands second raises the file's version again.
- **`drain_drive.go` and `drain_drive_screen.go`.** Steps 3, 4, 8, 9 and 11 edit one or both. They land in that order on one branch, so nothing is contended inside this spec.
- **`drivescreen`.** Steps 5, 6 and 7 add files of their own and edit none another step edits, so they can be built side by side.
- **The pages.** `commands/drain.md` and `.abcd/development/brief/04-surfaces/35-drain.md` are edited by steps 3, 4, 5, 8, 9, 11 and 12; each edits only the paragraphs it names.

## Technical decisions

Each was settled by the plan, with its reason. None changes a ruling beyond what the product thinker ruled on 2026-12-02.

| Choice | Settled as | Why |
| --- | --- | --- |
| The shared piece | `drivekeys`: key names and their reader, importing nothing of `ask` or the drive | Ruling 4. `ask` can adopt it later without a cycle; the byte decoding stays `ask.DecodeKeys`, extended, so it is not written twice (F-2) |
| Esc | Back one level everywhere; never a Meta prefix by hand | The mock's README holds over its spec here. One meaning for the key a person reaches for |
| Ctrl-C under the keyboard protocol | Decoded as a key and sent down the signal's path | It no longer raises the signal there, and it must mean the same in every terminal |
| What a first interrupt does where keys are read | Opens the question, sets nothing | The intent's decision 9, which the product thinker's ruling of 2026-12-02 confirms |
| A second interrupt | Within two seconds: stop now. Later: the question again | A person who presses twice in a hurry means now; one who presses again a minute later is asking again |
| Withdrawing the stop after the lane | Offered until the lane ends | The mock shows it on the key bar. The cost is one more recorded line and a boundary to call again |
| Where the ask is kept | In the drive's memory, in each lane's record, and in the drive's state value | A field in the drain's state would raise its schema version. The ask need not outlive the drive |
| The exits of a stopped drive | 0 for a stop chosen at the question (`a` or `n`) and for a stop after the lane; 130 for an interrupt that stopped it now or killed it; 143 on a termination; 129 on a hang-up or a headless client gone | dcn-2612022147133051: the mock's codes, which are the shell's convention. Today every first signal exits 3 |
| A paste | Bracketed paste dropped outside a prompt; a read of several keys never acts on a stop | Pasted text with a `q` and an `a` in it must not stop a drive |
| Flow control and extended input | Switched off while keys are read | `C-s` would freeze the output and `C-v` would swallow the next key |
| Windows from the inline view | Drawn on the alternate screen | The scrollback is then exactly as it was |
| The queued group | Headed as an estimate | The drain reads the ledger afresh at each move |
| Links | Pull requests only, https only, from the checkout's remote | An id has no address a terminal can open, and nothing an issue wrote may choose one |
| Notifications | One per issue that becomes the person's, only while unfocused, never for the drive's end | The terminal already notifies when a long command ends |
| Feature opt-outs | `--no-progress`, `--no-notify`, and the plain look for all | The two a person may dislike have a flag; the mock's other switches were for its own tests |
| Headless commands | `stop-after`, `keep-going`, `stop-now`, beside `start` and `decline` | The keys' three stops, through the one function |
| The parent gone | Taken as a hang-up | Ruling 1, as settled on 2026-11-25 |

## How the Acceptance Criteria are met

The criteria are numbered in the order the intent lists them.

1. **The key bar names only keys that work; the rest are in the help window; any other key does nothing.** The key names (step 1), the key cells (step 4), the help window (step 5). Proved by `drain_drive_keys_test.go`, which presses every key name in every view and compares what changed with a table.
2. **`q` or one Ctrl-C asks and changes nothing; `k` or Esc leaves the drive as it was.** Step 4 over step 3. Proved by `drain_drive_keys_test.go`: after the question and `k`, the loop's ask is unset, the state file's bytes are unchanged and no event was written.
3. **`a`: the lane runs to its end, no lane opens, exit 0, and the state and the record say who set it; `k` withdraws it.** `loop.AfterLane` (step 2), `applyDriveStop` (step 3), the keys (step 4). Proved by `afterlane_test.go` and `drain_drive_stop_test.go`.
4. **`n`, or a second Ctrl-C within two seconds: the orderly stop now; one more interrupt kills.** Steps 3 and 4. Proved by `drain_drive_signal_test.go` on a fixture clock.
5. **Where no key is read: after the lane, then now, then kill; a termination and a hang-up unchanged; the start says so.** Step 3. Proved by `drain_drive_signal_test.go` and `drain_drive_start_test.go`.
6. **The yours and help windows; the scrollback as it was; the drive ran on.** Step 5. Proved by `window_test.go` and by a pseudo-terminal test that compares the scrollback before and after.
7. **The full-screen view: groups, quick view, levels, Esc back, never stops the drive, scrollback untouched.** Steps 6 to 8. Proved by `commander_test.go` over the fixture and by the pseudo-terminal test of step 8.
8. **Search, filter and copy.** Step 7. Proved by `commander_search_test.go` and `control_test.go`.
9. **Two panes, one pane, too small; a resize keeps selection, level and scroll.** Steps 6 and 8. Proved by `commander_test.go` at every size from 20 by 6 to 200 by 60.
10. **`a` moves through the three looks; `NO_COLOR`.** Step 4 over the display's looks. Proved by `drain_drive_keys_test.go` with the test terminal failing on any escape byte in plain.
11. **Not a terminal: no key read, nothing drawn; a paste never acts.** Steps 1 and 4. Proved by a counting seam on `StartKeys` and the input, and by `reader_test.go`.
12. **The terminal is asked, never assumed; everything is undone; all of it is optional.** Step 9. Proved by `drain_drive_probe_test.go` with a terminal that answers each subset, and by the walk over every exit.
13. **Untrusted text is made safe everywhere it goes.** Steps 5, 7 and 9, and step 10 for the messages. Proved by `control_test.go`, `window_test.go` and `encode_test.go`.
14. **A headless client reads typed values and sets the stops, with the same effect and record.** Steps 10 to 12. Proved by `drain_drive_headless_commands_test.go`.
15. **A headless run and a terminal run of one fixture agree in every value.** Step 11. Proved by `drain_drive_headless_parity_test.go`.
16. **A slow or silent client is never waited on; a client that has gone ends the drive.** Steps 10 and 11. Proved by `queue_test.go` and `drain_drive_headless_test.go`.

## Open Questions

_All resolved: no question is open, and the checks below are kept for the reader, each with the rule its step follows._

None. The three places where the mock differs from the rulings of 2026-11-25 (the intent's decisions 3, 5 and 6) were ruled for the mock by the product thinker on 2026-12-02 (dcn-2612022147121907).

Four things a step checks on the default branch when it is cut, each with the rule it follows whichever way the check comes out:

- How a drain move reports that it holds no lane it is driving. Step 2 ends the drive on that report and adds none of its own if the move already makes it for the cap.
- Whether the keyboard protocol's Ctrl-C can be told from a typed one in every terminal checked. Step 4 sends both down one path whatever the answer.
- Which children of the drive are started with the drive's own standard streams. Step 11 lists them in its pull request; the isolation holds whatever the list is.
- Whether the pipe a client hands the drive can be told from a named pipe on both platforms. If it can, step 11 refuses a named pipe on the standard input; if it cannot, the reference page says that the drive reads whatever its starter gave it.

## Footprint

- packages: internal/surface/cli/ask/keys.go, internal/surface/cli/drivekeys/names.go, internal/surface/cli/drivekeys/reader.go, internal/term/keymode.go, internal/term/vttest/vttest.go, internal/core/implement/loop/afterlane.go, internal/core/implement/loop/terminal.go, internal/core/implement/loop/drain.go, internal/core/implement/loop/drivestate.go, internal/surface/cli/drain_drive_signal.go, internal/surface/cli/drain_drive_stop.go, internal/surface/cli/drain_drive.go, internal/surface/cli/drain.go, internal/surface/cli/drain_drive_keys.go, internal/surface/cli/drain_drive_term.go, internal/surface/cli/drain_drive_screen.go, internal/surface/cli/drain_drive_update.go, internal/surface/cli/drain_drive_full.go, internal/surface/cli/drain_drive_probe.go, internal/surface/cli/drain_drive_headless.go, internal/surface/cli/drivescreen/start.go, internal/surface/cli/drivescreen/bars.go, internal/surface/cli/drivescreen/stopask.go, internal/surface/cli/drivescreen/window.go, internal/surface/cli/drivescreen/commander.go, internal/surface/cli/drivescreen/commander_levels.go, internal/surface/cli/drivescreen/commander_search.go, internal/surface/cli/drivescreen/control.go, internal/surface/cli/driveproto/message.go, internal/surface/cli/driveproto/encode.go, internal/surface/cli/driveproto/decode.go, internal/surface/cli/driveproto/queue.go, internal/README.md, commands/drain.md, docs/reference/drive-headless.md, docs/reference/README.md, docs/reference/cli/commands.md, docs/reference/cli/commands/drain.json, .abcd/development/brief/04-surfaces/35-drain.md
- tests: internal/surface/cli/ask/keys_test.go, internal/surface/cli/drivekeys/names_test.go, internal/surface/cli/drivekeys/reader_test.go, internal/term/keymode_test.go, internal/term/vttest/vttest_test.go, internal/surface/cli/drain_drive_plain_test.go, internal/core/implement/loop/afterlane_test.go, internal/core/implement/loop/drivestate_afterlane_test.go, internal/surface/cli/drain_drive_signal_test.go, internal/surface/cli/drain_drive_stop_test.go, internal/surface/cli/drain_drive_start_test.go, internal/surface/cli/drain_drive_keys_test.go, internal/surface/cli/drain_drive_full_test.go, internal/surface/cli/drain_drive_probe_test.go, internal/surface/cli/drivescreen/bars_test.go, internal/surface/cli/drivescreen/stopask_test.go, internal/surface/cli/drivescreen/window_test.go, internal/surface/cli/drivescreen/commander_test.go, internal/surface/cli/drivescreen/commander_search_test.go, internal/surface/cli/drivescreen/control_test.go, internal/surface/cli/drivescreen/testdata/full-90x24.txt, internal/surface/cli/drivescreen/testdata/full-60x20.txt, internal/surface/cli/drivescreen/testdata/full-120x40.txt, internal/surface/cli/driveproto/encode_test.go, internal/surface/cli/driveproto/decode_test.go, internal/surface/cli/driveproto/queue_test.go, internal/surface/cli/driveproto/guard_test.go, internal/surface/cli/driveproto/testdata/hostile-input.txt, internal/surface/cli/driveproto/testdata/drive-ten-runs.jsonl, internal/surface/cli/drain_drive_headless_test.go, internal/surface/cli/drain_drive_headless_fd_test.go, internal/surface/cli/drain_drive_headless_parity_test.go, internal/surface/cli/drain_drive_headless_commands_test.go

## Steps

1. Key names and the reader that makes them
   - criteria: 1, 11
   - needs: none
   - packages: internal/surface/cli/ask/keys.go, internal/surface/cli/drivekeys/names.go, internal/surface/cli/drivekeys/reader.go
   - tests: internal/surface/cli/ask/keys_test.go, internal/surface/cli/drivekeys/names_test.go, internal/surface/cli/drivekeys/reader_test.go
   - reuses: nothing of the paused branch; `ask.DecodeKeys` on the default branch.
   - proves: every key name is produced from its bytes in the plain form and in the keyboard protocol's form, Ctrl-C included; Esc and a key in one read is Meta, and a lone Esc is `ESC` after 50 milliseconds on a fixture clock and at once under the protocol; an arrow key split across two reads is one key; `C-x` then `C-c` is the stop chord and `C-x` then anything else is nothing; a marked paste is dropped whole and reported as a paste; a read of several keys is flagged so a caller can refuse to act on it; an unknown sequence is dropped and never read as the keys of its bytes; the interviews' own key tests pass unchanged; the package imports nothing of `ask`'s loop, the drive or the loop, held by a test of its imports. Watched failing first: the package does not exist and `ask.DecodeKeys` drops a `CSI u` key. Waits on no other step and no other spec.
2. The loop stops after the lane in hand, and the ask can be withdrawn
   - criteria: 3
   - needs: none
   - waits on: step 4 of spc-2611251805244246 reaching the default branch, since both edit `terminal.go` and this step emits its typed event
   - packages: internal/core/implement/loop/afterlane.go, internal/core/implement/loop/terminal.go, internal/core/implement/loop/drain.go, internal/core/implement/loop/drivestate.go
   - tests: internal/core/implement/loop/afterlane_test.go, internal/core/implement/loop/drivestate_afterlane_test.go
   - reuses: nothing of the paused branch.
   - proves: on the package's fixture worlds, an ask while a lane is at its implement stage lets that lane run through its review, its preflight and its landing, opens no lane after it though eligible issues remain, and ends `TerminalAfterLane` with the drain still open; the next drive on the same world opens the next lane; the lane's record holds one `stop-after-lane` line naming the source and the time; a second ask changes nothing; a withdrawal before the lane ends writes its line, and the next move opens a lane and calls the boundary again; a withdrawal after the drive has ended is refused; a source outside the closed list is refused; an ask with no lane in hand ends the drive on its next pass; an ask during the pace window's wait ends that wait at once, and one during a rate limit keeps waiting and lands the lane; a lane passed over gets no line and does not hold the drive; `AtBoundary` is not called while the ask is set; a stop closed after the ask ends `TerminalStopped` as today; `--until` passing first ends as today; with `AfterLane` nil every existing test of the package is unchanged; the state value carries the ask from the move after it, the file's version rose by one and the reader refuses a newer one, and the composed line names the source and the time. Watched failing first: on the default branch nothing but the cap stops lanes opening. Narrow runs name the changed tests with `-run`.
3. The interrupt, and the one function that applies a stop
   - criteria: 4, 5
   - needs: 2
   - packages: internal/surface/cli/drain_drive_signal.go, internal/surface/cli/drain_drive_stop.go, internal/surface/cli/drain_drive.go, internal/surface/cli/drain.go, internal/surface/cli/drivescreen/start.go, commands/drain.md, docs/reference/cli/commands.md, docs/reference/cli/commands/drain.json, .abcd/development/brief/04-surfaces/35-drain.md
   - tests: internal/surface/cli/drain_drive_signal_test.go, internal/surface/cli/drain_drive_stop_test.go, internal/surface/cli/drain_drive_start_test.go
   - reuses: nothing of the paused branch.
   - proves: with the exit and the clock as seams, and no key read: a first interrupt sets the ask with the source `interrupt`, leaves `stop` open and says how to stop now; a second closes `stop`, says how to kill, and the drive ends with exit 130 once its orderly stop is done; a third ends the context and exits 130 inside the grace; a first termination or hang-up closes `stop`, sets no ask, and ends the drive with exit 143 or 129; with the ask already set the first interrupt sets no second ask and the second closes `stop`; an interrupt before the loop's first move is today's stop with today's words and exit. With a key reader attached: a first interrupt calls the reader's ask and sets nothing; a second within two seconds closes `stop` and the drive ends with exit 130; one after three seconds asks again; `n` at the question closes `stop` and the drive ends with exit 0, and so does a stop after the lane; a start that is declined exits as it does today, pinned by its own test line; a drive that held issues back exits 3 whichever way it was stopped. `applyDriveStop` with `after`, `keep-going` and `now` from each source has the effect and writes the record line the table lists, and refuses a kind or a source outside it; a drive that ended after its lane prints that it stopped after its lane, with the source, the time and the command to resume, and exits 0; the line on what an interrupt does is printed once after the yes, under 50 columns, in each of its three wordings: keys read, keys read in the plain look, and no key read; a start in the plain look at a terminal never prints the wording for no key read; the full plan and the log of every start hold the `stop` line. Watched failing first: on the default branch the first interrupt closes `stop` and the drive ends with exit 3 and a lane left on its branch. The command page, the brief page and the long help say what each interrupt does in each case, and the generated reference is regenerated.
4. The inline keys, the key bar, the stop question and the look
   - criteria: 1, 2, 3, 4, 10, 11
   - needs: 1, 3
   - packages: internal/term/keymode.go, internal/surface/cli/drain_drive_keys.go, internal/surface/cli/drain_drive_term.go, internal/surface/cli/drain_drive_screen.go, internal/surface/cli/drain_drive.go, internal/surface/cli/drivescreen/bars.go, internal/surface/cli/drivescreen/stopask.go, commands/drain.md, .abcd/development/brief/04-surfaces/35-drain.md
   - tests: internal/term/keymode_test.go, internal/surface/cli/drain_drive_keys_test.go, internal/surface/cli/drain_drive_plain_test.go, internal/surface/cli/drivescreen/bars_test.go, internal/surface/cli/drivescreen/stopask_test.go
   - reuses: nothing of the paused branch.
   - proves: with `driveTerminal` standing in a loop that replays the fixture, the window pinned and the keys fed through a seam: the key bar holds `q stop` and `? help`, and `y yours` only while something is the person's; `q` shows the question with the line on the issue in hand and changes nothing; `k`, Esc and `C-g` close it with the ask unset and the state file unchanged; `a` sets the ask with the source `keys`, the bar says which issue the drive stops after, and the key bar offers `n` and `k`; `k` then withdraws it; `n` closes `stop`; one read holding `q` and `a` sets nothing; a marked paste holding both sets nothing; in the plain look, on a fixture clock, `a` once sets nothing and prints the line asking for it again; `a` twice two hundred milliseconds apart sets the ask, and so does a second `a` four seconds after the first; two taps of `a` ten milliseconds apart, and two that a slow link delivers in one read, are one press, print the line, and a third `a` a second later sets the ask; a second `a` two and a half seconds after the first sets the ask, and one six seconds after is a new first press, prints the line again, and a third in time sets the ask; `a` then another key then `a` sets nothing; a read of several different keys prints the line saying they were ignored and clears a pending press; the same holds of `n` and of `k` while a stop is set; a paste of `q`, `a`, `a` delivered as one read, as two and as three, each within 100 milliseconds, sets nothing; a key on neither the bar nor the help table changes nothing; `a` moves the look through the three and the bar names it for two seconds on a fixture clock; in plain the output from then on holds no escape byte and a key's effect is a line; `C-l` repaints; `C-z` restores the terminal and the continue draws the region afresh; with flow control's keys typed, the output is not frozen; with a pipe, an input that is another terminal, `TERM=dumb` and `TERM` unset, `StartKeys` is never called and the input is never read; with `--accessible plain` at a terminal the keys are read, `q` asks in a printed line, the look key says that plain was asked for, bracketed paste is never switched on, and no escape byte is written, which replaces the display spec's pin for that look in `drain_drive_plain_test.go`; with `NO_COLOR=1` the keys act and no colour code is written; the terminal's attributes and bracketed paste are restored on every way out, through a recording seam. One pseudo-terminal test types `q`, `a`, `k`. Watched failing first: on the default branch a key typed during a drive changes nothing. The pages say what each key does, that a stop is asked about first, and that a paste is ignored.
5. The help and yours windows
   - criteria: 6, 13
   - needs: 4
   - packages: internal/surface/cli/drivescreen/window.go, internal/surface/cli/drain_drive_keys.go, internal/surface/cli/drain_drive_screen.go, commands/drain.md, .abcd/development/brief/04-surfaces/35-drain.md
   - tests: internal/surface/cli/drivescreen/window_test.go, internal/surface/cli/drain_drive_keys_test.go
   - reuses: nothing of the paused branch.
   - proves: a window is centred at every size from 20 by 6 to 200 by 60, never wraps a line, scrolls its body when the box does not fit and drops its border last; the help window lists exactly the keys the view's table holds; the yours window lists every yours entry of the fixture with its whole id, title, ask and command, and says so when there is none; Enter opens an entry with the full sentence of its event, Esc returns to the list, and no key of the window changes the ask, the state file, a run's record or the drain's state, each compared before and after; `w` on an entry copies its command through step 9's seam or shows it to select; a title, an ask and a sentence carrying an erase-screen code and a bidirectional override are drawn masked; through a pseudo-terminal, the scrollback and the screen after closing a window opened inline equal those before it, and the status bar changed while it was open; in plain the window is printed once as lines; the stop keys close a window first and then ask. Watched failing first: `?` and `y` do nothing.
6. The full-screen view: the list and the quick view
   - criteria: 7, 9
   - needs: none
   - waits on: spc-2611251805244246 reaching the default branch, for the model and the bars
   - packages: internal/surface/cli/drivescreen/commander.go
   - tests: internal/surface/cli/drivescreen/commander_test.go, internal/surface/cli/drivescreen/testdata/full-90x24.txt, internal/surface/cli/drivescreen/testdata/full-60x20.txt, internal/surface/cli/drivescreen/testdata/full-120x40.txt
   - reuses: nothing of the paused branch.
   - proves: `Draw` returns exactly the window's rows and no line wider than its columns at every size from 20 by 6 to 200 by 60; the groups stand in the order named with their counts and new counts; an issue that is the person's or done is its two outcome lines; the selection is one full-width reverse row and moves by the movement keys, a page, and to the ends; the quick view follows it and shows the ask and the command first where the issue is the person's; `TAB` moves the focus and the focused pane scrolls; `a` returns `look`; two panes at 90 columns and one below; below 40 by 10 the two bars and the too-small line; as the fixture advances, the selection stays on the same issue while it changes group; a resize keeps the selection and the scroll position; the title bar's catch-up counts what changed since the last look. The screens at three sizes equal the golden files. Watched failing first: the file does not exist. Shares no file with steps 5 and 7.
7. The full-screen view: the timeline, a stage, a finding, search, filter and copy
   - criteria: 7, 8, 13
   - needs: 6
   - packages: internal/surface/cli/drivescreen/commander_levels.go, internal/surface/cli/drivescreen/commander_search.go
   - tests: internal/surface/cli/drivescreen/commander_test.go, internal/surface/cli/drivescreen/commander_search_test.go
   - reuses: nothing of the paused branch.
   - proves: Enter goes from the list to an issue's timeline, to a stage and to a finding, and Esc, `q` and `C-g` each go back one level and at the top return `leave`; `f` returns `leave` from any level; the breadcrumb names the level; the timeline holds every stage, round and event of the issue with clock times and one divider where the last look falls; a stage lists its rounds and each failed round's findings, and a finding shown whole is wrapped after masking; a search finds forwards and backwards as it is typed, Enter keeps it and Esc restores the selection and the scroll; a filter narrows the list to rows whose shown text matches and Esc clears it; a search for the last digits of an id finds the row that shows them and resolves nothing; `w` yields the whole id of the highlighted issue, or the command where one is shown, and never a title or a finding; no key of the view but the stop chord returns `ask-stop`. Watched failing first: Enter on a row does nothing.
8. The full screen at the drive's terminal
   - criteria: 7, 9
   - needs: 5, 7
   - packages: internal/surface/cli/drain_drive_full.go, internal/surface/cli/drain_drive_keys.go, internal/surface/cli/drain_drive_screen.go, internal/surface/cli/drain_drive_update.go, internal/term/vttest/vttest.go, commands/drain.md, .abcd/development/brief/04-surfaces/35-drain.md
   - tests: internal/surface/cli/drain_drive_full_test.go, internal/term/vttest/vttest_test.go
   - reuses: nothing of the paused branch; the test terminal `internal/term/vttest` of spc-2611251805244246, which this step teaches the alternate screen.
   - proves: `f` enters the alternate screen with the cursor hidden and draws the view; the drive's events go on changing it while it is open; leaving restores the main screen with its scrollback byte for byte and draws the inline region afresh, with the outcomes that arrived meanwhile printed above it; a resize while it is open redraws at the new size and keeps the level; a window opens over it and closes back to it; `a` changes the look, and a change to plain leaves the full screen for the inline view; the stop chord and an interrupt ask here as inline; entering and leaving set the last look; in plain `f` prints a line saying plain has no full screen; the alternate screen and the cursor are restored on every way out, a panic and `driveReexec` included, through a recording seam. One pseudo-terminal test of 90 by 24 enters, goes in two levels, comes back and leaves. Watched failing first: `f` does nothing.
9. The terminal is asked what it can do
   - criteria: 12, 13
   - needs: 8
   - packages: internal/surface/cli/drain_drive_probe.go, internal/surface/cli/drivescreen/control.go, internal/surface/cli/drain_drive_term.go, internal/surface/cli/drain_drive_screen.go, internal/surface/cli/drain.go, internal/README.md, commands/drain.md, docs/reference/cli/commands.md, docs/reference/cli/commands/drain.json, .abcd/development/brief/04-surfaces/35-drain.md
   - tests: internal/surface/cli/drain_drive_probe_test.go, internal/surface/cli/drivescreen/control_test.go
   - reuses: nothing of the paused branch.
   - proves: each security point is a test of its own, named for it. With a test terminal that answers a chosen subset of the questions: only what was answered is switched on, and with nothing answered the drive draws and reads keys as before; the questions are one write with the device-attributes question last, and the wait is 200 milliseconds at most on a fixture clock; an answer that arrives late, is over its bound, or is not in the form asked for is not taken as an answer; an ambiguous character reported two columns wide selects the ASCII glyph set; frames are wrapped as one where answered, and a resize repaints whole; a notification is sent once per issue that becomes the person's and only while unfocused; the progress report follows the state and is cleared at the end; the title is pushed and popped; `--no-progress` and `--no-notify` switch theirs off; in plain none of it is written. (composed only) every control string is built from typed values, and a title carrying an escape, a bell, a string terminator and the string's own separator cannot end or split one, over a corpus that is also a fuzz seed; (links) only a pull request's number is linked, only to an https address taken from the checkout's remote, and a remote of any other form links nothing; (copy) the clipboard string is written only where the keyboard question was answered, and carries only an id of the record shape or a command the loop composed; (undo) a walk over every exit, the end, each stop, each signal, a panic, the kill, `driveReexec` and a suspend, finds every mode switched off and the title popped. Watched failing first: the drive asks its terminal nothing. The pages list each feature, when it is used and how to switch it off; the command facts and the reference are regenerated for the two flags. This step's pull request closes the spec with the remainder.
10. The headless messages, with their bounds
   - criteria: 13, 14, 16
   - needs: none
   - packages: internal/surface/cli/driveproto/message.go, internal/surface/cli/driveproto/encode.go, internal/surface/cli/driveproto/decode.go, internal/surface/cli/driveproto/queue.go
   - tests: internal/surface/cli/driveproto/encode_test.go, internal/surface/cli/driveproto/decode_test.go, internal/surface/cli/driveproto/queue_test.go, internal/surface/cli/driveproto/guard_test.go, internal/surface/cli/driveproto/testdata/hostile-input.txt, internal/surface/cli/driveproto/testdata/drive-ten-runs.jsonl
   - reuses: nothing of the paused branch.
   - proves: each security point is a test of its own, named for it. (line bound) a line of 4096 bytes is read and one of 4097 is refused, and a line of 64 MiB with no newline is discarded while the reader holds no more than its fixed buffer; (strict decode) a duplicate key, an unknown field, an unknown type, trailing data, an array, a bare string, invalid UTF-8, a NUL byte and deep nesting are each refused with their fixed code; (closed set) the five commands decode and nothing else does, over a corpus of several hundred hostile lines that is also the seed of a fuzz target; (no reflection) no refusal's reply holds any byte of the refused line, and a bad id is not echoed; (refusal budget) after 100 refused lines in a row the decoder reports that it has stopped, and a good line resets the count; (safe output) every string field of every message type, fed a C0 control, DEL, a C1 control, a bidirectional override, a zero-width run, a tag character and a newline, is encoded with none of them raw or escaped; (framing) a title that is itself a complete `end` line encodes as one line that decodes to one `event`; the fixture as messages is compared byte for byte; (never blocks) with a writer that never returns, 10,000 messages are accepted without the caller waiting, the queue holds 256 at most, the unsent `state` is the newest, dropped events are counted, and a `reply` and the `end` are never dropped; (bounded replies) with 64 replies unsent the queue reports itself full; (no reach) the package imports none of `os/exec`, `net`, `os` and `syscall`. Watched failing first: the package does not exist. Waits on no other step.
11. A drive started headless reports over its own pipes
   - criteria: 13, 14, 15, 16
   - needs: 3, 10
   - packages: internal/surface/cli/drain.go, internal/surface/cli/drain_drive_headless.go, internal/surface/cli/drain_drive.go, internal/surface/cli/drain_drive_update.go, internal/surface/cli/drain_drive_screen.go, commands/drain.md, docs/reference/drive-headless.md, docs/reference/README.md, docs/reference/cli/commands.md, docs/reference/cli/commands/drain.json, .abcd/development/brief/04-surfaces/35-drain.md
   - tests: internal/surface/cli/drain_drive_headless_test.go, internal/surface/cli/drain_drive_headless_fd_test.go, internal/surface/cli/drain_drive_headless_parity_test.go
   - reuses: nothing of the paused branch.
   - proves: each security point is a test of its own. (the flag) `--headless` without `--drive`, with `--json`, and with a terminal on the input or the output is refused with exit 2; (the start is the person's) under each host-session marker and with a credential in the environment the start is refused as today and the channel's one message is an `end`; (consent) with no `--yes` the drive sends `hello` and `plan` and starts nothing until `start`, a `decline` or an input that ends first starts nothing; (only messages) over a whole fixture run every byte of the channel is a line that decodes to a known message, `hello` first and `end` last, and a write the test makes to the process's standard output lands on standard error; (nothing to join) after a run the local tier and the home hold no socket, no named pipe and no file the drive read a command from; (a slow or silent client) the fixture run ends as the plain run does at the same fixture time; (the app gone) with a client whose input ends, whose output end closes, or that exits, each while a lane is in hand, the drive closes `stop` exactly as a hang-up does and ends with exit 129; (no channel without the flag) a drive started without `--headless` with command lines on its input sets no ask and writes no message; (no forged message) a child that writes a complete `end` line to its standard output puts nothing on the channel; (no stolen command) a child that reads its standard input reads its end at once; (across the re-execution) the pipes are on 0 and 1 at the exec and nowhere else inheritable, and the new process's first message follows the old one's last; (parity) the plain lines composed from the decoded messages equal the plain run's byte for byte, and the state and the lane in hand from the last `state` equal the live run's. Watched failing first: the flag does not exist. The reference page gives every message and command, the bounds, what a client does with standard error, how to stop the drive, and that a drive started at a terminal cannot be joined.
12. A headless drive takes the stops
   - criteria: 14, 15
   - needs: 11
   - packages: internal/surface/cli/drain_drive_headless.go, internal/surface/cli/drain_drive_stop.go, commands/drain.md, docs/reference/drive-headless.md, .abcd/development/brief/04-surfaces/35-drain.md
   - tests: internal/surface/cli/drain_drive_headless_commands_test.go
   - reuses: nothing of the paused branch.
   - proves: `stop-after` sets the ask with the source `app`, is answered by a `reply` with the source and the time, is followed by a `state` whose `stop_after` is set, and the drive ends after its lane with exit 0 and an `end` that says so; `keep-going` withdraws it; `stop-now` closes `stop` and the drive ends with exit 0, as it does after `n` at the keys, and after `stop-after` with exit 0 too; for each of the three, the loop's ask, the run's record line and the state file after the command equal those after the same stop set from the keys, but for the source; (closed effects) the whole hostile corpus of step 10 sent to a running drive changes none of the ask, the state file, the run's record and the drain's state, starts no process and opens no file; (before the start) a stop before `start` is refused and a second `start` is refused; (budget) after 100 refused lines the drive takes no further command, says so once, and logs a count and no refused text; (replies) 10,000 commands from a client that reads nothing leave the fixture run ending at the same fixture time; an interrupt sent to a headless drive sets the ask with the source `interrupt` and a second stops it now. Watched failing first: after step 11 a headless drive answers every stop command as unknown.

## Size

Twelve steps, two pull requests. Steps 1 and 10 are leaf packages and can be built today. Step 2 is the one edit to the loop. Steps 5, 6 and 7 are pure drawing with table tests and can be built side by side once step 4 and the display are in. Steps 4 and 9 are each nearer two days: step 9 is small in code and long in tests. Steps 10 to 12 are the earlier spec's last three steps, with the option commands replaced by the three stops; they move to the follow-on spec at the close.
