---
schema_version: 1
id: "iss-2612080850202953"
slug: "a-suspended-drive-keeps-the-checkout-and"
severity: "major"
category: "bug"
source: "agent-observation"
found_during: "live drive, 8 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Explain a suspend to the product thinker and the technical facilitator in plain words wherever they meet it. When the drive is suspended, its last line before the stop says the drive is paused, that its running run is paused with it, and that typing fg in this window resumes it or C-c ends it; on resume it prints one line saying it is running again and for how long it was paused. A second drive refused because the holder is stopped names that: a drive is paused in another window (pid N), type fg there to resume it or C-c to end it. The drain page and the drive's help say the same in one short paragraph. Underneath, on SIGTSTP the drive stops every lane process group it owns before stopping itself and on SIGCONT continues them, as job control expects of a program that puts children in groups of their own (GNU C Library manual, Implementing a Job Control Shell)."
resolution: "On a suspend the drive stops every agent and preflight process group it leads, writes the paused screen and continues them on fg; a start against a paused drive names its pid and says fg there resumes it."
impact: fix
resolved_by:
  commit: "31e52303c"
---

A suspended drive keeps the checkout and leaves its lane running unwatched. On 8 Dec the delayed-suspend key (C-y) stopped a live drive. Its lane agent runs in its own process group, so it kept running with nothing reading its output. The drive's reservations stopped being renewed. A second drive was then refused with only the words another drive holds this checkout. That refusal does not say the holder is stopped, nor that fg in its terminal resumes it. The live view handles Ctrl-Z as a byte in raw mode, but a stop the terminal driver delivers as SIGTSTP (C-y, or C-z outside raw mode) reaches the drive alone.
