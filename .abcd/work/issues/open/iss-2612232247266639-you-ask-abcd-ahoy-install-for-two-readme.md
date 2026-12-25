---
schema_version: 1
id: "iss-2612232247266639"
slug: "you-ask-abcd-ahoy-install-for-two-readme"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/setup_report.go"
remedy: "Add a short `Left out` list to the report: each chosen README part that was not written or was left as it is, with its reason, and the note about tracked records under `public`. Use the one-line form only when that list is empty. Do not put these under `Needs you`, since a badge left out of a private repository would then ask for a step on every run. Test first: a hand-edited licence part is named in the plain report."
---

You ask `abcd ahoy install` for two README badges in a private repository. It answers `clean` and lists the setting as changed; the README has no badge, and no reason is given. You edit the licence line by hand and later change the licence: the next run says only `abcd is already set up here; nothing changed.`, and the README still names the old licence. You pass `--visibility public` in a repository that already commits `.abcd/`: the report does not say that those records stay in git. The reasons exist as notes, but the plain report never reads them (`composeReport` in `internal/core/ahoy/setup_report.go`). `--json` has them. `--details` shows the README ones on a later run too, but the one about the records only on the run that makes the change. `docs/how-to/install.md` promises the reason (lines 822, 844 and 863). Present since v0.16.0. Seen in throwaway repositories.
