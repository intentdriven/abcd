---
id: dcn-2611291420110440
slug: stale-forward-looking-markers-that
date: 2026-11-29
---
2026-11-29 — Stale forward-looking markers that launch --dry-run reports are rewritten in the live tier only (the brief, open issues, planned and draft intents, and open specs); those in dated or terminal records (research notes, shipped intents, closed specs, resolved issues, ADRs, and decisions) are left as written. Grounds: a terminal or dated record states what was true when it was written, so a marker there was accurate at the time and editing it would rewrite history; the cut only reports stale markers and never refuses on them, so leaving them costs a longer report and nothing else. Reverse it by rewriting those markers the same way, in a change that says the history tier is now in scope, or by having the release audit skip terminal folders when it lists stale markers.
