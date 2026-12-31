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
remedy: "Answered in itd-2612302121430634: abcd says in plain words what checks a change and when nothing does, offers to connect the commands the repository already names, one confirmed change at a time, and lists an unreadable workflow as a gap."
related_intents: [itd-2612302121430634]
---

A managed repository with no tests on GitHub can merge on auto untested, and setup never offers to add them

Seen in one managed repository running with `facilitator.mode` on auto, against abcd v0.19.3.

What happens

- Its `AGENTS.md` listed seven commands a change must pass, and no workflow ran any of them on a pull request.
- A pull request with two passing reviews and an empty check list merged through the guard. A change to code would take the same route with no test run.
- `abcd land` arms a merge on an empty check list once it is three minutes old, with a note that no check was seen (`commands/land.md`).
- `abcd ahoy --remote` proposes, and `abcd ahoy remote apply` makes required, checks that already exist. A repository with no CI is given no required check, and nothing says that this matters more on auto.
- The repository's one workflow file could not be parsed, and GitHub had marked its runs as failed for months. `abcd ahoy --remote` named the file and line only inside the detail of `required_status_checks`, which read as unknown, and did not list it as a gap.

What would close it

1. Setup offers a test workflow where none runs on pull requests, drafted from the test commands in `AGENTS.md` and shown before it is written, because commands, runners and toolchains differ. It starts with read-only permissions, actions pinned by commit and no secrets, and offers to make the checks required once they have reported.
2. Where the mode is auto and no check runs on pull requests, the board, `abcd ahoy` and the guard's merge answer say so. Whether auto should refuse to merge a code change with no check at all is for the product thinker.
3. A workflow file GitHub cannot parse is a gap of its own, with the line and a hint for the fix.

Points 2 and 3 can each ship alone. Saying that no check runs, and listing the unreadable workflow as a gap, wait for no other work; whether auto should refuse is a separate question in point 2, which the saying does not wait for. Point 1 needs a part that writes workflows, which is not built (itd-106, a draft). The older issue iss-2610290748300390 asks for a starter workflow for a repository that has none.

Filed through the abcd inbox as an enhancement; the report is kept there.
