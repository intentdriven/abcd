---
schema_version: 1
id: "iss-2612230851418309"
slug: "two-listed-clones-of-one-repository-that"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/dogfood/dogfood.go"
remedy: "Give each listed line its own record: add the listed checkout's path (Checkout.Repo) to what tipName hashes, pass it wherever the record is read or written, and update TipNameForTest and its caller. Test: two clones with the same URL and branch and different origin tracking refs, one Build each, after which neither Resolve asks for a build."
---

Two listed clones of one repository that declare the same remote and branch can make each other's hooks query the remote over the network again and again, instead of once in 30 minutes. The tip record in internal/core/dogfood/dogfood.go is named by URL and branch only, yet it stores the asking clone's own tracking ref. Resolve treats a check as due whenever that value differs from this clone's, so each clone overwrites the other's. It needs both clones listed by hand in one account's dogfood-roots, fetched at different times, with sessions alternating between them. It lasts only while their tracking refs differ. The extra work is a background build process and one git ls-remote; a clone holding the reported tip's build still runs it. Found by reading the code.
