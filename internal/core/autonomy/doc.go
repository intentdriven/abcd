// Package autonomy is the away mode: the person's word that they are away and
// sessions should work on, held once per repository on the machine, and the
// shapes the stop check reads (itd-2610180912189125, spc-2610180914469489).
//
// It is a library: it returns values and errors, and never prints. The front
// doors (`abcd mode autonomous|back|queue`, and later the hooks) format what it
// returns.
//
// # The away store
//
// One folder per repository, keyed on the repository's root commit as the
// worktree store is, below abcd's home: `away/<root-sha>/` (Store.Dir,
// Store.Rel). Every working copy of the repository reads the same folder. It
// holds:
//
//   - record.json (RecordFile, Store.RecordPath): the Record in the shape
//     v0.19.1 reads, at schema_version 1, with its open steps alone;
//   - settled.json (SettledFile): the settled steps, whole, under a bound of
//     their own, and extras.json (ExtrasFile): every field added since
//     v0.19.1, read back over record.json so an older build's write of it
//     erases nothing (split.go);
//   - lock (LockFile, Store.LockPath): the one lock every read-modify-write in
//     the folder holds, the record's and any sibling file's alike;
//   - sibling files other parts of the slice add (a working copy's created
//     branches, a session's start copy), read and written through
//     Store.ReadFile and Store.WriteFile inside Store.WithLock.
//
// Outside the folder, SetAway lays the repository's sentinel,
// `away-sentinels/<root-sha>` below abcd's home (SentinelDir), and the record
// says it did (sentinel_laid); the stop check reports its absence while the
// record holds (Store.SentinelAlarm, sentinel.go). It also records the names
// of the home folder's top-level real directories (home_dirs, at most
// MaxHomeDirs), and the stop check reports one gone, no longer a directory,
// or replaced (Store.HomeDirsAlarm, homewatch.go); Store.AwayAlarm reads
// both, and Back names the missing ones as it ends the mode. Both checks go
// on while a record an agent's session closed waits for the person's
// acknowledgement (Record.Watched), the alarm then naming the
// acknowledgement as what ends them; the close keeps what was missing then
// (home_dirs_missing), and a view shows it beside a fresh read
// (Store.ShownHomeDirsAlarm), as it does while a record carries that close
// unread. A record that lapsed with no such close unread is not checked, and
// the views and the lapsed line name what is missing.
//
// Every file in it is used only when it is a regular file this account owns
// that no one else can write, within MaxFileBytes (64 KiB), and only through
// folders no one else can change: the checks a user-layer rules.json gets.
// A file failing them is ErrUnsafe, naming the file. Writes go through
// fsutil's atomic writer.
//
// # The lock
//
// Store.WithLock holds fsutil.WithFileLock on the lock file for at most
// LockTimeout (two seconds); past it the call returns ErrLockBusy. Store.Update
// re-reads the record inside the lock, hands it to the caller's function, and
// writes what that returns, so two writers never lose an update and a check
// that read the record before a slow forge listing never writes away back
// after `abcd mode back` (Store.RecordStop records only while the re-read
// record still holds).
//
// # Failing open
//
// Store.Away is the hooks' read: an unreadable or unsafe record (or lock)
// reads as not away, with the reason returned for a stderr line. A verb asked
// to change such a record refuses, naming the file, except Back: ending the
// mode never depends on the record (end.go). A record past its bound is
// printed whole and kept fitted (Record.Fit); one that does not parse, names
// another schema or is not safely this account's is kept aside, extras.json
// with it, and replaced by a closed record, printing nothing from it; parts of
// the wrong shape are left out; and a lock not had within LockTimeout, or not
// safe to take, is gone around, the atomic write re-checked. BackResult.Notes
// names each. The one refusal is an agent's close that cannot keep its mark or
// a copy of what it would replace (ErrMarkNotKept).
//
// # Record
//
// Record is the away record. Its fields, as read back from the store's three
// files (split.go says which file holds which):
//
//	schema_version  1
//	set_by          who set it (Who.Name): the holder name reservations
//	                resolve without a network read, else git's user.name
//	set_from        the working copy it was set from (Who.Copy, its root)
//	start, until    when it was set and when it ends
//	open_ended      set without --until (until is then start plus MaxWindow)
//	hold_pushes     the person said pushes wait (--hold-pushes); it narrows
//	                and grants nothing
//	queue           []QueuedStep: steps for the person (`abcd mode queue`)
//	handed_back     []HandBack: items the stop check handed back, by branch
//	                and head, once each
//	stops           []Stop: the stops recorded, a stop identical to one
//	                already recorded, anywhere, kept as that entry with a
//	                count and the last time
//	dropped_*       what was let go to stay within MaxFileBytes, counted:
//	                the oldest stops and hand-backs past their own bounds,
//	                and queued steps only when SetAway carries, or Back
//	                closes, a record past its bound; a queue past its bound
//	                refuses the next step (ErrQueueFull) instead
//	closed          *Closing: once ended by word, who ended it and from
//	                which copy, the host's session id and whether an agent's
//	                marker was set, and, for a record an agent's session
//	                closed, the person's acknowledgement once given, and
//	                the watched home-folder directories missing at the
//	                close (home_dirs_missing, at most eight as the alarm
//	                showed each, the rest counted in home_dirs_missing_more)
//	carried_from_agent
//	                *Closing: the closing of an unacknowledged record an
//	                agent's session closed, kept when SetAway carried it
//	sentinel_laid   the sentinel was laid when the mode began, so the stop
//	                check looks for it
//	home_dirs       []HomeDir: the home folder's top-level real
//	                directories when the mode began, each by name and, on
//	                the home's own device, inode number, at most MaxHomeDirs
//	                and within their byte budget, the whole watch of a
//	                record not yet closed carried first; the stop check
//	                looks for each (homewatch.go), and none, as an older
//	                abcd wrote, is no check
//	home_dirs_unwatched
//	                the real directories left out: past the cap or the
//	                budget, a name not valid UTF-8 or not one plain path
//	                element, or an entry that could not be read
//
// A queued step's shown_to_person says the person's own `abcd mode back`, or
// their acknowledgement, has shown it and logged its answer, once: the line
// is appended before the write that sets the mark.
//
// A record holds (Record.Holds) while it is not closed and now is before
// Record.Ends, which is never more than MaxWindow (seven days) after its
// start, whatever is stored. Past its end and not yet closed it is lapsed
// (Record.Lapsed). A human prompt never ends it. A record an agent's session
// closed and the person has not acknowledged (Record.Unacknowledged) is
// still shown to the person, and SetAway carries it as it carries an
// unclosed one, until Acknowledge (`abcd mode back --ack`, the person's
// alone) marks it read (iss-2612222328489228); a carried record that lapses
// unclosed shows the agent's closing again (Record.AgentClosing), until the
// person ends it or acknowledges it, which closes it as theirs.
//
// # Owed
//
// Owed is the stop check's input: the owed items, each an OwedItem with its
// OwedKind, whether it is capped (an item the session can act on itself, which
// a wake releases at most twice in a row), and its branch or record id (plus
// its pull request and head where it has them). While away, a capped item on
// a branch carries Live, the live work standing for it, when the preflight's
// whole test run of this account (a full preflight at the load gate or
// running past it, whose waiter records itself: implement.WholeRunMarker; a
// records-only preflight writes no marker) has a marker that says its command
// is the preflight's stages and names the item's head as the commit it was
// queued or started at, runs in the worktree the item's branch is checked out
// in, and no receipt names that head (livework.go). It carries Live too when
// it rides such a run in another branch's worktree: its next step is its
// preflight, it has no open pull request, and its head is inside the commit
// that run was queued or started at (livework.go has every condition).
// Owed.CappedAllLive reports that every capped item has it. The commit the
// stages test is not known: a run queued or started before a commit does not
// count for it. A checkout whose abcd
// predates the marker's present shape writes none that counts. A process of
// this account can write a marker and run under abcd's name, so the proof
// holds against other accounts and stale state, not against this account's
// own agent: that a counted marker is a real preflight is a must nothing
// enforces. A build run's lane agent and a host's background agent abcd did
// not start are not live work, and must not be counted as such until
// something proves them; nothing enforces that beyond the reader reading
// neither. Owed.Next names an item with no live work standing for it first,
// and one that has it only when every item does; within each, the first by
// kind, in this order (owedKinds): a renewal due, a failing pull request, a
// behind one, a stacked branch, an unpushed branch, and a reservation whose
// work no pull request carries. Owed.Fingerprint and Owed.CappedFingerprint
// compare two owed sets item by item, ignoring order and reasons.
// Owed.NextRenewal is the earliest renewal due among the live reservations
// under this copy's key (zero when none), Owed.WakeBy the latest a wake may
// fire for them (a renewal not yet due, or the lapse of one already due, so
// a renewal only due keeps releasing on a wake), and Owed.HandedBack the items a
// queued step handed back, which the verdict accepts only under
// --hold-pushes and only for an unpushed branch's item with its head.
//
// # The stop verdict
//
// Judge(record, owed, input, session, now) is the stop check's verdict, pure:
// present, it allows (with a SystemMessage naming owed work); away, the seven
// rows of the plan decide, from the owed set, the host's payload (StopInput:
// stop_hook_active, the last message, session_crons, background_tasks, the
// host's cap) and the session's SessionState. A block for owed work gives the
// whole text for a set, held to maxOwedReason bytes, until a block that was
// made has given it (SessionState.WholeSaid, kept across chains), and from
// then only the count, the next item with its act and the row's tail, until
// another set is given whole, the session is compacted (ForgetWhole) or the
// away record is another (SessionState.Under). A set no made block gave whole
// is held, a look scheduled or not, save where a hold earlier in the chain
// gave the set's text (OwedSaid), which a compaction in mid-chain leaves
// standing: with a qualifying wake that stop is let go, and the next chain's
// first hold gives the whole text. While
// a qualifying wake stands, that text is given once in a chain
// of held stops (SessionState.OwedSaid, forgotten by NewChain when
// stop_hook_active is false): the chain's next stops are let go and count as no
// wake. A set whose every capped item
// has live work is waiting, not stuck: a qualifying wake releases it however
// many wakes have passed, and the wake count does not advance, for
// LiveWorkBound (one preflight's bound, 18 hours) from the first check that
// found it (SessionState.WaitingSince, reset with the capped set, so the bound
// does not hold against a set that keeps changing, as the wake count does
// not); past it the two-wake rule holds again, and its block says the wait on
// the named branch is past the bound. Without a wake, the block names the
// branch, the live work and since when. A hold that comes after the verdict (the
// checklist's, the findings list's) on a stop Judge let go counts one block,
// records no stop and takes back the wake that release counted (heldAfterAll).
// While the record holds, where nothing is found to be owed, or rows 3 and 6
// let a stop go, the text names the sources of owed work that were not read
// (Owed.Unread), then the notes on work read and judged not owed
// (Owed.NotOwed). A question's own block names neither, a reading cut short
// names only what its time left unread, and where a later hold turns such a
// release into a block the person's line that named them is not written. While
// the home-folder alarm stands on a record that holds, the stop is judged by
// JudgeAlarm alone:
// held once for the alarm, then let go and recorded. A block for owed work hands on the
// first item that can move, one this session is known to own before one it may
// not, the first of all when none can, and its whole text ends by naming the
// others by the
// state each is in, never an act to take, at most twelve within maxReasonNote
// bytes with the rest counted, the person's condition on pushes after the
// names where one is to come; an item handed on that waits is said to, and for
// what, by its own reason, the tail or one more sentence; a riding item handed
// on is given no push words, and past the bound the first riding item is told
// it may run its own preflight and is not listed as waiting; where the live
// sessions were not read, a branch no record names this session as the maker
// of is handed on, as it is listed, only on the condition that this session
// made it (mayBeAnothers). The person's lines and a recorded stop's detail
// name that same item (nextMovable), so the same owed set can be recorded as
// two stops, one while an item waited and one after. No verdict or fingerprint
// reads any of this. A wake qualifies (qualifyingWake) when a session cron's
// latest fire time (latestFire: its next match, by abcd's own five-field cron
// parser, parseCron, plus the host's lateness) is no later than wakeDeadline,
// which is never sooner than now plus MinWakeLead. The session's state lives
// in the copy's local tier (SessionsDir, LoadSession, SaveSession), keyed by a
// session id ValidSessionID accepts. The session-start hook notes each
// session's start copy in the store (Store.NoteSessionCopy); ResolveCopy reads
// it back.
//
// # The created-branch list
//
// The guard's pre-tool hook records the branches a session creates
// (spc-2610180914469489 step 3) through RecordCreated(copyRoot, runDir,
// changes, Options), whether or not the person is away: a BranchCreated name
// only when no branch of that name exists yet, a BranchCheckedOut one (`git
// worktree add <path> [<branch>]`) when it is a branch no worktree has
// checked out (git refuses that command, which runs after the recorder) or
// names nothing git resolves, and a BranchMoved rename carrying a record by
// whole name, its creator with it. Each name added keeps the session that
// created it (Options.SessionID), when the hook had one. The worktree store's
// add verb, whose branch no git command line shows the hook, records it
// through RecordAdded once the worktree stands, with the session its
// environment names (iss-2611211734561033). The list
// is createdFile(copyKey) in the away store, keyed on the working copy's
// reservation copy key (claim.CopyKey), written under the store's lock
// (Store.RecordBranches) and capped at MaxCreatedBranches, the oldest
// dropped; Store.CreatedBranches reads it. A checkout abcd does not manage
// (Managed: no `.abcd/` at its root, nor at its main worktree's) records
// nothing, and every away hook returns at once there.
//
// # Reading the owed work
//
// ReadOwed is the stop check's one seam onto owed work:
//
//	func ReadOwed(ctx context.Context, o ReadOptions) (Owed, error)
//
// o.Root is the session's working copy and o.Record the away record as the
// check read it. While o.Record does not hold at o.Now the person is present
// and ReadOwed reads disk only: renewals due and unpushed own branches, with
// no forge call. While it holds, ReadOwed adds one `gh pr list` of the open
// pull requests (o.Forge, landing.GHContext by default) under ForgeDeadline
// (ten seconds, o.ForgeDeadline in a test), for failing, behind (the forge's
// merge state: BEHIND, and DIRTY as behind; UNKNOWN is a note), stacked and
// uncarried work. A listing that fails or is late is a note, and the check
// judges from disk alone: a pushed branch is compared with the last-fetched
// default branch, naming the fetch, and no reservation is reported uncarried
// (adr-2610181003541997).
//
// A pull request into the default branch that is BEHIND, and not a draft, is
// judged by the merge queue where one guards that branch
// (iss-2610311339274372, dcn-2611081501502395): the queue tests every entry
// against the latest base, so merging the base in would only move the head
// and void its receipts. The forge's live rules for the branch are read once
// (`gh api repos/{owner}/{repo}/rules/branches/<branch>`, never the in-tree
// mirror under .abcd/work/rulesets/), and where they declare a merge queue a
// pull request armed, or already queued (claim.ArmedPullRequestsQuery, read
// once and only for one the listing shows unarmed), is not owed; one nobody
// armed is owed with "arm it" as its next move. Each forge read runs under
// RulesetDeadline (three seconds, o.RulesetDeadline in a test); one that
// fails, is late or cannot be read whole is a note, and the pull request is
// owed its merge as before, unless the check's own deadline ended it: then
// it owes nothing on that account and the reading is marked cut short. A
// conflict (DIRTY), failing checks and a stacked base are owed as they were,
// except that a conflict the local branch has already merged is owed as the
// push of that head (the unpushed item, excused as any is while its
// preflight runs or the load gate is full, or handed back under --hold-pushes
// with a note that says the forge reported the conflict, the default branch's
// tip, by its short object name, that the merge was checked against, and when
// that ref last moved in the reflog; the note is kept in the away record
// (HandBack.Note, bounded and cleaned) and printed by "abcd mode back" under
// the handed-back line): the local head strictly descends
// from the pull request's head, holds the default branch's tip as last
// fetched, and is not pushed. Only ancestry is tested; the preflight and the
// forge judge whether the merge is clean, and after the push the forge
// judges again, so a base that moved since the fetch brings the conflict item
// back once the local head equals the pull request's head.
//
// One nobody armed is owed nothing, and a note names it as waiting on its
// base, when its branch carries commits of another armed or queued pull
// request that are not on the default branch (iss-2611262226253325): land
// refuses to arm it until that base merges (landing.SharesCommitsContext, the
// check land asks). land judges the share after fetching the default branch,
// and the check fetches nothing, so a share found against the default branch
// as last fetched is checked against its head as the forge answers it
// (`gh api repos/{owner}/{repo}/git/ref/heads/<branch>`, one more read under
// RulesetDeadline): the same head stands, and a later one this checkout holds
// is judged again. The git reads of the share (cat-file, merge-base) run under
// the check's own context alone, never RulesetDeadline. A forge head not read
// or not held here, a base head the forge did not name as a commit or this
// checkout does not hold, and a share git cannot read are each a note, and
// the arming stays owed.
//
// The arming of an own pull request a merge queue guards (its "arm it") is
// owed nothing while a release another copy is cutting holds its merge
// (iss-2612021123210747): `abcd land` arms and queues nothing then. Only the
// arming waits: a push, a merge-in, the fixes for failing checks and a
// conflict stay owed, since a branch may still be pushed during a cut. The
// hold is land's own judgement (claim.MergeHolds), made read-only under the
// check's ctx (claim.MergeHoldsContext) from the reservations as last
// fetched, with no network, and only while an arming is owed. land judges it
// for the checkout it runs in, so the arming waits only while it holds this
// copy and, for a branch checked out in another worktree, that worktree too:
// an arming the cutting copy may make stays owed. The armings left out are
// named in one note that names three pull requests at most, each branch cut
// short, and says next when the reservations were fetched and `abcd peers` to
// fetch them again, then each release holding, its holder, until when and
// what ends it. The view is dated by the newest fetch stamp of this copy and
// each worktree judged, read before any reservation; a stamp dated ahead of
// the clock counts as none. A view older than two hours, or one no such copy
// stamped, is not trusted and no reservation is read. More than sixteen
// release reservations as last fetched are not judged, an arming checked out
// in a worktree past the three other worktrees judged is not judged, and a
// hold that cannot be read is not judged. The judgement keeps no first
// sighting in any worktree, so a release dated ahead of this clock that the
// copy judged has not sighted holds nothing here; once it has read a sighting
// a copy keeps of a release, it asks git once whether it tracks a file in the
// folder the sightings are kept in, and when git does, or cannot say, that
// copy judges no hold, as a release counted from its own date in place of its
// sighting could look held while land finds it lapsed (with no sighting kept
// there of a release it reads, git is not asked and the hold is judged as
// usual); and it lists no worktree:
// a release of the person's own cut from another copy is named as another
// copy of theirs. Each of these leaves the arming owed, said in a note. Every
// git the judgement starts runs under the check's ctx, so a deadline that
// ends during it stops it and the reading is marked cut short.
//
// A branch is the session's own when this copy's HEAD reflog has checked it
// out (not in the main checkout while another live session started there too,
// whose shared reflog proves nothing, iss-2612162309243963), the copy's
// created-branch list holds it, or it is checked out now in a
// worktree of the machine-scoped store whose start record names a branch that
// list holds and its own history holds a commit that branch's reflog set
// other than by creating it (a branch cut inside a worktree this copy's
// sessions made, iss-2612011425290581; the record outlives its worktree, so
// without that commit, or with either read failing, it proves nothing), each
// only while it holds
// a commit of this checkout's author email made within StaleWindow (14 days)
// or a live reservation under this copy's key links it; when it is a lane of
// an unfinished run in this copy's local tier whose reservation is live under
// this copy's key; or when it heads an open pull request of the person's that
// a live reservation under this copy's key links. Never the default branch,
// nor a branch whose open pull request another person authored. A pull
// request carries a reservation's work when the record id is in its head
// branch's name or on a Resolves: or Delivers: line of its body, on word
// boundaries; a Refs: line carries it only for a head already own.
//
// An own branch this copy's checklist has dropped is then taken out again
// (dropChecklisted): a dropped item names it as `branch:<name>` with the tip
// it recorded (at the drop, or as the branch was added) still its tip
// (checklist.Item.DroppedHeads), and no working or waiting item names it. It is
// neither owed nor in Owed.Owned, and when it still holds commits not pushed it
// is in Owed.Dropped with their count, which the stop names once whether or not
// anything else is owed. The checklist read is kept in Owed.Checklist for the
// stop hook's behind check. A list that could not be read, or whose drop tips
// were passed over, retires nothing, and a note in Owed.Notes says which.
//
// Several sessions can work from one copy, or from the worktrees beside it.
// With o.SessionID set, what another live session holds is left out of the
// owed work and counted in one sentence that names no session and no branch
// (holders.go): the
// lanes of a run whose control record names that session as its driver, a
// branch the guard recorded it creating (CreatedBranch.Session, which
// RecordCreated keeps from Options.SessionID), a branch checked out in the
// worktree it started in (its occupancy marker), and a reservation only its
// runs are for. The session's own evidence wins over another's: a branch it
// recorded creating, or a lane of a run it drives, stays its own. An item
// whose holder cannot be told stays owed: a record with no session kept
// (unless it is checked out in a worktree of the machine-scoped store other
// than this copy while another live session works in the repository: then it
// is left out, and a note says to leave it unless this session made it;
// anywhere else (this copy, a worktree outside the store, or nowhere) while
// another live session works in this copy, it stays owed but marked
// OwedItem.Unclaimed, and the stop names it as owed only if this session made
// it, tells that session how to push it or queue the push, and tells any
// other to leave it untouched, iss-2611211734561033), a
// lane of a run no session drives (unless a live session started in the
// worktree it is checked out in, or a live drive holds it, below), a
// reservation made by hand, a holder that has ended (its work returns to the
// sessions left), and every session's item when the session has no id or the
// live sessions (ReadOptions.LiveSessions, occupancy.Live by default) cannot
// be read. With or without a session id, the lanes of a run whose control
// record names a live drive as its driver, and a reservation only such runs
// are for, are the drive's and counted in a note (iss-2611150851542274): a
// drive started in a plain terminal records its own process and no session,
// and the record is the drive's while the process table proves that process
// alive, abcd by its program name, this account's, and neither the check's
// own process nor one above it; a drive that has ended, or any process that
// cannot be told so, leaves the lane owed. A branch created again under a
// name the guard recorded is its new creator's. A branch a peer holds still
// serves as the base of the session's own branch stacked on it. Whenever owed
// work remains, a copy another live session started in is named, once, as a
// breach of one session per checkout.
//
// A stacked branch (its pull request's base is not the default branch, or,
// with none, its nearest own ancestor branch is not in the default branch) is
// owed by the clearing rule alone. One ancestor is never that base: the branch
// a store worktree was added on, once it is checked out in no worktree and the
// branch checked out in that worktree now was cut from it (its own history
// holds a commit the older branch's reflog set other than by creating it; a
// read that fails proves nothing, and then nothing is superseded).
// The re-cut supersedes it for stacking (iss-2612011425290581), so neither
// the re-cut nor a branch holding the re-cut's head is read as stacked on it;
// its own judgement, its unpushed commits among it, is unchanged. The
// clearing rule owes a stacked branch work while it is behind its base, failing, has a
// review outstanding (CHANGES_REQUESTED, or a run lane with no passing review
// of its head) or is not verified (a preflight receipt naming its head where
// the repository mints receipts, else passing checks); an item whose only
// unmet condition is checks still running is not capped. With --hold-pushes,
// an unpushed own branch a queued step names as a whole name, whose head
// contains its base's last-fetched tip and has a receipt, is handed back:
// moved out of Owed.Items into Owed.HandedBack. ReadOwed records nothing:
// the verdict accepts the hand-back (Verdict.HandBacks) and the stop hook
// records it, once per branch and head (Store.RecordHandBack), so a
// hand-back has one owner. Owed.NextRenewal is filled present or away. The
// items come sorted by owedKinds' order. The
// error is a root that is not a working copy; anything else ReadOwed could
// not read is a note in Owed.Notes.
//
// These reads of ReadOwed are bound to ctx: finding the checkout, the
// author's identity and the reservations' holder, the default branch and
// the local branches, the fetch stamp, the receipt folder and the landing
// receipt, the runs' tracked check, the created-branch list's store key and
// this copy's key, the other worktrees, each branch's own history, reflog,
// ancestry and landing, the reservations as last fetched (claim.ViewContext),
// the forge reads and the live sessions' wait. The stack-base search reads
// each own branch's reflog once a check and walks each branch's own history
// once, so its cost grows with the branches, not their pairs. A context
// that ends before everything is read stops the reading where it is:
// Owed.Incomplete is set, a note says what was not read, and Judge allows
// the stop with a line naming it, recording a StopCheckIncomplete while
// away. These reads mark the reading cut short, which sets Owed.Incomplete,
// when the context ended them: the author's identity, the holder, the
// default branch, the receipt folder, the landing receipt, the runs' tracked
// check, this copy's key and the created-branch list's store, the other
// worktrees, the fetch stamp, the stack index, the reservations as last
// fetched, the live sessions' wait, the merge queue's rules and its armed
// set, what a behind pull request shares with that set, and each call made
// through `r.git`. A reservations read the context
// ended uses none of what it read: no reservation reads as live from it, and
// none counts as this copy's. The pull-request listing and the landing
// check's merge-driver, merge-tree, cherry and worktree.Rebased reads are
// marked when the reading runs out. Four of the reads owe nothing on their
// own account once the context has ended: no preflight for a receipt it could
// not read, no merge for an ancestry it could not ask, and no merge or arming
// for a merge queue's rules or armed set it could not read. A branch with no upstream
// and no commit in any remote branch is owed only when merging it into the
// last-fetched default branch would change it; one squash- or rebase-merged
// already is not, and one that cannot be told is a note. A listing at its
// limit of 200 may be truncated: a note says so, and no reservation is
// reported uncarried from it.
package autonomy
