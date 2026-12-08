---
id: dcn-2612071609514410
slug: the-session-start-s-short-launch-abcd
date: 2026-12-07
on_auto: true
---
2026-12-07 — The session start's short launch (abcd start) reads a refused login as the login wall too, fixed in the same change as the drive since it shared the defect: it came to no verdict before. Its refusal keeps the start's existing wall wording, which now carries the login step (iss-2612071552382466). Reverse by dropping the claudeAuthFailed check in ProveSession in internal/core/runner/session_start.go.
