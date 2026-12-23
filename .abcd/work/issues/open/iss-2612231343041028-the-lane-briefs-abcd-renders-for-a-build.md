---
schema_version: 1
id: "iss-2612231343041028"
slug: "the-lane-briefs-abcd-renders-for-a-build"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "majors-1223"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/brief.go"
remedy: "Write the one probe rule text the agent definitions are generated from into the lane briefs renderBrief and renderIssueBrief render, with a test that fails when a rendered brief lacks it."
---

The lane briefs abcd renders for a build or a drain do not carry the rule about probes that every shipped agent definition which can run a shell carries: the definitions hold it as generated text, held by a test, and neither renderBrief nor renderIssueBrief writes it.
