---
schema_version: 1
id: "iss-2612130557314051"
slug: "the-drive-screen-can-leave-the-terminal"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "drivescreen-1211 reviews of 2a2919e"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_screen.go"
remedy: "Leave the cursor shown where no key session stands. The exit that a stalled terminal holds is iss-2612230848564885, whose remedy covers it."
---

The drive screen can leave the terminal's cursor hidden, or hold a kill's exit on it. leave bounds its wait for the lock but not the show-cursor write after it, so a terminal nobody reads holds a kill's exit until it drains; and a board drawn with no key session (a background start with --yes) hides the cursor with no leaving hook, so a later SIGQUIT leaves it hidden. Found by the drivescreen-1211 reviews of 2a2919e.

Note, 2026-12-23: the first half, the exit that waits on the show-cursor write, is now iss-2612230848564885, which says when it happens, what it leaves behind and how to test it. This record keeps the second half: a board drawn with no key session hides the cursor, and it stays hidden when the drive ends by SIGQUIT.
