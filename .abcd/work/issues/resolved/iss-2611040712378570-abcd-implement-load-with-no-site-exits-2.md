---
schema_version: 1
id: "iss-2611040712378570"
slug: "abcd-implement-load-with-no-site-exits-2"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "the v0.16.1 cut, 2026-11-04"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Word the refusal for a missing flag separately and name the two sites; a test runs the bare command."
resolution: "implement load with no --site now has its own refusal, naming the two sites and the waiting modes, instead of the unknown-site wording that spoke of a value given"
impact: fix
resolved_by:
  commit: "e0dd7a007"
---

abcd implement load with no --site exits 2 and says the value given is not repeated here, when no value was given.

## Grounds

- pursued: a bare implement load should be refused at exit 2 without mentioning a value given, naming --site, preflight and eval-harness; falsified if TestImplementLoadWithNoSiteSaysTheSiteIsMissing still sees 'value given' in the bare refusal or the unknown-site wording is lost
