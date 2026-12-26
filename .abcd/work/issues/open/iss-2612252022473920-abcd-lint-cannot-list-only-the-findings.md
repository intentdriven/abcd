---
schema_version: 1
id: "iss-2612252022473920"
slug: "abcd-lint-cannot-list-only-the-findings"
severity: "nitpick"
category: "ux"
source: "agent-observation"
found_during: "friction round 24 of 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/lint.go"
remedy: "Give abcd lint a --since flag naming a base commit, which lints the base as well and lists only the findings the change adds, with the count of the ones it left out. Test, seen failing first: a tree with one old and one new finding lists the new one alone."
---

abcd lint cannot list only the findings a change adds. A repository with standing warnings shows the new ones among all the old ones, and whoever runs it sorts them apart by hand: one branch on 25 December 2026 had nine expected blockers to pick out among 1,597 warnings in every run (measured), a minute or two each time (estimate). Any project that adopts a rule before clearing what it already finds has the same.
