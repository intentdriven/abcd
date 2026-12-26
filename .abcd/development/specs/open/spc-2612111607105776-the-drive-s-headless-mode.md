---
id: spc-2612111607105776
slug: the-drive-s-headless-mode
intent: itd-2611150636498012
origin: researcher-authored
production_mode: hand-written
---
# the-drive-s-headless-mode

## Summary

This spec delivers the headless mode of itd-2611150636498012: `abcd drain --drive --headless`, a drive started by a program that reads typed messages from the drive's standard output and sends the stops on its standard input, one JSON value a line. It is the follow-on that spc-2611251808081374 minted when it closed with its remainder, as the split at the headless mode planned (dcn-2612021739062131). Of the terminal half, steps 1 to 9 there, pull request 2043 landed steps 1 to 3; the board of runs (dcn-2612080855587672) replaced or dropped what steps 4 to 9 asked for, and the close that marked them landed, each with what of it survives, is recorded in dcn-2612111606591165. Three steps carry, the messages with their bounds, the channel over the drive's own pipes and the stops over it, and they prove the intent's criteria 5 and 13 for a drive started headless, and 14, 15 and 16. The early messages work on drivetui-b10 stays for the first step (dcn-2612050806107004). Before a step is cut, its packages and needs are read again against the board: every file the steps name that they do not create exists on the default branch, drain_drive_screen.go among them, but the full-screen view and the terminal probe the original plan's channel step leaned on are gone, so what that step changes in them is the board's drawing, and the source of a stop set at a terminal is the board's keys, not a key bar's.

abcd records no aim to have a native app (dcn-2612251401449816, 2026-12-25). Where this spec says app, the stop source `app` included, it means whatever program started the drive. A stop sent from the dashboard is no part of this spec (dcn-2612260937165533).

## Footprint

- packages: internal/surface/cli/driveproto/message.go, internal/surface/cli/driveproto/encode.go, internal/surface/cli/driveproto/decode.go, internal/surface/cli/driveproto/queue.go, internal/surface/cli/drain.go, internal/surface/cli/drain_drive_headless.go, internal/surface/cli/drain_drive.go, internal/surface/cli/drain_drive_update.go, internal/surface/cli/drain_drive_screen.go, commands/drain.md, docs/reference/drive-headless.md, docs/reference/README.md, docs/reference/cli/commands.md, docs/reference/cli/commands/drain.json, .abcd/development/brief/04-surfaces/35-drain.md, internal/surface/cli/drain_drive_stop.go
- tests: internal/surface/cli/driveproto/encode_test.go, internal/surface/cli/driveproto/decode_test.go, internal/surface/cli/driveproto/queue_test.go, internal/surface/cli/driveproto/guard_test.go, internal/surface/cli/driveproto/testdata/hostile-input.txt, internal/surface/cli/driveproto/testdata/drive-ten-runs.jsonl, internal/surface/cli/drain_drive_headless_test.go, internal/surface/cli/drain_drive_headless_fd_test.go, internal/surface/cli/drain_drive_headless_parity_test.go, internal/surface/cli/drain_drive_headless_commands_test.go

## Approach

`abcd drain --drive --headless` is started by a program, which writes commands to the drive's standard input and reads messages from its standard output, one JSON object a line. `--headless` without `--drive`, with `--json`, or with a terminal on the standard input or output is refused with exit 2.

**Messages from the drive.** Each has a `type`. Times are RFC 3339 in UTC and durations whole seconds.

```text
{"type":"hello","protocol":1,"abcd":"…","pid":4242,"interrupt":"…"}
{"type":"plan","lanes":8,"runs":40,"ends":{"at":"…","text":"…"},"runs_on":"…","review":["…"],"full":[{"label":"…","text":"…"}],"awaiting":"start"}
{"type":"log","path":"…"}
{"type":"state","state":{"word":"working","since":"…","until":null,"on":"…","do":"","stop_after":{"source":"keys","at":"…"},"line":"…"},"lanes":{"done":3,"in_flight":1,"set_aside":0,"handed_back":1},"lane":{"issue":"…","title":"…","run":"…","lane":"…","stage":"…","round":1,"since":"…"}}
{"type":"event","at":"…","kind":"wait","issue":"…","run":"…","lane":"…","stage":"…","round":1,"title":"…","pr":0,"wait":30,"until":null,"cause":"…","ask":"…","command":"…","activity":"…","acts":false,"quiet":false,"sentence":"…"}
{"type":"reply","id":"7","ok":true,"result":{"command":"stop-after","source":"app","at":"…"}}
{"type":"reply","id":"8","ok":false,"code":"unknown-field"}
{"type":"dropped","events":12}
{"type":"end","ended":"after-lane","exit":0,"message":"…","counts":{"done":4,"in_flight":0,"set_aside":0,"handed_back":1},"resume":"abcd drain --drive"}
```

The shapes are fixed: `ends` is `{at, text}`; `lanes` and an end's `counts` are `{done, in_flight, set_aside, handed_back}`; `lane` is `{issue, title, run, lane, stage, round, since}`, or null between lanes; `stop_after` is null or `{source, at}`; a reply's `result` is `{command, source, at}`, and a refused command's reply carries `ok` false and a fixed `code` in its place. `state` is the state value, the counts and the lane in hand as typed values, sent on every change and never on a tick. `event` is the loop's typed event, less a detail written for a host session. `end` is the last message of every run, a refused start included. A change that removes or renames a field or a type raises `protocol`; an added field does not, because a client ignores a field it does not know in a message. Commands stay strict the other way: the drive refuses a command with a field it does not know.

**Commands to the drive.** A closed set of five: `start` and `decline` answer the plan, as `y` and anything else do at a terminal; `stop-after`, `keep-going` and `stop-now` call `applyDriveStop` with the source `app`. Each carries an `id` and is answered by a `reply`. No command names a path, a program, a record or free text.

**The channel is a trust boundary.**

- **What comes in is parsed as hostile, though the parent is trusted.** A line is at most 4096 bytes; a longer one is discarded up to its newline without being held in memory. A line is one JSON object decoded with `jsonstrict.Decode`: a duplicate key, an unknown field, an unknown type, trailing data and text that is not valid UTF-8 are each refused with a `reply` carrying a fixed code and no text taken from the input but a well-formed `id`. An `id` is at most 64 characters of letters, digits, `.`, `_` and `-`, and any other is refused and not echoed. After 100 refused lines in a row the drive takes no further command, says so once, and runs on, still reading its input so that it sees the input's end. Replies wait in a queue of their own of 64; while it is full the reader takes no further line.
- **What goes out is made safe for a reader that will draw it.** Every string the drive did not compose passes `termsafe.SanitizeLine` before it is encoded. One message is one line whatever the text holds.
- **Nothing but the drive writes to the channel, and nothing but the drive reads it.** Before it starts any process, a headless drive moves the two pipes to descriptors of its own that close on exec, points descriptor 0 at the null device and descriptor 1 at its standard error. Before `driveReexec` the two pipes are put back on 0 and 1 under `syscall.ForkLock`, and the new process moves them away again at its start.
- **The drive opens nothing a third process could find.** No socket, no named pipe, no token and no file that carries a command. A drive started without `--headless` decodes no line of its input as a command.
- **The start is still the person's.** `--headless` changes none of `drivePreconditions`. A `start` message is as strong as `--yes` and no stronger.

**A client that is slow, silent or gone.** Messages go through a queue of 256 with one writer goroutine; when it is full a newer `state` replaces the unsent one, events are dropped and counted, and the next message written is `dropped`. A `reply` and the `end` are never dropped from the queue. A client that reads or sends nothing changes nothing. At the drive's end the wait for the `end` to reach a client that has stopped reading is bounded at two seconds; when the bound passes the drive closes the channel and exits, so a stalled client never holds a finished drive open. An input at its end, or an output whose write fails as closed, means the program that started the drive has gone, and the drive takes it exactly as a hang-up: stop now, in order. A program that wants a drive to outlive it does not use `--headless`.

## Technical decisions

| Choice | Settled as | Why |
| --- | --- | --- |
| Headless commands | `stop-after`, `keep-going`, `stop-now`, beside `start` and `decline` | The keys' three stops, through the one function |
| The parent gone | Taken as a hang-up | Ruling 1, as settled on 2026-11-25 |

## How the Acceptance Criteria are met

The headless steps prove these of itd-2611150636498012's criteria, numbered as the intent lists them:

- **5, for a drive started headless: one interrupt stops it after the lane, a second stops it now.** The commands step, over the signal levels already on the default branch. Proved by `drain_drive_headless_commands_test.go`.
- **13, for what is sent over the headless interface: untrusted text is made safe first.** The messages step, and the channel step for what reaches the pipes. Proved by `encode_test.go` and `drain_drive_headless_test.go`.
- **14. A headless client reads typed values and sets the stops, with the same effect and record as the keys; nothing but its starter reaches the run.** The messages, channel and commands steps. Proved by `decode_test.go`, `drain_drive_headless_fd_test.go` and `drain_drive_headless_commands_test.go`.
- **15. A headless run and a terminal run of one fixture agree in every value.** The channel step, and the commands step for the stops. Proved by `drain_drive_headless_parity_test.go` and `drain_drive_headless_commands_test.go`.
- **16. A slow or silent client is never waited on; a client that has gone ends the drive as a hang-up.** The messages step and the channel step. Proved by `queue_test.go` and `drain_drive_headless_test.go`.

## Open Questions

_All resolved: no question is open, and the checks below are kept for the reader, each with the rule its step follows._

Two things the channel step checks on the default branch when it is cut, each with the rule it follows whichever way the check comes out:

- Which children of the drive are started with the drive's own standard streams. The channel step, "A drive started headless reports over its own pipes", lists them in its pull request; the isolation holds whatever the list is.
- Whether the pipe a client hands the drive can be told from a named pipe on both platforms. If it can, the channel step refuses a named pipe on the standard input; if it cannot, the reference page says that the drive reads whatever its starter gave it.

## Steps

1. The headless messages, with their bounds
   - criteria: 13, 14, 16
   - needs: none
   - packages: internal/surface/cli/driveproto/message.go, internal/surface/cli/driveproto/encode.go, internal/surface/cli/driveproto/decode.go, internal/surface/cli/driveproto/queue.go
   - tests: internal/surface/cli/driveproto/encode_test.go, internal/surface/cli/driveproto/decode_test.go, internal/surface/cli/driveproto/queue_test.go, internal/surface/cli/driveproto/guard_test.go, internal/surface/cli/driveproto/testdata/hostile-input.txt, internal/surface/cli/driveproto/testdata/drive-ten-runs.jsonl
   - reuses: nothing of the paused branch.
   - proves: each security point is a test of its own, named for it. (line bound) a line of 4096 bytes is read and one of 4097 is refused, and a line of 64 MiB with no newline is discarded while the reader holds no more than its fixed buffer; (strict decode) a duplicate key, an unknown field, an unknown type, trailing data, an array, a bare string, invalid UTF-8, a NUL byte and deep nesting are each refused with their fixed code; (closed set) the five commands decode and nothing else does, over a corpus of several hundred hostile lines that is also the seed of a fuzz target; (no reflection) no refusal's reply holds any byte of the refused line but a well-formed id, and a bad id is not echoed; (refusal budget) after 100 refused lines in a row the decoder reports that it has stopped, and a good line resets the count; (safe output) every string field of every message type, fed a C0 control, DEL, a C1 control, a bidirectional override, a zero-width run, a tag character and a newline, is encoded with none of them raw or escaped; (framing) a title that is itself a complete `end` line encodes as one line that decodes to one `event`; the fixture as messages is compared byte for byte; (shapes) each encodes with exactly these fields, pinned field by field: `ends` as `at` and `text`; `lanes` and an end's `counts` as `done`, `in_flight`, `set_aside` and `handed_back`; `lane` as `issue`, `title`, `run`, `lane`, `stage`, `round` and `since`, or null between lanes; `stop_after` as null or `source` and `at`; a reply's `result` as `command`, `source` and `at`; and a refused command's reply as `ok` false with a fixed `code` in place of `result`; (open messages, strict commands) a message carrying a field the client's decoder does not know decodes with that field ignored, while a command carrying one is refused with `unknown-field`; (never blocks) with a writer that never returns, 10,000 messages are accepted without the caller waiting, the queue holds 256 at most, the unsent `state` is the newest, dropped events are counted, and a `reply` and the `end` are never dropped from the queue; (bounded replies) with 64 replies unsent the queue reports itself full; (no reach) the package imports none of `os/exec`, `net`, `os` and `syscall`. Watched failing first: the package does not exist. Waits on no other step.
2. A drive started headless reports over its own pipes
   - criteria: 13, 14, 15, 16
   - needs: 1
   - packages: internal/surface/cli/drain.go, internal/surface/cli/drain_drive_headless.go, internal/surface/cli/drain_drive.go, internal/surface/cli/drain_drive_update.go, internal/surface/cli/drain_drive_screen.go, commands/drain.md, docs/reference/drive-headless.md, docs/reference/README.md, docs/reference/cli/commands.md, docs/reference/cli/commands/drain.json, .abcd/development/brief/04-surfaces/35-drain.md
   - tests: internal/surface/cli/drain_drive_headless_test.go, internal/surface/cli/drain_drive_headless_fd_test.go, internal/surface/cli/drain_drive_headless_parity_test.go
   - reuses: nothing of the paused branch.
   - proves: each security point is a test of its own. (the flag) `--headless` without `--drive`, with `--json`, and with a terminal on the input or the output is refused with exit 2; (the start is the person's) under each host-session marker and with a credential in the environment the start is refused as today and the channel's one message is an `end`; (consent) with no `--yes` the drive sends `hello` and `plan` and starts nothing until `start`, a `decline` or an input that ends first starts nothing; (only messages) over a whole fixture run every byte of the channel is a line that decodes to a known message, `hello` first and `end` last, and a write the test makes to the process's standard output lands on standard error; (nothing to join) after a run the local tier and the home hold no socket, no named pipe and no file the drive read a command from; (a slow or silent client) the fixture run ends as the plain run does at the same fixture time; (the end is time-boxed) with a client that stopped reading and an output pipe full, the drive's wait for its `end` to be written ends at its bound of two seconds on a fixture clock, the channel is closed and the drive exits with the code its stop gave; (the app gone) with a client whose input ends, whose output end closes, or that exits, each while a lane is in hand, the drive closes `stop` exactly as a hang-up does and ends with exit 129; (no channel without the flag) a drive started without `--headless` with command lines on its input sets no ask and writes no message; (no forged message) a child that writes a complete `end` line to its standard output puts nothing on the channel; (no stolen command) a child that reads its standard input reads its end at once; (across the re-execution) the pipes are on 0 and 1 at the exec and nowhere else inheritable, and the new process's first message follows the old one's last; (parity) the plain lines composed from the decoded messages equal the plain run's byte for byte, and the state and the lane in hand from the last `state` equal the live run's. Watched failing first: the flag does not exist. The reference page gives every message and command, the bounds, what a client does with standard error, how to stop the drive, and that a drive started at a terminal cannot be joined.
3. A headless drive takes the stops
   - criteria: 5, 14, 15
   - needs: 2
   - packages: internal/surface/cli/drain_drive_headless.go, internal/surface/cli/drain_drive_stop.go, commands/drain.md, docs/reference/drive-headless.md, .abcd/development/brief/04-surfaces/35-drain.md
   - tests: internal/surface/cli/drain_drive_headless_commands_test.go
   - reuses: nothing of the paused branch.
   - proves: `stop-after` sets the ask with the source `app`, is answered by a `reply` with the source and the time, is followed by a `state` whose `stop_after` is set, and the drive ends after its lane with exit 0 and an `end` that says so; `keep-going` withdraws it; `stop-now` closes `stop` and the drive ends with exit 0, as it does after `n` at the keys, and after `stop-after` with exit 0 too; for each of the three, the loop's ask, the run's record line and the state file after the command equal those after the same stop set from the keys, but for the source; (closed effects) every line of the messages package's hostile corpus, `internal/surface/cli/driveproto/testdata/hostile-input.txt`, sent to a running drive changes none of the ask, the state file, the run's record and the drain's state, starts no process and opens no file; (before the start) a stop before `start` is refused and a second `start` is refused; (budget) after 100 refused lines the drive takes no further command, says so once, and logs a count and no refused text; (replies) 10,000 commands from a client that reads nothing leave the fixture run ending at the same fixture time; an interrupt sent to a headless drive sets the ask with the source `interrupt` and a second stops it now. Watched failing first: with `--headless` and its channel in place and the three stop commands not yet wired to `applyDriveStop`, a headless drive answers every stop command as unknown.
