---
schema_version: 1
id: "iss-2612091916020427"
slug: "a-drive-that-ends-straight-after"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "session notes of 9 Dec, a drive that ended after its header"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Make every end of a drive, a refusal before the first lane included, write one closing line with the reason to the drive's log, opening the log if it is not yet open, and a stopped drive state carrying the same reason."
---

A drive that ends straight after printing its header leaves no line in its drive log saying why, and leaves .abcd/.work.local/logs/drive-state.json as the previous drive wrote it. A refusal from the static walls or the tools reading comes before the log opens; the plain refusal from the live proof (driveRefusal) comes after it opens but is said only on standard error, though a lapsed login does write its line to the log; and only the terminal loop writes the drive state. On 9 Dec at 18:57:56 an older binary refused in this way, and neither the log nor the state said anything of it.
