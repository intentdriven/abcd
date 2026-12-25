---
schema_version: 1
id: "iss-2612241211018894"
slug: "difflines-in-internal-core-reviewsheet"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reviewsheet/sheetread/lane.go"
remedy: "Give git the name as it stands: `--literal-pathspecs` before `diff`, as other calls in abcd do. Test, failing first: with both files changed, only the lines of the named one come back."
---

`diffLines` in `internal/core/reviewsheet/sheetread/lane.go` hands a file name to `git diff` after `--`, where git reads brackets, `*` and `?` as a pattern. In a project with `app/[slug]/page.tsx`, git also shows the change of `app/s/page.tsx`, and that file's changed lines are read as those of the first. So a later issue about the first file will be shown as naming a changed line when it names only the file. It needs a second folder named with one letter of the bracket, and both files changed. No command uses this reader yet. Tried with git in a small repository. Since v0.19.2.
