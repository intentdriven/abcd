---
schema_version: 1
id: "iss-2610281328229800"
slug: "the-drain-should-start-by-itself"
severity: "minor"
category: "future-work-seed"
source: "user-observation"
found_during: "product thinker request, 2026-10-28 coordinator session"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/35-drain.md"
remedy: "Treat a runner's out-of-credit response like the rate-limit checkpoint: record the lane as paused for credit with the reason, try the runner again on a backoff with the short probe a recognised limit already uses, since no runner reports a remaining quota, and let the run that waits go on when the probe passes. Nothing starts a drain by itself when a key gets credit (answer 9 of dcn-2612241549285141). Grounds: reuses build's rate-limit checkpoint and budget check (34-build.md), so no new mechanism."
---

The drain should start by itself whenever a runner with an API key and remaining credit is available, and pause by itself when that credit runs out, picking up again once the account is recharged. Today a run that hits an exhausted balance stops, and a person has to notice and restart it. The build loop already ends a window early on a rate-limit response and writes next_eligible_at, and its budget check asks each runner for its remaining quota, but nothing treats an exhausted balance as a pause that ends when credit returns, and nothing starts a drain when a funded key appears. Raised by the product thinker on 2026-10-28. On 2026-12-24 they withdrew the start by itself: a person starts the drain (answer 9 of dcn-2612241549285141). A run that already waits still goes on by itself once a limit is back (dcn-2612241412591208).
