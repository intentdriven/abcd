---
schema_version: 1
id: "iss-2612302120596514"
slug: "a-managed-repository-with-no-tests-on"
severity: "major"
category: "process"
source: "managed-repo"
found_during: "abcd inbox report rpt-2612302101194411 from a managed repository"
origin: researcher-authored
production_mode: hand-written
found_at: "abcd ahoy install, abcd ahoy --remote, abcd land and the merge guard"
remedy: "Held in parts: itd-2612310852141162 lists the checks, their gaps and an unreadable workflow file in abcd checks; itd-2612302121430634 offers the named commands, notes an automatic landing that no check ran on, and holds, not yet confirmed, the board and abcd ahoy statement and the limits on an offered workflow; itd-106 writes workflows."
related_intents: [itd-2612302121430634, itd-2612310852141162]
deferred_after: v0.19.4
deferral_reason: "The parts that close it belong to two intents. itd-2612310852141162 is planned and waits for no other work; it is not built and will not be in time for this release. itd-2612302121430634 is a draft, blocked by itd-2611241456272313, itd-106 and itd-2612310852141162, none of them built. Until then abcd land already notes a landing that no check ran on: it arms on an empty check list with a note that no check was seen. The deferral holds for this one release."
---

A managed repository with no tests on GitHub can merge on auto untested, and setup never offers to add them

Seen in one managed repository running with `facilitator.mode` on auto, against abcd v0.19.3.

What happens

- Its `AGENTS.md` listed seven commands a change must pass, and no workflow ran any of them on a pull request.
- One of the listed checks had been run until the middle of September 2026. The computer used after that had no toolchain for it, so it was no longer run. Its next run, on GitHub, found a problem that nobody had known of.
- A pull request with two passing reviews and an empty check list was merged.
- `abcd land` arms a merge on an empty check list once it is three minutes old, with a note that no check was seen (`commands/land.md`).
- `abcd ahoy --remote` proposes, and `abcd ahoy remote apply` makes required, checks that already exist. A repository with no CI is given no required check, and nothing says that this matters more on auto.
- The repository's one workflow file could not be parsed, and GitHub had marked its runs as failed for months. `abcd ahoy --remote` named the file and line only inside the detail of `required_status_checks`, which read as unknown, and did not list it as a gap.

What would close it

1. Setup offers a test workflow where none runs on pull requests, drafted from the test commands in `AGENTS.md` and shown before it is written, because commands, runners and toolchains differ. It starts with read-only permissions, actions pinned by commit and no secrets, and offers to make the checks required once they have reported.
2. Where the mode is auto and no check runs on pull requests, the board, `abcd ahoy` and the guard's merge answer say so. The product thinker decided on 2026-12-31 that auto does not refuse: the change goes ahead with a note that no check ran (dcn-2612250053234426 stands).
3. A workflow file GitHub cannot parse is a gap of its own, with the line and a hint for the fix.

Which record holds which part:

- Point 1. Offering the commands the repository names, each shown before anything runs and added as a change of its own, and making a check required once it has passed: itd-2612302121430634. Read-only permissions, actions pinned by commit and no secrets: criteria of the same intent, not yet confirmed by the product thinker. Writing the workflow: itd-106, a draft, not built.
- Point 2. Listing the checks and saying that none was found: `abcd checks`, itd-2612310852141162. The note on a landing that no check ran on, the guard's answer included: itd-2612302121430634. The board and `abcd ahoy` saying that nothing checks a change: the same intent, as criteria not yet confirmed.
- Point 3. In `abcd checks`, itd-2612310852141162. `abcd ahoy --remote` is not changed by either intent.

itd-2612310852141162 waits for no other work. itd-2612302121430634 is blocked by three intents: itd-2612310852141162, itd-2611241456272313 and itd-106. The older issue iss-2610290748300390 asks for a starter workflow for a repository that has none.

Filed through the abcd inbox as an enhancement; the report is kept there.

## Deferral 2027-01-01

Deferred past v0.19.4: The parts that close it belong to two intents. itd-2612310852141162 is planned and waits for no other work; it is not built and will not be in time for this release. itd-2612302121430634 is a draft, blocked by itd-2611241456272313, itd-106 and itd-2612310852141162, none of them built. Until then abcd land already notes a landing that no check ran on: it arms on an empty check list with a note that no check was seen. The deferral holds for this one release.
