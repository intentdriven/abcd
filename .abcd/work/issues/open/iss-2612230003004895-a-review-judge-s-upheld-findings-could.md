---
schema_version: 1
id: "iss-2612230003004895"
slug: "a-review-judge-s-upheld-findings-could"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reviewsheet/findings.go"
remedy: "Let the caller choose where a section ends, and have the judge's reader (readStrikes in loop/judge.go) end the Struck section at any later heading, indented, deeper or not. Add judge tests for an indented heading and for a deeper one after the Struck heading. Do it before the first judge is calibrated."
---

A review judge's upheld findings could be recorded as struck if the judge indents the heading after its Struck section, or makes it deeper. The section reader shared with the findings list (EachSectionLine) no longer ends a section at an indented heading since b3dbb92af5. That is right for findings, where reading more is safe, but wrong for strikes, because a struck finding is left out of the fix brief. No judge runs in production yet, so this cannot happen today.
