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
lease state and acknowledges it ([MS-SMB2] § 2.2.23.2 and § 2.2.24.2); in NFSv4.1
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
   the reservation rules already let make it. No reservation abcd makes on
   its own (a run's resume or start, a drive's take-up, a lane leaving its
   landing for a fresh round, a drain's hold for a judgement, a renewal)
   widens a hold back over paths its holder gave up in answer, or reserves
   again a hold its holder released in answer: each is judged by the holding
   copy's own record of the answers it pushed, the newest governing, never by
   a tip's age or a reply on the remote; the narrowing it keeps is the
   footprint the answer itself pushed, with only the paths this copy's own
   callers named after it (a lane's widening to a path within a requested
   one adds that path alone, never the requested path nor any other path
   beneath it) and never a path read from a tip or a path the
   run widened to before the answer, narrowed further
   as the run's own landings narrow it and never widened back over what they
   dropped; a receipt that hands the record back moves no path the answer
   gave up onto another record's hold; a live tip is taken as the run's or the drain's hold only when
   the holding copy wrote it and it names nothing beyond that footprint, so
   a tip of that footprint and a requested path is narrowed back, never
   renewed as it stands, and while a release answer stands no tip is taken
   as a hold, a hold the drain kept for a judgement, the holds a forming
   bundle keeps for its lead and members, and one handed to a run's start
   or carried by it as a member's included, whatever commit the tip shows (a run's renewal between two such reservations still re-signs
   the tip it finds, as every renewal does, which is accepted as a forged
   reservation is, since any pusher can already hold a path by one); and after a release only the holder's explicit reservation,
   whether it reserves afresh, renews this copy's own hold or takes it
   over, reserves the record again. An answer's effect ends only when the holding
   copy's own act writes that end into its record once its push reached
   origin, never because a tip shows a requested path again or a fresh
   reservation, since anyone who can push can write such a tip under the
   holder's id. A lane's own widening, for a path its branch changes or at
   a step's opening to its packages, is a new reservation of that path,
   judged for overlap like any other, and ends a narrowing answer's effect
   when it names a path that is or contains a path the request asked for;
   one that names a path lying within a requested path leaves the effect
   standing and the kept footprint grows by that path alone, so the rest
   of the requested path stays given up and no later reservation widens
   back over it. No code
   path of abcd's releases, narrows or lets a hold lapse early because a
   request exists: not the
   implement loop, the drain, build, land, a renewal or any hook. A hold that
   is not answered stays until its own lease ends, and the take-over margin
   after that is unchanged.
2. **A request is a fixed form, judged true before it is sent and again before
   it is shown.** It names the held record, the requester's own record and the
   paths they share, and nothing else; no field is free text. abcd refuses to
   send one unless the hold is live, someone else's and held under a holder
   id, its sender a holder id read from a branch named by one (no request or
   reply carries a login in any field), the paths are shared
   with it, and the requester holds those paths or would be refused them by
   this hold alone, judged at the footprint it holds now with those paths
   added. The reader judges it again on its own view and shows a
   request that fails as a doubt, never by its fields. A path is text the
   sender chose, and so is a held footprint, since anyone who can push can
   write a reservation tip under another's holder id; so the reader shows only
   what it can vouch for: a path that names an entry of origin's default branch
   as last fetched, looked up by its literal path and never as a pattern,
   text that passed review to reach it, or a path this copy's own caller
   named to a reservation act that reached origin (a fresh reservation's
   footprint, a widening's added paths or an answer's narrowing), as its
   local record of those acts keeps it; a run's start and a drain's hold for
   a judgement name only what their caller read from the record or the
   footprint an answer kept, never a tip's path. An act that carries a fetched tip's
   footprint forward, a renewal or a resume, adds nothing to that record,
   since a tip under the reader's own id may be anyone's text and a renewal
   only re-signs it. A held path that is not vouched is shown only as the
   deepest path above it that names such an entry, or counted. A requested
   path that is not vouched makes the request a doubt, and the writer refuses
   to send a path that neither names such an entry nor equals a path of the
   held footprint. Every surface (the prompt block, a verb's output, the status
   text, its full listing and their JSON) prints a path of any request,
   standing, ended, a third party's or a doubt, only through this rule, and
   counts the rest. A sanitiser is no vouching: the footprint grammar admits
   any printing text, a sentence or a shell command among it.
3. **Nothing private or held back is asked about.** Both records must be on
   origin's default branch, and neither they nor a path may be under embargo,
   by the checks an announcement passes. A release hold (`rel-vX.Y.Z`) cannot
   be asked about: the session cutting a release has the final say on what
   merges before its tag.
4. **A request and its answer are bounded, and the reader holds the bounds.**
   A request lapses with the hold it asks about and within 24 hours, and ends
   at a reply naming it, when its hold passes to another holder, or when its
   hold narrows off any one of its paths; an ended request is shown to no one
   and is no doubt. The
   writer keeps an honest sender's courtesies: one standing per requester and
   held record, a decline barring the same pair for an hour, at most five
   standing per requester, the decline's hour checked first and kept only for
   a decline naming a request this copy sent, all counted from this
   copy's own record of the requests it sent, never from a branch another
   pusher can append to. A reader does not rely on them, since a request can
   be written by hand and a sender id minted at will: the reader's own decline,
   one its own answer pushed, bars new requests for that held record from any
   sender for an hour; the same held record, requester's record and paths
   are shown at most once while the request shown with them stands, whatever
   the commit or sender; at most three are shown for one held record in a
   day, counted across senders. A request is marked shown only by a surface
   that printed it, and a verb that prints requests prints every one its copy
   has judged and not yet marked, whichever act fetched it, on every return
   it makes: the surface reads its copy's record once the act returns,
   whatever it returned, a refusal, a wait or a back-off included, and
   prints the requests beside what it renders there. A request line is bounded in
   bytes, reply lines are bounded in number, and both sit inside the status
   block's existing line cap, so requests cannot crowd the rules out of the
   prompt.
5. **An answer reports an act, and the reservation is the truth.** An answer
   names the request commit its holder was shown, never the newest one. A reply
   of released or narrowed is pushed only after that act reached origin, a
   narrowed only when the renewal did narrow, and a narrowing the writer
   cannot write is refused before any push; a reader shows a reply only to a
   request its own copy's record of its asks keeps, and one the reservations
   contradict as a doubt. The requester's
   own next reservation is judged on the reservation branch, never on a reply.
   A forged decline is the one reply the reservations cannot contradict; it
   can make an honest requester wait an hour for one held record, which is
   accepted as inside the good-faith scope, since it moves no hold and a
   forged reservation already blocks more. So are two more silencing levers:
   three true requests from minted ids use a held record's day of shown
   requests, and the holder's own decline bars every sender for its hour.
   So is a wider one: the reader keeps the caps it already holds on how many
   status branches and kept commits it reads, so a pusher minting enough of
   either can keep every request unread, which silences the whole channel
   but moves no hold and leaves each requester waiting out the lease as
   today.
6. **The request travels only by fetches a verb's meaning names.** No hook
   fetches for it. A reservation act keeps its own fetch of the reservations as
   it is, and reads the status branches in a second fetch after it, whose
   failure never fails or delays the act and whose judgement of what it
   brought runs inside that fetch's time bound, so one bad status branch, or
   a mass of requests written by hand, cannot cost a renewal; what the bound
   leaves unjudged is counted as not yet judged, and the next fetching act
   judges it first, in the order it was first fetched; a reserve act never asks the forge's record of pushes. The ask
   and the answer each push once to the sender's own status branch.
   Invariant 7's clauses say all of this in the changes that build it.

Brief invariant 32 states this rule; it binds itd-2612092137574573 as it is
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
- **Vouching for a held footprint because the reservation branch shows it
  under the reader's own id, or because the reader's own renewal re-signed
  it.** Rejected: the reservation branches admit any pusher's commit, and a
  renewal pushes the tip's footprint as it found it, so a forged tip under
  the reader's id would carry a sentence into its prompt labelled as its own
  footprint.
- **Showing any requested path that passes the footprint grammar and the
  sanitiser.** Rejected: the grammar admits every printing rune, spaces and
  shell metacharacters included, and a path beneath a held directory or file
  passes the overlap tests whatever it says, so a path would be free text by
  another name, the alternative above.

## Consequences

- **Easier:** two accounts on different machines settle an overlapping hold
  without a person relaying a message, and nothing beyond the shared remote is
  needed.
- **Harder:** a holder that never answers holds until its lease ends, up to 24
  hours; a request cannot shorten that. A holder sees a request only after a
  fetch, in the output of the next verb its session runs that prints
  requests (a reserve act, a loop step or receipt), whether that verb
  succeeds, waits or is refused, and whichever act of its copy fetched it, so the answer is not immediate; a session that runs no
  such verb sees it at its next prompt.
- **A run keeps an answer:** every reservation the loop and the drain make
  on their own must read the holding copy's own record of the answers it
  sent, so a narrowing or a release on a run's hold is not undone by the
  run's next resume, take-up, fresh round, a new run's start or a drain's
  hold for a judgement, however many renewals came between; after a release
  the run waits for the holder's explicit reservation.
- **Every reservation act fetches more:** one listing and one separate fetch
  of the status branches after the reservations' own; invariant 7's
  reservation clause must name it, and that a reserve act never asks the
  forge's push record.
- **A new file cannot be named before it is merged:** a requester who needs a
  file the default branch does not hold yet asks for the deepest path above it
  that the default branch holds, or for the held path itself.
- **Readers judge twice:** the writer's check and the writer's bounds are not
  trusted by a reader, since anyone who can push can write a request by hand.
- **New obligations:** write invariant 32 at planning and invariant 7's clause
  in the building change; keep every automated path free of any answer, which
  a test in the build holds.
