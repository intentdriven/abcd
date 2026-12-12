---
id: dcn-2612111433499409
slug: the-live-drive-screen-says-a-pull
date: 2026-12-11
on_auto: true
---
2026-12-11 — The live drive screen says a pull request the merge queue dropped waits to be armed again, not that the lane opens a fix round as the approved mock words it. The loop opens a fix round only where its own preflight fails at the landing head; a queue drop is reported with the failed check and the commands that re-run and re-arm it, and the drive's next move reads the queue again, so a line promising a fix round would say what the drive does not do. Reverse it by changing the line in board_run.go's RunLines once the loop opens a fix round on a queue drop.
