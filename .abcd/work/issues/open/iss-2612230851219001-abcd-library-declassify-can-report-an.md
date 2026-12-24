---
schema_version: 1
id: "iss-2612230851219001"
slug: "abcd-library-declassify-can-report-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/source/add.go"
remedy: "On any failure after the move, restore as Add does: move the folder back, write the earlier sources.json bytes and reset the index for both paths. If the restore itself fails, name the state and the git commit that finishes it. Test: a commit that fails leaves the source confidential and a second run works."
---

abcd library declassify can report an error after it has already moved the source and lifted its ban, and running it again is refused. Declassify in add.go moves the folder, rewrites sources.json and commits, with no rollback if either later step fails; Add has one. After a failed commit the corpus reads as declassified, so the next banlist sync drops the source's bans. The pre-commit guard runs that sync itself, so the next commit in a guarded repository can drop them with nobody asking. After a failed write of sources.json the folder and the entry disagree and the corpus is refused. This was found by reading; no test was run. It needs a fault such as a commit signing setting that fails, so it is rare. A manual commit completes the first case.
