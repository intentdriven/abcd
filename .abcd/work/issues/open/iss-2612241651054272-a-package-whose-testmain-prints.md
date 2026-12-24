---
schema_version: 1
id: "iss-2612241651054272"
slug: "a-package-whose-testmain-prints"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "code review of the pages for reviewing an outside pull request, 24 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/intake.sh"
remedy: "Read each package's result from Go's own events in place of the printed lines, or say on the page that such a package gives the answer 2 and why. A test feeds a log in which a `TestMain` prints after its run and reads the answer or the sentence."
---

A package whose `TestMain` prints something after its tests have run is taken as one that stopped before its end, so scripts/intake.sh answers that it could not tell where it could have said that the run passes. The comparison of the two logs asks that the line before a failed package's line end in `FAIL`.
