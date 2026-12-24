---
schema_version: 1
id: "iss-2612232016327821"
slug: "tests-that-need-a-disk-which-tells"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Have a full run name at its end the tests that were skipped on this computer, and then give a gated run of named tests a flag that puts `TMPDIR` on a case-sensitive disk image made for that run."
---

Tests that need a disk which tells capital letters apart are skipped on a Mac whose disk does not, and are met first on a Linux check. On 23 December 2026 two new tests, which guard against losing work where two file names differ only in capitals, were skipped in every full run on one Mac. They were run by hand on a disk image made to tell capitals apart, with `TMPDIR` set to a folder on it and `GOTMPDIR` left on the normal disk, and both passed; without that their first run would have been the Linux checks of the pull request. It took about 4 minutes, waiting included (measured). Any project developed on a Mac and run on Linux has the same.
