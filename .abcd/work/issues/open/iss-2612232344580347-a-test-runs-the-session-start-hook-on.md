---
schema_version: 1
id: "iss-2612232344580347"
slug: "a-test-runs-the-session-start-hook-on"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/version_check_test.go"
remedy: "Call `sessionStartSandbox` as the test's first line, as two other session-start tests do. To prove it, put a note of lost transcripts in a stand-in starting home, run the test, and check the note is still there. It should fail before the change and pass after."
---

A test runs the session-start hook on the person's own transcripts. The test that checks which commands use the network, `TestOnlyUpdateCheckTouchesTheNetwork`, runs the session-start hook without giving itself a home folder. The hook then works in the home folder of whoever runs the tests, using the code under test. It files transcripts waiting there. It deletes a raw copy when no store is noted for the session and its folder is in no repository with a commit. It also deletes the note saying transcripts were lost. A real session start would handle the files the same way, but would report what it did. The test throws that report away. This needs a waiting transcript or a note. It was found by reading the code, not by seeing it happen. The test is in `internal/surface/cli/version_check_test.go`.
