---
schema_version: 1
id: "iss-2612232322556496"
slug: "a-site-built-by-abcd-site-build-learns"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/site/project.go"
remedy: "Let `abcd site build` and `abcd lint site` warn when the project holds records and the build found none, or when a switch is on and its store was not found, and name `.abcd/record-lint.json`. Let `abcd site` say `switched on` instead of `published`. Add the decisions folder to the list that `--project` assumes. Say in `commands/site.md` what the file must hold. Test: a managed project without the file gets the warning, and its `--project` build with `decisions` on has the decision log page."
---

A site built by `abcd site build` learns where the records lie from `.abcd/record-lint.json`. No abcd command writes that file in a project it manages. After `abcd site setup` in such a project, the build says `record: 0 records`, `record.json` names none, and there is no page for any intent, issue or decision. `abcd lint site` still says `every gate passes`. With `issue_ledger` and `decisions` switched on in `.abcd/site.json`, `abcd site` prints `Issue ledger published` and `Decision log published`, and the build is as empty as before. A site built with `--project` assumes abcd's usual folders, but its list (`standardRecordConfig` in `internal/core/site/project.go`) leaves out the decisions, so that switch does nothing there either. A hand-written `.abcd/record-lint.json` that names the stores helps on both routes; no page says so. Seen in a small npm project. Since v0.11.1; the decisions switch since v0.15.0.
