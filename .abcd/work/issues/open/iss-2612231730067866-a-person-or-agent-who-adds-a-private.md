---
schema_version: 1
id: "iss-2612231730067866"
slug: "a-person-or-agent-who-adds-a-private"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/banlist_summary.go"
remedy: "Words only; the add still writes where it does. With no local store, `banlistWarnings` says that the main checkout's keys are enforced here, only if it has entries; with an empty one, that nothing is checked. A private add in a linked worktree says, as text and as a `--json` field, that it guards this worktree only; print no path. `commands/banlist.md`: read `inherited`, and add shared names in the main checkout. Reword `per-machine` in the help and the `abcd ahoy` texts. Test, seen failing first: in a worktree neither screen says nothing is checked, an empty main list still does, and the add states its reach."
---

A person or agent who adds a private name with `abcd banlist add --private` in a linked worktree is not told that it is checked in that worktree only, and nowhere once `git worktree remove` has deleted the list. The add writes to the worktree's own list (chosen, itd-150), answers that the name lives only on this machine, and its `--json` has no field for the reach. In a new worktree, `abcd banlist` (`banlistWarnings`) also says that nothing is checked, and `abcd ahoy` that the private layer is inactive, while the commit hook checks every commit there against the main checkout's list. That invites an add on the spot. `abcd ahoy worktree prune` keeps a copy of the file, which no check reads. Read in the code; no test was run and no lost name was seen.
