---
schema_version: 1
id: "iss-2612081450035206"
slug: "a-paste-can-close-the-stop-question"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "live drive screen key handling, on branch drivetui-v6"
remedy: "Treat any multi-key read during the stop question as ignored, and print the ignored line."
---

In the live drive screen, a multi-key read that holds k while the stop question is open closes the question silently: no stop is changed, and no keys-ignored line is shown.

The file the fix touches, as it stands on branch drivetui-v6 (not yet on main): `internal/surface/cli/drain_drive_board.go`, in `takeKeysLocked`, where a read of several keys is handled.
