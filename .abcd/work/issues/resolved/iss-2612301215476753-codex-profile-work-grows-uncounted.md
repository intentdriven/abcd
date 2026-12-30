---
schema_version: 1
id: "iss-2612301215476753"
slug: "codex-profile-work-grows-uncounted"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "review of the Codex profile guard for itd-2612090324132384"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/codexprofile.go"
remedy: "Fold the name of the home folder once, refuse a followed folder that is longer than a path can be, and count the work so that a growth test holds it."
resolution: "The home folder's name is folded once, a followed folder is bounded to the length of a path, each reading of a word from a folder is counted, and the growth test for the folder walk holds the count."
impact: internal
---

The work of the Codex profile rule must stay in proportion to the line, and be counted. On a very long line it grows with the folders followed times the words judged, and the growth tests do not count it.
