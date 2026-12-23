---
schema_version: 1
id: "iss-2612231314366452"
slug: "the-release-gate-runbook-tells-the"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/release-gate/README.md"
remedy: "Rewrite both window sentences and the Gate 5 paragraph to the carried-over pin: verify accepts a pin naming the previous release's archive or exactly this one. Until the publish, installs and updates get the previous release, and they stay there until `abcd launch pin` has landed, so run it as soon as the Release is published. Re-read iss-2610151617249338 and close or re-scope it. Test: none for the wording; `gate_lockstep` checks only the step list and must still pass."
---

The release-gate runbook tells the person cutting a release that installs and updates fail closed between the ship's merge and the publish, and to approve the release deployment promptly. That is no longer true: the ship leaves the plugin catalogue on the previous release, and installs and updates get that release until `abcd launch pin` has landed. `.abcd/development/release-gate/README.md` says it twice, at the end of its Gate 5 paragraph and in the macOS gate section. The rest of the Gate 5 paragraph is stale too: it says the rendered archive's SHA-256 must be the one the ship pinned, and that a queued payload change needs a re-pin, but the gate now accepts a pin on the previous release. `commands/launch.md` states the present rule. iss-2610151617249338 describes the old behaviour and looks overtaken. Older than the commits of 7 to 20 December; stale since v0.18.2, in the repository's record only, not in the released binaries. Read in the code and the record; no test was run.
