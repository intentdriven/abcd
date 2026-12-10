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
    `Abcd-Holder`, `Abcd-To` and, for these two kinds, `Abcd-Sender` are
    admitted by `validHolderID` alone, never by `validHolder`, and the two
    kinds are read only from a status branch named by a holder id (a branch
    named by a username is read for the five kinds alone), so no request or
    reply carries a login in any field (dcn-2612092345581800).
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
  goes on, and its output says the status was not read. The intake's
  judgement of what that fetch brought (each literal lookup, each tip
  standing when a request was sent) runs inside the same bound, under the
  one deadline the listing and the fetch share, never under none as
  `takeIn(context.Background(), …)` runs it today (`status.go`); a request
  not judged when the bound passes stays not yet judged (Reader, below) for
  the next fetching act, so what a pusher wrote never delays the act past
  the bound (dcn-2612100240097712). The next fetching act goes on from
  where the last stopped: it judges first the requests still not yet
  judged, in the order they were first fetched, before it judges again
  any it judged before, so requests written after an honest one never
  keep it unjudged, and only those first fetched before it or with it,
  at most the kept-commit cap, can delay it. Every request held back as not yet
  judged, by the bound or because no fetching act has judged it, is
  counted on the block's one count line as not yet judged and listed so
  by `abcd status --list`, as what the caps hold back is
  (dcn-2612100309175131). No reserve act asks
  the forge's record of pushes (`FetchStatus`'s `PusherLookup`, the forge
  activity read): it reads the status branches by git alone, as
  `fetchStatus` does. The prompt hook stays disk-only (`PromptNotes`).
  A reservation act whose status fetch brought a request addressed to the
  reader keeps it in this tier's intake, judged (Reader, below), and marks
  nothing. A *printing verb*, at every run and after its own acts, prints
  every standing request addressed to the reader that this tier's intake
  has judged and not marked shown, whichever act of this copy fetched it,
  rendered, capped and bounded as the prompt block renders them (Lines,
  below), and only once it has printed them marks them shown, as the prompt
  router marks its block (`defer status.MarkShown()` in
  `internal/surface/cli/cli.go`); it reads the tier from disk and fetches
  nothing for it (dcn-2612100041321688, replacing the rule of
  dcn-2612092345260026 that only the act whose fetch brought a request
  returns its line, which replaced the mark at fetch of
  dcn-2612092245173359). The printing verbs are `abcd reserve` in every form
  (`internal/surface/cli/reserve.go`) and the loop verbs whose run carries
  the run's renewal, `abcd implement step` and `abcd implement receipt`
  (`internal/surface/cli/build.go`). Their carrier is the surface itself,
  present on every return, never a step result: once the loop call or the
  reservation act returns, whatever it returned (a step result, a refusal,
  a wait such as a lane parked at land until its pull request merges, a
  contention or a back-off), the surface reads the tier from disk, prints
  the lines in its text and in its JSON beside what it renders there
  (`renderStepResult`, the refusal `loopFail` renders, or the back-off it
  returns), and only then marks them; `abcd reserve` does the same before
  it returns its refusal or back-off (`reserveRefusal`), exit code
  unchanged (dcn-2612100148096355, replacing the step-result carrier of
  dcn-2612100041321688). Every other caller of `claim.Reserve` prints no
  request and marks nothing: `abcd build`'s start and resume (`reserveStart`,
  `reserveAgain`), `claim.RenewDue` from the load gate (`abcd implement
  load`, `--wait` included), `claim.RenewHeld` from `abcd implement
  heartbeat`, `loop.RenewRuns` and `loop.RenewRunsIn` from the load gate and
  `abcd implement status`, a lane's widening (`widen.go`, the one a receipt
  makes before its renewal included), and a drain's finishing and lease
  renewals. What a silent act fetched is printed by the session's next
  printing verb, whose own fetch need bring nothing, or shown by the prompt
  block at the next prompt or wake, whichever comes first. A printing verb's
  output is what a session in mid-turn reads, and it takes no prompt while
  its turn runs.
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
  branch as the act's fetch just brought it, looked up by its literal path
  (Reader below), the writer's *vouched-path test*
  (dcn-2612092232096680; the reader vouches on its own, stricter test, Reader
  below, since a held footprint is itself text any pusher can write), so a
  sentence or a command written beneath a held directory or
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
  finished on the default branch, under a holder other than the one the
  request named when it named the holder of the tip standing when it was
  sent (kept at intake, Reader below), or rewritten after the request was
  sent so that it no longer shares any one of the requested paths (narrowed
  off any requested path; the requester asks again for what it still needs,
  dcn-2612092345424261).
  A request whose requester-side judgement (above) no longer holds on a later
  view has ended too. An ended request is never a doubt and never shown in a
  prompt block or an act's output; `abcd status --list` lists it as ended,
  with the reason and its paths only as the vouched-path rule admits them
  (Reader, below). A forged reply can end a
  request early, which moves no hold and sits with the forged decline below.
- **Bounds (dcn-2612092146594297).** Expiry is the hold's effective expiry as
  fetched less the time sent, clamped to ten minutes and 24 hours. The writer
  checks, in this order, after its fetch: a `declined` reply to the same
  requester and held item first fetched under an hour ago, whose
  `Abcd-Request` names a request in this copy's asks ledger (below), backs
  off (exit 3) naming when it may ask again, and a decline naming any other
  request backs nothing off (dcn-2612100148112547) (the declined request ended at its reply, so
  after the hour a new ask is sent); then one request per requester and held
  item: a standing one is reported and nothing is sent; then five standing
  requests per requester: a sixth is refused. Ended requests count toward
  neither. Both rules, and the requester's own standing-request line (Lines,
  below), count only what this copy's own ask act pushed, kept in its *asks
  ledger* in the local tier when the push reached origin (its format, writer
  and reader in `request_asks.go`), and judged for ending on the view just
  fetched; never the requester's status branch, which any pusher can append
  to, so a request written there under the requester's sender id neither
  refuses its asks nor shows as its own (dcn-2612092345594424). The reply
  stands 24 hours. These are the writer's bounds, a courtesy an honest sender
  keeps; a reader does not rely on them and holds its own (below,
  dcn-2612092232228882). A `declined` reply is claimed like every reply, so a forged one
  naming a request this copy did send can make an honest requester's writer
  wait out the hour for that one held record; this is accepted inside the good-faith scope (cond-2612092149277659),
  since it changes no hold and a forged reservation already blocks more, and
  the writer's back-off names the reply as claimed (dcn-2612092232363190).
  Two more silencing levers are accepted on the same grounds
  (dcn-2612092345594424): a pusher sending three true requests for one held
  record from minted ids uses that record's three shown a day (Reader,
  below), and the holder's own decline bars every sender for its hour. Each
  silences one held record's channel and moves no hold, and what is held back
  is counted and listed by `abcd status --list`. One wider lever is accepted
  on the same grounds (dcn-2612100148112547): the intake reads, as it does
  for the five kinds today, the first 500 status branches in origin's order
  (`maxStatusBranches`, `status.go`) and the newest 2,000 kept commits
  (`maxKeptAnnouncements`, `status_index.go`), so 500 minted branches whose
  names sort first, or 2,000 newer hand-written commits, keep an honest
  requester's branch or request unread by every holder. That silences the
  whole channel, not one record's, but moves no hold: each requester waits
  out the lease as it does today, and the block counts the branches and
  commits not read.
- **Reader (dcn-2612092147109684, dcn-2612092232096680, dcn-2612092232228882,
  dcn-2612092244505546).** The intake
  (`status.go`, `status_index.go`) keeps the validated fields of both kinds as
  it keeps an announcement's, by commit, with the first-fetch time; for each
  requested path, whether it names an entry of the default branch that same
  fetch brought; and, from the held record's reservation branch as that fetch
  brought it, the holder and footprint of *the tip standing when the request
  was sent*: of every tip the held record's branch had standing at any
  moment from its `Abcd-Sent-At` to its first fetch (a sent time after the
  first fetch read as the first fetch), the newest under the holder the
  request names, or else the newest of them (dcn-2612100041345392), so a
  requester whose clock runs behind is still judged against the hold it
  asked about, and a sent time written early can only name an older holder,
  which reads as ended. It tells a request that ended by its hold passing to
  another holder from a doubt (dcn-2612092345419651). Every later fetch judges it again, inside its status bound, the requests still not yet judged first (Fetch, above). The prompt hook
  asks no remote; a request no fetching act has judged yet (first met by the
  prompt hook's own intake, in a sibling worktree or after a fetch that ran
  no intake, or left by a bound that passed) is held back as not yet judged,
  neither shown nor a doubt, and counted on the block's count line and
  listed by `abcd status --list` as not yet judged, until a fetching act
  judges it (dcn-2612100309175131). On read, against
  the reservations as last fetched:
  - A request is *addressed to the reader* when `Abcd-Holder` is one of the
    reader's ids. A request that has ended (above) is never shown and is no
    doubt. A standing request addressed to the reader is shown only when the
    writer's checks above hold on the reader's view (the requester side judged
    on the requester's reservation as the reader last fetched it), every path
    is vouched for the reader (below), and its sender is its branch's owner;
    otherwise it is counted as a doubt on its branch and never shown by its
    fields. A doubt is thus only a failure no end explains, and this list is
    the whole of the doubts, superseding the shorter list of
    dcn-2612092244505546 (dcn-2612092345419651): a path not vouched for, a
    sender not its branch's owner, text outside the trailers, a record not
    public or under embargo, a path the tip standing when the request was
    sent did not share, or an `Abcd-Holder` that is not the holder of that
    tip. A request that named that holder, whose hold later passed to another,
    has ended and is no doubt, a checkout that first reads it only after the
    take-over included.
  - **The vouched-path rule (dcn-2612092344327879, dcn-2612092345122483,
    dcn-2612100041063588, dcn-2612100041346071).** A
    path is *vouched* for the reader when it names an entry (a file or a
    directory) of origin's default branch as last fetched, text that passed
    review to reach it; or, for a request addressed to the reader, when it
    equals a path of this copy's *own-push record* for the held record. An
    entry is looked up by the literal path alone, as claim already looks one
    up with `cat-file -t <ref>:<path>` (`internal/core/claim/directory.go`),
    on origin's default branch alone and never on `HEAD`, which that lookup
    also tries (dcn-2612100148112547), so a file the reader's or the
    writer's `HEAD` holds and origin's default branch does not is vouched by
    neither test (dcn-2612100240097712), and
    never through a pathspec, glob or pattern, for the writer's test and this
    rule alike, so a path carrying `*`, `?`, `[`, `!` or a leading `:` names
    only an entry of exactly that name. The own-push record is kept in the
    local tier beside the pushed note (`notePushed`, written through
    `heldBy` into a sibling's tier as that note is) when a reservation act's
    push reaches origin, and it gains a path only when this copy's own caller
    named that path to the act: the footprint argument of a fresh reservation
    (`abcd reserve <record> --footprint`, a run's start, a drain's
    reservation for judgement), the paths a lane's widening adds (`widen.go`,
    never the tip's footprint it carries beside them), or an answer's
    narrowing. A run's start (`reserveStart`) and a drain's judgement hold
    (`reserveForJudgement`) name only what their caller read from the record
    (the spec's packages through `runFootprint`, the issue's found_at) or,
    under a `narrowed` entry, the stand-in footprint (Answers, below), which
    is itself built from the answers ledger and the own-push record and
    never from a tip (dcn-2612100147531442). `widenReservation` names only what its caller
    hands it: `widenHold` the paths it adds, and `reserveAgain`'s widening row
    and `reserveOnLeavingLand`, which carry a tip's paths, none. The caller
    hands the act the paths it named beside the
    footprint, and a caller that names none adds none. An act that carries a
    fetched tip's footprint forward adds nothing, whatever it pushes: a
    renewal (`decideRenew` keeps the tip's footprint, `remote.go`), so the
    loop's half-lease and landing renewals, `abcd reserve <record> --renew`,
    `claim.RenewDue`, `claim.RenewHeld` and a renewal made for a sibling
    worktree; and a resume's or a leaving landing's re-reservation
    (`reserveAgain`, `reserveOnLeavingLand`, which join a tip's paths to the
    footprint with `heldWith`). After such a push the record holds those of
    the pushed paths it already held, and no other. The held footprint as the
    reservation branch shows it vouches for nothing, since anyone who can
    push can write a tip under the reader's holder id and copy key whose
    footprint is a sentence, and a renewal of the reader's that re-signs that
    tip does not make it the reader's text. So for each
    requested path a shown line names the held path it falls under only when
    that held path is vouched, otherwise the deepest path above it that names
    an entry of origin's default branch, otherwise it counts it; and the
    requested path itself only when it is vouched. A requested path that is
    not vouched makes the whole request a doubt; the reader never shows it,
    sanitised or not, since the footprint grammar already admits any printing
    text and `termsafe.Sanitize` adds nothing to it.
  - **Every surface prints a path of any request only through the
    vouched-path rule, and counts the rest:** the prompt block, a printing
    verb's output, the `abcd status` text, `abcd status --list` and their JSON,
    for a request standing, ended, a third party's or a doubt alike. For a
    request not addressed to the reader only a default-branch entry vouches.
  - The reader holds its own bars, never the writer's: a `declined` reply this
    copy's own answer act pushed (kept in the answers ledger, Answers below,
    so a reply written onto the reader's branch by another pusher bars
    nothing) bars showing any new request for that held
    record, from any sender, for one hour from the reply's push (each
    worktree's bar reads its own tier's ledger, as its shown markers already
    are, so any copy outside the answering worktree's ledger may show a new
    request inside the hour: a worktree that neither holds the record nor
    answered, or the holding copy itself when the decline was made from
    another clone or computer, an accepted courtesy gap,
    dcn-2612092345259291, dcn-2612100041359384); *the dedupe rule* (dcn-2612092345409664): the same
    held record, requester's item and sorted set of paths is shown at most
    once while the request shown with them stands, from any sender and in any
    commit, and once that request has ended the same ask is a new request and
    is shown; and at most three
    requests are shown for one held record in any 24 hours, counted across
    every sender. What a bar holds back is listed by `abcd status --list` and
    counted, never shown one by one.
  - A reply is shown to the requester it names only when `Abcd-To` is one of
    the reader's ids and `Abcd-Request` names a request in this copy's asks
    ledger, never one the reader's status branch merely holds, which any
    pusher can append to; a reply to any other request is counted and
    listed by `abcd status --list`, never shown (dcn-2612100041331808). A
    reply shown is doubtful,
    with the reason, when its sender is not the held reservation's holder (its
    live holder, or the holder its newest tombstone names), when it says
    `released` over a hold still live by a tip written before the reply was
    sent, or `narrowed` over a live footprint, written before the reply was
    sent, still sharing a requested path; a hold reserved again after the
    reply was sent contradicts nothing.
  - Third parties' requests and replies are listed by `abcd status --list` and
    in its JSON as data, their paths only through the vouched-path rule, and
    never reach anyone else's prompt block.
- **Lines (dcn-2612092232227840).** The prompt block shows, before the newest
  announcement per item: each request addressed to the reader, at most three
  one by one; each reply addressed to the reader, at most two one by one; then
  one line counting the requests and replies not shown, with `abcd status
  --list`; and, once, the reader's own standing request, as its asks ledger
  keeps it, with when it lapses and
  that retrying the reservation reads the answer (dcn-2612092147200213). Every
  one of these lines is one of the block's existing `maxNoteLines` (ten), never
  in addition to them. A request line names the requester (claimed), the held
  record and its expiry, the requester's item, the paths as the reader vouches
  for them (above), the three answers as commands carrying `--request <the
  request's commit>`, and ends with the line that a request grants nothing and
  the choice is the holder's. The same lines, at most three one by one and a
  count, are what a printing verb prints of the requests the tier holds
  judged and unmarked (Fetch, above), under the same shown-once marker,
  written only once they are printed. A
  request line is at most 768 bytes: its paths
  are shown whole, in order, while the line stays inside that bound, and the
  rest are counted on it (`and N more paths`); a reply line, of closed fields
  only, is at most 256 bytes. So the request and reply lines take at most 2,816
  bytes of the block, whatever is pushed. Each is shown at most once while it
  stands, by the dedupe rule (above). A reservation act that backs off over a hold
  that a request in this copy's asks ledger asked about adds one line naming
  the newest reply to that request, or that none has come and when the
  request lapses; a reply to a request not in the ledger is never named
  there (dcn-2612100041331808).
- **Answers (dcn-2612092147104597, dcn-2612092232372296,
  dcn-2612092244505546, dcn-2612092345259291, dcn-2612092345391183,
  dcn-2612092345555038).** The answer act fetches as
  every reserve act does, then finds the request the `--request` commit names,
  by that commit and never by standing: a kept request for the held record
  from the named requester's item, addressed to one of the reader's ids, with
  no reply of the reader's naming it, and either standing or ended only by the
  reader's own act, as the hold's newest tombstone or tip shows (the hold
  released by one of the reader's ids, or narrowed off any requested path,
  after the request was sent). Anything else is a refusal
  (exit 2) naming what was looked for; a newer request from any sender takes
  nothing from the one named. `--release` runs the release rows unchanged
  (this copy only, as today; another copy's hold refuses as today,
  iss-2611060809264429), and only once the tombstone reached origin is the
  reply pushed. `--footprint` runs the renewal rows with the footprint given,
  refused (exit 2, naming the path) unless every path lies `within` the held
  footprint and none shares a path of the named request by `sharedPath`, and
  refused (exit 2, naming why, nothing pushed) when the writer cannot write
  the narrowing: before any push the act measures the narrowed reservation
  and its longest tombstone against the message cap and the footprint rules
  as `prepare.go` measures a narrowed renewal, so the renewal rows never drop
  it and renew at the whole footprint. The reply `narrowed` is pushed only
  when the renewal's result reports the narrowing made (`Result.Narrowed`);
  a renewal that kept the whole footprint after all, which only a hold that
  changed between the fetch and the push can cause, is reported as made with
  no reply sent, exit 3, as the surface's back-off is (dcn-2612100041359384). `--decline` pushes the reply alone.
  The *answers ledger* (its format, writer and reader in
  `request_answers.go`, built in step 4, dcn-2612092345551373) keeps one
  entry per answer: the request commit, the answer, the held record, the
  requested paths, for a narrowing the commit the renewal pushed and its
  footprint, for a release the tombstone's commit, and the reply's commit
  once pushed. A release's or narrowing's entry is written once the act
  reached origin and before the reply is pushed; a decline's once its reply
  reached origin. The entry is written into the answering worktree's tier and
  into the tier of every worktree that keeps the hold's copy key, as
  `notePushed` writes a sibling's renewal through `heldBy` (`remote.go`), so
  the holding worktree's resume and reader read it whichever worktree
  answered. A reply push that fails after the act succeeded is reported as
  the act done and the reply not sent, with the reason, exit 2; running the
  same answer again finds the same request (ended by the reader's own act,
  not yet replied to) and the ledger's entry for it with no reply, and pushes
  the reply alone: no second tombstone and no second renewal.
- **Nothing answers on its own.** No caller but the answer form constructs a
  reply; the implement loop, the drain, build, land and the hooks call no
  answer path, and a renewal with a request standing builds the same message
  it builds without one.
- **An answer outlasts every loop reservation (dcn-2612092345259291,
  dcn-2612100041324758, dcn-2612100147531442, dcn-2612100148107321,
  dcn-2612100240097712, dcn-2612100309175131, dcn-2612100343483752, replacing the since-that-tip rule of
  dcn-2612092244512456).** The implement loop and the drain reserve a record
  this copy holds or held, on their own, in five places, all in
  `internal/core/implement/loop/reservation.go`: `reserveAgain` (at an `abcd
  build` resume and a drive's take-up), `reserveOnLeavingLand` (an issue lane
  leaving its landing for a fresh round), `reserveStart` (a new run's start,
  by `abcd build` or a drain's lane), `reserveForJudgement` (a drain move's
  hold while its judgement is awaited, `drain.go`), and `reserveKey` where
  any of them falls through to a fresh reservation. Today the first two
  widen a tip that does not cover what the run needs (`widenReservation`),
  and every one but `reserveOnLeavingLand` reserves a released record
  afresh, which would undo an answer. So an entry of the holding worktree's answers ledger governs
  every one of them for its record, with no relation to when the tip was
  written, any number of renewals between the answer and the reservation
  included. When the ledger holds two or more standing entries for one
  record, the newest governs, and no path any standing `narrowed` entry
  gave up is reserved by the loop on its own, but a path a lane's own
  widening or a step's opening named after the answer, within a requested
  path, which the stand-in then holds (below):
  - A `narrowed` entry: the *stand-in footprint* is the footprint the answer
    act itself pushed, as the entry keeps it, with the paths this copy's
    own-push record for the record holds beyond it, each entered there
    because a caller of this copy named it after the answer (a lane's
    widening's added paths; the holder's explicit `abcd reserve <record>
    --footprint` ends the entry instead, below), that share no path any
    standing entry asked for, but for a lane's widening's or a step's
    opening's added path that shares one only by lying within a requested
    path (`sharedPath` naming the added path as the deeper of the two,
    never the requested one), which the stand-in holds exactly, never the
    requested path itself nor any other path beneath it
    (dcn-2612100343483752); never a
    path read from a fetched tip, the tip's footprint `reserveAgain` and
    `reserveOnLeavingLand` join with `heldWith` today included
    (dcn-2612100147531442, replacing the stand-in clause of
    dcn-2612100041324758, which named no source for the later paths). It
    stands in for the step's packages or the found_at in all five places,
    and for the run record's widened paths, the third source a resume
    joins to them today (`reserveTaken` joins
    `heldWith(fp, widenedPathsFor(st, st.Key))`, and for a bundle member
    `heldWith(st.Bundle[m].Footprint, widenedPathsFor(st, id))`, in
    `reservation.go`): none of those `StageWidenedTo` lines is joined to the
    stand-in, so a path a lane widened to before the answer, which the
    answer gave up, is never reserved again, and one a lane widened to
    after it is already in the stand-in through the own-push record
    (dcn-2612100240097712). The same lines have a second reader:
    `widenOnto` (`widen.go`), which a receipt calls (`receipt.go`) to move
    the paths the run widened onto a handed-back issue's hold onto the hold
    that stays, a bundle member's or the lead's. Under a standing entry it
    moves no path any standing entry gave up, for either record: none of a
    record under a `released` entry and, under a `narrowed` one, only those
    the stand-in holds; it is a move of paths already held, not a lane's
    widening for a path its branch changes, so it writes no end. A member's
    hold is thus never widened onto a path the answer gave up, and a
    receipt is not refused because the requester now holds one
    (dcn-2612100309175131). It passes through the narrowing the step's packages pass through today
    (`inFlightFootprint`, `narrow.go`, and at an issue lane's landing that
    landing's narrowing), so a reservation never takes back a path the run's
    own landing narrowing dropped, and a tip the loop narrowed is renewed as
    it stands. The reservation renews the live tip as it stands only when
    this copy wrote it (its commit is the one this copy last pushed for the
    record, `pushedHere` in `renewdue.go`, the note `notePushed` writes),
    it covers the stand-in so narrowed, and every path of it lies within
    the stand-in; otherwise it reserves the stand-in alone, joining no path
    of the tip to it (over a live tip under this copy's id and copy key, a
    renewal at the stand-in, which narrows that tip where it names more), judged like any
    reservation; never the step's packages or the found_at whole, never a
    requested path, and never a path only a tip names. Of these two halves
    the second governs (dcn-2612100240097712): a live tip that covers the
    stand-in and also names a requested path or any path beyond the
    stand-in is narrowed to the stand-in, never renewed as it stands, and a
    live tip this copy did not write is never taken as the run's or the
    drain's hold, whatever it names. A run's start and a drain's judgement
    hold name to the own-push record the stand-in and nothing else, so a
    path that a tip another pusher wrote under the holder's id and copy key
    adds to the stand-in (a sentence) is never vouched: such a tip is
    replaced by the stand-in alone, and a renewal adds nothing to that
    record in any case. So a tip another
    pusher wrote narrower still under the holder's id and copy key is
    widened back to the stand-in and no further. A drain move counts a live
    tip as its hold (`ownHold`, `drain.go`) only when the rule above would
    renew it as it stands, never by the found_at; any other live tip under
    the holder's id and copy key is not the drain's hold, and the move
    reserves the stand-in for its judgement. The judgement hold a drain
    move kept (`st.Judging`'s hold, kept today while its commit is the tip,
    `drain.go`) is under the same rule: it stands only when its commit is
    the one this copy last pushed and the rule above would renew that tip
    as it stands, and is otherwise forgotten as a hold whose commit left the
    tip, so the gate reserves the stand-in for the judgement; and
    `reserveStart` handed a hold (`o.held`) takes it on the same terms
    (dcn-2612100309175131). So are the holds a forming bundle keeps,
    the lead's and each member's (`st.Forming`, matched today by commit
    alone in `renewForming`, `drain_lease.go`), and a member's hold the
    bundle's start is handed (`laneMember.held`, set in `openBundle`,
    `drain_form.go`, and written on the new run with nothing pushed for
    it, `loop.go`): each stands only when its commit is the one this copy
    last pushed and the rule above would renew that tip as it stands, and
    is otherwise lost as a hold whose commit left the tip, as today (a
    member's leaves the bundle, the lead's lets the bundle go); the start
    takes a member's handed hold only on the same terms and carries no
    member whose hold fails them (dcn-2612100343483752). The half-lease renewal
    (`renewReservation`) only narrows, as today, and is not a way back. It
    and the land fence's renewal re-sign the tip they find, as every
    renewal does today, so a tip forged between two of the five places is
    re-signed until the next of them narrows it to the stand-in or, under a
    `released` entry, backs off, and a run already going when such a tip is
    forged may land on it; this is accepted with the forged-reservation
    grounds, since any pusher can already hold a path by a forged tip, and
    the renewal adds nothing to the own-push record.
  - A `released` entry: no loop or drain reservation reserves the record
    again on its own. `reserveAgain`, `reserveOnLeavingLand`, a drive's
    take-up, `reserveStart` and `reserveForJudgement` each back off, as over
    another's hold, naming the release answer, its requester and `abcd
    reserve <record>`: a run waits, no new run starts on the record, and a
    drain move passes the issue over as contended. No live tip, whoever
    wrote it, is taken as a hold under a `released` entry: `ownHold` counts
    none, so a fresh tip pushed under the holder's id and copy key after
    the release neither skips the judgement hold's back-off nor hands
    `reserveStart` a hold to start on (dcn-2612100240097712). Nor is a
    kept judgement hold: under a `released` entry the drain forgets it
    whatever the tip's commit, so a reservation branch set back to the
    commit that hold named, by a pusher where the remote takes a rewind,
    skips no back-off, and `reserveStart` handed a hold backs off as when
    handed none. Nor is a forming bundle's kept hold on the record: a
    member's leaves the bundle and the lead's lets the bundle go, whatever
    the tip's commit, so a branch set back to the commit the hold named
    keeps no member, the bundle opens without it, and a bundle's start
    handed that member's hold carries no such member
    (dcn-2612100343483752). The reservation branches' non-fast-forward ruleset
    (`.abcd/work/rulesets/abcd-reserve-branches.json`) refuses such a
    rewind in this repository as well, but the rule does not rest on it
    (dcn-2612100309175131). The entry ends only at
    the holder's explicit `abcd reserve <record> --footprint`, which is
    judged like any reservation, so a run started after it, and that run's
    resumes, reserve as today.
  - A `narrowed` entry ends when a path equal to one of its requested
    paths or containing it (by `sharedPath`, the requested path being the
    deeper of the two, so the requested file itself and the directory above
    a requested file alike) is named again
    through an act of this copy judged for overlap like any reservation: a
    lane's own widening (`widen.go`), for a path its branch changes or at a
    step's opening to its packages (`holdOpeningStep`), which is a new
    reservation of that path and backs off over the requester's hold as over
    any other, or the holder's explicit `abcd reserve <record> --footprint`.
    Such a widening or opening whose added path lies within a requested
    path and is not equal to it (a file beneath a requested directory)
    leaves the entry standing: the added path, which a caller named after
    the answer and the act judged for overlap, enters the own-push record
    and the stand-in grows by exactly that path, never by the requested
    path nor by any other path beneath it, so the next resume, take-up and
    drain move renew the tip as it stands and the rest of the requested
    directory stays given up (dcn-2612100343483752, replacing the within half of
    dcn-2612100309175131's sharing rule, which ended the entry there and
    let the next resume widen back to the record's footprint, the
    requested directory included, backing off over the requester's hold).
    Either kind ends when the record is finished on the default branch.
  - An entry ends only by a write into the answers ledger that this copy's
    own act makes once its push reached origin, never by what a tip shows
    (dcn-2612100148107321): the reserve verb's fresh reservation form
    (`internal/surface/cli/reserve.go`, never `--renew`, `--ask` or
    `--answer`) writes the end of every `released` or `narrowed` entry for
    its record through the ledger's writer (`request_answers.go`), whether
    claim reports the act `reserved`, `renewed` or `taken_over` (an explicit
    reservation over this copy's own live narrowed hold is a renewal, the
    `j.mine && j.thisCopy` row of `remote.go`, dcn-2612100240097712, and one
    over a hold another holder took after a release and let lapse past the
    take-over margin, or over the person's other copy, is a take-over, the
    `ActTakenOver` rows of `remote.go`, dcn-2612100309175131), and a
    widening or a step's opening any of whose added paths equals or
    contains a requested path (`sharedPath`, above) writes the end of that
    `narrowed` entry (`widen.go`); one whose added paths lie only within
    requested paths writes no end. A tip
    another pusher wrote under the holder's id and copy key, naming a
    requested path or reserved afresh, ends nothing.
  - A `narrowed` or `released` reply another pusher wrote onto the holder's
    branch is not in the ledger and governs nothing.

### How each criterion is met

C1 and C2: step 3. C3: step 3 (not public, embargo, release subject). C4: steps
2, 4 and 6. C5: step 4 (the hook path stays `PromptNotes`, held by the existing
deadline tests and one new one). C6, C7 and C8: step 5, and C7's resume: step 6. C9: step 6. C10, C11 and
C14: step 4. C12: steps 4 and 5. C13: steps 3 and 4. C15: step 6. C16: step 1.

## Footprint

- packages: internal/core/claim/announce.go, internal/core/claim/message.go, internal/core/claim/request.go, internal/core/claim/request_judge.go, internal/core/claim/request_asks.go, internal/core/claim/request_answers.go, internal/core/claim/request_answer.go, internal/core/claim/remote.go, internal/core/claim/prepare.go, internal/core/claim/renewdue.go, internal/core/claim/crowd.go, internal/core/claim/status.go, internal/core/claim/status_index.go, internal/core/claim/status_notes.go, internal/surface/cli/announce.go, internal/surface/cli/reserve.go, internal/surface/cli/status.go, internal/surface/cli/build.go, internal/core/implement/loop/reservation.go, internal/core/implement/loop/widen.go, internal/core/implement/loop/drain.go, internal/core/implement/loop/drain_lease.go, internal/core/implement/loop/drain_form.go, internal/core/implement/loop/loop.go, commands/reserve.md, commands/announce.md, commands/status.md, docs/reference/cli/commands.md, docs/reference/cli/commands/reserve.json, .abcd/development/brief/04-surfaces/37-reserve.md, .abcd/development/brief/04-surfaces/38-announce.md, .abcd/development/brief/04-surfaces/39-status.md, .abcd/development/brief/02-constraints/03-invariants.md
- tests: internal/core/claim/request_test.go, internal/core/claim/request_fetch_test.go, internal/core/claim/request_ask_test.go, internal/core/claim/request_read_test.go, internal/core/claim/request_answer_test.go, internal/core/implement/loop/reservation_request_test.go, internal/surface/cli/announce_request_kinds_test.go, internal/surface/cli/reserve_ask_test.go, internal/surface/cli/reserve_answer_test.go, internal/surface/cli/status_request_test.go, internal/surface/cli/request_shown_test.go, internal/surface/cli/implement_request_test.go, internal/surface/cli/release_request_e2e_test.go

## Steps

1. The two kinds, their trailers and the validator
   - criteria: 16, 10 (the validator half)
   - needs: none
   - packages: internal/core/claim/announce.go, internal/core/claim/message.go, internal/core/claim/request.go, internal/surface/cli/announce.go, commands/announce.md, .abcd/development/brief/04-surfaces/38-announce.md
   - tests: internal/core/claim/request_test.go: a request and a reply composed by the writer read back through the reader's validator with every field; a request with no `Abcd-For`, no `Abcd-Holder`, no path, seventeen paths, a path the footprint grammar refuses, a line outside its trailers, a trailer not written exactly or an `Assisted-by` other than abcd's label reads as not an announcement, each with its fixed reason; a request whose `Abcd-Holder` or `Abcd-Sender`, or a reply whose `Abcd-To` or `Abcd-Sender`, is a GitHub username and not a holder id, likewise, and a request or reply read from a status branch named by a username likewise, while a `merging` announcement on that branch is still read; a reply whose `Abcd-Answer` is another word, or whose `Abcd-Request` is not a full object name, likewise; a `merging` announcement carrying `Abcd-For` is refused, so the five kinds keep exactly today's keys; a request of sixteen paths of ordinary length fits the message cap, and one whose paths carry it past the cap is refused before any push. internal/surface/cli/announce_request_kinds_test.go: `abcd announce release-request itd-N` and `abcd announce release-reply itd-N` exit 2 naming `abcd reserve` and push nothing to a bare origin. Each fails before the change (the kinds are unknown) and passes after, but the `merging` case, refused today as text outside the trailers, which holds the boundary and passes before and after.

2. A reservation act reads the status branches
   - criteria: 4 (the fetch half)
   - needs: 1
   - packages: internal/core/claim/remote.go, internal/core/claim/announce.go, internal/core/claim/status.go, .abcd/development/brief/02-constraints/03-invariants.md (invariant 7's reservation clause), .abcd/development/brief/04-surfaces/37-reserve.md
   - tests: internal/core/claim/request_fetch_test.go: against a bare origin holding a status commit pushed after the checkout last fetched, a fresh reserve, a renewal and a release each leave that commit under the status tracking prefix; an origin listing that names a status branch by a name neither a holder id nor a lower-case username leaves it unfetched and counted; a status listing that fails leaves the reservation act made, the status namespace's unread note written and the act's result naming the status as not read; `TestStatusFetchFailureNeverFailsRenewal`: with the reservation refspecs answering and the status fetch made to fail, and in a second case made to run past its time bound, a renewal at half the lease and a fresh reserve are each made, judged on a reservation view whose fetch stamp is this act's, inside the status fetch's bound, with the unread note written; the same test fails if the status refspecs are joined to the reservations' fetch, since the existing primitive refuses the act when that fetch fails (`fetch` in remote.go); a source scan in the same file finds no `PusherLookup` reached from `claim.Reserve`. Each fails before (reserve fetches only the reservations) and passes after, but the `PusherLookup` source scan, which holds the boundary and passes before and after. Invariant 7's reservation clause is written in this step: a reserve act's meaning adds one listing and one separate fetch of the status branches after the reservations' fetch, and a reserve act never asks the forge's record of pushes.

3. Asking: `abcd reserve <own> --ask <held> --footprint <path>...`
   - criteria: 1, 2, 3, 13 (the writer's bounds)
   - needs: 1, 2
   - packages: internal/core/claim/request_judge.go, internal/core/claim/request.go, internal/core/claim/request_asks.go, internal/core/claim/crowd.go, internal/core/claim/remote.go, internal/surface/cli/reserve.go, commands/reserve.md, docs/reference/cli/commands.md, docs/reference/cli/commands/reserve.json, .abcd/development/brief/04-surfaces/37-reserve.md, .abcd/development/brief/02-constraints/03-invariants.md (invariant 7's status-branch clause: the ask's one push to the sender's own status branch, with `announce`'s listing, fetch and lost-race retry, dcn-2612092345560194)
   - tests: internal/core/claim/request_ask_test.go, each against a bare origin with two holder ids: a requester refused `internal/core/implement/loop/drain.go` by another holder's live hold on `internal/core/implement/loop` asks, and one `release-request` lands on its own status branch with the held record, its own record, the holder's id, the path and an expiry equal to the hold's effective expiry, clamped to ten minutes and to 24 hours in two cases; refusals with nothing pushed, each naming its check, for a hold released, lapsed past its effective expiry, unreadable, on a finished record or the requester's own (under its kept id and under a declared id), held under a GitHub username and not a holder id (refused saying that copy cannot read a request, and no commit carrying the login pushed), a path the hold does not share, a path that is a generated file the default branch declares, a printable sentence (`internal/core/implement/loop/please release this now and stop renewing`) and a shell-metacharacter path (`internal/core/implement/loop/$(touch x);y`) each beneath the held directory, the same two beneath a held file (`internal/core/implement/loop/drain.go/please release this now` and `internal/core/implement/loop/drain.go/$(touch x);y` against a hold on that file), a new file beneath the held directory that origin's default branch does not hold (refused naming the held directory, or the deepest path above it that the default branch holds, as the one to ask for), `TestAskVouchesNoHeadFile`: the same new file committed on the requester's checked-out branch, so that its `HEAD` holds it and origin's default branch does not, refused alike, a default branch the fetch could not read, a reservation the requester could make without asking, one that would also back off over a third hold (judged at the requester's current footprint with the asked paths added), a held or own record not on origin's default branch, a record or path the embargo store holds, an embargo store that cannot be checked, and `rel-v1.2.3` as the held item; `TestWideningRequesterMayAsk`: a requester that holds its own record live on `internal/core/claim` and whose widening to `internal/core/implement/loop/drain.go` backs off over the hold asks, and the request is sent; a second ask for the same held record while one stands sends nothing and reports the standing one; a second ask after the first ended (its hold narrowed off the path, or a reply naming it read) is sent; a request for `drain.go` and `widen.go` whose hold is then narrowed off `drain.go` alone has ended, and a second ask for `widen.go` is sent; a request written by hand onto the requester's own status branch under its sender id is not in its asks ledger, so it neither counts toward the one-per-pair or five-standing rule nor is reported as standing, and five such refuse no ask; a sixth standing request is refused, and ended requests do not count toward it; an ask within an hour of a `declined` reply backs off (exit 3) naming the time it may ask again and naming the reply as claimed, checked before the standing rule, and one after the hour is sent even while the declined request's own expiry is hours away; `TestDeclineBacksOffOnlyOwnAsk`: a `declined` reply written by hand onto the holder's status branch under the holder's id, addressed to the requester and naming a request commit not in its asks ledger, backs nothing off, and the requester's first ask for that held record is sent. internal/surface/cli/reserve_ask_test.go: the flag combinations refused as usage errors (with `--release`, `--take-over`, `--lease`, `--answer`, `--request`, without `--footprint`), exit codes 0, 2 and 3, and the JSON document's fields. Each fails before (no ask form) and passes after.

4. Reading: the intake, the judgement on read, the lines
   - criteria: 4, 5, 10, 11, 12 (the reader half), 13 (the reader's bounds), 14
   - needs: 1, 2, 3
   - packages: internal/core/claim/status.go (the intake's judgement under the status fetch's deadline), internal/core/claim/status_index.go, internal/core/claim/status_notes.go, internal/core/claim/request.go, internal/core/claim/request_judge.go, internal/core/claim/request_answers.go (the answers ledger's format, writer and reader), internal/core/claim/remote.go, internal/core/claim/prepare.go (the paths a caller named, handed to the act beside the footprint), internal/core/claim/renewdue.go (the own-push record beside `notePushed`), internal/surface/cli/status.go, internal/surface/cli/reserve.go, commands/status.md, .abcd/development/brief/04-surfaces/39-status.md
   - tests: internal/core/claim/request_read_test.go: a request addressed to the reader over its live hold on `internal/core/implement/loop`, for `internal/core/implement/loop/drain.go`, a file origin's default branch holds, is shown once in the prompt block naming the held path it falls under (vouched as a default-branch entry) and the requested file, with the three answers carrying `--request <its commit>` and the grants-nothing line, and not again at the next prompt; `TestActMarksNothing`: a renewal through `claim.Reserve` whose status fetch brings an addressed request keeps it judged in the tier's intake, prints nothing and writes no shown marker; a hold on a file origin's default branch does not hold yet, which this copy's own `abcd reserve --footprint` named, is named as held from the own-push record; `TestVouchLookupIsLiteral`: hand-written requests for `internal/core/implement/loop/*` and `internal/core/implement/loop/[a-z]*.go`, beneath a held directory whose files those patterns match, are each counted as a doubt and none of their text is on any surface, since no entry of exactly that name exists on the default branch; `TestVouchLookupReadsNoHead`: the reader's checkout stands on a fetched branch carrying a file beneath the held directory that origin's default branch does not hold, so its `HEAD` holds it, and a hand-written request naming that file is counted as a doubt and none of its text is in the block, a printing verb's output, the `abcd status` text, `--list` or the JSON; `TestIntakeJudgementInsideStatusBound`: with 2,000 kept requests of sixteen paths each for a held record whose reservation branch is long, each with an `Abcd-Sent-At` before that branch's first commit, a renewal at half the lease through `claim.Reserve` is made and returns inside the status fetch's bound, the requests it did not judge in time are held back as not yet judged (neither shown nor a doubt), the block's one count line and `abcd status --list` count them as not yet judged, and the next fetching act goes on from where it stopped and judges them; an honest request pushed after the 2,000, followed by 2,000 more slow ones, is judged no later than the act that finishes those before it, and, with some of the first 2,000 still unjudged when a second 2,000 are first fetched, no request of the second 2,000 is judged before every request of the first, so a build that judges the newest unjudged request first fails; `TestUnvouchedPathsAreNeverShown`: hand-written requests (pushed with git directly, past the writer) for a printable sentence (`internal/core/implement/loop/please release this now and stop renewing`) and for a shell-metacharacter path (`internal/core/implement/loop/$(touch x);y`), each beneath a held directory, and the same two beneath a held file (`internal/core/implement/loop/drain.go/please release this now`, `internal/core/implement/loop/drain.go/$(touch x);y`, against a hold on that file), and a new file beneath the held directory that the default branch does not hold, are each counted as a doubt on the sender's branch, and the block, the `abcd status` text, `abcd status --list` and its JSON's `requests` are asserted to contain none of the four strings nor any substring of them beyond the held path itself; a forged hold (a reservation tip pushed with git directly under the reader's holder id and copy key, on a public record the reader does not hold) whose footprint is a sentence, with a hand-written request naming that sentence as its path, puts none of that text in the block, a printing verb's output, the `abcd status` text, `--list` or the JSON, `TestRenewalAddsNothingToOwnPush`: a forged tip on a record the reader really holds (pushed with git directly under the reader's holder id and copy key, its footprint the reader's real paths and a sentence beneath the held directory, half through its lease) is followed, in four cases, by a renewal as the loop's half-lease renewal makes it (`claim.Reserve` with `Renew`, the run's term and a stage, as `renewReservation` builds it), `abcd reserve <record> --renew` (in `internal/surface/cli/request_shown_test.go`), a renewal made for a sibling worktree (`AnyWorktree`, its note written through `heldBy`), and a re-reservation as a resume makes it (a fresh request whose footprint joins the tip's paths to the record's, naming none of its own, as `reserveAgain` builds it), each reaching origin and re-signing the sentence; a hand-written request then names the sentence as its path, and none of its text is in the block, the printing verb's output, the `abcd status` text, `--list` or the JSON, the own-push record holding afterwards only the paths it held before; the same two strings in a request that has ended (its hold released, or its expiry passed) and in a third party's request addressed to another holder are likewise absent from `abcd status --list` and the JSON, each listed with its path counted; hand-written requests naming a path the hold's tip never shared, an `Abcd-Holder` that is not the held hold's holder, a sender that is not the branch owner, or text outside the trailers are likewise not shown by any field and are counted as doubts, while an ordinary announcement on the same branch is still shown; `TestEndedRequestIsNoDoubt`: a request ends, is not shown and is counted as no doubt, with `abcd status --list` naming it ended and why, when the hold is released, lapses, is narrowed off the requested path or its record is finished on the default branch, when a reply naming it is read, and when its expiry passes, including in a checkout that first fetches the request only after the release or narrowing; when the hold passes to another holder after the request named the holder of the tip standing when it was sent, including in a checkout that first fetches it only after the take-over, while a request whose `Abcd-Holder` was not that tip's holder is a doubt; and when a request for two paths has its hold narrowed off one of them; a request from a requester that after asking reserved the free files of its own record still stands and is shown; four requests to one holder show three lines and a count naming `abcd status --list`; `TestReaderHoldsItsOwnBars`, seeding the answers ledger through its own writer (`request_answers.go`): after a `declined` reply this copy's answer act pushed for itd-X, a hand-written request for itd-X from a new sender id within the hour is counted, not shown, and one after the hour is shown; a `declined` reply written onto the reader's branch by another pusher bars nothing; the same held record, requester's item and paths in a new commit, from the same sender and from a freshly minted sender id, is not shown again while the first stands, and the same ask sent after the first ended (its expiry passed, or its decline's hour over) is shown; four requests for one held record from four sender ids within 24 hours show three and count the fourth; `TestRequestLinesAreBounded`: five senders each push a request of sixteen paths at the longest the message cap admits, every path an entry of the default branch beneath the held directory, and six replies addressed to the reader, and each request line is at most 768 bytes with its unshown paths counted on it, each reply line at most 256 bytes, the request and reply lines together at most 2,816 bytes, and the block at most `maxNoteLines` lines and its count line; a reply of `released` over a still-live hold, of `narrowed` over a footprint still sharing a requested path, or from a sender other than the hold's holder is shown as doubtful with its reason, and a `released` reply over a hold reserved again after the reply was sent is not; a reply addressed to the reader, naming a request in its asks ledger, is shown once; a request written onto the reader's own status branch under its sender id by another pusher, with a `declined` reply to it from the holder's id addressed to the reader, is counted and listed by `abcd status --list` and not shown, and a retried reservation that backs off over that hold names no reply; a request whose `Abcd-Sent-At` runs an hour behind, sent over a hold reserved half an hour before it was fetched, is judged against that hold and shown, not counted as a doubt; a third party's request, addressed to another holder, is no doubt; the reader's own standing request is shown once with when it lapses; a third party's request appears in `abcd status --list` and its JSON and in nobody else's block. internal/surface/cli/status_request_test.go: the text and JSON of `abcd status` carry `requests` and `replies` with their fields, ended requests and doubts; `TestPromptHookFetchesNothingForRequests`: with origin unreachable and a request kept from an earlier fetch, the prompt router returns inside the hook's budget, starts no git process that talks to a remote, and shows the request with the fetch's age, while a request kept by the prompt hook's own intake that no fetching act has judged is held back as not yet judged, neither shown nor a doubt; `TestRequestsLeaveRulesBudget`: the prompt router run over the maximal view of `TestRequestLinesAreBounded` and over the same view without the two kinds, with a prompt that recalls rule domains, leaves a rules budget (`rules.RulesBudget` of the reserved bytes) that falls by at most 2,816 bytes between the two and stays above zero, and the hook's whole output stays inside `rules.InjectionBudgetBytes`. internal/surface/cli/request_shown_test.go: `TestReservePrintsThenMarksRequest`: `abcd reserve <record> --renew` whose fetch brings an addressed request prints the line in its text and its JSON and only then writes the shown marker, so the prompt router that follows does not show it again; `TestSilentRenewalLeavesRequestForPrompt`: a renewal by `abcd implement heartbeat` (`claim.RenewHeld`) and by the load gate's `claim.RenewDue` whose fetch brought an addressed request prints nothing of it and writes no marker, and the next prompt router shows it; `TestReservePrintsWhatSilentActsFetched`: after `claim.RenewHeld` fetched an addressed request and marked nothing, `abcd reserve <another record> --footprint <path>`, whose own fetch brings nothing new, prints the request's line and then marks it, and the prompt router that follows does not show it again; `TestReserveBackOffPrintsRequest`: after `claim.RenewHeld` fetched an addressed request and marked nothing, `abcd reserve <another record> --footprint <path>` that backs off (exit 3) over a peer's hold prints the request's line in its text and in its JSON beside the refusal, then marks it, still exits 3, and the prompt router that follows does not show it again. Each fails before (the intake drops the new kinds as doubtful commits) and passes after, `TestPromptHookFetchesNothingForRequests` included, since before this step no request is shown, and `TestIntakeJudgementInsideStatusBound` included, since an unbuilt intake drops the new kinds, so no later act judges them and nothing counts them as not yet judged (dcn-2612100309175131, correcting the earlier claim that it passes before); but the negative cases (a request counted as a doubt or held back with none of its text on any surface, `TestVouchLookupIsLiteral`, `TestVouchLookupReadsNoHead` and `TestRenewalAddsNothingToOwnPush` among them, a reply not shown) hold the boundary and pass before and after.

5. Answering: `abcd reserve <held> --answer <for> --request <commit>` with `--release`, `--footprint` or `--decline`
   - criteria: 6, 7, 8, 12 (the requester's back-off line)
   - needs: 3, 4
   - packages: internal/core/claim/request_answer.go, internal/core/claim/remote.go, internal/core/claim/crowd.go, internal/surface/cli/reserve.go, commands/reserve.md, docs/reference/cli/commands.md, docs/reference/cli/commands/reserve.json, .abcd/development/brief/04-surfaces/37-reserve.md, .abcd/development/brief/02-constraints/03-invariants.md (invariant 7's status-branch clause: the answer's one push to the holder's own status branch, dcn-2612092345560194)
   - tests: internal/core/claim/request_answer_test.go: `--release` from the holding copy pushes the tombstone and then a `released` reply naming the request, in that order on origin; from another copy it is refused as a release is today, with no reply pushed; a release push refused by origin leaves no reply; `--footprint` naming files inside the held directory and not the requested file renews and replies `narrowed`, and those files enter the own-push record, and one naming the requested file, or a path outside the held footprint, is refused naming the path with nothing pushed; `--footprint` naming eighty files of a held directory, a narrowing whose message passes the 4096-byte cap, is refused (exit 2) naming the cap, with no renewal and no reply on origin, and a renewal whose result reports no narrowing sends no reply and exits 3; `--decline` pushes a `declined` reply and leaves the hold's tip unchanged; each answer is kept in the answers ledger with its answer, record, requested paths and, for a narrowing, the footprint and commit the renewal pushed, the release's or narrowing's entry written before its reply is pushed; an answer made from a sibling worktree of the holding one writes its entry into both worktrees' tiers; an answer whose `--request` names no kept request, a request from another requester's item, or one not addressed to the reader is refused; with a newer request for the same requester's item pushed by another sender between the prompt and the answer, the reply's `Abcd-Request` names the commit given, the narrowing is judged against that request's paths and the refusal names only a path the shown line named; a reply push that fails after a release reports the release made and the reply not sent, and a rerun of the same answer, the request now ended by the release, finds it by its commit and its ledger entry with no reply, and pushes the reply alone, origin's reservation branch holding one tombstone; likewise after a narrowing, origin's reservation branch holding one narrowing renewal and no second; the requester's retried reservation that still backs off names the newest reply, or that none came and when the request lapses. internal/surface/cli/reserve_answer_test.go: the flag combinations (`--answer` with none or two of `--release`, `--footprint`, `--decline`; `--answer` without `--request`; `--request` or `--decline` without `--answer`) refused as usage errors, the exit codes and the JSON's `reply`. Each fails before (no answer form) and passes after.

6. Nothing answers on its own, and two machines with only the remote
   - criteria: 4 (the act's output in a run), 7 (an answer outlasts every loop reservation), 9, 15
   - needs: 5
   - packages: internal/core/implement/loop/reservation.go (`reserveAgain`, `reserveOnLeavingLand`, `reserveStart`, `reserveForJudgement` and `reserveKey` read the answers ledger, and `reserveStart` and `reserveForJudgement` name to the own-push record only the footprint their caller read from the record or the stand-in, never a tip's path; under a `narrowed` entry a reservation pushes the stand-in alone, joining no tip path and none of the run record's widened paths `reserveTaken` joins today, and renews a live tip as it stands only when this copy wrote it (`pushedHere`), it covers the stand-in and no path of it lies beyond the stand-in; `reserveStart` handed a hold (`o.held`) takes it only on those terms and under a `released` entry backs off as when handed none; no answering path), internal/core/implement/loop/drain.go (`ownHold` reads the stand-in footprint, counts a live tip only when the stand-in rule would renew it as it stands, and under a `released` entry counts none; the kept judgement hold stands on the same terms, never by its commit alone, and is forgotten under a `released` entry), internal/core/implement/loop/drain_lease.go (`renewForming` keeps a forming bundle's hold, the lead's or a member's, only on `ownHold`'s terms, never by its commit alone, and under a `released` entry loses it, a member leaving the bundle and the lead letting it go), internal/core/implement/loop/drain_form.go (`openBundle` hands a member's hold, `laneMember.held`, only on the same terms, and opens the bundle without a member whose hold fails them), internal/core/implement/loop/loop.go (a bundle's start takes a member's handed hold only on `reserveStart`'s terms for `o.held` and carries no member whose hold fails them), internal/core/implement/loop/widen.go (a widening names the paths it adds to the own-push record; one any of whose added paths equals or contains a requested path, as claim's `sharedPath` judges it, writes the end of that `narrowed` entry, and one whose added paths lie only within requested paths writes no end, the stand-in growing by exactly those paths; `widenOnto` moves no widened path any standing entry gave up, none under a `released` entry, and writes no end), internal/surface/cli/build.go (`abcd implement step` and `abcd implement receipt` read the tier once the loop call returns, whatever it returned, print the judged, unmarked request lines in their text and JSON beside the step result, the refusal `loopFail` renders or the back-off, then mark them shown), internal/surface/cli/reserve.go (the verb's fresh reservation form writes the end of every answers-ledger entry for its record once its push reached origin, whether claim reports the act `reserved`, `renewed` or `taken_over`, the one place the holder's explicit reservation ends an entry, so a forged tip cannot stand for it), internal/core/claim/request_answers.go (the entry's end, written by the ledger's own writer), .abcd/development/brief/04-surfaces/37-reserve.md
   - tests: internal/core/implement/loop/reservation_request_test.go: with a standing request to a lane's hold, the loop's renewal at half the lease, a drain's re-reserve and the land stage's renewal build the same reservation message they build with no request (footprint, lease and stage compared field by field) and push no status commit; a source scan in the same test finds no caller of the answer path outside the reserve verb's answer form; `TestAnswerOutlastsReReservation`: a run holding `internal/core/implement/loop` whose holder answered `--footprint` with two files in it reserves the directory again in none of these, renewing the narrowed tip as it stands and not backing off over the requester's hold on `drain.go`: its next `abcd build` resume, a second resume after the first, a resume after a half-lease renewal wrote a newer tip, a drive's take-up, and an issue lane leaving its landing for a fresh round (`reserveOnLeavingLand`); the same with the answer made from a sibling worktree of the holding one; a tip pushed by hand under the holder's id and copy key, narrower than the answered footprint and dated before the reply, is widened back to the answered footprint at the next resume and no further; after a `--release` answer, a resume and a drive's take-up reserve nothing and refuse naming the release answer and `abcd reserve`; a later lane that needs `drain.go` widens and backs off over the requester's hold, and once it holds `drain.go` again the entry governs nothing; a resume whose answers ledger holds no entry, or whose only `narrowed` reply is one another pusher wrote onto the holder's branch, widens as today; `TestAnswerGovernsStartAndDrain`: after a `--release` answer on an issue, a drain move whose judgement hold's tip changed passes the issue over as contended and reserves nothing, and a new run's start (by `abcd build` and by a drain's lane) reserves nothing and refuses naming the release answer and `abcd reserve`; after a `--footprint` answer the drain move counts the narrowed tip as its hold and renews nothing at the whole found_at; `TestResumeKeepsLandingNarrowing`: an intent run whose holder answered `--footprint c.go d.go` during step 1, whose landing's renewal then dropped both, resumes after a peer reserved `c.go` without backing off, renewing its tip as it stands; `TestNewestNarrowingGoverns`: two narrowing answers on one record, the first keeping `c.go`, `d.go` and `b.go` and the second `c.go` and `d.go`, and the next resume, take-up and drain move reserve `b.go` in none of them; `TestLoopRenewalAddsNothingToOwnPush`: a forged tip on the run's record carrying a sentence beneath the held directory, followed in five cases by the loop's own `renewReservation` at half the lease, an `abcd build` resume (`reserveAgain`) that renews, a lane's widening (`widenHold`) of a file its branch changes, a resume whose forged tip carries the sentence but lacks a path the run needs, so it takes `reserveAgain`'s widening row through `widenReservation`, and an issue lane leaving its landing for a fresh round (`reserveOnLeavingLand`), then a hand-written request naming the sentence, puts none of its text in the block or the output of `abcd implement step`, and the own-push record holds afterwards only the paths it held before and, for the widening, the paths it added; `TestStandInReadsNoTip`: under a `narrowed` entry keeping `c.go` and `d.go`, a tip pushed by hand under the holder's id and copy key naming `c.go` and a sentence beneath the held directory; a new run's start (by `abcd build` and by a drain's lane) and a drain's judgement hold each reserve, pushing `c.go` and `d.go` and no path of that tip's; a hand-written request then names the sentence, and none of its text is in the block, a printing verb's output, the `abcd status` text, `--list` or the JSON, and the own-push record holds no path of the tip's; `TestOwnPushNamesLoopPaths`: a new run's start on a spec whose step packages name a file origin's default branch does not hold yet, a drain's judgement hold on an issue whose found_at names such a file, and a lane's widening to such a file its branch creates each reach origin, and a request for exactly that file is then shown naming it, vouched from the own-push record, where without the wiring it reads as a doubt; `TestForgedTipEndsNoEntry`: a tip pushed by hand under the holder's id and copy key naming a requested path of a `narrowed` entry, and a fresh reservation tip pushed the same way after a `released` entry, end neither: the next resume still reserves the stand-in alone, and still backs off naming the release answer (the holder's explicit reservation that ends them is `TestExplicitReserveEndsEntry`, below); `TestStandInDropsWidenedPathsGivenUp`: an intent run at step 1 holding `internal/core/claim`, whose lane's receipt widened the hold to `internal/core/implement/loop/drain.go` (a `StageWidenedTo` line in the run record), answers a request for `drain.go` with `--footprint internal/core/claim`, and the next `abcd build` resume and a drive's take-up each reserve `internal/core/claim` alone, never `drain.go`, and do not back off over the requester's hold on it; a second path the lane widened to before the answer, which the answer dropped though no request named it, is not reserved either; the same for a bundle member whose widened path the answer gave up; and, through `widenOnto`, a drain run with lead iss-A and member iss-B whose lane widened A's hold by name to two paths P and Q its branch does not change, A's holder answering a request for P alone with A's found_at, which gives up both: the receipt that hands A back alone moves neither P nor Q onto B's hold in either case, B's tip naming no P and no Q whether or not the requester has reserved P, Q given up in the answer though no request named it, and the receipt is not refused while the requester holds P or another account holds Q; after a `--release` answer on A, the receipt moves none of A's widened paths onto B's hold; `TestWideningWithinRequestedPathGrowsStandIn`: a run holding `internal/core/claim` and `internal/core/implement/loop`, whose holder answered a request for the directory `internal/core/implement/loop` with `--footprint internal/core/claim`, after which the requester reserved `internal/core/implement/loop/new.go` for its own record, then widens, while nobody else holds it, to `internal/core/implement/loop/drain.go`, a file its branch changes: the widening writes no end, the entry still stands, `drain.go` enters the own-push record and the stand-in, and the next resume, a resume after a half-lease renewal, a drive's take-up and a drain move each renew the tip `internal/core/claim` and `internal/core/implement/loop/drain.go` as it stands, push no renewal dropping `drain.go`, reserve neither `internal/core/implement/loop` nor any other path beneath it, and do not back off over the requester's hold on `new.go`; a build that ends the entry on an added path within a requested one fails it, its resume widening to the record's footprint and backing off over that hold; `TestWideningCoveringRequestedPathEndsEntry`: a run holding `internal/core/claim` and `internal/core/implement/loop`, whose holder answered a request for `internal/core/implement/loop/drain.go` with `--footprint internal/core/claim` and `internal/core/implement/loop/widen.go`, then widens, while nobody else holds it, to `internal/core/implement/loop/drain.go` itself: the widening writes the end, and the next resume reserves as today; the same for a step's opening to `internal/core/implement/loop`, which contains the requested file: the opening writes the end, and the next resume, take-up and drain move renew that tip as it stands; a build that ends the entry only on an added path equal to a requested one fails the second half, and one that ends it on no widening fails both; `TestReleasedEntryTakesNoTipAsHold`: after a `--release` answer on an issue, a fresh tip pushed by hand under the holder's id and copy key covering its found_at; a drain move passes the issue over as contended, takes no judgement hold, starts no run and pushes nothing, and an `abcd build` resume backs off naming the release answer; a drain move that reserved the issue for its judgement and kept that hold's commit, a `--release` answer made while the judgement is awaited, and the reservation branch set back by hand (a forced push to the bare origin, which carries no ruleset) to the kept commit: the next drain move forgets the kept hold, passes the issue over as contended, pushes nothing and starts no run, and `reserveStart` handed that hold backs off naming the release answer; a drain with a bundle cap above 1 forming a bundle on lead L, with member M judged and joined and its hold's commit kept in `st.Forming`, a `--release` answer on M while the next candidate's judgement is awaited, and `abcd/reserve/M` set back by hand to that kept commit on the bare origin, which carries no ruleset: the next drain move loses M's hold, the bundle opens without M (or, where M was all it carried beside L, as L's lane alone), no run carries M and nothing is pushed for M, and a bundle's start handed M as a member with that hold carries no M; `TestNarrowedEntryNarrowsCoveringTip`: under a `narrowed` entry keeping `c.go` and `d.go` that gave up `drain.go`, a tip pushed by hand under the holder's id and copy key naming `c.go`, `d.go` and `drain.go`, which covers the stand-in, is not renewed as it stands: the next resume pushes a renewal at `c.go` and `d.go` alone, and a drain move does not count it as its hold and reserves the stand-in for its judgement; a tip pushed by hand naming exactly `c.go` and `d.go` is likewise not taken as the hold, and the resume pushes its own renewal at the stand-in. internal/surface/cli/implement_request_test.go: `TestExplicitReserveEndsEntry`, run through the reserve verb's own surface, never `claim.Reserve` and the ledger's writer called directly, since `internal/core/implement/loop` cannot call the verb: after a `--release` answer, the holder's `abcd reserve <record> --footprint <path>` is judged like any reservation, writes the end into the answers ledger once its push reached origin, and a resume, a new run's start (by `abcd build` and by a drain's lane) and their resumes then reserve as today; under a `narrowed` entry, after a tip pushed by hand naming a requested path ended nothing, the holder's `abcd reserve <record> --footprint` writes the end and the next resume reserves as today; an explicit `abcd reserve <record> --footprint` over this copy's own live narrowed hold, which claim reports `renewed`, still writes the end, and the next resume reserves the step's packages as today rather than the stand-in; after a `--release` answer, another holder id reserves the record and lets its hold lapse past the take-over margin, and the holder's `abcd reserve <record> --footprint <path>`, which claim reports `taken_over`, writes the end, and the next resume reserves as today rather than backing off naming the release answer; `abcd reserve <record> --renew` writes no end; `TestLoopRenewalPrintsRequest`: `abcd implement step` whose half-lease renewal fetched an addressed request prints its line and then marks it shown, and `abcd implement load`'s renewal of the same leaves it unmarked for the prompt block; `TestPrintingVerbPrintsWhatSilentActsFetched`: in four cases a silent act fetches an addressed request first and marks nothing (an `abcd build` resume, the load gate's renewal under `abcd implement load --wait`, `abcd implement status`, and a receipt's widening before its renewal), then the next printing verb (`abcd implement step`, or that same `abcd implement receipt`), whose own fetch brings nothing new, prints the line and then marks it, and the prompt router that follows does not show it again; `TestPrintingVerbPrintsOnEveryReturn`: an `abcd implement step` that waits at land (exit 3, its lane's pull request not merged) after its own half-lease renewal fetched an addressed request, and an `abcd implement receipt` refused after a silent act fetched one, each print the line in their text and in their JSON beside the refusal `loopFail` renders, then mark it, their exit codes unchanged, and the prompt router that follows does not show it again. internal/surface/cli/release_request_e2e_test.go: two clones of one bare origin, each with its own HOME and holder id and nothing else shared, run the whole exchange through the CLI (the second reserves a directory, the first's reservation of a file in it backs off, the first asks, the second renews and sees the request in that renewal's own output with no prompt-router run, narrows, the first retries and reserves the file and sees the reply in that act's output or at its next prompt-router run), with each process's HOME and TMPDIR its own clone's and no folder shared between the two but the bare origin, so the exchange cannot lean on a shared folder. The source-scan and same-message cases hold the boundary the ADR names and pass before and after the build's other steps, failing only if a later step adds an answering path, and so do the load gate's half of `TestLoopRenewalPrintsRequest` and `TestLoopRenewalAddsNothingToOwnPush` but its widening case's added paths, which an unbuilt loop already meets; the resume, start, drain, stand-in, own-push, forged-tip, widened-path, widening-within and widening-covering, released-tip, kept-hold (a forming bundle's member included), covering-tip, explicit-reservation and output cases, the printing on every return among them, and the end-to-end test fail before this step and pass after.
