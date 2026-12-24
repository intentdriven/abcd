---
schema_version: 1
id: "iss-2612230848539973"
slug: "a-person-can-ask-a-drive-to-stop-after"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_update.go"
remedy: "Give the update step the standing stop-after-lane and per-run stops, and check them beside each halt check and again just before the re-execution; if one stands, keep the installed release and do not move. Test: a proof stand-in that asks the stop; expect no re-execution."
---

A person can ask a drive to stop after the lane in hand, be told that no new lane will open, and then find that the drive opened more. It happens when the ask arrives while the drive is taking a new release. The loop checks for the ask once, before the take starts. The take then downloads, rehearses and proves the release with the keys still live, and its later checks (halted, in drain_drive_update.go) read only the context and the stop-now signal. The ask lives in the process's memory, and the new process starts with a fresh one (drain_drive.go). It needs a newer release and a stop asked inside that one window, so it is rare. It was read in the code and not run. Related record: iss-2612132125347588.
