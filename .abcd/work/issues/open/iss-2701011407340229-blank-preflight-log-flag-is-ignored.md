---
schema_version: 1
id: "iss-2701011407340229"
slug: "blank-preflight-log-flag-is-ignored"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/build.go"
remedy: "Refuse a --preflight-failed that was set and is blank, as a blank --yielded is refused; test first that an empty value is refused and drives nothing."
---

An empty value for --preflight-failed, which an unset shell variable gives, is ignored without a word, and abcd implement step runs as if the flag were absent. The command tests the value and never whether the flag was set (internal/surface/cli/build.go, every use of preflightFailed), though it does test that for --yielded. The person believes a failed preflight was noted, and no fix round opens for it.
