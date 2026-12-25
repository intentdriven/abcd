---
schema_version: 1
id: "iss-2612231832504636"
slug: "a-person-running-abcd-build-or-abcd"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/validate.go"
remedy: "In `writeValidatorBrief`, say that each issue's record stands between `<!-- begin <issue path> -->` and `<!-- end <issue path> -->`, and a decision naming it under `### Decision records in` at the end of that file: read those parts. Read the conventions too, between `<!-- begin AGENTS.md -->` and `<!-- end AGENTS.md -->`, unless the reviewer's instructions already hold AGENTS.md. Change nothing else. Test, failing first: the reviewer's brief for one issue and for a bundle names every issue's markers, the decisions' heading and the conventions with their condition, and each occurs in the lane's brief rendered from the same state."
---

A person running `abcd build` or `abcd drain` pays for needless reading: a host-run reviewer of an issue lane is sent into the lane's whole brief for a record that is usually under 2,000 characters. `writeValidatorBrief` names only the brief's path, and about three quarters of that file is AGENTS.md, which every sub-agent seen reading such a brief already held. In 243 stored briefs the median is 43,464 characters and the record about 1,700. Twenty reviewers got 25,000 characters or more from one. No sub-agent last active on 22 or 23 December read one that way. Counted in stored briefs and transcripts and read in the code; no test was run. A stage the drive starts gets no instruction files from the host, so it still needs the conventions.
