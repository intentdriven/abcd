---
schema_version: 1
id: "iss-2612240244592113"
slug: "the-reviewer-s-brief-asks-for-no-check"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, seventh round"
origin: researcher-authored
production_mode: hand-written
found_at: "agents/ruthless-reviewer.md"
remedy: "Add two lines to the reviewer's brief: for a change to a lock file, ask the author for the output of the package manager's own check, as for any test evidence, and report it when it is missing; and search the code for other lists that hold a name the change adds to one. The reviewer still runs no check itself. A test reads both lines in the brief."
---

The reviewer's brief asks for no check of a lock file or of a list of names, so reviewers write their own. On 24 December 2026 a review of the documentation build's list of 29 packages with 468 hashes used a script written for it, which compares each version and hash with the package index's own data, looks for a build for the right system and Python and for withdrawn versions, and for a package missing from the list: about 20 minutes to write (estimate), under a minute a run. In another review two readers looked with scripts of their own for other places that hold the same name (about 23 minutes of the two together, measured). `agents/ruthless-reviewer.md` names neither step, and it tells the reviewer to run no tests, builds or lint gates and to ask the author for the evidence. Whether `pip install --dry-run --require-hashes` finds every missing hash and package was not tried. Any project with a hashed package list, or with names written out twice, has the same.
