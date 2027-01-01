---
id: itd-2612092137574573
slug: one-account-can-ask-another-through-the
spec_id: spc-2612092149277464
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609151838312703, itd-2609091034175565]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_intents: [itd-2609151838327688, itd-2610170634394993]
related_adrs: [adr-2612092147248131, adr-2610150729333337, adr-2610031352212697, adr-38]
---

# One account can ask another, through the shared remote

## Press Release

> **An account blocked by another's reservation can ask for it, and the holder's own session answers.** One account can ask another, through the shared remote alone, to release or narrow a reservation it holds: a fixed-form request naming the held item, the requester's own item and the files they overlap on, with no free text. abcd checks the request is true before it goes out, so a request always names a hold that is live and files it really shares. The holder's session is shown the request in the output of the next reserve or loop verb it runs once any act of its copy has fetched the request, its own renewal among them, or, where it runs none first, at its next prompt or wake, and answers it itself by releasing, narrowing or declining; the answer goes back the same way and the requester's session sees it at its next fetch. Two accounts on different machines settle an overlapping hold without a person relaying a message, and nothing relies on a folder only one machine can read.
>
> Maya, an autonomous-development practitioner, runs their sessions under one account while a colleague's sessions run under another, on another computer. "One evening my session needed one file in a package my colleague's lane had reserved whole. It asked for that file, my colleague's session narrowed its hold to the files it was really changing, and my session reserved the file and carried on. Neither of us had to be there, and nobody's session could be talked into giving anything up by a message."

## Why This Matters

On 2026-12-09 a reservation one account held on a whole package, `internal/core/implement/loop`, blocked an urgent fix another account needed to make in one file there. The reservation rules refused the second account's reservation, as they should, and gave it no way to ask: the only ask was a note left in a folder that one machine shares between its accounts, which no other computer and no hosted session can read, and which itd-2609151838312703 decision 3 already ruled out as a carrier. Announcements carry no fields for a request, and the holder's agent had no way to tell a real overlap from a made-up one. Until a holder can be asked through the shared remote, an overlapping hold is settled only by a person relaying a message, or by waiting out a lease that may run 24 hours.

## Mechanism

We expect two accounts to settle an overlapping hold without a person relaying a message, because the request reaches the holder through a fetch its own reservation acts and renewals already make and is shown in the output of the next verb its session runs that prints requests, and a request that abcd has proved true and that carries no free text is something an agent can decide on by itself, safely. This would be shown wrong if, in the first two weeks of two-account work after the change ships, a hold whose holder renewed it during a request's life is settled by a person relaying a message instead of an answer, or if more than half of the requests that reach a renewing holder lapse unanswered.

## Scope Conditions

- Holds for participants who can push to the shared remote and hold or seek reservations of issues and intents: people with write access and the hosted sessions they start. A release hold is never asked about. <!-- cond: cond-2612092149276006 -->
- Holds for a holder whose hold is renewed (a build, a drain lane, or a person's renewals) or whose session runs a reservation act or reads its status: such a holder sees a request in the output of the next verb that prints requests (`abcd reserve`, `abcd implement step` or `abcd implement receipt`) its session runs after any act of its copy fetched it, a silent act's fetch (a resume, a heartbeat's or a load gate's renewal) included, so within half its lease while its session runs those verbs; a holder whose session runs none of them sees it at its next prompt or wake after that fetch, and a request whose life ends first is never shown. A hold never renewed and never read is bounded by its own lease alone, at most 24 hours. <!-- cond: cond-2612092149279281 -->
- Holds for accounts acting in good faith: a request and its answer coordinate and are no access control. Anyone who can push can write one by hand, so a reader judges each one again on its own view and shows what fails as a doubt. <!-- cond: cond-2612092149277659 -->
- Holds while the requester's item, the held item and the paths they share may be public for ever: both records are on the default branch, and each path a request may carry is a path of the hold's own footprint or an entry of origin's default branch as fetched, and a reader shows a path only when it is such an entry or a path its own caller named to a reservation act it pushed, so a request shows nothing that is not already public or the reader's own; status branches are never deleted. <!-- cond: cond-2612092149272234 -->
- Holds for senders shown as claimed: a holder id names no account the forge's record of pushes could be matched against (itd-2609151838312703 C17). <!-- cond: cond-2612092149279272 -->
- Holds for copies on a release that reads the two new kinds; an older copy shows each request or reply as a doubtful commit on its sender's branch and reads the rest. <!-- cond: cond-2612092149274745 -->

## Acceptance Criteria

- **C1, a true request is sent.** **Given** an account whose reservation of iss-Y with the footprint `internal/core/implement/loop/drain.go` backs off over another account's live reservation of itd-X, which holds the directory `internal/core/implement/loop`, and both records on origin's default branch, **when** its session runs `abcd reserve iss-Y --ask itd-X --footprint internal/core/implement/loop/drain.go`, **then** one commit that changes no file lands on the requester's own status branch, of kind `release-request`, naming itd-X, iss-Y, the hold's holder id and the path, standing until the hold's expiry as fetched (at least ten minutes, at most 24 hours), and the requester is told what went out and until when.
- **C2, an untrue request is refused.** **Given** a request whose hold is released, lapsed, unreadable, the requester's own or held under a username rather than a holder id, whose path the hold does not share, whose path is neither a path of the hold's footprint nor an entry of origin's default branch (a sentence or a command written beneath a held directory or file, or a file not merged yet), whose reservation the requester could make without it, or that would back off over another hold too (judged at the requester's current footprint with the asked paths added), **when** the session asks, **then** abcd refuses with exit 2, naming the check that failed, and pushes nothing.
- **C3, nothing private or held back is asked about.** **Given** a held item or a requester's item not on origin's default branch, a record or path the embargo store on this machine holds, or a release hold `rel-vX.Y.Z`, **when** the session asks, **then** abcd refuses before any push, as an announcement is refused, and says why.
- **C4, the holder's session is shown the request once, as data.** **Given** a standing request addressed to a holder, **when** any act of the holder's copy (its own reserve act, the implement loop's renewal at half the lease, or a silent act such as a resume or a load gate's renewal) has fetched it, **then** the output of the next verb that prints requests (`abcd reserve`, `abcd implement step` or `abcd implement receipt`) the holder's session runs, whether that verb succeeds, waits or is refused, or, where none runs first, the prompt block at the holder's next prompt or wake, shows one line rendered from the fields, naming the held record and its expiry, the requester's item, for each requested path the held path it falls under and the requested path itself, each only where it names an entry of origin's default branch or a path the holder's own caller named to a reservation act it pushed (never one a renewal, a resume, a new run's start or a drain's hold only carried forward from a fetched tip) (a held path otherwise shown as the deepest path above it that names such an entry, or counted), the three answers naming the request's commit and the line that a request grants nothing and the choice is the holder's; the line is shown once, and marked shown only once printed.
- **C5, no hook fetches for it.** **Given** a shared remote that does not answer, **when** a prompt is submitted, **then** the prompt hook returns within its one-second budget, touches no network, and shows requests from the last completed fetch with its age.
- **C6, a release answers it.** **Given** a standing request to a holder, **when** the holder's session runs `abcd reserve itd-X --answer iss-Y --request <the request's commit> --release` from the copy holding the reservation, **then** the release tombstone reaches origin first and a `release-reply` of `released` naming the request follows on the holder's own status branch; when the release is refused or fails, no reply is pushed.
- **C7, a narrowing answers it.** **Given** a standing request for `internal/core/implement/loop/drain.go` over a hold on `internal/core/implement/loop`, **when** the holder's session renews with `--answer iss-Y --request <the request's commit>` and a footprint naming files inside the held directory and not that file, **then** the narrowing renewal reaches origin and a reply of `narrowed` follows; a footprint that shares a requested path or reaches outside the held one, or a narrowing too long to write, is refused, naming why, and nothing is pushed; a reply of `narrowed` follows only a renewal that narrowed. When the hold is a run's or a drain's, no reservation the loop or the drain makes on its own (a resume, a drive's take-up, a lane leaving its landing for a fresh round, a new run's start, a drain's hold for a judgement) reserves the requested file again, however many renewals came between, from whichever worktree the answer was made and whichever of two narrowing answers is the newer, nor takes back a path the run's own landing narrowing dropped; a lane's own widening to a file within a requested directory, judged for overlap, is held from then on and the rest of that directory stays given up, while one to the requested path itself or a path containing it ends the answer's effect; after a `--release` answer neither the run, a new run, a drain nor a bundle it forms reserves or carries the record again until the holder's explicit reservation.
- **C8, a decline answers it.** **Given** a standing request, **when** the holder's session runs `abcd reserve itd-X --answer iss-Y --request <the request's commit> --decline`, **then** a reply of `declined` is pushed, the hold is unchanged, and the same requester's new request for itd-X within an hour of the reply's first fetch is refused, naming when it may ask again.
- **C9, nothing answers on its own.** **Given** a standing request to a hold that a build or drain lane holds, **when** the implement loop renews, validates or lands, a drain moves, or any hook runs, **then** the hold's footprint and expiry change only as they would with no request, and no reply is pushed.
- **C10, a forged request reaches nobody as a request.** **Given** a `release-request` written by hand that names a path the hold never shared, a path beneath a held directory or file that names no entry of origin's default branch, a path that equals the footprint of a hold written by hand under the holder's id, an `Abcd-Holder` that is not the holder of the hold's tip standing when it was sent, a sender that is not its branch's owner or not a holder id, or text outside its trailers, **when** the holder's checkout reads it, **then** it is not shown by its fields, only counted as a doubt on its branch, and every other announcement is still read; one naming a hold that is not live has ended (C14) and is not shown either; and no surface, `abcd status --list` and its JSON included, prints a path of any request, ended or a third party's, that names no entry of origin's default branch (looked up by its literal path) or a path the reader's own caller named to a reservation act it pushed.
- **C11, a reply is checked against the reservations.** **Given** a reply of `released` while the hold is still live, of `narrowed` while the footprint still shares a requested path, or from a sender other than the hold's holder, **when** the requester's checkout reads it, **then** it is shown as doubtful with the reason, and the requester's next reservation is judged on the reservation branch alone.
- **C12, the requester sees the answer.** **Given** a reply to its request, **when** the requester's next reserve act or `abcd status` has fetched it, **then** its prompt block shows the reply once, only when it answers a request its own copy sent, and a retried reservation that still backs off over the hold names the newest reply to that request, or that no reply has come and when the request lapses.
- **C13, requests are bounded.** **Given** a requester with a standing request for itd-X, **when** it asks for itd-X again, **then** nothing is sent and the standing request is reported, counted from the requests its own copy sent; within an hour of a `declined` reply the ask backs off first, and after it a new request is sent; a sixth standing request from one requester is refused, ended requests counting toward neither rule; and a holder's block shows at most three requests one by one, then a count and the command that lists them. **Given** requests written by hand past the writer, **when** the holder's checkout reads them, **then** its own decline bars new requests for that held record for an hour from any sender, the same held record, requester's item and paths are shown at most once while the request shown with them stands, at most three are shown for one held record a day across senders, and the request and reply lines stay inside the block's existing line cap and a fixed byte bound, so the rules still reach the prompt.
- **C14, a request ends with its hold or its answer.** **Given** a standing request, **when** its expiry passes, a reply naming it is read, the hold is released, lapses, passes to another holder after the request named its holder, or is narrowed off any one of the requested paths, or its record is finished on origin's default branch, **then** no checkout shows it as standing, and none counts it as a doubt, a checkout that first reads it only after the end included.
- **C15, it works across machines with nothing shared but the remote.** **Given** two clones with different homes and holder ids that share only one bare remote, **when** the first asks, the second renews and answers, and the first retries, **then** each step behaves as C1, C4, C7 and C12 say, and no file outside each clone and its own home is read.
- **C16, announce does not send them.** **Given** a session, **when** it runs `abcd announce release-request itd-X` or `abcd announce release-reply itd-X`, **then** abcd refuses, naming `abcd reserve` as the verb that sends them, and pushes nothing.

## Decomposition

Hand-run four-piece table, 2026-12-09, with the technical facilitator on auto.

| Part | Type | Home | Verdict |
| --- | --- | --- | --- |
| Asking a holder to release or narrow, showing the request to the holder, answering it, and showing the answer to the requester (C1 to C16) | capability | this intent | file here |
| A request asks and never takes: only the holder's own act gives a hold up, a request is judged true before it is sent and again before it is shown, nothing private, embargoed or a release hold is asked about, and requests are bounded | trust rule | [adr-2612092147248131](../../decisions/adrs/2612092147248131-a-request-to-release-a-hold-asks-and.md) and brief invariant 32, written at planning | minted |
| A reservation act's fetch reads the status branches too | trust rule | brief invariant 7 and [adr-38](../../decisions/adrs/0038-implicit-checks-are-disk-only.md) as they stand, with the reservation clause naming the listing and fetch in the building change | clause at build |
| A message from a peer informs and never authorises | stance | already held: itd-2609151838312703 decision 4 | cite, no new record |
| The two kinds, their trailers, the reserve forms, the intake and the lines | plumbing | brief `37-reserve.md`, `38-announce.md` and `39-status.md`, at the spec's steps | spec |

Verdict: SPLIT, the trust rule to an ADR and an invariant. Typed links: `builds_on` itd-2609151838312703 (the status branches and announcements) and itd-2609091034175565 (reservations). No reversal is flagged: the ADR keeps adr-2610150729333337 and adr-2610031352212697 as they stand, and the point of decision 14 of itd-2609151838312703 stands, no hook fetching and invariant 7 unbroken, while its list of the commands that fetch the status branches widens to every reservation act and the loop's renewals.

## Decisions

1. The product thinker's, on 2026-12-09 (dcn-2612092138003656, dcn-2612092140128267): the request is planned as its own intent, and built as soon as it is ready and its footprint is free; the overlap of that day was settled by a person, outside this intent.
2. The technical facilitator's, on auto (dcn-2612092146248066): the request and its answer are two new announcement kinds on the status branches, `release-request` and `release-reply`, not a record family or namespace of their own, since the kinds reuse the per-writer branch, the push hook's row, the ruleset, the validator, the intake and the prompt block.
3. On auto (dcn-2612092146442945): asking and answering are forms of `abcd reserve`, so the request is judged on the reservation view and a reply is pushed only after the act it reports.
4. On auto (dcn-2612092146517350): what makes a request true, checked before it is sent.
5. On auto (dcn-2612092146519361): only verbs whose meaning is a fetch bring requests in; every reserve act and the implement loop's renewal read the status branches with the reservations, and the prompt hook stays disk-only.
6. On auto (dcn-2612092146594297): a request's life, the one-per-pair rule, the decline's hour, the five-request cap and the block's three lines.
7. On auto (dcn-2612092147109684): a reader judges a request again and shows paths in the holder's own words; a reply the reservations contradict is a doubt.
8. On auto (dcn-2612092147104597): only the holder's own act answers, and nothing automated answers or releases.
9. On auto (dcn-2612092147201738): the names of the kinds, trailers and flags, and the version skew accepted.
10. On auto (dcn-2612092147200213): the requester learns the answer at its own next fetch; nothing schedules a wake for it.
11. On auto, folding a security review of the plan (dcn-2612092232096680): a requested path is shown only as the holder's own footprint path it falls under, and itself only when it names an entry of origin's default branch; anything else is a doubt, and the writer refuses it.
12. On auto (dcn-2612092232227840): request and reply lines are bounded in bytes and number inside the status block's existing line cap.
13. On auto (dcn-2612092232228882): the reader holds its own bars: its own decline, a dedupe by held record, item and paths, and a cap per held record across senders.
14. On auto (dcn-2612092232363190): a forged decline is accepted inside the good-faith scope.
15. On auto (dcn-2612092232372296): an answer names the request commit it was shown, and a rerun after its act finds it.
16. On auto (dcn-2612092232374585): a reservation act reads the status branches in a separate fetch whose failure never fails it, and never asks the forge's record of pushes.
17. On auto, folding a code review of the plan (dcn-2612092244505546): one rule for when a request ends, by a reply naming it or by its hold ending or narrowing; an ended request is no doubt; the answer's rerun finds the request by its commit; the decline's hour is checked first.
18. On auto (dcn-2612092244512456): a narrowing answer on a run's hold outlasts the run's resume, read from the copy's own answers ledger.
19. On auto (dcn-2612092245173359): the act whose fetch brought a request shows it in its own output, under the prompt block's shown-once marker (replaced by decision 25, then 36).
20. On auto (dcn-2612092245187936): a requester is judged at the footprint it holds now with the asked paths added.
21. On auto (dcn-2612092245197619): only a hold under a holder id is asked about, and no request or reply carries a login.
22. On auto, folding a second security review of the plan (dcn-2612092344327879): a held-footprint path is vouched only as a default-branch entry or a path this copy's own reservation act pushed, never because the reservation branch shows it (its own-push clause replaced by decision 35).
23. On auto (dcn-2612092345122483): every surface prints a path of any request, ended and third parties' included, only through the vouched-path rule.
24. On auto, folding a second code review (dcn-2612092345259291, replacing decision 18's time test): an answer governs every loop re-reservation of its record, read from the holding worktree's answers ledger, with the footprint the answer pushed standing in; a release answer stops the loop reserving the record again on its own (extended by decision 37).
25. On auto (dcn-2612092345260026, replacing decision 19's mark at fetch): the act returns the request line and marks nothing; only a verb that printed it marks it shown, and the rest leave it for the prompt block (replaced in part by decision 36).
26. On auto (dcn-2612092345391183): a narrowing too long to write is refused before any push, and `narrowed` is replied only when the renewal narrowed.
27. On auto (dcn-2612092345409664): one dedupe rule, at most once while the request shown stands.
28. On auto (dcn-2612092345419651): a take-over is told from a doubt by the holder of the tip standing when the request was sent, kept at intake; the spec's doubt list is the rule.
29. On auto (dcn-2612092345424261): a request ends when its hold stops sharing any one requested path.
30. On auto (dcn-2612092345551373): the answers ledger is built with the reader, the asks ledger with the ask.
31. On auto (dcn-2612092345555038): a rerun after a failed reply push sends the reply alone.
32. On auto (dcn-2612092345560194): invariant 7's status-branch clause names the ask's and the answer's pushes.
33. On auto (dcn-2612092345581800): a request's or reply's sender is a holder id, read only from a branch named by one.
34. On auto (dcn-2612092345594424): the writer's bounds count only this copy's own asks, and two more silencing levers are accepted.
35. On auto, folding a third security review and a third code review (dcn-2612100041063588, replacing decision 22's own-push clause): the own-push record gains a path only when this copy's own caller named it to a fresh reservation, a widening or an answer's narrowing; a renewal or a resume adds nothing.
36. On auto (dcn-2612100041321688, replacing decision 25's act-carries-the-line rule): a printing verb prints every judged, unmarked request in its tier, whichever act fetched it (its carrier replaced by decision 43).
37. On auto (dcn-2612100041324758): the answers ledger governs all five reservations the loop and the drain make on their own; a release answer ends only at the holder's explicit reservation; the stand-in footprint passes through the run's own landing narrowing; the newest entry governs (its stand-in clause replaced by decision 42).
38. On auto (dcn-2612100041331808): a reply is shown, and a back-off names one, only for a request in this copy's asks ledger.
39. On auto (dcn-2612100041346071): a default-branch entry is looked up by its literal path, never as a pattern.
40. On auto (dcn-2612100041345392): the tip standing when a request was sent is found over the window from its sent time to its first fetch, so a clock running behind reads no honest request as a doubt.
41. On auto (dcn-2612100041359384): step 4 needs step 3, a narrowing kept whole exits 3, a step's opening ends a narrowed entry, C15 names C7, and the decline-bar gap covers any copy outside the answering worktree.
42. On auto, folding a fourth security review and a fourth code review (dcn-2612100147531442, replacing decision 37's stand-in clause): the stand-in footprint's later paths come from the own-push record, never a tip, and a run's start and a drain's judgement hold name only what their caller read from the record or the stand-in.
43. On auto (dcn-2612100148096355, replacing decision 36's step-result carrier): a printing verb's surface reads the tier on every return, a refusal, a wait or a back-off included, prints the lines beside what it renders, then marks them.
44. On auto (dcn-2612100148107321): an answers-ledger entry ends only by a write this copy's own act makes into the ledger, the reserve verb's fresh reservation or a widening naming a requested path again, never by what a tip shows.
45. On auto (dcn-2612100148112547): the ask's decline hour counts only a decline to one of its own asks, the intake's caps are an accepted silencing lever, the entry lookup reads the default branch alone, and step 6 gains the widening, forged-tip and positive own-push cases.
46. On auto, folding a fifth code review and a fifth security review (dcn-2612100240097712): under a narrowed answer the stand-in also replaces the run record's widened paths; a live tip is taken as a run's or a drain's hold only when this copy wrote it and it names nothing beyond the stand-in, and none under a release answer; the intake's judgement runs inside the status fetch's bound; the explicit-reservation cases move to the surface package; and a file only `HEAD` holds is vouched by neither test.
47. On auto, folding a sixth code review and a sixth security review (dcn-2612100309175131): `widenOnto` moves no widened path a standing entry gave up; a widening ends a narrowed entry when an added path shares a path with a requested one; the explicit reservation writes the end when claim reports it taken over too; the drain's kept judgement hold and a hold handed to a run's start stand only on `ownHold`'s terms; and requests the intake's bound holds back are counted as not yet judged and judged first by the next fetching act.
48. On auto, folding a seventh combined review (dcn-2612100343483752, replacing the within half of decision 47's sharing rule): a lane's widening to a path within a requested path leaves the narrowed entry standing and grows the stand-in by that path alone, one equal to or containing a requested path ends it; a forming bundle's kept holds and a member's hold handed to a bundle's start stand only on `ownHold`'s terms, none under a release answer; and the given-up-path and intake-order cases gain the assertions that tell a wrong build apart.

## SOTA

Read on 2026-12-09 from the primary sources named.

- **The lease break.** In SMB2 and SMB3 a server breaking a lease sends the holder a lease break notification, and the holder answers with a lease state that is a subset of the one the notification offers ([MS-SMB2] § 2.2.23.2 Lease Break Notification, § 2.2.24.2 Lease Break Acknowledgment). In NFSv4.1 the server recalls a delegation and the client returns it (RFC 8881 § 20.2 CB_RECALL, § 18.6 DELEGRETURN). Adopted: the holder chooses its own narrower hold, or returns it. Not adopted: both servers can revoke a holder that does not answer, and abcd has no server; the lease is the bound instead.
- **The lease as the bound on an unresponsive holder** (Gray and Cheriton, SOSP 1989): a holder that does not renew loses the grant when its term ends. Reservations already work this way; a request does not shorten it.
- **Forced unlock** (the Git LFS locking API): a user deletes another user's lock only with `force`, and the API has no way to ask the owner. Not adopted: abcd keeps release to the holder and asks instead.
- **Peer text reaching an agent** (CaMeL, arXiv 2503.18813; design patterns for securing agents, arXiv 2506.08837; both read for [the session-messages note](../../research/notes/2026-10-14-session-messages-across-accounts.md)): keep untrusted text from reaching an agent as free text. Adopted: fixed fields, judged against the reader's own view, shown in the holder's own words.
- **Per-writer namespaces on a shared git remote** (Radicle, the peer-to-peer forge [the forge-sync note](../../research/notes/2026-08-19-issue-ledger-forge-sync-sota.md) names; the note does not read its collaborative objects, so this is an analogy, not a reading): each account writes only its own branch, which the status branches already do.

Path 2: native, on the status branches and the reservation view already on the remote; no dependency.

## Prior Art

- [itd-2609151838312703](../shipped/itd-2609151838312703-sessions-announce-what-they-are-doing.md): the status branches, announcements, the prompt block and decision 14 on fetches.
- [itd-2609091034175565](../shipped/itd-2609091034175565-nothing-tells-an-agent-that-a-record-it.md): reservations, their footprints, overlap and lease.
- [itd-2609151838327688](../drafts/itd-2609151838327688-an-opt-in-adapter-to-a-local-message.md): the draft faster carrier, which would deliver a request sooner where it applies.
- [itd-2610170634394993](itd-2610170634394993-several-headless-agents-work-one.md): coordination between headless agents, whose invariant 25 a request's bounded life keeps.
- iss-2611060809264429: the exit code of a release refused over another holder, which the release answer meets and does not change.

## Open Questions

_None recorded yet._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: we expect two accounts to settle an overlapping hold without a person relaying a message, because a request proved true and carrying no free text reaches the holder through the fetch its renewal already makes; shown wrong if in the first two weeks of two-account work a renewing holder's overlap is still settled by a relayed message, or most requests that reach a renewing holder lapse unanswered
