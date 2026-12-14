---
schema_version: 1
id: "iss-2611251828544304"
slug: "invariant-7-omits-four-shipped-requests"
severity: "minor"
category: "documentation"
source: "agent-finding"
found_during: "manual build of 25 November, logged as a test of what abcd relies on"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/02-constraints/03-invariants.md"
remedy: "Name each request still unreconciled in invariant 7 with the act or opt-in that covers it, or remove the request. Grounds: an invariant a reader trusts must list what code does."
decision_needed: "For each of the three shipped network requests invariant 7 does not yet reconcile (the hook bootstrap's newest-release resolve, the dogfood build's background git ls-remote, and the prompt hook's detached forge ask about scheduled runs), is it kept and named in the invariant with the act or opt-in that covers it, and which one, or is the request removed?"
---

Brief invariant 7 says no version-discovery request exists anywhere in abcd and lists what the network is asked for, and three requests that shipped are not in it: the resolve of the newest release by the bootstrap from a hook (itd-132), the background git ls-remote of the dogfood build (opted in per machine), and the detached ask of the forge about scheduled runs that the prompt hook starts (the status chapter). Checked on 2026-11-25 by reading the invariant for each name; a fourth, the hourly ask about a newer release by a drive on its yes (itd-2611062149308723), was named in the invariant on 12 Dec, as the paragraph below says. The slug still says four, since a record's slug never changes.

Checked again on 2026-12-13: on 12 Dec main named the drive's release request in the invariant under adr-2611062149324491 and replaced the statement that no version-discovery request exists with the rule that abcd makes none implicitly, pointing at this issue for the rest. Three requests remain: the hook bootstrap's resolve, the dogfood build's git ls-remote and the prompt hook's forge ask.
