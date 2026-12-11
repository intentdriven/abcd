---
schema_version: 1
id: "iss-2612111459330396"
slug: "a-drive-run-from-a-source-checkout-pins"
severity: "major"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "At drive start, copy the binary the drive runs to a private, read-only path under the drive's own state and run every stage from that copy, so a relink of the checkout's build cannot change what the drive runs"
---

A drive run from a source checkout pins the checkout's shared build of abcd (.abcd/.work.local/bin/abcd), which any scripts/abcd.sh call in that checkout relinks. On 11 Dec a relink at 13:19 made the settings check fail at 14:46, and the drive ended 4h20m in, just after its lane's landing preflight had passed in 1h28m, leaving that lane on its branch.
