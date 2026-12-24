---
schema_version: 1
id: "iss-2612240244554349"
slug: "text-for-a-page-that-another-session"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, seventh round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim"
remedy: "Keep the waiting text for a reserved page with the branch, show it to the reviewers and put it in when the page is free; a test reserves a page from one copy and sees another copy's waiting text in what its review reads."
---

Text for a page that another session holds waits outside the branch, and both reviewers read the change without it. From 16:51 on 23 December to 01:38 on 24 December 2026, nearly nine hours (counted), one change's text for a command page and a chapter of the brief waited as patch files outside the repository, because other work held the page; they were then applied with `git apply --3way`. Both reviewers had read the change without its pages, and two untrue sentences were found there late, one of them older text that the change had overtaken. It cost one more commit after the approval, the checks again and one more confirmation, and one sentence was left for a later branch. A reservation names a record and the paths its work will change, and keeps no waiting text for them. Any project with long pages that several changes touch has the same.
