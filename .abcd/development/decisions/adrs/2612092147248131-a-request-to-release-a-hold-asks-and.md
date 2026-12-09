---
id: adr-2612092147248131
slug: a-request-to-release-a-hold-asks-and
status: proposed
date: 2026-12-09
supersedes: null
superseded_by: null
related_intents: [itd-2612092137574573, itd-2609151838312703, itd-2609091034175565]
related_rfcs: []
related_adrs: [adr-2610150729333337, adr-2610031352212697, adr-38]
---

# ADR-2612092147248131: A request to release a hold asks and never takes

## Context

[itd-2612092137574573](../../intents/planned/itd-2612092137574573-one-account-can-ask-another-through-the.md)
lets one account ask another, through the shared remote alone, to release or
narrow a reservation it holds. The request is read by the holder's agent
session, so it is text from another account that reaches an agent, and the
answer changes who may edit which files.

Three things were already locked:

- **Reservations coordinate people in good faith and are no access control**
  ([adr-2610031352212697](2610031352212697-claims-are-branches-on-the-shared-remote.md),
  brief `37-reserve.md`). Anyone who can push can write a commit naming any
  holder id, so nothing pushed proves who sent it.
- **An announcement informs and grants nothing, and carries no free text**
  ([itd-2609151838312703](../../intents/shipped/itd-2609151838312703-sessions-announce-what-they-are-doing.md)
  decisions 1 and 4, C3, C6), because peer text is a live prompt-injection
  route. The status branches are each one person's, protected from rewrite and
  deletion ([adr-2610150729333337](2610150729333337-a-status-branch-moves-without-a.md)).
- **Only verbs whose meaning is a fetch touch the network** (brief invariant 7,
  [adr-38](0038-implicit-checks-are-disk-only.md)); the prompt hook reads from
  disk (itd-2609151838312703 decision 14).

The outside practice is the lease break. In SMB2 and SMB3 the server sends the
holder a lease break notification and the holder itself chooses a new, narrower
lease state and acknowledges it ([MS-SMB2] 2.2.23.2 and 2.2.24.2); in NFSv4.1
the server recalls a delegation and the client returns it (RFC 8881 § 20.2
CB_RECALL, § 18.6 DELEGRETURN). Both have a server that can revoke a holder that
does not answer. Git LFS's locking API has none of this: another user's lock is
only removed by a forced delete (the Git LFS locking API document). abcd has no
server: the shared remote stores branches and judges nothing, so a holder that
does not answer is bounded only by its own lease, which is the role Gray and
Cheriton gave a lease (SOSP 1989).

## Decision

We will treat a request to release a hold as a question, never as a grant:

1. **Only the holder's own act gives a hold up.** A hold is released or narrowed
   only by the holder's explicit release or narrowing renewal, made from a copy
   the reservation rules already let make it. No code path of abcd's releases,
   narrows or lets a hold lapse early because a request exists: not the
   implement loop, the drain, build, land, a renewal or any hook. A hold that
   is not answered stays until its own lease ends, and the take-over margin
   after that is unchanged.
2. **A request is a fixed form, judged true before it is sent and again before
   it is shown.** It names the held record, the requester's own record and the
   paths they share, and nothing else; no field is free text. abcd refuses to
   send one unless the hold is live and someone else's, the paths are shared
   with it, and the requester holds those paths or would be refused them by
   this hold alone. The reader judges it again on its own view and shows a
   request that fails as a doubt, never by its fields; the paths it shows are
   the holder's own footprint's.
3. **Nothing private or held back is asked about.** Both records must be on
   origin's default branch, and neither they nor a path may be under embargo,
   by the checks an announcement passes. A release hold (`rel-vX.Y.Z`) cannot
   be asked about: the session cutting a release has the final say on what
   merges before its tag.
4. **A request and its answer are bounded.** A request lapses with the hold it
   asks about and within 24 hours; one stands per requester and held record;
   a decline bars the same pair for an hour; a requester has at most five
   standing; a reader shows at most five per sender.
5. **An answer reports an act, and the reservation is the truth.** A reply of
   released or narrowed is pushed only after that act reached origin, and a
   reader shows a reply the reservations contradict as a doubt. The requester's
   own next reservation is judged on the reservation branch, never on a reply.
6. **The request travels only by fetches a verb's meaning names.** No hook
   fetches for it; a reservation act's fetch grows to read the status branches,
   and invariant 7's clause says so in the change that builds it.

Brief invariant 31 states this rule; it binds itd-2612092137574573 as it is
built.

## Alternatives Considered

- **The chosen option: ask, and let only the holder act.** It adds no power to
  any account: a forged or injected request can at most put a true, bounded
  question to the holder's agent, which may decline it.
- **A request that releases the hold after a timeout, as a server revokes an
  unanswered lease.** Rejected: abcd has no server, so the revocation would be
  the requester's own act over another person's hold, which the reservation
  rules refuse before the hold lapses; the lease already bounds the wait.
- **A forced release by the requester, as Git LFS's forced unlock.** Rejected:
  it would make a reservation an access control one side can break, and the
  take-over after a lapse already covers an abandoned hold.
- **A free-text message beside the fixed fields.** Rejected: it is the
  injection route itd-2609151838312703 closed, and the fields say everything a
  holder needs to decide.

## Consequences

- **Easier:** two accounts on different machines settle an overlapping hold
  without a person relaying a message, and nothing beyond the shared remote is
  needed.
- **Harder:** a holder that never answers holds until its lease ends, up to 24
  hours; a request cannot shorten that. A holder sees a request only after a
  fetch, at its next renewal at the latest, so the answer is not immediate.
- **Every reservation act fetches more:** one listing and one fetch of the
  status branches beside the reservations; invariant 7's reservation clause
  must name it.
- **Readers judge twice:** the writer's check is not trusted by a reader,
  since anyone who can push can write a request by hand.
- **New obligations:** write invariant 31 at planning and invariant 7's clause
  in the building change; keep every automated path free of any answer, which
  a test in the build holds.
