---
schema_version: 1
id: "iss-2612231406327997"
slug: "abcd-ahoy-does-not-notice-an-outdated"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "the fix of what the scaffolded release workflow publishes on its first run"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/scaffold/scaffold.go"
remedy: "Have ahoy render the scaffold for the declared artefact kind and report as a gap each scaffolded workflow present that differs, naming abcd launch scaffold and writing nothing. Compare release.yml outside its build job, which is the repository to fill. Test: an older auto-release.yml is reported; a current one with a filled build job is not."
---

abcd ahoy does not notice an outdated scaffolded workflow. A repository that ran an older abcd launch scaffold keeps its old auto-release.yml and release.yml, later fixes to them included, until someone runs the scaffold again, which refuses and names the files that differ. No other command says the copy is out of date, so an adopter has no reason to run it.
