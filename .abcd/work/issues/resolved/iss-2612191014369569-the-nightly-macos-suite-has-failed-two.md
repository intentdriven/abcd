---
schema_version: 1
id: "iss-2612191014369569"
slug: "the-nightly-macos-suite-has-failed-two"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "nightly CI review, 19 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_screens_test.go"
remedy: "Reproduce both on macOS through the narrow gate, find what the experiment changes do differently there (terminal input handling, process-group stop, or copy packing time), fix the cause rather than raise the timeouts, and show both tests passing on macOS"
resolution: "Two causes, both on macOS only. The agent-start test ran go run with an explicit -trimpath while the macOS suite sets no GOFLAGS, so go run rebuilt every package (measured 13.5 s against 3.0 s cold) and outlasted its 120 s on a loaded runner; it now takes the caller's flags. The bundle read the stop only between directory batches, so Ctrl-C waited for one 96 MiB file to compress under the race detector; it now reads the stop between 1 MiB chunks, with a test that fails without it. Neither failure was reproduced on this faster machine, so the nightly run after the merge is the final proof."
impact: internal
resolved_by:
  commit: "ba6a6fc34ad06de27ad879a6f0c4655c2eb8142c"
---

The nightly macOS suite has failed two nights running (18 and 19 Dec) on two experiment tests in internal/surface/cli, and passed on 16 and 17 Dec: TestStoppingWhileTheCopiesArePackedKeepsEveryTry waits a minute for the packing-the-copies-away line and never sees it, and the go_run case of TestAnAgentsStartIsRefusedUnderAnyProgramName never ends within 120s, its terminal showing an answer followed by a long run of escape characters. Linux passes both. The change range between the passing and failing nightlies holds the experiment bundles #2160, #2171 and #2173. The macOS gate holds every release cut until it passes.
