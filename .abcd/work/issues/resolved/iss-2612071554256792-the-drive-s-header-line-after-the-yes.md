---
schema_version: 1
id: "iss-2612071554256792"
slug: "the-drive-s-header-line-after-the-yes"
severity: "nitpick"
category: "ux"
source: "user-observation"
found_during: "drain drive live test 7 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drivescreen/start.go"
remedy: "Label the count as what the drive may take (988 it may take) in the header, and test the header with an eligible count below the open count"
resolution: "The header labels its count as eligible, so it no longer reads as the whole ledger"
impact: fix
resolved_by:
  commit: "bfe56c57d"
---

The drive's header line after the yes reads abcd drain --drive, 988 issues, started 15:50, with 988 the issues the drain counted eligible while the ledger holds about 1650 open; the line does not say the count is of the issues the drive may take, so it reads as the whole ledger.
