---
schema_version: 1
id: "iss-2612230855470543"
slug: "abcd-never-tells-anyone-about-a-security"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/embargo/intake.go"
remedy: "Have abcd embargo intake also list published advisories with no patched version and name each that no issue in the ledger cites, with the capture command that would record it. A published text is no longer private, so a public issue is its place. Show the count in bare abcd embargo and in abcd launch, and hold no cut on it: the issue's own severity does that. An advisory whose issue is in wontfix/ is not named again. Test: with a forge answer that holds one published advisory with no patched version and one with, intake names only the first; once an issue cites it, intake names none."
---

abcd never tells anyone about a security advisory that was published on the forge with no fix. abcd embargo intake asks the forge only for advisories in triage and in draft (intakeStates in internal/core/embargo/intake.go), so one that was published by hand is never taken in. One already held and then found published is recorded without a look at its patched version, and the status and the publish plan leave it out from then on. The release gate reads only the issue ledger. A code review on 23 December 2026 found eight published advisories of this repository with no patched version. None was fixed, no abcd command had named them and no issue recorded them. Related: iss-2611221400190610 covers only advisories that are held.

Added 24 December 2026: Build after iss-2612240159334383 and read the published list the way it does, with the title and the severity added, which the capture command needs, and the patched versions, which show whether there is a fix. Where the published list cannot be read, say so.

## Note, 25 December 2026

A second case for the same list: nothing counts the published advisories that name no patched version, and no command writes the version in once there is one to name, so both are done by eye and in the browser. Asked for: bare `abcd embargo` counts them, and the version is written through a shown plan and its approval digest, as with `abcd embargo publish`.
