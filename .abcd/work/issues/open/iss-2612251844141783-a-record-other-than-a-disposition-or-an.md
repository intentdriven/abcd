---
schema_version: 1
id: "iss-2612251844141783"
slug: "a-record-other-than-a-disposition-or-an"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
remedy: "Move the commit-marker check to internal/core/readingitem, beside the occasion resolver, hold the item occasion of capture surprise, capture reframe and intent condition, and the item capture promote stamps, to it, and have the reading match leave items of runs with no commit marker out of its candidates; prove the three occasion verbs with an interrupted ingest, promote with an accepted item that has no marker, and the match with a ledger item that has neither marker nor stage, as a second checkout holds it."
---

Writers other than the disposition and admission ones can still name a reading item of a run that has no commit marker, and be left naming nothing when the orphan sweep removes the item. capture surprise, capture reframe and intent condition each accept such an item as --occasioned-by: all three resolve it with the occasion resolver, which looks for the item's file alone, and reframe asks besides only that git history holds it. A scribe ingest that transcribes a surprise goes the same way as capture surprise. capture promote writes the item's id into the intent it mints or links and asks only for a standing acceptance, so an acceptance written before the writers checked the marker, or carried into a checkout without it, still passes. The filing-time match of a later ingest can also write a duplicates or refines link to one, but only across two checkouts: where the stage is, the sweep removes the item before the match runs, while a second checkout that received the item without its marker has no stage, so nothing sweeps there, the match sees the item, and the link names nothing once the first checkout's rollback is merged.
