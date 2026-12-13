---
schema_version: 1
id: "iss-2612131244400456"
slug: "issues-have-no-short-title"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drivescreen/board_run.go"
remedy: "Give each issue a bounded title field written at capture (refuse one over the ceiling itd-172 settles, 65 characters by its GOV.UK grounds unless ruled otherwise) and derive one for existing records from their slug; have the drive's run view show that title cut at a word to at most that length, and under it the record's first paragraph in grey, re-wrapped at word boundaries to the smaller of 64 columns and the window; test the cut, the wrap and a record with no title."
---

Issue records carry no short title, so the drive's run view shows the first sentence of the record cut only at the window's edge: on 13 Dec 2026 with v0.19.0 the product thinker saw lane 1 headed by TestTheConfigurationPageDocumentsTheTable ranges over a threshold map the test spells out itself, so a threshold added to thresholdBounds, Thresholds and table.json… across a wide terminal (internal/surface/cli/drivescreen/board_run.go cuts the title to the window; the loop takes it from the lane's step title, the record's first line). The product thinker wants issue titles short and bounded, rewritten where they are not, the drive to show a title cut to a sensible length rather than the whole label, and, optionally, the first paragraph of the issue under the title in grey, wrapped at word boundaries to a narrower width, the smaller of a set column count and the screen. Related: itd-172 (every record has a short title and a one-line summary; its SOTA note cites GOV.UK's 65-character title rule) and iss-2609020721396212 (intent and spec titles, ruled at 120 characters).
