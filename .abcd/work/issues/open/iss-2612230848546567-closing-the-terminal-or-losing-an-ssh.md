---
schema_version: 1
id: "iss-2612230848546567"
slug: "closing-the-terminal-or-losing-an-ssh"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/land.go"
remedy: "Add syscall.SIGHUP to the signal context in makePreflight, unless the hang-up is already ignored, so that a nohup landing goes on. In the same change, do the same for each listed sibling that starts a child in a process group of its own. Test: send a hang-up to a land whose preflight is a sleeping stand-in, and check that the whole group has ended."
---

Closing the terminal, or losing an ssh link, during abcd land ends abcd but leaves its make preflight running on its own. It can keep holding a load gate slot or a queue place, and a second abcd land queues another preflight behind it. The preflight leads its own process group, so the terminal's signals do not reach it and abcd has to end it. makePreflight (land.go) catches interrupt and terminate only, so a hang-up ends abcd at once without killing the group. Some other commands here catch the hang-up, but the same signal set without it is also in cli/build.go, cli/drain.go, cli/start.go, cmd/check-tests and cmd/precheck-audits; each needs its own look. How long the orphan lasts depends on the make recipe; it was not measured. It was read in the code and no hang-up was tried. Related record: dcn-2610222224054666 covers the drive only.
