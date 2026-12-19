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
---

The nightly macOS suite has failed two nights running (18 and 19 Dec) on two experiment tests in internal/surface/cli, and passed on 16 and 17 Dec: TestStoppingWhileTheCopiesArePackedKeepsEveryTry waits a minute for the packing-the-copies-away line and never sees it, and the go_run case of TestAnAgentsStartIsRefusedUnderAnyProgramName never ends within 120s, its terminal showing an answer followed by a long run of escape characters. Linux passes both. The change range between the passing and failing nightlies holds the experiment bundles #2160, #2171 and #2173. The macOS gate holds every release cut until it passes.
