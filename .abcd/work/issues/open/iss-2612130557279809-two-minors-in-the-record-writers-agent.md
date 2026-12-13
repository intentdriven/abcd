---
schema_version: 1
id: "iss-2612130557279809"
slug: "two-minors-in-the-record-writers-agent"
severity: "minor"
category: "security"
source: "impl-review"
found_during: "recwriters-1211 full-head security review at e90c377"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/occupancy/occupancy.go"
remedy: "Refuse the lab allowance where Lstat shows a symlink on the way to the lab store, and name the forged stage variables in iss-2612111810450785 as a second route of the same kind."
---

Two minors in the record writers' agent rule: a lab store symlinked to an ancestor of a person's checkout switches the agent rule off in that checkout, since the lab allowance is judged on the path as resolved; and an agent that forges the ABCD_STAGE_ variables in a nested host session gets one named record past the rule. Both sit inside the mistake-filter bound iss-2612111810450785 describes for clearing the session markers. Found by the recwriters-1211 full-head security review at e90c377.
