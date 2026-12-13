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
found_at: "internal/core/implement/loop/driveevent.go"
remedy: "Cut the drive's issue title once at its source to a display length of 72 characters at a word boundary with an ellipsis (planTitle and the lane step title alike, so the run, yours, outcome and plain views all get it), and in the run view show the record's first paragraph under it in grey, re-wrapped at word boundaries with Frame.Wrap to the smaller of 64 columns and the window; test the cut, the wrap, a narrow window and plain mode; leave the stored title field and its ceiling to itd-172."
---

The drive shows an issue's whole first line as its title. Issue records carry no title field: the drain's plan takes the record's first non-blank body line as its title (issueTitleLine, internal/core/capture/promote.go), and the drive's events carry it uncut through planTitle (internal/core/implement/loop/driveevent.go), so the run view cuts it only at the window (internal/surface/cli/drivescreen/board_run.go). The lane's step title is capped at 120 characters mid-word (issueStepTitle, internal/core/implement/loop/check.go), but the event the screen drew took the plan's title: on 13 Dec 2026 with v0.19.0 the product thinker saw lane 1 headed by a 164-character label, TestTheConfigurationPageDocumentsTheTable ranges over a threshold map the test spells out itself, so a threshold added to thresholdBounds, Thresholds and table.json…, across a wide terminal. The same label reaches the yours view's second line, the outcome view and the plain output. The product thinker asked for issue titles short and bounded, rewritten where they are not; for the drive to show a title shortened to a sensible length rather than the whole label; and, as an option, the issue's first paragraph under the title in grey at a narrower width, re-wrapped after whole words.

This is the issue-record instance of itd-172 (every record has a short title and a one-line summary), which owns the stored title field, its ceiling (its draft proposes 65 characters on GOV.UK's grounds, warn-first) and the rewriting of existing titles; iss-2609020721396212 ruled 120 characters for intent and spec titles. This record asks only for the display: a drive that never shows more than a short line, whatever the record holds. The 72-character display cut is a reading-width choice for a terminal heading, not a ruling on the stored ceiling.
