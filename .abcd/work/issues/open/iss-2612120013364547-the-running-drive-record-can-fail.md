---
schema_version: 1
id: "iss-2612120013364547"
slug: "the-running-drive-record-can-fail"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "drivepin-1211 review at b5427a5"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/running.go"
remedy: "Keep a mismatched record rather than delete it when no boot id was read, and amend dcn-2612112046586048 to say the command is never read from the record while the checkout it names is record text, sanitised."
---

The running-drive record can be removed wrongly, and its decision overstates what it prints. On Linux without a boot id, a wall-clock step between a drive's start and an update reads the live drive as another process and removes its record for good; and dcn-2612112046586048 says abcd update prints no text read from the record, while the checkout line is record text, sanitised. Found by the drivepin-1211 review pair at b5427a5; its third part, a drive that cannot record itself saying nothing, was fixed on the branch before it merged (PR #2102), which now prints a line.
