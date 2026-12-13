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
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Right after the yes, before the live proof or any other slow step, print one line saying the drive is starting and how to stop it, in the drive screen colour for a success (green on a colour terminal, the same words in plain output), in both the board and the plain mode; test that the line follows a yes and never a no."
---

After abcd drain --drive shows its plan (lanes, end time, runner, review, first step: the login check) and the person types y, the screen stayed blank: the cursor sat on an empty line, so the person could not tell an accepted yes from a hang. Seen by the product thinker on 13 Dec 2026 with v0.19.0, in a colour terminal where the plan was drawn as a tree, from a fresh worktree; the drive's log shows it had started (state at 12:36:15Z, first judgement at 12:36:41Z). The code prints the resume line only where no board is drawn (internal/surface/cli/drain_drive.go, after the yes); where the board is drawn, its start-up steps come up once the board draws, and nothing is said between the yes and that first draw, which covers the live proof of the login. Related, not duplicates: iss-2612100358477490 (live output leaves out the review-change line) and iss-2611051719447823 (a signal during the login).
