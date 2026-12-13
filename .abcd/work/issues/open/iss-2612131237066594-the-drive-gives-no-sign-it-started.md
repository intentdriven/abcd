---
schema_version: 1
id: "iss-2612131237066594"
slug: "the-drive-gives-no-sign-it-started"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_screen.go"
remedy: "Right after the yes, print one green line in the drive's screen saying the drive is starting, with the first step it takes (the login check) and how to stop it, before any slow work begins, and test that the line follows a yes and never a no."
---

After abcd drain --drive shows its plan (lanes, end time, runner, review, first step) and the person types y, nothing on screen says the drive has started: the cursor sits on an empty line while the login check and the first lane begin, so the person cannot tell an accepted yes from a hang. Seen by the product thinker on 13 Dec 2026 with v0.19.0 from a fresh worktree.
