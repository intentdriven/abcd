---
schema_version: 1
id: "iss-2612241315475510"
slug: "guard-does-not-judge-advisory-text-sent"
severity: "minor"
category: "security"
source: "plan-review"
found_during: "plan review of itd-149, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
blocked_by: [iss-2610121016162262]
found_at: "internal/core/guard"
remedy: "Judge the text of any gh api call that writes, read from its fields and its input file. On a public path run the embargo check of iss-2610121016162262; on an advisory or an advisory comment refuse the id of any other unpublished advisory. The hook reads the local store alone and asks the forge nothing. Test each form of the call on each path, and that a read passes"
---

The shell guard judges the text of gh pr and gh issue commands before they post, and not the text of a gh api call that writes, whether to a public path, an advisory or an advisory comment. The route exists without abcd, since any program can call the forge; abcd judges it only as a help against mistakes, and only where its guard already runs
