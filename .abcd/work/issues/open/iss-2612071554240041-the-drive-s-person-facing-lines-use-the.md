---
schema_version: 1
id: "iss-2612071554240041"
slug: "the-drive-s-person-facing-lines-use-the"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "drain drive live test 7 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/limit_evidence.go"
remedy: "Name the evidence kind in plain words on the terminal and in the log (the live check's output is kept at the path), keeping the internal kind only in the evidence file's name; test the say line for each kind"
---

The drive's person-facing lines use the loop's internal word for a run of limit evidence: on 7 Dec 2026 it printed the evidence of this suspect-live-proof is kept at a log path, a kind name meant for code, which tells the person nothing about what went wrong.
