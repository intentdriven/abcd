---
schema_version: 1
id: "iss-2701011408557809"
slug: "doubled-ignore-line-hides-an-uncovered"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/ignore_covers.go"
remedy: "Compare from the last copy of the line in both lists; test first a line written twice with a ! line between, the second copy removed, and expect the line reported as dropped."
---

When one ignoring line stands twice in .gitignore, the report of what git no longer ignores compares from the first copy and not the last. standsAsBefore takes the first copy in both the old and the new lines (internal/core/ahoy/ignore_covers.go:118-127), so a ! line that stood between two copies is not seen to gain force once the second copy is gone. Files that the rewrite uncovered this way are then not reported.
