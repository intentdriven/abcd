---
schema_version: 1
id: "iss-2612131638151608"
slug: "one-drive-stop-printed-two-different"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Build the resume line once, from the resolved options the run started with (the profile as resolved, not as typed), carrying every flag it started with, and use that one value everywhere a drive names it: the plan's restart line, the line after the yes, f.head.Resume, the login-lapsed line, the final summary, and the running-drive record that abcd update reads for its own resume line; test that a drive started without --profile shows the same line in each."
---

One drive stop printed two different resume lines. When the person's drive ended on 13 Dec 2026, the board's state line said to run abcd drain --drive --until <end> --profile drive, while the final summary said abcd drain --drive --until <end> without --profile drive; the plan's restart line at the start also left it out. Every line goes through loop.DriveResumeCommand, but the CLI passes the profile as typed (f.profile in internal/surface/cli/drain_drive.go: the plan's restart line, the line after the yes and the end's res.Resume), while the loop passes the profile the run resolved (t.o.Options.Profile in internal/core/implement/loop/drive_profile.go), so a drive started without --profile that runs on the drive profile names it in one place and not the other. The same typed value also reaches f.head.Resume, the login-lapsed line and the running-drive record (Profile: f.profile), which abcd update uses for its resume line (internal/surface/cli/update.go).
