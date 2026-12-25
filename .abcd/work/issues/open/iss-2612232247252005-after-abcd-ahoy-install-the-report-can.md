---
schema_version: 1
id: "iss-2612232247252005"
slug: "after-abcd-ahoy-install-the-report-can"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/setup_report.go"
remedy: "While files the set-up wrote are uncommitted, let the report's last step say: commit them and bring them to the default branch on origin before an agent starts. Say the same in one sentence in the README and in the install guide. Let `abcd ahoy worktree add` print one line on stderr when the main checkout has a set-up that the new worktree lacks; keep the path alone on stdout. Refuse nothing. Test first: a fresh set-up's report names the step."
---

After `abcd ahoy install`, the report can end with `Open this repository in your AI coding assistant`. The files it wrote are not committed, and neither that report, the README's first-issue step (`README.md:179`) nor `docs/how-to/install.md` says to commit and push them. Only `--details` says to commit (`internal/core/ahoy/install_summary.go:99`). Since v0.19.0 an agent files issues in a separate worktree, which `abcd ahoy worktree add` makes from the default branch. Until the set-up is on that branch at origin, the worktree lacks it: the board says `No abcd record here` and names `abcd ahoy install`. An agent that follows this writes a second set-up on its branch. Once that branch is merged, `git pull` in your own checkout stops, because eleven files would be overwritten. Nothing is lost, but the first hour is confusing. Seen in throwaway repositories.
