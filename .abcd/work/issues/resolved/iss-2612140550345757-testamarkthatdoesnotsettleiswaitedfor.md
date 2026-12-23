---
schema_version: 1
id: "iss-2612140550345757"
slug: "testamarkthatdoesnotsettleiswaitedfor"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal_claim_test.go"
remedy: "Give the test a process-table reader it controls (the drive's liveness check takes an injected reader in tests) so a runner that cannot read the process table cannot change the outcome; and, separately, have the passed-over reason name which read failed and why, so a real failure on a person's machine says what to fix. Watch the test fail with a reader that errors, then pass with the injected one, under -race."
resolution: "The test's drives read a stand-in process table, and a drive that passes a run over because the table cannot be read now says what the read failed with."
impact: fix
---

TestAMarkThatDoesNotSettleIsWaitedFor (internal/core/implement/loop/terminal_claim_test.go) failed in main's merge queue on 14 Dec (ubuntu loop race job, run 49198560673, on PR #2128, which does not touch the loop package): the drive ended passed-lanes instead of waiting on the mark until its bound, because the drive passed over the test's own in-progress lane with the reason that the process table cannot be read, so whether the recorded process still drives the run cannot be told. The test depends on reading the process table of a fake run, which a loaded or sandboxed CI runner can refuse, so the failure is a flake that dropped an unrelated pull request from the queue.
