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
    requester's own record), `Abcd-Holder` (the hold's holder id as fetched),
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
    <item>`. The 4096-byte cap holds with sixteen paths of the longest a
    footprint path may be; a request whose message would pass it is refused
    before any push.
  - `abcd announce` keeps its five kinds and refuses the two new ones, naming
    `abcd reserve` (C16). `AnnouncementKinds` stays the verb's list; the reader
    admits the five and the two.
- **Surface (dcn-2612092146442945, dcn-2612092147201738).** Two forms of `abcd
  reserve`:
  - Ask: `abcd reserve <own item> --ask <held item> --footprint <path>...`.
    Refused with `--release`, `--take-over`, `--answer` or a release subject;
    `--lease` is refused (the life is derived, below).
  - Answer: `abcd reserve <held item> --answer <requester's item>` with exactly
    one of `--release` (the release, then the reply `released`), `--footprint
    <path>...` (a narrowing renewal, then the reply `narrowed`) or `--decline`
    (the reply `declined` alone). `--decline` without `--answer` is refused.
  - Exit 0 when sent; 2 on every refusal (a false request, a form error, not
    public, embargo); 3 when the ask or the answer backs off (the hold changed
    under it between the fetch and the push, or the decline's hour stands).
  - JSON: the ask carries `kind`, `item`, `for`, `holder`, `footprint`,
    `sent_at`, `expires_at`, `commit`, `attempts`, `standing` (true when an
    earlier request stood and nothing was sent); the answer carries the
    reservation act's own document with `reply` (the reply's commit, answer and
    times) beside it.
- **Fetch (dcn-2612092146519361).** Every `claim.Reserve` act lists the status
  branches and fetches them, by the same listing and per-branch refspecs
  `fetchStatus` uses, in its one fetch with the reservations and origin's
  default branch; the implement loop's renewals reach it through
  `claim.Reserve`. A status listing or fetch that fails never refuses the
  reservation act: it is kept as the status namespace's unread note
  (`noteFetchFailure`), the act goes on, and its output says the status was
  not read. The prompt hook stays disk-only (`PromptNotes`).
- **What makes a request true (dcn-2612092146517350).** Judged after the
  act's fetch, in this order, each failure refused with exit 2 naming the
  check and nothing pushed: the held item is a reservable record and not a
  release subject; its reservation is present, readable, not released, live by
  its effective expiry, not finished on origin's default branch, and held by
  none of the requester's own ids (`Self.Owns`); the held item and the
  requester's item are on origin's default branch (the not-public reader
  `NotPublicError` uses); the embargo check over the whole message passes; the
  paths number one to sixteen and each passes the footprint grammar; each path
  is shared with the held footprint by `sharedPath` and is not a generated file
  the default branch declares; and either every path lies `within` the
  requester's own live reservation of its item, or the requester holds no live
  reservation of that item and `crowding`, run as a dry judgement on a
  reservation of that item with exactly those paths, backs off over the held
  record and over no other.
- **Bounds (dcn-2612092146594297).** Expiry is the hold's effective expiry as
  fetched less the time sent, clamped to ten minutes and 24 hours. One request
  per requester and held item: a standing one (read from the requester's own
  status branch as just fetched, as `UnlessLive` reads it) is reported and
  nothing is sent. A `declined` reply to the same requester and held item
  first fetched under an hour ago backs off (exit 3) naming when it may ask
  again. Five standing requests per requester: a sixth is refused. The reply
  stands 24 hours.
- **Reader (dcn-2612092147109684).** The intake (`status.go`,
  `status_index.go`) keeps the validated fields of both kinds as it keeps an
  announcement's, by commit, with the first-fetch time. On read, against the
  reservations as last fetched:
  - A request is *addressed to the reader* when `Abcd-Holder` is one of the
    reader's ids and the held reservation is live under that id. It is shown
    only when the writer's checks above hold on the reader's view (the requester
    side judged on the requester's reservation as the reader last fetched it)
    and its sender is its branch's owner; otherwise it is counted as a doubt on
    its branch and never shown by its fields. A path equal to one of the
    holder's footprint paths is shown in the footprint's spelling; one beneath
    a held directory is shown after the footprint grammar and
    `termsafe.Sanitize`.
  - A request stands until its expiry, and stops standing as soon as the held
    reservation as last fetched is released, lapsed, finished or under another
    holder (C14).
  - A reply is shown to the requester it names (`Abcd-To` one of the reader's
    ids, `Abcd-Request` a request the reader's own branch holds); it is doubtful,
    with the reason, when its sender is not the held reservation's holder (its
    live holder, or the holder its newest tombstone names), when it says
    `released` over a hold still live, or `narrowed` over a live footprint still
    sharing a requested path.
  - Third parties' requests and replies are listed by `abcd status --list` and
    in its JSON as data, and never reach anyone else's prompt block.
- **Lines.** The prompt block shows, before the newest announcement per item:
  each request addressed to the reader, at most three one by one, then one line
  counting the rest with `abcd status --list`; each reply addressed to the
  reader; and, once, the reader's own standing request with when it lapses and
  that retrying the reservation reads the answer (dcn-2612092147200213). A
  request line names the requester (claimed), the held record and its expiry,
  the requester's item, the paths, the three answers as commands, and ends with
  the line that a request grants nothing and the choice is the holder's. Each is
  shown once, kept by commit. A reservation act that backs off over a hold the
  requester asked about adds one line naming the newest reply, or that none has
  come and when the request lapses.
- **Answers (dcn-2612092147104597).** The answer act fetches as every reserve
  act does, then finds the newest standing request from the named requester's
  item for the held record addressed to one of the reader's ids; none is a
  refusal (exit 2) naming what was looked for. `--release` runs the release
  rows unchanged (this copy only, as today; another copy's hold refuses as
  today, iss-2611060809264429), and only once the tombstone reached origin is
  the reply pushed. `--footprint` runs the renewal rows with the footprint
  given, refused (exit 2, naming the path) unless every path lies `within` the
  held footprint and none shares a requested path by `sharedPath`; the reply
  follows the renewal's push. `--decline` pushes the reply alone. A reply push
  that fails after the act succeeded is reported as the act done and the reply
  not sent, with the reason, exit 2; running the answer again sends the reply
  without repeating the act (the act's own idempotence: a released tip is
  reported released, a renewal of the same footprint renews).
- **Nothing answers on its own.** No caller but the answer form constructs a
  reply; the implement loop, the drain, build, land and the hooks call no
  answer path, and a renewal with a request standing builds the same message
  it builds without one.

### How each criterion is met

C1 and C2: step 3. C3: step 3 (not public, embargo, release subject). C4: steps
2 and 4. C5: step 4 (the hook path stays `PromptNotes`, held by the existing
deadline tests and one new one). C6, C7 and C8: step 5. C9: step 6. C10, C11 and
C14: step 4. C12: steps 4 and 5. C13: steps 3 and 4. C15: step 6. C16: step 1.

## Footprint

- packages: internal/core/claim/announce.go, internal/core/claim/message.go, internal/core/claim/request.go, internal/core/claim/request_judge.go, internal/core/claim/request_answer.go, internal/core/claim/remote.go, internal/core/claim/crowd.go, internal/core/claim/status.go, internal/core/claim/status_index.go, internal/core/claim/status_notes.go, internal/surface/cli/announce.go, internal/surface/cli/reserve.go, internal/surface/cli/status.go, commands/reserve.md, commands/announce.md, commands/status.md, docs/reference/cli/commands.md, docs/reference/cli/commands/reserve.json, .abcd/development/brief/04-surfaces/37-reserve.md, .abcd/development/brief/04-surfaces/38-announce.md, .abcd/development/brief/04-surfaces/39-status.md, .abcd/development/brief/02-constraints/03-invariants.md
- tests: internal/core/claim/request_test.go, internal/core/claim/request_fetch_test.go, internal/core/claim/request_ask_test.go, internal/core/claim/request_read_test.go, internal/core/claim/request_answer_test.go, internal/core/implement/loop/reservation_request_test.go, internal/surface/cli/announce_request_kinds_test.go, internal/surface/cli/reserve_ask_test.go, internal/surface/cli/reserve_answer_test.go, internal/surface/cli/status_request_test.go, internal/surface/cli/release_request_e2e_test.go

## Steps

1. The two kinds, their trailers and the validator
   - criteria: 16, 10 (the validator half)
   - needs: none
   - packages: internal/core/claim/announce.go, internal/core/claim/message.go, internal/core/claim/request.go, internal/surface/cli/announce.go, commands/announce.md, .abcd/development/brief/04-surfaces/38-announce.md
   - tests: internal/core/claim/request_test.go: a request and a reply composed by the writer read back through the reader's validator with every field; a request with no `Abcd-For`, no `Abcd-Holder`, no path, seventeen paths, a path the footprint grammar refuses, a line outside its trailers, a trailer not written exactly or an `Assisted-by` other than abcd's label reads as not an announcement, each with its fixed reason; a reply whose `Abcd-Answer` is another word, or whose `Abcd-Request` is not a full object name, likewise; a `merging` announcement carrying `Abcd-For` is refused, so the five kinds keep exactly today's keys; a request at sixteen paths of the longest footprint path fits the message cap. internal/surface/cli/announce_request_kinds_test.go: `abcd announce release-request itd-N` and `abcd announce release-reply itd-N` exit 2 naming `abcd reserve` and push nothing to a bare origin. Each fails before the change (the kinds are unknown) and passes after.

2. A reservation act reads the status branches
   - criteria: 4 (the fetch half), 5
   - needs: 1
   - packages: internal/core/claim/remote.go, internal/core/claim/announce.go, internal/core/claim/status.go, .abcd/development/brief/02-constraints/03-invariants.md (invariant 7's reservation clause), .abcd/development/brief/04-surfaces/37-reserve.md
   - tests: internal/core/claim/request_fetch_test.go: against a bare origin holding a status commit pushed after the checkout last fetched, a fresh reserve, a renewal and a release each leave that commit under the status tracking prefix; an origin listing that names a status branch by a name neither a holder id nor a lower-case username leaves it unfetched and counted; a status listing that fails leaves the reservation act made, the status namespace's unread note written and the act's result naming the status as not read. internal/surface/cli/status_request_test.go `TestPromptHookFetchesNothingForRequests`: with origin unreachable and a request kept from an earlier fetch, the prompt router returns inside the hook's budget, starts no git process that talks to a remote, and shows the request with the fetch's age. The first fails before (reserve fetches only the reservations) and passes after; the second holds the boundary.

3. Asking: `abcd reserve <own> --ask <held> --footprint <path>...`
   - criteria: 1, 2, 3, 13 (the writer's bounds)
   - needs: 1, 2
   - packages: internal/core/claim/request_judge.go, internal/core/claim/request.go, internal/core/claim/crowd.go, internal/core/claim/remote.go, internal/surface/cli/reserve.go, commands/reserve.md, docs/reference/cli/commands.md, docs/reference/cli/commands/reserve.json, .abcd/development/brief/04-surfaces/37-reserve.md
   - tests: internal/core/claim/request_ask_test.go, each against a bare origin with two holder ids: a requester refused `internal/core/implement/loop/drain.go` by another holder's live hold on `internal/core/implement/loop` asks, and one `release-request` lands on its own status branch with the held record, its own record, the holder's id, the path and an expiry equal to the hold's effective expiry, clamped to ten minutes and to 24 hours in two cases; refusals with nothing pushed, each naming its check, for a hold released, lapsed past its effective expiry, unreadable, on a finished record or the requester's own (under its kept id and under a declared id), a path the hold does not share, a path that is a generated file the default branch declares, a reservation the requester could make without asking, one that would also back off over a third hold, a held or own record not on origin's default branch, a record or path the embargo store holds, an embargo store that cannot be checked, and `rel-v1.2.3` as the held item; a second ask for the same held record while one stands sends nothing and reports the standing one; a sixth standing request is refused; an ask within an hour of a `declined` reply backs off naming the time it may ask again, and one after the hour is sent. internal/surface/cli/reserve_ask_test.go: the flag combinations refused as usage errors (with `--release`, `--take-over`, `--lease`, `--answer`, without `--footprint`), exit codes 0, 2 and 3, and the JSON document's fields. Each fails before (no ask form) and passes after.

4. Reading: the intake, the judgement on read, the lines
   - criteria: 4, 5, 10, 11, 12 (the reader half), 13 (the reader's bounds), 14
   - needs: 1, 2
   - packages: internal/core/claim/status.go, internal/core/claim/status_index.go, internal/core/claim/status_notes.go, internal/core/claim/request.go, internal/core/claim/request_judge.go, internal/surface/cli/status.go, commands/status.md, .abcd/development/brief/04-surfaces/39-status.md
   - tests: internal/core/claim/request_read_test.go: a request addressed to the reader over its live hold is shown once in the prompt block, its paths in the holder's footprint's spelling, with the three answers and the grants-nothing line, and not again at the next prompt; hand-written requests (pushed with git directly) naming a hold not live, a path outside the reader's footprint, an addressee that is not the reader, a sender that is not the branch owner, text outside the trailers, or a path carrying an escape sequence beneath a held directory are not shown by any field and are counted as doubts, while an ordinary announcement on the same branch is still shown; a request stops standing when the hold is released, lapses or its record is finished on the default branch, and when its expiry passes; four requests to one holder show three lines and a count naming `abcd status --list`; a sixth standing request from one sender is counted, not shown; a reply of `released` over a still-live hold, of `narrowed` over a footprint still sharing a requested path, or from a sender other than the hold's holder is shown as doubtful with its reason; a reply addressed to the reader is shown once; the reader's own standing request is shown once with when it lapses; a third party's request appears in `abcd status --list` and its JSON and in nobody else's block. internal/surface/cli/status_request_test.go: the text and JSON of `abcd status` carry `requests` and `replies` with their fields and doubts. Each fails before (the intake drops the new kinds as doubtful commits) and passes after.

5. Answering: `abcd reserve <held> --answer <for>` with `--release`, `--footprint` or `--decline`
   - criteria: 6, 7, 8, 12 (the requester's back-off line)
   - needs: 3, 4
   - packages: internal/core/claim/request_answer.go, internal/core/claim/remote.go, internal/core/claim/crowd.go, internal/surface/cli/reserve.go, commands/reserve.md, docs/reference/cli/commands.md, docs/reference/cli/commands/reserve.json, .abcd/development/brief/04-surfaces/37-reserve.md
   - tests: internal/core/claim/request_answer_test.go: `--release` from the holding copy pushes the tombstone and then a `released` reply naming the request, in that order on origin; from another copy it is refused as a release is today, with no reply pushed; a release push refused by origin leaves no reply; `--footprint` naming files inside the held directory and not the requested file renews and replies `narrowed`, and one naming the requested file, or a path outside the held footprint, is refused naming the path with nothing pushed; `--decline` pushes a `declined` reply and leaves the hold's tip unchanged; an answer naming a requester's item with no standing request addressed to the reader is refused; a reply push that fails after a release reports the release made and the reply not sent, and a rerun sends the reply without a second tombstone; the requester's retried reservation that still backs off names the newest reply, or that none came and when the request lapses. internal/surface/cli/reserve_answer_test.go: the flag combinations (`--answer` with none or two of `--release`, `--footprint`, `--decline`; `--decline` without `--answer`) refused as usage errors, the exit codes and the JSON's `reply`. Each fails before (no answer form) and passes after.

6. Nothing answers on its own, and two machines with only the remote
   - criteria: 9, 15
   - needs: 5
   - packages: internal/core/implement/loop/reservation.go (read only unless the test finds a path that answers), .abcd/development/brief/04-surfaces/37-reserve.md
   - tests: internal/core/implement/loop/reservation_request_test.go: with a standing request to a lane's hold, the loop's renewal at half the lease, a drain's re-reserve and the land stage's renewal build the same reservation message they build with no request (footprint, lease and stage compared field by field) and push no status commit; a source scan in the same test finds no caller of the answer path outside the reserve verb's answer form. internal/surface/cli/release_request_e2e_test.go: two clones of one bare origin, each with its own HOME and holder id and nothing else shared, run the whole exchange through the CLI (the second reserves a directory, the first's reservation of a file in it backs off, the first asks, the second renews, sees the request at its next prompt-router run, narrows, the first retries and reserves the file and sees the reply at its next prompt-router run), with each process's HOME and TMPDIR its own clone's and no folder shared between the two but the bare origin, so the exchange cannot lean on a shared folder. The first holds the boundary the ADR names and passes before and after the build's other steps, failing only if a later step adds an answering path; the second fails before step 5 and passes after.
