---
schema_version: 1
id: "iss-2612040958346494"
slug: "commands-launch-md-s-list-of-release"
severity: "minor"
category: "documentation"
source: "user-observation"
found_during: "v0.18.1 release verify, 4 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/launch.md"
remedy: "Add the test-stage failure to the page's When it goes wrong list: nothing was tagged, the version is still free, land the fix and its merge re-runs auto-release, and installs and updates fail closed until it publishes."
resolution: "The launch page's failure list names a test failing after the ship merge: nothing tagged, the version still free, re-run or land a fix whose merge re-runs auto-release, and installs keep the previous release meanwhile."
impact: fix
resolved_by:
  commit: "5d9666b014"
---

commands/launch.md's list of release failures has no entry for the commonest one: verify failing in its test stage after the ship pull request merged. On 4 December v0.18.1's verify failed in Test (race, internal) on a test that lapsed that morning; the page does not say that the version is still free, that the way on is a pull request fixing main whose merge re-runs auto-release, or that plugin updates fail with 404 until then, so the cutting session and the person had to work it out.
