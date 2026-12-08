---
schema_version: 1
id: "iss-2612051631368650"
slug: "after-a-release-is-cut-and-its-updated"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "planning tonight's release cut on 5 December"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep"
remedy: "Run the sweep as the release's last step, once the site deploy succeeds: it clears what the release made spent (merged clean worktrees, landed branches, released reservations) as its dry run then apply already do, then reads the release guards against the new anchor and prints a blockers section naming each open major or critical record without a deferral for the new anchor, and any other guard the next cut would fail, each with its id and the command that fixes or defers it. The same section shows in the bare sweep and the board until it is empty, and --json carries it as a list."
---

After a release is cut and its updated site is deployed, nothing cleans up after the release or says what would block the next one. The sweep is not run as part of the release, so spent worktrees, branches, reservations and markers the release work left stay behind, and nobody learns until the next cut refuses that a major or critical record is open past the new anchor, or that another release guard would trip. The person asked that the sweep clean up after a release and report everything that would block a follow-up release, so maintainers or their agents can prioritise fixing those first. On 5 December, three new majors were found only when the person asked before the cut.
