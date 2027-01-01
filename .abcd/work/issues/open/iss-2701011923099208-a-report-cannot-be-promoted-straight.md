---
schema_version: 1
id: "iss-2701011923099208"
slug: "a-report-cannot-be-promoted-straight"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "taking up an enhancement report, 1 January 2027"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/report/inbox.go"
remedy: "Give inbox promote an intent form that files a draft, or links a named one, and writes both ends of the join in one step, and have it settle what severity a proposal so taken up carries."
---

Promoting a report offers no direct route to an intent

`abcd inbox promote` files every report as an issue, an enhancement proposal included. Taking one up as an intent then needs a second act, `capture promote` with `--intent` where a draft already exists, and a hand edit of the body the first act copied from the sender. The issue stays open after that and keeps the severity the sender gave it, so a proposal marked major that is new since the last release tag makes the next cut refuse until the record is resolved, closed or deferred, as a major defect would.
