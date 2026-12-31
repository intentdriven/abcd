---
schema_version: 1
id: "iss-2612311744393573"
slug: "release-chapter-check-counts-missing"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/release-gate/brief-surface-crosscheck.js"
remedy: "Refuse unless the answers match the manifest's chapter and surface names exactly once each, naming those missing or repeated; match started checkers by position, since the model writes the item name; print the expected and returned numbers. Test: one missing, one dead, one repeated, one unknown and none at all are each refused."
resolution: "The cross-check script takes hand-gathered answers only when they match the manifest's chapter and surface names exactly once each; it matches the checkers it starts by position, hands back an incomplete run without the keys a receipt is made from, and reports how many were expected and returned; a receipt records the two counts."
impact: fix
---

The release's brief and surface cross-check reads a checker that never answered as one that found nothing. brief-surface-crosscheck.js merges whatever it is given: hand-gathered results with a chapter missing, repeated or unknown, or an empty list, end in a count of discrepancies with no error. When the script starts the checkers itself, `.filter(Boolean)` drops a dead one before the merge, so every checker dying gives a count of 0. Only a result that lacks its discrepancies array is refused. The log prints how many returned and never how many were expected, although the release gate's README says an un-run semantic pass is never a silent pass.
