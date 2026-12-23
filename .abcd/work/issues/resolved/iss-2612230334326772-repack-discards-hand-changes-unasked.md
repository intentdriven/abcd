---
schema_version: 1
id: "iss-2612230334326772"
slug: "repack-discards-hand-changes-unasked"
severity: "minor"
category: "ux"
source: "review-followup"
found_during: "review of the fix for iss-2611040555097951"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/pack.go"
remedy: "Refuse without the confirm flag when the existing lifeboat no longer matches its sealed manifest hash, and have each deterministic run record the hash of what it wrote so an edit to that output is refused the same way"
resolution: "A pack over a lifeboat now names every file it would lose, a file added anywhere in the folder, an edited packed file and an edit to a deterministic run's output among them, and is refused without the replace flag."
impact: fix
resolved_by:
  commit: "3729b07718b8dfdc22ef7916e56556acac02a11d"
---

A re-pack over a lifeboat still discards, unasked, what a person changed by hand that the delegated-output check does not look at: a file added elsewhere in the lifeboat, and an edit to the rendering or record of a deterministic run. The check covers only the places the later disembark verbs write, and leaves out whatever a record says a deterministic run wrote.
