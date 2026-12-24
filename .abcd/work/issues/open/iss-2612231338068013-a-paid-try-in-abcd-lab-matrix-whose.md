---
schema_version: 1
id: "iss-2612231338068013"
slug: "a-paid-try-in-abcd-lab-matrix-whose"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/hiddenrun.go"
remedy: "Build after iss-2612231233302222, reusing its step-by-step link check. First, for hidden tests too, carry a relative link whose every step stays inside the tree; other links still leave the copy `unexamined`. Second, in the same change, keep what the frozen commit ignores out of the reviewers' request and the seeded copies, or `node_modules` could crowd out the real change. Third, say in `commands/lab.md`, `31-lab.md` and the consent line that the command starts in a copy with no `.git` and few variables, with packages only where that try's builder left them, so it must install what it needs, for example `[\"sh\", \"-c\", \"npm ci && npm test\"]`; correct the two report lines. That record's test, that a hidden-test copy with an ignored link stays `unexamined`, must change: true for an absolute link, not for one that stays inside. Python virtual environments stay unscored; a declared setup command is the next step. Test: a copy with relative `node_modules/.bin` and `docs/README.md` links is scored; links leaving the tree are not."
deferred_after: v0.19.1
deferral_reason: "The fix rests on the link check that iss-2612231233302222 brings in this cut, and changes one of its tests, so it is built on top of it after this release. Until then a copy that cannot be scored is shown as unexamined and is in no pass rate. A try that installed nothing can still be failed for want of packages, as in every release since v0.18.0, unless test_command installs what it needs."
---

A paid try in `abcd lab matrix` whose builder installed packages is never scored by the hidden tests, and it cannot be scored later. This is the other half of iss-2612231233302222, which leaves copies scored by hidden tests as they are. Before scoring, `digestForChecks` reads the copy's tree, and the export gives up at any link that is absolute or holds `..` (`inertLink` in `hiddenrun.go`). npm's `node_modules/.bin` links and a Python virtual environment's `bin/python` are such links. The try is written as `unexamined`, `test_command` never starts, and the try is in no pass rate. One committed link, such as `docs/README.md` to `../README.md`, does this to every copy. A try that installed nothing is scored without packages, so where the tests need them it is failed unless `test_command` installs them, although its code may be right. `commands/lab.md` does not say what the copy lacks. Refusing links that leave the tree is deliberate and stays. In releases since v0.18.0. Read in the code; no test was run, and how often builders install packages was not observed.

## Deferral 2026-12-23

Deferred past v0.19.1: The fix rests on the link check that iss-2612231233302222 brings in this cut, and changes one of its tests, so it is built on top of it after this release. Until then a copy that cannot be scored is shown as unexamined and is in no pass rate. A try that installed nothing can still be failed for want of packages, as in every release since v0.18.0, unless test_command installs what it needs.
