---
schema_version: 1
id: "iss-2610252214200070"
slug: "05-intent-md-523-says-every-record-in"
severity: "minor"
category: "drift"
source: "agent-finding"
found_during: "brief single-source study, 2026-10-25, reader S02"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/05-intent.md"
remedy: "Correct the sentence, or backfill the four records by hand in one change and say so: kind_at_supersession on itd-17, itd-27 and itd-58, and on itd-20 bundle: null with bundle_at_supersession: spc-83-operator-surfaces."
---

05-intent.md:523 says every record in superseded/ carries kind_at_supersession; itd-17, itd-27 and itd-58 do not, and itd-20 keeps a non-null bundle with no bundle_at_supersession, against :509.

Carried over from iss-2611040554418865 when it was closed as a duplicate: 05-intent.md:511 and :525 (now 512 and 526) say an intent in superseded/ with kind_at_supersession: bundle-member carries bundle: null and bundle_at_supersession: <bundle-id>. superseded/itd-20-top-level-abcd-dispatcher.md has kind_at_supersession: bundle-member, keeps bundle: spc-83-operator-surfaces and has no bundle_at_supersession, so its backfill sets bundle: null and bundle_at_supersession: spc-83-operator-surfaces.
