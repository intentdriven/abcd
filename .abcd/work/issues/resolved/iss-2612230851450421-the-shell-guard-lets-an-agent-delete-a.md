---
schema_version: 1
id: "iss-2612230851450421"
slug: "the-shell-guard-lets-an-agent-delete-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/deleteproof.go"
remedy: "In remoteBranch make the second listing that the sweep makes, open pull requests with this branch as base, and refuse on any hit, a failed or unreadable listing, or a full page. Test: a merged branch with an open pull request based on it must not be proved safe to delete."
resolution: "The delete proof for a branch on origin now lists open pull requests by base as well as by head, as the sweep does, and refuses on any hit, a listing that fails or does not parse, or one that comes back at its limit; a head listing at its limit refuses too."
impact: fix
---

The shell guard lets an agent delete a branch on origin that open pull requests use as their base, although abcd sweep keeps the same branch as still needed. remoteBranch (deleteproof.go) lists pull requests by head branch only, so a branch that is merged, has no open pull request of its own and is the base of another is proved safe to delete. The sweep also lists by base (remote.go). It happens with stacked pull requests, when an agent deletes the lower branch after that branch's own pull request has merged. Whether the forge then closes or retargets the dependent pull request was not verified; either way it can be recovered. It was read in the code, with no forge call. It is public because the guard filters the mistakes of a cooperating agent and is no wall against an attacker (adr-42), and a branch deleted this way can be restored. Related record: dcn-2611300957040798.
