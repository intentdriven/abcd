---
schema_version: 1
id: "iss-2701020711599576"
slug: "plan-reads-a-large-gitignore-as-empty"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "setup repairs, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/setup_plan_writes.go"
remedy: "Judge the guard's files by what git ignores in the working tree when the file is too large to read, or have the plan say it could not read .gitignore; a test with a file over the limit compares the plan with what the run writes."
---

The setup plan treats a .gitignore over 256 KiB as if it were empty. judgeIgnore in internal/core/ahoy/setup_plan_writes.go cannot read such a file and hands no text on, so the name guard's files are judged against an empty ignore list and the plan leaves out files the run writes (two, as the review counted them). Read from the code, not run.
