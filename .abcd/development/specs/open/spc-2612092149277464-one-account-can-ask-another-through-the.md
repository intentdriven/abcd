---
id: spc-2612092149277464
slug: one-account-can-ask-another-through-the
intent: itd-2612092137574573
origin: researcher-authored
production_mode: hand-written
---
# one-account-can-ask-another-through-the

## Summary

The design record for itd-2612092137574573: an account blocked by another's
reservation asks the holder, through the shared remote alone, to release or
narrow it; the holder's own session answers; the answer goes back the same way.
The trust rule is adr-2612092147248131 and brief invariant 32: a request asks
and never takes.

### Approach

- **Carrier (dcn-2612092146248066).** Two new announcement kinds on the status
  branches, each an empty-tree commit on its sender's own
  `abcd/status/<holder id>` branch, written and pushed by the announcement's
  writer (`internal/core/claim/announce.go`), with its lost-race retry, its
  read-back and its pre-push and ruleset protection unchanged
  (adr-2610150729333337). The pre-push hook needs no change: both kinds change
  no file.
  - `release-request`, on the requester's branch. Trailers: `Abcd-Announcement:
    release-request`, `Abcd-Item` (the held record), `Abcd-For` (the
    requester's own record), `Abcd-Holder` (the hold's holder id as fetched; never a username, dcn-2612092245197619),
    one `Abcd-Footprint` per path (one to sixteen), `Abcd-Sender`, `Abcd-Copy`,
    `Abcd-Sent-At`, `Abcd-Expires-At`, `Assisted-by: abcd:<version>`.
  - `release-reply`, on the holder's branch. Trailers: `Abcd-Announcement:
    release-reply`, `Abcd-Item` (the held record), `Abcd-For`, `Abcd-To` (the
    requester's holder id), `Abcd-Answer` (`released`, `narrowed` or
    `declined`), `Abcd-Request` (the request commit's full object name), and the
    sender, copy, times and attribution as above.
  - The family's key list becomes per kind: the five existing kinds keep exactly
    today's keys, and each new kind admits exactly its own. Nothing outside the
    trailers is admitted, as today. The subject stays `abcd announcement: <kind>
    <item>`. A footprint path has no length limit of its own, so the 4096-byte
    message cap is what bounds a request: one whose message would pass it is
    refused before any push, and sixteen paths of ordinary length fit.
    `Abcd-Holder` and `Abcd-To` are admitted by `validHolderID` alone, never
    by `validHolder`, so no request or reply carries a login.
  - `abcd announce` keeps its five kinds and refuses the two new ones, naming
    `abcd reserve` (C16). `AnnouncementKinds` stays the verb's list; the reader
    admits the five and the two.
- **Surface (dcn-2612092146442945, dcn-2612092147201738).** Two forms of `abcd
  reserve`:
  - Ask: `abcd reserve <own item> --ask <held item> --footprint <path>...`.
    Refused with `--release`, `--take-over`, `--answer` or a release subject;
    `--lease` is refused (the life is derived, below).
  - Answer: `abcd reserve <held item> --answer <requester's item> --request
    <request commit>` with exactly one of `--release` (the release, then the
    reply `released`), `--footprint <path>...` (a narrowing renewal, then the
    reply `narrowed`) or `--decline` (the reply `declined` alone). `--request`
    takes the full object name of the request commit the prompt line showed,
    and the line's commands print it (dcn-2612092232372296). `--decline`
    without `--answer`, and `--answer` without `--request`, are refused.
  - Exit 0 when sent; 2 on every refusal (a false request, a form error, not
    public, embargo); 3 when the ask or the answer backs off (the hold changed
    under it between the fetch and the push, or the decline's hour stands).
  - JSON: the ask carries `kind`, `item`, `for`, `holder`, `footprint`,
    `sent_at`, `expires_at`, `commit`, `attempts`, `standing` (true when an
    earlier request stood and nothing was sent); the answer carries the
    reservation act's own document with `reply` (the reply's commit, answer and
    times) beside it.
- **Fetch (dcn-2612092146519361, dcn-2612092232374585).** Every `claim.Reserve`
  act keeps its own fetch of the reservations and origin's default branch
  exactly as today, and only once that fetch has landed lists the status
  branches and fetches them in a second, separate fetch, by the same listing
  and per-branch refspecs `fetchStatus` uses, under its own time bound; the
  implement loop's renewals reach it through `claim.Reserve`. The act is
  judged on the reservation view its own fetch brought, never on a view the
  status fetch waited for. A status listing or fetch that fails or runs out
  of time never refuses or delays the reservation act past that bound: it is
  kept as the status namespace's unread note (`noteFetchFailure`), the act
  goes on, and its output says the status was not read. No reserve act asks
  the forge's record of pushes (`FetchStatus`'s `PusherLookup`, the forge
  activity read): it reads the status branches by git alone, as
  `fetchStatus` does. The prompt hook stays disk-only (`PromptNotes`).
  The act whose status fetch brought a request addressed to the reader, a
  reserve act or the implement loop verb whose renewal made it, prints the
  request's line in its own output, rendered and bounded as the prompt block
  renders it (Lines, below), and marks it shown, so the prompt block does not
  show it again (dcn-2612092245173359): that output is what a session in
  mid-turn reads, and it takes no prompt while its turn runs.
  Invariant 7's reservation clause, written in step 2, names the listing, the
  second fetch, and that a reserve act never asks the forge's push record.
- **What makes a request true (dcn-2612092146517350, dcn-2612092245187936).** Judged after the
  act's fetch, in this order, each failure refused with exit 2 naming the
  check and nothing pushed: the held item is a reservable record and not a
  release subject; its reservation is present, readable, not released, live by
  its effective expiry, not finished on origin's default branch, and held by
  none of the requester's own ids (`Self.Owns`), under a holder id and not a
  username (a copy that old cannot read a request, dcn-2612092245197619); the
  held item and the
  requester's item are on origin's default branch (the not-public reader
  `NotPublicError` uses); the embargo check over the whole message passes; the
  paths number one to sixteen and each passes the footprint grammar; each path
  is shared with the held footprint by `sharedPath` and is not a generated file
  the default branch declares; each path either equals a path of the held
  footprint or names an entry (a file or a directory) of origin's default
  branch as the act's fetch just brought it, the *vouched-path test*
  (dcn-2612092232096680), so a sentence or a command written beneath a held directory or
  a held file is refused, and a file not yet on the default branch is refused
  naming the deepest path above it that passes, which the requester may ask
  for instead; a default branch the fetch could not read refuses the request;
  and either every path lies `within` the requester's own live reservation of
  its item, or `crowding`, run as a dry judgement on the requester's
  reservation of its item at the footprint it holds now (none when it holds
  none) with exactly those paths added, backs off over the held record and over
  no other. So a run holding its record on one step's packages and blocked at a
  later step's widening may ask, and a requester that later reserves the free
  files of its record keeps its request true.
- **When a request ends (dcn-2612092244505546).** One rule, for the writer's
  bounds and for every reader's lines alike. A request *stands* from when it is
  sent until it ends, and it ends at the first of: its own expiry; a reply
  naming its commit, read from the status branch of the held hold's holder; or
  its hold, as last fetched, released, lapsed past its effective expiry,
  finished on the default branch, under another holder, or rewritten after the
  request was sent so that it no longer shares a requested path (narrowed).
  A request whose requester-side judgement (above) no longer holds on a later
  view has ended too. An ended request is never a doubt and never shown; `abcd
  status --list` lists it as ended, with the reason. A forged reply can end a
  request early, which moves no hold and sits with the forged decline below.
- **Bounds (dcn-2612092146594297).** Expiry is the hold's effective expiry as
  fetched less the time sent, clamped to ten minutes and 24 hours. The writer
  checks, in this order, after its fetch: a `declined` reply to the same
  requester and held item first fetched under an hour ago backs off (exit 3)
  naming when it may ask again (the declined request ended at its reply, so
  after the hour a new ask is sent); then one request per requester and held
  item: a standing one (read from the requester's own status branch as just
  fetched, as `UnlessLive` reads it) is reported and nothing is sent; then five
  standing requests per requester: a sixth is refused. Ended requests count
  toward neither. The reply
  stands 24 hours. These are the writer's bounds, a courtesy an honest sender
  keeps; a reader does not rely on them and holds its own (below,
  dcn-2612092232228882). A `declined` reply is claimed like every reply, so a forged one
  can make an honest requester's writer wait out the hour for that one held
  record; this is accepted inside the good-faith scope (cond-2612092149277659),
  since it changes no hold and a forged reservation already blocks more, and
  the writer's back-off names the reply as claimed (dcn-2612092232363190).
- **Reader (dcn-2612092147109684, dcn-2612092232096680, dcn-2612092232228882,
  dcn-2612092244505546).** The intake
  (`status.go`, `status_index.go`) keeps the validated fields of both kinds as
  it keeps an announcement's, by commit, with the first-fetch time, and, for
  each requested path, whether it passes the vouched-path test against the
  default branch that same fetch brought; every later fetch judges it again,
  so the prompt hook starts no git process for it. On read, against the
  reservations as last fetched:
  - A request is *addressed to the reader* when `Abcd-Holder` is one of the
    reader's ids. A request that has ended (above) is never shown and is no
    doubt. A standing request addressed to the reader is shown only when the
    writer's checks above hold on the reader's view (the requester side judged
    on the requester's reservation as the reader last fetched it), every path
    passes the vouched-path test, and its sender is its branch's owner;
    otherwise it is counted as a doubt on its branch and never shown by its
    fields. A doubt is thus only a failure no end explains: a path not vouched
    for, a sender not its branch's owner, text outside the trailers, a record
    not public or under embargo, a path the hold's tip written before the
    request was sent never shared, or an `Abcd-Holder` that named no holder of
    a live hold of the held record when the request was first fetched.
  - What a shown request names of its paths is only what the reader can vouch
    for: for each path, the holder's own footprint path it falls under, in the
    footprint's spelling, and the requested path itself only when it names an
    entry of origin's default branch as last fetched (text that passed review
    to reach it). A requested path that does neither makes the whole request a
    doubt; the reader never shows it, sanitised or not, since the footprint
    grammar already admits any printing text and `termsafe.Sanitize` adds
    nothing to it.
  - The reader holds its own bars, never the writer's: a `declined` reply this
    copy's own answer act pushed (kept in the answers ledger, Answers below,
    so a reply written onto the reader's branch by another pusher bars
    nothing) bars showing any new request for that held
    record, from any sender, for one hour from the reply's push; requests are
    deduplicated by held record, requester's item and the sorted set of paths,
    not by commit, so the same ask in a new commit, from the same or another
    sender, is not shown again while the one shown stands; and at most three
    requests are shown for one held record in any 24 hours, counted across
    every sender. What a bar holds back is listed by `abcd status --list` and
    counted, never shown one by one.
  - A reply is shown to the requester it names (`Abcd-To` one of the reader's
    ids, `Abcd-Request` a request the reader's own branch holds); it is doubtful,
    with the reason, when its sender is not the held reservation's holder (its
    live holder, or the holder its newest tombstone names), when it says
    `released` over a hold still live, or `narrowed` over a live footprint still
    sharing a requested path.
  - Third parties' requests and replies are listed by `abcd status --list` and
    in its JSON as data, and never reach anyone else's prompt block.
- **Lines (dcn-2612092232227840).** The prompt block shows, before the newest
  announcement per item: each request addressed to the reader, at most three
  one by one; each reply addressed to the reader, at most two one by one; then
  one line counting the requests and replies not shown, with `abcd status
  --list`; and, once, the reader's own standing request with when it lapses and
  that retrying the reservation reads the answer (dcn-2612092147200213). Every
  one of these lines is one of the block's existing `maxNoteLines` (ten), never
  in addition to them. A request line names the requester (claimed), the held
  record and its expiry, the requester's item, the paths as the reader vouches
  for them (above), the three answers as commands carrying `--request <the
  request's commit>`, and ends with the line that a request grants nothing and
  the choice is the holder's. The same line is what the act whose fetch
  brought the request prints (Fetch, above), under the same shown-once
  marker. A request line is at most 768 bytes: its paths
  are shown whole, in order, while the line stays inside that bound, and the
  rest are counted on it (`and N more paths`); a reply line, of closed fields
  only, is at most 256 bytes. So the request and reply lines take at most 2,816
  bytes of the block, whatever is pushed. Each is shown once, kept by the
  reader's dedupe key (above). A reservation act that backs off over a hold
  the requester asked about adds one line naming the newest reply, or that
  none has come and when the request lapses.
- **Answers (dcn-2612092147104597, dcn-2612092232372296,
  dcn-2612092244505546, dcn-2612092244512456).** The answer act fetches as
  every reserve act does, then finds the request the `--request` commit names,
  by that commit and never by standing: a kept request for the held record
  from the named requester's item, addressed to one of the reader's ids, with
  no reply of the reader's naming it, and either standing or ended only by the
  reader's own act, as the hold's newest tombstone or tip shows (the hold
  released by one of the reader's ids, or narrowed off the requested paths,
  after the request was sent). Anything else is a refusal
  (exit 2) naming what was looked for; a newer request from any sender takes
  nothing from the one named. `--release` runs the release rows unchanged
  (this copy only, as today; another copy's hold refuses as today,
  iss-2611060809264429), and only once the tombstone reached origin is the
  reply pushed. `--footprint` runs the renewal rows with the footprint given,
  refused (exit 2, naming the path) unless every path lies `within` the held
  footprint and none shares a path of the named request by `sharedPath`; the
  reply follows the renewal's push. `--decline` pushes the reply alone. Every
  reply the act pushes is kept, with its answer, record, requested paths and
  time, in the copy's *answers ledger* in the local tier beside the shown
  ledger, which the reader's decline bar and a run's resume (below) read. A
  reply push that fails after the act succeeded is reported as the act done
  and the reply not sent, with the reason, exit 2; running the same answer
  again finds the same request (ended by the reader's own act, not yet replied
  to) and sends the reply without repeating the act (the act's own
  idempotence: a released tip is reported released, a renewal of the same
  footprint renews).
- **Nothing answers on its own.** No caller but the answer form constructs a
  reply; the implement loop, the drain, build, land and the hooks call no
  answer path, and a renewal with a request standing builds the same message
  it builds without one.
- **A narrowing outlasts a run's resume (dcn-2612092244512456).** A run's
  resume (`reserveAgain` in `internal/core/implement/loop/reservation.go`, at
  `abcd build` and a drive's take-up) today widens a live tip that does not
  cover the step's packages (`widenReservation`), which would undo a narrowing
  answer. So a resume whose live tip is narrower than the step's packages, with
  a `narrowed` reply for that record in this copy's answers ledger since that
  tip was written, renews the tip as it stands, as it does an issue lane's
  landing narrowing, and leaves the requested paths out of the footprint it
  carries on; a later lane that needs one of them widens by the ordinary
  widening, which backs off over the requester's hold as over any other. A
  `narrowed` reply another pusher wrote onto the holder's branch is not in the
  ledger and changes no resume.

### How each criterion is met

C1 and C2: step 3. C3: step 3 (not public, embargo, release subject). C4: steps
2, 4 and 6. C5: step 4 (the hook path stays `PromptNotes`, held by the existing
deadline tests and one new one). C6, C7 and C8: step 5, and C7's resume: step 6. C9: step 6. C10, C11 and
C14: step 4. C12: steps 4 and 5. C13: steps 3 and 4. C15: step 6. C16: step 1.

## Footprint

- packages: internal/core/claim/announce.go, internal/core/claim/message.go, internal/core/claim/request.go, internal/core/claim/request_judge.go, internal/core/claim/request_answer.go, internal/core/claim/remote.go, internal/core/claim/crowd.go, internal/core/claim/status.go, internal/core/claim/status_index.go, internal/core/claim/status_notes.go, internal/surface/cli/announce.go, internal/surface/cli/reserve.go, internal/surface/cli/status.go, internal/core/implement/loop/reservation.go, commands/reserve.md, commands/announce.md, commands/status.md, docs/reference/cli/commands.md, docs/reference/cli/commands/reserve.json, .abcd/development/brief/04-surfaces/37-reserve.md, .abcd/development/brief/04-surfaces/38-announce.md, .abcd/development/brief/04-surfaces/39-status.md, .abcd/development/brief/02-constraints/03-invariants.md
- tests: internal/core/claim/request_test.go, internal/core/claim/request_fetch_test.go, internal/core/claim/request_ask_test.go, internal/core/claim/request_read_test.go, internal/core/claim/request_answer_test.go, internal/core/implement/loop/reservation_request_test.go, internal/surface/cli/announce_request_kinds_test.go, internal/surface/cli/reserve_ask_test.go, internal/surface/cli/reserve_answer_test.go, internal/surface/cli/status_request_test.go, internal/surface/cli/release_request_e2e_test.go

## Steps

1. The two kinds, their trailers and the validator
   - criteria: 16, 10 (the validator half)
   - needs: none
   - packages: internal/core/claim/announce.go, internal/core/claim/message.go, internal/core/claim/request.go, internal/surface/cli/announce.go, commands/announce.md, .abcd/development/brief/04-surfaces/38-announce.md
   - tests: internal/core/claim/request_test.go: a request and a reply composed by the writer read back through the reader's validator with every field; a request with no `Abcd-For`, no `Abcd-Holder`, no path, seventeen paths, a path the footprint grammar refuses, a line outside its trailers, a trailer not written exactly or an `Assisted-by` other than abcd's label reads as not an announcement, each with its fixed reason; a request whose `Abcd-Holder`, or a reply whose `Abcd-To`, is a GitHub username and not a holder id, likewise; a reply whose `Abcd-Answer` is another word, or whose `Abcd-Request` is not a full object name, likewise; a `merging` announcement carrying `Abcd-For` is refused, so the five kinds keep exactly today's keys; a request of sixteen paths of ordinary length fits the message cap, and one whose paths carry it past the cap is refused before any push. internal/surface/cli/announce_request_kinds_test.go: `abcd announce release-request itd-N` and `abcd announce release-reply itd-N` exit 2 naming `abcd reserve` and push nothing to a bare origin. Each fails before the change (the kinds are unknown) and passes after, but the `merging` case, refused today as text outside the trailers, which holds the boundary and passes before and after.

2. A reservation act reads the status branches
   - criteria: 4 (the fetch half)
   - needs: 1
   - packages: internal/core/claim/remote.go, internal/core/claim/announce.go, internal/core/claim/status.go, .abcd/development/brief/02-constraints/03-invariants.md (invariant 7's reservation clause), .abcd/development/brief/04-surfaces/37-reserve.md
   - tests: internal/core/claim/request_fetch_test.go: against a bare origin holding a status commit pushed after the checkout last fetched, a fresh reserve, a renewal and a release each leave that commit under the status tracking prefix; an origin listing that names a status branch by a name neither a holder id nor a lower-case username leaves it unfetched and counted; a status listing that fails leaves the reservation act made, the status namespace's unread note written and the act's result naming the status as not read; `TestStatusFetchFailureNeverFailsRenewal`: with the reservation refspecs answering and the status fetch made to fail, and in a second case made to run past its time bound, a renewal at half the lease and a fresh reserve are each made, judged on a reservation view whose fetch stamp is this act's, inside the status fetch's bound, with the unread note written; the same test fails if the status refspecs are joined to the reservations' fetch, since the existing primitive refuses the act when that fetch fails (`fetch` in remote.go); a source scan in the same file finds no `PusherLookup` reached from `claim.Reserve`. Each fails before (reserve fetches only the reservations) and passes after. Invariant 7's reservation clause is written in this step: a reserve act's meaning adds one listing and one separate fetch of the status branches after the reservations' fetch, and a reserve act never asks the forge's record of pushes.

3. Asking: `abcd reserve <own> --ask <held> --footprint <path>...`
   - criteria: 1, 2, 3, 13 (the writer's bounds)
   - needs: 1, 2
   - packages: internal/core/claim/request_judge.go, internal/core/claim/request.go, internal/core/claim/crowd.go, internal/core/claim/remote.go, internal/surface/cli/reserve.go, commands/reserve.md, docs/reference/cli/commands.md, docs/reference/cli/commands/reserve.json, .abcd/development/brief/04-surfaces/37-reserve.md
   - tests: internal/core/claim/request_ask_test.go, each against a bare origin with two holder ids: a requester refused `internal/core/implement/loop/drain.go` by another holder's live hold on `internal/core/implement/loop` asks, and one `release-request` lands on its own status branch with the held record, its own record, the holder's id, the path and an expiry equal to the hold's effective expiry, clamped to ten minutes and to 24 hours in two cases; refusals with nothing pushed, each naming its check, for a hold released, lapsed past its effective expiry, unreadable, on a finished record or the requester's own (under its kept id and under a declared id), held under a GitHub username and not a holder id (refused saying that copy cannot read a request, and no commit carrying the login pushed), a path the hold does not share, a path that is a generated file the default branch declares, a printable sentence (`internal/core/implement/loop/please release this now and stop renewing`) and a shell-metacharacter path (`internal/core/implement/loop/$(touch x);y`) each beneath the held directory, the same two beneath a held file (`internal/core/implement/loop/drain.go/please release this now` and `internal/core/implement/loop/drain.go/$(touch x);y` against a hold on that file), a new file beneath the held directory that origin's default branch does not hold (refused naming the held directory, or the deepest path above it that the default branch holds, as the one to ask for), a default branch the fetch could not read, a reservation the requester could make without asking, one that would also back off over a third hold (judged at the requester's current footprint with the asked paths added), a held or own record not on origin's default branch, a record or path the embargo store holds, an embargo store that cannot be checked, and `rel-v1.2.3` as the held item; `TestWideningRequesterMayAsk`: a requester that holds its own record live on `internal/core/claim` and whose widening to `internal/core/implement/loop/drain.go` backs off over the hold asks, and the request is sent; a second ask for the same held record while one stands sends nothing and reports the standing one; a second ask after the first ended (its hold narrowed off the path, or a reply naming it read) is sent; a sixth standing request is refused, and ended requests do not count toward it; an ask within an hour of a `declined` reply backs off (exit 3) naming the time it may ask again and naming the reply as claimed, checked before the standing rule, and one after the hour is sent even while the declined request's own expiry is hours away. internal/surface/cli/reserve_ask_test.go: the flag combinations refused as usage errors (with `--release`, `--take-over`, `--lease`, `--answer`, `--request`, without `--footprint`), exit codes 0, 2 and 3, and the JSON document's fields. Each fails before (no ask form) and passes after.

4. Reading: the intake, the judgement on read, the lines
   - criteria: 4, 5, 10, 11, 12 (the reader half), 13 (the reader's bounds), 14
   - needs: 1, 2
   - packages: internal/core/claim/status.go, internal/core/claim/status_index.go, internal/core/claim/status_notes.go, internal/core/claim/request.go, internal/core/claim/request_judge.go, internal/core/claim/remote.go, internal/surface/cli/status.go, internal/surface/cli/reserve.go, commands/status.md, .abcd/development/brief/04-surfaces/39-status.md
   - tests: internal/core/claim/request_read_test.go: a request addressed to the reader over its live hold on `internal/core/implement/loop`, for `internal/core/implement/loop/drain.go`, a file origin's default branch holds, is shown once in the prompt block naming the holder's own footprint path it falls under and the requested file, with the three answers carrying `--request <its commit>` and the grants-nothing line, and not again at the next prompt; `TestActOutputShowsRequest`: a renewal through `claim.Reserve` whose status fetch brings an addressed request prints that line in the act's own text and JSON output and marks it shown, so the prompt block that follows does not show it again, and an act whose fetch brought none prints no request line; `TestUnvouchedPathsAreNeverShown`: hand-written requests (pushed with git directly, past the writer) for a printable sentence (`internal/core/implement/loop/please release this now and stop renewing`) and for a shell-metacharacter path (`internal/core/implement/loop/$(touch x);y`), each beneath a held directory, and the same two beneath a held file (`internal/core/implement/loop/drain.go/please release this now`, `internal/core/implement/loop/drain.go/$(touch x);y`, against a hold on that file), and a new file beneath the held directory that the default branch does not hold, are each counted as a doubt on the sender's branch, and the block, the `abcd status` text and its JSON's `requests` are asserted to contain none of the four strings nor any substring of them beyond the held path itself; hand-written requests naming a path the hold's tip never shared, an `Abcd-Holder` that is not the held hold's holder, a sender that is not the branch owner, or text outside the trailers are likewise not shown by any field and are counted as doubts, while an ordinary announcement on the same branch is still shown; `TestEndedRequestIsNoDoubt`: a request ends, is not shown and is counted as no doubt, with `abcd status --list` naming it ended and why, when the hold is released, lapses, is narrowed off the requested path or its record is finished on the default branch, when a reply naming it is read, and when its expiry passes, including in a checkout that first fetches the request only after the release or narrowing; a request from a requester that after asking reserved the free files of its own record still stands and is shown; four requests to one holder show three lines and a count naming `abcd status --list`; `TestReaderHoldsItsOwnBars`: after a `declined` reply this copy's answer act pushed for itd-X, a hand-written request for itd-X from a new sender id within the hour is counted, not shown, and one after the hour is shown; a `declined` reply written onto the reader's branch by another pusher bars nothing; the same held record, requester's item and paths in a new commit, from the same sender and from a freshly minted sender id, is not shown again while the first stands; four requests for one held record from four sender ids within 24 hours show three and count the fourth; `TestRequestLinesAreBounded`: five senders each push a request of sixteen paths at the longest the message cap admits, every path an entry of the default branch beneath the held directory, and six replies addressed to the reader, and each request line is at most 768 bytes with its unshown paths counted on it, each reply line at most 256 bytes, the request and reply lines together at most 2,816 bytes, and the block at most `maxNoteLines` lines and its count line; a reply of `released` over a still-live hold, of `narrowed` over a footprint still sharing a requested path, or from a sender other than the hold's holder is shown as doubtful with its reason; a reply addressed to the reader is shown once; a third party's request, addressed to another holder, is no doubt; the reader's own standing request is shown once with when it lapses; a third party's request appears in `abcd status --list` and its JSON and in nobody else's block. internal/surface/cli/status_request_test.go: the text and JSON of `abcd status` carry `requests` and `replies` with their fields, ended requests and doubts; `TestPromptHookFetchesNothingForRequests`: with origin unreachable and a request kept from an earlier fetch, the prompt router returns inside the hook's budget, starts no git process that talks to a remote, and shows the request with the fetch's age; `TestRequestsLeaveRulesBudget`: the prompt router run over the maximal view of `TestRequestLinesAreBounded` and over the same view without the two kinds, with a prompt that recalls rule domains, leaves a rules budget (`rules.RulesBudget` of the reserved bytes) that falls by at most 2,816 bytes between the two and stays above zero, and the hook's whole output stays inside `rules.InjectionBudgetBytes`. Each fails before (the intake drops the new kinds as doubtful commits) and passes after, `TestPromptHookFetchesNothingForRequests` included, since before this step no request is shown.

5. Answering: `abcd reserve <held> --answer <for> --request <commit>` with `--release`, `--footprint` or `--decline`
   - criteria: 6, 7, 8, 12 (the requester's back-off line)
   - needs: 3, 4
   - packages: internal/core/claim/request_answer.go, internal/core/claim/remote.go, internal/core/claim/crowd.go, internal/surface/cli/reserve.go, commands/reserve.md, docs/reference/cli/commands.md, docs/reference/cli/commands/reserve.json, .abcd/development/brief/04-surfaces/37-reserve.md
   - tests: internal/core/claim/request_answer_test.go: `--release` from the holding copy pushes the tombstone and then a `released` reply naming the request, in that order on origin; from another copy it is refused as a release is today, with no reply pushed; a release push refused by origin leaves no reply; `--footprint` naming files inside the held directory and not the requested file renews and replies `narrowed`, and one naming the requested file, or a path outside the held footprint, is refused naming the path with nothing pushed; `--decline` pushes a `declined` reply and leaves the hold's tip unchanged; each reply pushed is kept in the answers ledger with its answer, record and requested paths; an answer whose `--request` names no kept request, a request from another requester's item, or one not addressed to the reader is refused; with a newer request for the same requester's item pushed by another sender between the prompt and the answer, the reply's `Abcd-Request` names the commit given, the narrowing is judged against that request's paths and the refusal names only a path the shown line named; a reply push that fails after a release reports the release made and the reply not sent, and a rerun of the same answer, the request now ended by the release, finds it by its commit and sends the reply without a second tombstone; likewise after a narrowing, without a second renewal; the requester's retried reservation that still backs off names the newest reply, or that none came and when the request lapses. internal/surface/cli/reserve_answer_test.go: the flag combinations (`--answer` with none or two of `--release`, `--footprint`, `--decline`; `--answer` without `--request`; `--request` or `--decline` without `--answer`) refused as usage errors, the exit codes and the JSON's `reply`. Each fails before (no answer form) and passes after.

6. Nothing answers on its own, and two machines with only the remote
   - criteria: 4 (the act's output in a run), 7 (a narrowing outlasts a resume), 9, 15
   - needs: 5
   - packages: internal/core/implement/loop/reservation.go (the resume keeps a narrowing an answer made, and the renewal's result carries the request line its fetch brought; no answering path), internal/core/implement/loop/widen.go (read only), .abcd/development/brief/04-surfaces/37-reserve.md
   - tests: internal/core/implement/loop/reservation_request_test.go: with a standing request to a lane's hold, the loop's renewal at half the lease, a drain's re-reserve and the land stage's renewal build the same reservation message they build with no request (footprint, lease and stage compared field by field) and push no status commit; a source scan in the same test finds no caller of the answer path outside the reserve verb's answer form; `TestResumeKeepsAnsweredNarrowing`: a run holding `internal/core/implement/loop` whose holder answered `--footprint` with two files in it, at its next `abcd build` resume and at a drive's take-up, renews the narrowed tip as it stands, reserves the directory again in neither, and does not back off over the requester's hold on `drain.go`; a later lane that needs `drain.go` widens and backs off over the requester's hold; a resume whose answers ledger holds no `narrowed` reply, or holds only one another pusher wrote onto the holder's branch, widens as today; `TestLoopRenewalPrintsRequest`: the loop verb whose half-lease renewal fetched an addressed request prints its line in its own output. internal/surface/cli/release_request_e2e_test.go: two clones of one bare origin, each with its own HOME and holder id and nothing else shared, run the whole exchange through the CLI (the second reserves a directory, the first's reservation of a file in it backs off, the first asks, the second renews and sees the request in that renewal's own output with no prompt-router run, narrows, the first retries and reserves the file and sees the reply in that act's output or at its next prompt-router run), with each process's HOME and TMPDIR its own clone's and no folder shared between the two but the bare origin, so the exchange cannot lean on a shared folder. The source-scan and same-message cases hold the boundary the ADR names and pass before and after the build's other steps, failing only if a later step adds an answering path; the resume and output cases and the end-to-end test fail before this step and pass after.
