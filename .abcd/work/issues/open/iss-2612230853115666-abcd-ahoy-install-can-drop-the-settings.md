---
schema_version: 1
id: "iss-2612230853115666"
slug: "abcd-ahoy-install-can-drop-the-settings"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/apply.go"
remedy: "Report every error from the locked write, sending a parse error to the malformed config refusal, and name the value flags that were not applied. Test: on a set-up repository, install with a new --visibility value and an unwritable .abcd folder, and find a refusal naming the flag in the result."
---

abcd ahoy install can drop the settings the person asked for and say nothing. In stepConfigValues, apply.go, a failed write of .abcd/config.json is reported only for a held lock or an unsafe lock path. Every other error returns without a note, including a permission error, a full disk and a config that no longer parses on the second read. On a repository already set up, a run with a value flag such as --visibility can then end as clean with nothing written. On a first install, earlier steps that meet the same unwritable folder report their own failures and the missing values keep the run partial, but this step says nothing. This was found by reading; no test was run. It needs an unwritable .abcd folder or a full disk, so it is rare. Related: iss-227 and iss-2609260057127611, both resolved, say that no failed install write is silent, which is untrue of this one; iss-2610031915495759 added the rollback only.

Added 24 December 2026, from a comparison of all the open records with each other: A reason given with `refuse` is only a note, and the plain report never shows notes (iss-2612232247266639). Record the failed write with `needYou`, naming each value flag that was not applied, also for the two lock errors reported today. Let the run end as `partial`, which `needYou` does not do by itself. Test the plain report and the status, not only `--json`. This need not wait for iss-2612232247266639.
