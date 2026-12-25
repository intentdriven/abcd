---
schema_version: 1
id: "iss-2612192135283389"
slug: "the-spend-ledger-guard-rule"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "spendcap-1218 round-5 review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard"
remedy: "Judge find's -exec command by what it writes rather than refusing every -exec on the line, and read a loop variable as bound to the ledger only when its value lands there, each with a case that is no longer refused. An -exec command or a loop value the guard cannot resolve stays refused, with a test for each."
---

The spend-ledger guard rule (spendcap-1218) refuses some reads and unrelated writes on a line that names the ledger: a find over the spend folder with -exec cat is refused although it only reads, and a loop over the home folder that writes only under another folder is refused through the loop variable. A false refusal of ordinary work is a failure of the rule, as a missed write would be.
