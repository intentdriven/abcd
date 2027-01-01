---
schema_version: 1
id: "iss-2701011259205270"
slug: "the-codex-probe-says-an-act-fails"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "a check of a reported item of the Codex probe"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/codex_probe.go"
remedy: "Have the control return why it did not succeed (not started, past its time limit, or the exit code) and word each item from that, saying the act did not run where it did not; test first with one stand-in tool that cannot be started and one that exits non-zero"
---

The Codex probe can say that an act fails outside Codex when nothing has shown why. In internal/core/runner/codex_probe.go, `control` runs each act outside Codex first and keeps only whether it succeeded: a program that could not be started, one that ran past its time limit and one that ran and was turned away all come back as the same no. The items that rest on it then say that the act fails outside Codex too, or that the keychain lookup does not print the planted word outside Codex, though the act may never have run. The item still reads not shown, so nothing passes on such a no. The fault is that the log gives a finding about the act that nobody checked, and the person running the probe cannot tell a setup fault on the computer from a real failure of the act.
