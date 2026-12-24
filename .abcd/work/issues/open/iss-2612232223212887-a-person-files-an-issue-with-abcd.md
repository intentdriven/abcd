---
schema_version: 1
id: "iss-2612232223212887"
slug: "a-person-files-an-issue-with-abcd"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/peers.go"
remedy: "Let the refusal say which case it is. For a record that git does not track in the main checkout: move the file into this worktree, do not copy it. For a record committed but not on the default branch: land it there first, do not take the file alone. Because a squash merge can still leave both files, let `abcd lint` report an id in two status folders as an error, and let the duplicate refusal say which file git does not track. Keep refusing two copies."
---

A person files an issue with `abcd capture` in the main checkout and asks an agent to fix it. abcd refuses the agent's record there and sends it to a worktree. The worktree starts from origin's default branch, so an issue not yet pushed is missing, and `capture resolve` says to `bring that branch's record here` (`internal/surface/cli/peers.go:530`). An agent that copies the file, or takes only that file from the branch, resolves its copy while the original stays open. After the merge and a pull both files exist, and git reports no conflict. `abcd capture`, its lists and `abcd <id>` then refuse until one file is removed; the refusal names both. `abcd lint` reports nothing. If both files reach origin's default branch, `abcd drain` and `abcd build` of any issue refuse for everyone who fetches it. Nothing is lost. Pushing the issue before handing it over avoids it. Related: iss-2609200832054807, a way to move such a record. The advice dates from v0.10.0; agents have been refused in every main checkout since v0.19.0.

Added 24 December 2026, from a comparison of all the open records with each other: Before advising a move, ask whether git ignores the record. A repository set to public ignores all of `.abcd/`, and a linked worktree can then never commit the file (iss-2612232149566399). For an ignored record, say to resolve it in the main checkout, typed by the person, and to move nothing. Advise the move only for a record that is not ignored and not yet added. Test both cases.
