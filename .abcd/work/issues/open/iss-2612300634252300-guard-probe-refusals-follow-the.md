---
schema_version: 1
id: "iss-2612300634252300"
slug: "guard-probe-refusals-follow-the"
severity: "minor"
category: "security"
source: "impl-review"
found_during: "review of the release-ready branch"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/guard_probe.go"
remedy: "Judge each line also with the bundled entries loaded for the repository without its file, and test it with the file's off switch set."
---

A guard probe should keep every refusal of the bundled entries, whatever the repository's guard file says. A line is judged by those entries on their own and by the guard as loaded for the repository with its file, so a refusal that needs a repository behind it follows that file. Required: the file can add refusals to a probe and take none of the bundled entries' away.
