---
schema_version: 1
id: "iss-2612132125347588"
slug: "on-a-resuming-drive-abcd-drain-drive"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Carry a stop asked after the lane across a retried start: the retry reads the standing ask and, when one stands, ends the drive as stopped after saying the start's refusal, instead of starting a fresh AfterLane; a test asks the stop, fails the start for an ordinary reason, and finds no second attempt and no go-back."
---

On a resuming drive (abcd drain --drive) with no keys read and the loop begun, one Ctrl-C asks for a stop after the lane and the drive says so; if the start then fails for an ordinary reason (not contention, not a signalled git), the drive retries the start with a fresh AfterLane (internal/core/implement/loop/terminal.go around the start loop, internal/surface/cli/drain_drive.go around the retry), so the person's ask is forgotten and the drive goes on to run lanes or goes back to the kept copy and runs again. The retry wait says it is trying again and a second signal ends it, so the person can still stop it, but the first ask should have held.
