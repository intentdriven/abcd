---
schema_version: 1
id: "iss-2612222340023735"
slug: "after-an-update-to-v0-19-0-abcd-s-update"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/afterupdate/act.go"
remedy: "Count a line only when the id stands alone as a quoted value or a JSON id, the shape an answers file holds, or when the same file also runs abcd ahoy. Leave the set of ids as wide as the refusal it mirrors. Look at the .performed, lane.step and record.json checks for the same looseness. Add a file name, a hyphenated file name and a method call to the test as lines that must not count."
---

After an update to v0.19.0, abcd's update news can tell a person to change a file that has nothing to do with abcd. The check for old setup approval ids (afterupdate/act.go, reApproveID) counts any approve.<word> other than approve.plan in the Makefile, scripts, workflow files or git hooks, so a line that runs approve.sh, names auto-approve.yml or calls token.approve.staticCall is reported as an old approval id that this repository must change. Two neighbouring checks in the same table, for .performed and lane.step, are as loose.

## Further cases, added 2026-12-23

The check for the retired decisions file in the same table is as loose. It counts any line that names a file called DECISIONS.md, which is an ordinary name for a project's own decision log. Count it only as .abcd/work/DECISIONS.md, or in a file that also runs abcd, and add docs/DECISIONS.md to the test as a line that must not count. It reaches only someone who updates across v0.15.0. Found by the review of the commits of 7 to 20 December 2026.
