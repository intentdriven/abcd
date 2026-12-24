---
schema_version: 1
id: "iss-2609100519122086"
slug: "which-session-holds-which-worktree"
severity: "major"
category: "future-work-seed"
source: "agent-finding"
found_during: "autonomous-run field experiment in a managed repository, 2026-09-10"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/work"
related_intents: [itd-2609150819440345, itd-2610170634394993]
remedy: "Waits on the M30 planning interview (transport): the per-machine half largely exists as abcd implement's lease-based claims and session records under ~/.abcd.noindex/runs/<root-sha>/ (itd-2609221656373558), so if per-machine, add a session's worktree path and branch to its record and have abcd peers name the session holding each sibling worktree, proven by a peers test with two joined sessions; if the code host, mirror the same lease onto the forge with its lapse time; if both, the machine store stays authoritative and the forge copy is a mirror."
deferred_after: v0.19.1
deferral_reason: "Still true in part: reservations on the shared remote, claims kept on this computer and abcd peers now show which records and files are held and by which working copy, and a build or a drain claims what it holds as it starts. Not built: a session working by hand publishes nothing unless it reserves, and no view shows one line per session with what it holds, waits on and when it was last seen. It can wait one release: reserving by hand and announcing to peers cover it meanwhile. It waits on itd-2610170634394993 being delivered."
---

Which session holds which worktree, branch or record is coordinated entirely by conversation, so every new session repeats a handshake that nothing records. A session joining work in progress has no way to ask what is already claimed: it messages the peers it can see, waits for replies, and rebuilds a picture that the sessions before it had already built and did not write down. One measured encounter cost four messages and about fifteen minutes before any work began, and the picture it produced is not durable, so the session after that pays again. The convention that a diff you did not make is a peer's work depends on knowing who the peers are and what they hold, which is precisely the thing no artefact carries. The repository already records this gap for the narrow case of detecting a peer session before mutating git state; the wider case is claim rather than presence, and the two want the same substrate. Whatever holds it should be as cheap to write as it is to read, because a coordination record nobody updates is worse than the chat it replaced.

Corroborated 2026-09-12, from inside this repository rather than a managed one, and more sharply than the original evidence. Two agents working the same checkout each reported that a peer session was editing it, each listed the other's files accurately, and each correctly declined to touch them. Neither was a peer: they were each other, plus a third agent of the same run. Both were reduced to judging their gates on a clean clone made outside the checkout, because the shared tree was transiently broken by work that was not theirs and they had no way to tell whether it would be fixed.

The original evidence was a session paying four messages and about fifteen minutes to rebuild the picture by conversation. This is worse in one respect and better in another. Worse: there was nobody to ask, so the picture could not be rebuilt at all, and both agents inferred a foreign session from file timestamps, right about the files and wrong about who held them. Better: the convention held anyway. Each one left the other's work untouched on the strength of the rule alone. That is the argument for the substrate rather than against it: restraint worked, and it cost two full verification clones and a wrong belief about who else was in the tree.

## Grounds

- pursued: we expect a claim record keyed on the root-commit SHA beside the worktree store to remove the handshake, because the worktree store is already the machine-scoped place a session's lane lives and a claim is one more fact about that lane; it is shown wrong if claims go stale faster than sessions release them, in which case a record nobody updates is worse than the conversation it replaced

## Deferral 2026-09-29

Deferred past v0.11.1: Promoted to itd-2609150819440345 (draft), and a promoted issue keeps its folder until the intent ships. abcd peers (itd-2609091416295622, shipped) shows what sibling worktrees hold, not which session holds what. The product thinker's ruling M30 of 2026-09-23 plans it next cycle as its own intent. Owed: that interview, which opens on transport: the code host, a per-machine helper, or both?

## Remedy grounds (2026-09-29)

- Leases (Gray and Cheriton, SOSP 1989, https://dl.acm.org/doi/10.1145/74851.74870, consulted 2026-09-29) make a holder's failure cost delay rather than correctness, which answers the record's own falsifier (claims going stale faster than sessions release them); the shipped claim already takes that form, so the remedy extends it rather than adding a second register.
- Rejected: a claim file inside the working tree, which every tree scan walks and which conflicts on merge.

## Deferral lapsed 2026-10-23

The deferral past v0.11.1 lapsed long ago and is withdrawn, on the old-majors triage of 2026-10-23. It stays open until itd-2610170634394993 ships. The reason it carried stays in the body above.

## Deferral 2026-12-23

Deferred past v0.19.1: Still true in part: reservations on the shared remote, claims kept on this computer and abcd peers now show which records and files are held and by which working copy, and a build or a drain claims what it holds as it starts. Not built: a session working by hand publishes nothing unless it reserves, and no view shows one line per session with what it holds, waits on and when it was last seen. It can wait one release: reserving by hand and announcing to peers cover it meanwhile. It waits on itd-2610170634394993 being delivered.
