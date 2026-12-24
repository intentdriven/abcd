---
schema_version: 1
id: "iss-2612241452503456"
slug: "a-failed-runner-hands-work-to-the-host"
severity: "minor"
category: "future-work-seed"
source: "review-followup"
found_during: "review of dcn-2612241412591208"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/dispatch.go"
remedy: "Plan it from answer 11 of dcn-2612241549285141, once the person has marked that decision reviewed: with the technical facilitator on auto only a configured API key takes over by itself, and another subscription, the host session's included, only where the person approved it in the screen of itd-2612241549284040. Where abcd cannot tell which subscription the host is on, the role waits. Amend itd-2609201916056194 in the same change."
---

When a role's runner fails, abcd hands the role to the host session or, where there is none, to the fallback the configuration names (internal/core/runner/dispatch.go, the shipped behaviour of itd-2609201916056194). A limit abcd recognises is the exception: it hands the role to no one. Where the runner and what takes over are on different subscriptions, that is a move the person did not make, which the ruling of 24 December 2026 (dcn-2612241412591208) forbids. abcd reads no account identity, so it cannot tell whether the two are one subscription. What happens instead is question 11 of iss-2612241434097922. It is graded minor because it needs a second subscription, which few people hold, and a failure other than a recognised limit.
