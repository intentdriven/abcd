---
id: dcn-2612071609503190
slug: the-dispatcher-still-falls-back-from-a
date: 2026-12-07
on_auto: true
---
2026-12-07 — The dispatcher still falls back from a launch the harness refused the login of, as it does for any failure but a rate limit; the drive ends anyway, since it hears every failed launch through RunnerFailed, fallen back from or not, and a host session's fallback stays useful (iss-2612071552382466). Reverse by refusing the fallback for ReasonLogin in internal/core/runner/dispatch.go, beside ReasonRateLimited.
