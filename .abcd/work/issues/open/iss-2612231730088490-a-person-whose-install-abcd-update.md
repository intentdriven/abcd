---
schema_version: 1
id: "iss-2612231730088490"
slug: "a-person-whose-install-abcd-update"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/copies/notice.go"
remedy: "(a) Give `NoticeOf` one fact: whether `update.Plan` refuses this install's target. Where it does, name `abcd update --check`, and in a session `/abcd:update`, not `abcd update`, in the `next:` line of `abcd --version` too. (b) On that refusal, attach to the receipt the plan `planLevel` makes with no release named (copies behind the newest installed), so the text and `--json` carry each one's refresh and update commands. It only reads the host's help. (c) One sentence each in `commands/update.md` and `commands/ahoy.md`. Levelling from a plugin folder would need its own decision. Test, seen failing first: two plugin copies differ and PATH has no abcd; the line does not name `abcd update`, and the refusal prints the commands."
---

A person whose install `abcd update` refuses to change, such as a plugin alone, is still told at session start, on the board, by `abcd ahoy` and by `abcd --version` to run `abcd update`, which levels every copy. It refuses and levels none. `NoticeOf` names that step whenever a plugin copy or the binary on PATH differs, without asking `update.Plan` whether the target is refused, and the command returns the refusal before it reaches any copy. `abcd --version` prints its own `next:` line from `copies.LevelCommand` whenever the copies differ (internal/surface/cli/version.go). The same holds where PATH has a link into a plugin folder, the development shim, a dangling or superseded link, or a file abcd does not own. dcn-2612071545079102 allows the step only when it levels a copy. `abcd update --check` still prints each copy's command. Copies at two releases have been seen (iss-2612071545176474); the refused step was read in the code, and no test was run.

Added 24 December 2026: Change the board too: `inUseSummary` in `internal/surface/cli/board_summary.go` writes `abcd update` itself whenever the notice has a step. Draw the step it was given, each form as a literal the summary audit reads. Where the step is the check, no text may promise that it levels every copy. Test the bare board. One change with iss-2612230851195626.
