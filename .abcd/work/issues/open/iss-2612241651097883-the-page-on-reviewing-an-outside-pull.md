---
schema_version: 1
id: "iss-2612241651097883"
slug: "the-page-on-reviewing-an-outside-pull"
severity: "nitpick"
category: "ux"
source: "agent-finding"
found_during: "code review of the pages for reviewing an outside pull request, 24 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/work/intake.md"
remedy: "Say on the page that the person types it. A test reads that sentence beside the command."
---

The page on reviewing an outside pull request ends with `git update-ref -d refs/intake/<n>` and does not say that a person types that command.
