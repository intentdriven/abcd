---
name: reserve
description: "Reserve an issue, intent or release on the shared remote, or release it: Writes one commit to its origin branch; refuses what someone else holds, with exit 3."
argument-hint: "<record-id> --footprint <path> [--footprint <path>…] [--take-over] [--lease <duration>] | rel-vX.Y.Z [--lease <duration>] | rel-vX.Y.Z --admit <pr> | --renew <record-id> [--lease <duration>] | <record-id|rel-vX.Y.Z> --release | --holder | --sweep [--apply] [--older-than <days>]"
block: agents
user-invocable: false
---

# `/abcd:reserve`

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain reserve`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

Reserve an issue or an intent on the shared remote before starting work on it,
so every other participant (a second person, a second computer, a hosted cloud
session) sees that it is taken before starting the same item. This verb is an
agent's, and so is `/abcd:peers`, which lists the reservations: a person sees
them on the board (bare `/abcd:abcd`) and on a record's page
(`/abcd:abcd <record-id>`), not by typing either.

**What it does to the remote.** The command's documented meaning is a push: it
writes one commit to the branch `abcd/reserve/<record-id>` on the remote named
`origin`, in the one folder, `abcd/`, that holds every branch abcd writes. A
reservation an older release wrote as `abcd-reserved/<record-id>` is read as
well, and the first act on it after writes `abcd/reserve/<record-id>` on top
of it, so the new branch carries its history; nothing writes the old name, and
a later release stops reading it. A subject held under both names is one
reservation: the branch that carries the other's history is shown, else the
one written later. A clone that wants none of abcd's branches keeps the whole
folder out with one negative fetch refspec, `git config --add
remote.origin.fetch '^refs/heads/abcd/*'`; abcd's own reads name their
refspecs on the command line, which git reads in place of the configured ones,
so they still see every reservation. The commit changes no file (its tree is the
empty tree); its trailers name the record, the holder (by an opaque holder id,
never the user's GitHub login), this working copy, the footprint and the
lease. The commit's author and committer fields carry the user's git identity
when that identity is a person's; when it is unset or a machine's, they carry the GitHub account the forge token resolves to, by its
login and its no-reply address, so a machine identity never reaches the
commit. The push is a plain fast-forward with the
repository's hooks running, never forced and never with `--no-verify`, and it
touches no HEAD, index or working tree here. When git's identity does not name
the holder (below), it also makes one read-only call to GitHub's user endpoint,
through `gh`, to learn whose account the forge token `gh` resolves from this session's
environment belongs to. A release reservation also reads and writes the
pull requests' merge state on GitHub, through `gh` under the session's own
identity (below): it withdraws the merges armed on the default branch, and
re-arms them when the release ends (its `--release`, its tag on `origin`, or
its lease lapsed for five minutes, which ends it for its own person alone).
Every act first settles each ended release of the user's not yet re-armed
(below): It pushes a tombstone to that release's branch when the user's own
newest push to it is not one yet, re-arms the merges, takes the user's own arming off a moved head the
merge gate refuses (below), records their new states on a further tombstone,
and posts its comment on each pull request it settles (none on one settled by
hand under `pre_id`) and the held comment on
each whose re-arm the merge gate holds (below). It writes nothing else.

## Reserve before starting

Run, naming every repository-relative path the work will change, once per path:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" reserve iss-2609020716570699 --footprint internal/core/claim/claim.go --footprint commands/reserve.md --json
```

The record is an issue (`iss-N`) or an intent (`itd-N`). The footprint is
required, one path per `--footprint`: a value holding a comma that names no
path in the checkout, whether it joins two paths or ends one with a stray
comma, is refused (exit 2, nothing pushed) with the repeated-flag form spelled
out, each path quoted, because it would otherwise be stored as one path that no
overlap check matches. Name files, not directories: a directory holds off every other
reservation of any file inside it, so a lane holding a whole package keeps
every unrelated lane that touches one file of it waiting. A footprint path
naming a directory git tracks is still reserved, exit 0, and warns on stderr,
`abcd reserve: warning: footprint "<path>" is a directory covering <n> tracked
files on <branch>, and holds off every other reservation of a file inside it;
reserved anyway: name the files the work changes instead`. The branch is
`origin`'s default branch as last fetched, or `HEAD` for a directory only it
holds; a path neither holds as a directory, such as a file the work will add,
draws no warning. `--lease <duration>` sets how long the reservation holds, from `1m`
to `24h`; the default is two hours. Running the same command again from the
same copy renews it.

The payload carries `act` (`reserved`, `renewed`, `taken_over`, `released` or
`already_released`), `record`, `holder`, `copy` (`this` or `another`, never a
copy's key), `footprint`, `claimed_at`, `effective_expiry`, `commit`, and
`replaced` when a take-over replaced a reservation: its `holder`, `copy`,
`your_copy` (for your own other copy, the worktree of this checkout that held
it, "your worktree … on this machine", or "your copy on another computer"),
`commit`, `effective_expiry`, and `unreadable` when it could not be read. When
origin's default branch could not be read, `derived_unchecked` says why: the
act went on, but whether the record is already finished there was not checked.
When GitHub could not say whether origin is a fork (gh missing, out of time or
refused), origin's host is not github.com by name, a push URL could not be
read, or a github.com URL does not name exactly one owner and one repository,
`fork_unchecked` says why: the act went on, and the text reads `not checked: whether origin is a fork
(…)`. When origin is the one fork the repository allows, `fork_allowed` names
it as `<owner>/<name>` and the text reads `origin is a fork the repository
allows (<owner>/<name>)`. Pass either on to the user.
`own_overlap` lists each path the reservation shares with the user's own from
another copy, as `path`, `record`, `effective_expiry` and `copy`, the copy it
is held from: "your worktree … on this machine", "your copy on another
computer", or "your other copy" when the worktrees here could not be listed,
with `copy_unread` saying why (see **When it refuses**); the text form warns of
each on stderr. `dropped_footprint` lists each path a live reservation of the
user's own that this act replaced held and its footprint leaves out, a reserve
that renews one included: none of them is held now, and the text form warns on
stderr. Tell the user which paths no longer hold, and reserve again naming
those the work still changes with the rest. A path named twice is written
once. `generated_shared` lists each generated file the reservation shares with a live reservation of another record
from another copy or another person (never this copy's own), as `path` and
`record`; the text form names each on a `shared:` line, so whoever
lands second knows to regenerate it after merging. `generated_unread` says why
no generated file was recognised, so every shared path was judged an overlap.
`directory_footprint` lists each footprint path naming a directory, as `path`,
`tracked_files` (`-1` when git could not count them) and `on`, the branch it
was read from; the text form warns of each on stderr. Pass them on to the
user, and reserve again naming the files the work changes.

Tell the user what was reserved and until when.

## Renew a reservation you hold

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" reserve --renew iss-2609020716570699 --json
```

`--renew <record-id>` renews your own reservation of an issue or an intent
with the footprint it already records, so no `--footprint` is named again
(iss-2611220942285216). It runs from the worktree that took the reservation
or from any other worktree of the same checkout. A renewal from another
worktree keeps the reservation that worktree's: the commit names that
worktree's copy, its own note of the last push moves to the renewal, and its
renewals and its release go on from there. The payload then carries `copy`
`another` and `held_from`, "your worktree … on this machine", and the text
reads `renewed <record> for <holder> from your worktree … on this machine
until <time>`. The lease is `--lease`, or the default two hours. A lapsed
reservation of yours is renewed too, judged for overlap as a new one would be.

It backs off (exit 3), pushing nothing, when the reservation is another
person's, when it is held from another clone or another computer (renew it
there, or move it here with `--take-over`), and when it is absent or
released. It takes no `--footprint`, `--take-over`, `--release` or `--admit`
(exit 2), and no release subject (exit 2): a release being cut is renewed by
reserving it again.

## Reserve a release before cutting it

A session cutting a release reserves the release itself, so every other
session's land step, the implement loop's and `abcd land`, holds its merge
until the cut is done:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" reserve rel-v0.16.0 --json
```

The subject is `rel-v` and the version, three plain numbers (`rel-v0.16.0`,
never `rel-0.16.0` or `rel-v0.16.0-rc1`). It takes no footprint (one is
refused, exit 2), and it does not count toward the cap. With no
`--lease` it holds for `24h`, so a cut that waits on checks and an approval
outlasts it; running the same command again from the same copy renews it for
another day, and without a renewal it holds no longer than a day (see
**Clocks** for one claimed ahead of this copy's clock). It ends by itself once the tag
`v0.16.0` is on `origin` (the listing shows it `released`, `released_by:
tag`), or with `--release` from the copy that holds it. Reserving a release
already tagged on `origin` is refused (exit 2). While it is live, an
`implement step` at the land fence or an `abcd land` in any other copy, the
user's own other computer included, exits 3 naming the release and its holder
and arms nothing;
this copy's own landings are not held. It also withdraws every merge armed or
queued before it (**Withdrawn merges** below). The hold binds sessions, not
people, so the cutting session tells people working in the repository by hand
to hold.

Reserving the release also takes its **freeze**: the commit `origin`'s
default branch names as the reservation's own fetch left it, noted in this
copy's local tier (`.abcd/.work.local/release/freeze/vX.Y.Z.json`) and reported
as `freeze` (`release`, `commit`, `branch`, `at`) and a `freeze:` line, which
says `noted now` for a freeze taken by this act and `kept, noted at <time>` for
one already in this copy (`freeze_kept` in `--json`). Only a
reservation made afresh takes a freeze, and a note already kept for the release
stands. A renewal, a take-over, or a cut resumed by reserving again after its
lease lapsed keeps the note its copy holds and takes none of its own: a
take-over into a copy that holds none reports why in `freeze_unnoted`, and the
cut there is judged against no freeze unless the note of the copy that reserved
it is copied across (dcn-2612030049145636). A take-over stamps the taking copy
on the reservation, so its next reservation is a renewal, and the reservation
records no difference between that copy and the one that first reserved the
release. A renewal or a take-over that finds no note therefore names both ways
on in `freeze_unnoted`: the note of the copy that first reserved the release,
copied here, keeps the freeze; `--release` and reserving again takes a new
freeze at the default branch as it then stands and drops the old one. `--release` from this copy clears
the note, so does one that finds the reservation already released, and the next
reservation takes a freeze of its own (dcn-2612022305274369). `abcd launch ship` cuts from it: it names the freeze and the time since, and its roll
refuses a cut whose base on the default branch is any other commit unless
`--refreeze <reason>` says why, so a cut does not wait at the freeze for pull
requests to merge. A clone that names no default branch of `origin` notes no
freeze and says why in `freeze_unnoted`; the reservation stands either way. A
note this copy holds that cannot be read is named in `freeze_unnoted` too, with
a warning that `abcd launch ship` here refuses to roll the cut (exit 2, nothing
written) until `--refreeze <reason>` says why it cuts without judging the
freeze; it does not cut against no freeze.
`/abcd:peers` shows the line "release
v0.16.0 being cut by h_0123456789abcdef0123456789abcdef (claimed): merges are
held; the hold lapses at <time> unless the cut renews it" (the holder's full
id, here an invented one, marked claimed wherever a line names an id that is
not yours, since no record of pushes vouches for whose it is; a release reserved before the holder id shows its holder's
username, `@octo`), by the same rule the hold
counts with: in the cutting copy it shows "you are cutting release v0.16.0
from this copy: every other session's merges are held", and a release dated
more than five minutes ahead whose first sighting this checkout cannot keep
is shown as not counted, in the words `abcd land`'s notice uses; `peers
--json`'s `release_holds` rows say so with `own` and `unsighted`. The fetch every act makes reads
`origin`'s release tags with the reservations, into `refs/abcd/release-tags/`,
and never touches this checkout's own tags. Those are ordinary refs in this
checkout, so `git log --all` lists the commits they name and `git push
--mirror` would push them.

## Withdrawn merges: admit and re-arm

The hold stops a merge from being armed, so a release reserved anew (any act
but a renewal of this copy's live reservation) also withdraws every merge
already armed: after its own push holds every other session's arming, it lists
the open pull requests into `origin`'s default branch with auto-merge on or in
the merge queue, records each on a renewal of the reservation, with the form it
was armed in (`queue`, or `auto:merge`, `auto:squash`, `auto:rebase`) and its
head, and only then turns each one's auto-merge off and takes it out of the
queue. The release pull request itself (one from this checkout's branch, in
this repository) is never withdrawn. The payload's `withdrew` lists them, as
`number`, `id`, `form`, `head`, `by` and `state`, and `withdrawals`
everything the reservation records. A renewal from the same copy while the
reservation is live keeps the record and withdraws nothing new: it withdraws
again only a pull request it records as yours, withdrawn, that the forge has
armed again (a run cut off between its record and the forge, or an arming made
by hand since), and only one your own newest push to the release's branch
records as yours (see "Your record is your own newest push" below); what
another account pushed above it is counted in `settles` and never read. A pull request the forge refused to withdraw stays
on the record as `kept`, carried by your renewals, and the next live renewal
tries the withdrawal again, so reserving the release again is the remedy. A
copy never withdraws a pull request whose entry under your holder id it did
not first record: one the release already records withdrawn or admitted
under your id, at the head and in the form it is armed in now, in a commit
another login pushed is left armed, with the forge untouched and nothing
recorded, and named in `forge_failures`; the launch check keeps naming it, so
tell the user to withdraw it from the merge path by hand. One recorded `kept`,
and one withdrawn under an id you only declare (another home or account of
yours), is withdrawn again, recorded under your own id. An admission under an
id you only declare that this copy does not act on is left armed, and the
launch check names it. Tell the user what was withdrawn.

One release is cut at a time: reserving a release while another release is
still being cut backs off (exit 3), naming the release and its holder. A
release is still being cut while its reservation is live, and also once its
lease has lapsed while it still holds pull requests withdrawn or admitted; the
back-off then says how it ends: its holder renews it, or ends it with
`--release`. A lapsed release that holds nothing does not block. A tombstone
over a release holding pull requests withdrawn or admitted ends it here only as
it ends the hold: its holder pushed it, as the forge's record of pushes says,
or its tag is on origin. One another account pushed leaves that release still
being cut, and when the record cannot be read the reservation backs off and
says why. When the reservations themselves cannot be read, it is refused
(exit 2), naming the failure.

Every withdrawal and re-arm is made through `gh` under the account its token
acts as, so each is refused when that account is not the reservation's holder:
the reservation stands, nothing is withdrawn, and `forge_unchecked` says which
account `gh` acts as; `--admit` and `--release` are refused (exit 2, nothing
pushed). Switch `gh` to the holder's account and run it again. When `gh`
cannot say which account it acts as at all (not logged in, no network), a
reservation withdraws nothing and says so in `forge_unchecked`, `--admit` is
refused (exit 2, nothing pushed), and `--release` still pushes the tombstone
but re-arms nothing, naming why in its settle's `failed`; the next
reservation act of a copy of yours, or its next `/abcd:peers`, re-arms them
once `gh` answers.

To let a withdrawn pull request into the cut, from the copy that holds the
release:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" reserve rel-v0.16.0 --admit 1234 --json
```

It renews the reservation recording that one admitted, then re-arms it in its
recorded form, pinned to its withdrawn head (`act: admitted`, `admitted`). It
is refused (exit 2, nothing pushed) from any other copy, by any other person,
on a lapsed or released reservation, for a pull request the reservation did
not withdraw, for one another person withdrew (a release you took over from
them: that person takes the release back with `--take-over` and admits it),
and for one whose head moved, or that was closed or merged, since. A release
another person now holds refuses your `--admit` of your own withdrawal the
same way: take the release back with `--take-over`, then admit it. Since an
admission arms the pull request under your account, it is also refused when
your own newest push to the release's branch cannot be found or placed in the
forge's record of pushes (see "Your record is your own newest push" below):
run `--admit` again in a minute, once the record has caught up, or arm it by
hand when an app pushed above it. Admitting one already admitted reads the forge again and arms it when
it is not armed, so an `--admit` cut off between its record and its arming is
finished by running it again (the release's settle arms it too). When the
forge then refuses the arming, a second renewal puts it back to withdrawn and
the refusal says so. The launch check lets an admitted pull request through
only at the head it was admitted at, and only as your own newest push to the
release's branch records it; one under an id you only declare passes only
when that id's own account or home recorded it, so one another login wrote
there is named armed.

Every other withdrawn pull request is re-armed when the release ends, and an
admitted one is checked on the forge and armed if it is not. A release ends
in any of these ways: `--release` from the cutting copy; its tag on `origin`;
or a tombstone of its holder's that is that holder's own newest push to the
branch, as the forge's record of pushes says, including another person who
took the reservation over and released it. A tombstone its holder did not
push ends nothing: it is named once for its tip (a settle's `not_ended`, and
`/abcd:peers`), and nothing is re-armed until the holder's `--release` or the
tag. `--release` pushes the tombstone
first, with every withdrawal as it stands, then re-arms; once the tag is on
`origin`, the next reservation act of any copy of the same person (any
reserve, a build or drain start), or its next `/abcd:peers`, does the
same (`/abcd:status` fetches the reservations and re-arms nothing), pushing a tombstone before it touches the forge when the tip is not one
yet. Two copies of the same person that settle the same release at once may
both re-arm; that is harmless, because a re-arm reads the forge first, is
pinned to the withdrawn head, and finds the pull request already armed. A
tombstone recording the new states is pushed only when a state changed, so a
re-arm the forge keeps refusing writes nothing to `origin` while it is tried
again. **A lapsed lease ends the cut for its own person.** Five minutes after
a release lease lapses with no tag on `origin`, the next act of any copy of the
person who reserved it ends it with a tombstone and re-arms exactly what it
recorded withdrawn, each with one comment saying the cut lapsed. It does so
only while the cut's tip is that person's own newest push, as the forge's
record of pushes places it; under a commit another login pushed, only their
`--release` or the tag ends it. Another person's act ends nothing of it
(dcn-2610271926369425). It also ends a cut holding only `pre_id` entries or
another holder's, while those are still withdrawn or admitted, settling each
`pre_id` one as `manual` and carrying the other holder's entries unchanged on
the tombstone, for that holder's own copy to settle. Nothing renews a
release lease by itself, so a cut still going on renews it by reserving the
release again from the cutting copy; until then the lapse is reported
(`/abcd:peers`, and the launch check refuses the cut).

**After a crash.** When the copy cutting the release is gone (its worktree
deleted, its machine down), end the release from another copy of the same
person: `reserve rel-vX.Y.Z --take-over`, which carries the withdrawals, then
`reserve rel-vX.Y.Z --release`, which re-arms them.

Each is re-armed in the form its withdrawer recorded, pinned to the head it
had, as the withdrawer's own newest push records it, and only where the merge
gate arms that head (`abcd land` says when: in `auto`, a review receipt in this
checkout's worktrees naming it). Where it does not, nothing goes to the forge,
the failure says why and the pull request stays withdrawn, one comment on it from
each acting worktree says so where the gate refuses the head, and a later act asks
the gate again, so recording the review re-arms it; `abcd land` from a checkout
holding the review arms it too. An admission is held to
the same gate. One
already armed or queued again counts as done (`armed`) at a head the merge gate
arms. One armed at another head the gate refuses is taken off the merge path and
read back, then recorded `moved`, where the arming is your account's; another
account's is left as it is and recorded `standing`, named with the command that
withdraws it. One armed at its recorded head the gate refuses stays recorded as it
was, and each act names it as standing armed, with that command, so a listing's
"not re-armed yet" covers it too until the forge is read. One is skipped and
named for its owner to act on: its head moved (`moved`), it was closed or
merged (`closed`, `merged`), the node id recorded for it is not the forge's for
its number (`mismatch`, never acted on), or it can merge now and the repository
has no merge queue to put it in (`manual`: abcd never merges another person's
pull request, so its owner merges it). The tombstone records every state, so no
copy acts twice; one the forge refused stays `withdrawn`, and the next such act
tries it again, up to five refusals counted by each copy; after the fifth it
is recorded `refused` and left to its owner. Only the forge refusing the arming
counts: a failure on the way to it (the network, a 5xx, `gh` out of time) is
named and tried again without counting. The payload's `settles` names
each release settled this way, with its `settled` pull requests, its
`failures` and the tombstone's `commit`.
**Your record is your own newest push.** abcd reads your withdrawals on a
release only from the newest commit the forge's record of pushes shows you
pushed to its branch. Whatever another account pushed above it is never read:
it cannot re-arm, drop, admit or change any of yours. The act that finds such
commits names them once for each tip, counted by who pushed them (`not_read`
in a settle and on `/abcd:peers`), and a renewal, `--admit` or `--release`
over them works from your own newest push, so your admissions are kept and
nothing is withdrawn or commented on twice. abcd reads the branch down from
its tip 64 commits at a time: when the commits above your newest push fill
the first 64, it reads on, a page of 64 at a time, until it finds your push,
up to 512 commits. It reads the forge's record of pushes to the branch a
page of 100 activities at a time, up to 600 activities (six pages), until
the record ends. When your newest push cannot be found or placed (an app
pushed a commit above it, which says nothing of which person sent it; the
record has not caught up with the tip, does not answer, has a push missing,
or holds more than the 600 activities read; or your push lies past the 512
commits read), abcd does nothing for
you on that release: nothing is re-armed, withdrawn, admitted or commented
on, the reason is named (`unplaced`, once for each tip on an act, and on
every `/abcd:peers`), and a later act asks again. A renewal, an `--admit` or
a `--release` is refused then, with nothing pushed. Past the 512 commits, or
past the 600 activities of the record,
the refusal names the one step left to you: once the release is tagged,
re-arm each pull request withdrawn for it by hand (`gh pr merge <number>
--auto`). A copy that
pushes through an app (a hosted session's installation token, say) has no
newest push of its own, so abcd acts on none of its withdrawals: re-arm them
by hand after the cut. What the record placed on each commit is kept for the
tip in the local tier, for listings only; every act asks the record again.
Other people's entries on the tip are carried forward as the tip records
them. A copy of another person
never re-arms: a reservation it makes over the release carries the
withdrawals forward untouched (`stranded`, and a `note:` line naming whose
they are), and `/abcd:peers` names them (`release_withdrawals`). Beside
`stranded`, `unpaired` lists each id the person declares in
`~/.abcd.noindex/holder-ids` with no login beside it that names one of the
stranded withdrawals: tell the user that writing that account's login after
the id, on its line, lets this copy settle them. Another holder's withdrawal
recorded before the holder id names their login, which nothing abcd pushes
carries, so a reservation over it writes it under the marker `pre_id` (a
holder from before the holder id): it is no one's, no copy re-arms or admits
it, and the act that ends the release settles it as `manual` and prints a line
naming its pull requests for their authors to re-arm by hand (`by_hand` on the
settle), and a reservation that writes one while the release is still being
cut names it so among the stranded, to be re-armed by hand once the release
ends; tell the user. The holder who recorded it still re-arms it from their
own newest push, which keeps their own entry over the marker one. A release
holds one entry for each pull request, and abcd never writes one twice. Where
two entries name one pull request, your own, as your own newest push records
it, is always the one kept: another login's entry never displaces it. A
withdrawal recorded on an earlier commit of the branch and missing from a
later one, with the tip not carrying it either, is reported lost
(`lost_withdrawals` on `/abcd:peers`, and a warning in the launch check): an
older abcd that renews the release drops the record that way. abcd's own
correction after a withdrawal the forge refused keeps that entry (`kept`)
instead, so it is never reported lost.

**A comment on each pull request it acts on.** abcd posts one fixed sentence
on a pull request, naming the release's tag, when it does one of these, once
the push recording it has landed (the sentences dcn-2610230833367984, and
dcn-2611050959161600 for what it changed):

- withdraws it whole (auto-merge off, and out of the queue): "abcd release
  hold: the merge of #1234 is withdrawn by octo while release v0.16.0 is cut,
  and is re-armed after it where the merge gate arms its head." Every such disarm is posted, a live renewal's
  withdrawal again included (after a run cut off before the forge, or after
  its owner re-armed it by hand);
- admits it: "abcd release hold: the merge of #1234 is admitted into release
  v0.16.0 by octo.";
- re-arms it: "abcd release hold: the merge of #1234 is re-armed; the hold for
  release v0.16.0 has ended.", or finds it armed already: "abcd release hold:
  the merge of #1234 is armed; the hold for release v0.16.0 has ended.";
- leaves it for its owner: "abcd release hold: the merge of #1234 is not
  re-armed; the hold for release v0.16.0 has ended." and one clause saying
  why: "Its head changed while it was held, so its owner needs to re-arm it."
  (`moved`), "It can merge now and there is no merge queue, so its owner can
  merge it." (`manual`), "GitHub refused to re-arm it five times, so its owner
  needs to re-arm it." (`refused`), "It was closed." or "It was merged.";
- finds it armed by another account at a head the merge gate does not arm
  (`standing`): "abcd release hold: the merge of #1234 stays armed at
  0123456789ab, which the merge gate in this checkout does not arm; the hold for
  release v0.16.0 has ended. To withdraw it: gh pr merge 1234 --disable-auto, and
  take it out of the merge queue on its page if it is queued.";
- holds its re-arm at the merge gate: "abcd release hold: the merge of #1234 stays
  withdrawn after release v0.16.0: no review or approval in this checkout names
  its head 0123456789ab. abcd land from a checkout holding the review re-arms
  it." This one is posted when the gate refuses, once for each pull request and
  head in each acting worktree, with no push to wait on.

Nothing is posted for a withdrawal the forge refused (`kept`), a partial one
(auto-merge off but still queued, which `forge_failures` names), a node id
that is not the forge's for its number (`mismatch`), an admission run again,
a withdrawal under `pre_id` settled as `manual` (its line names it instead),
or a second copy whose settle does not land; a re-arm whose tombstone was not
pushed is posted by the act that next records it. The sentence carries
nothing but validated fields: no session URL, no tool footer, and the login
without an at-sign, so it mentions no one (every subscriber of the pull
request is notified, as by any comment). Each one is judged by the outbound
policy the commit-msg hook judges a commit message by before it is posted,
and a body the policy refuses is never posted; once posted it is read back
from the forge, and one that reads back as other than what was sent (a footer
appended, say) is reported for you to correct on the pull request, never
edited. A comment that fails is named in `forge_failures` (or a settle's
`failures`) with act `comment`, and never holds up or undoes the withdrawal
or the re-arm it reports.

**Failures are loud and lose nothing.** A withdrawal or re-arm the forge
refuses is named in `forge_failures` (`number`, `act`, `reason`) and on
stderr, and the reservation stands; a merge left armed is what the launch
check refuses the cut on (`/abcd:launch`). `forge_unchecked` says why the
merges could not be listed or touched at all: `origin` is not one repository
on github.com, the forge did not answer, or `gh` acts as another account. A
pull request the 4096-byte message (at most 40) could not record is not
withdrawn, and is named. When the renewal recording the withdrawals cannot be
pushed, the forge is not touched and each one stays armed, named. Pass every
one of these on to the user.

## When it refuses

**Exit 3 means back off: take other work.** The record is reserved by someone
else and still live, or lapsed less than five minutes ago, or its reservation
cannot be read and is still within its two-hour hold, or another push reserved
it while this one was on its way. Say who holds it and until when, and pick
something else. Never retry in a loop.

**Exit 3 also covers a shared path.** A footprint path that another person's
live reservation also holds, for whatever record, is refused, naming that path,
the other record, its holder and until when. Two paths are shared when they are
equal or one is a directory holding the other. A shared path that is a file
`origin`'s default branch declares generated is no overlap: generated files are
those its root `.gitattributes`, as last fetched, marks `linguist-generated`
(or `linguist-generated=true`), and a reservation made over one names it and
the other record on a `shared:` line (`generated_shared`) for the second lander
to regenerate after merging. That one file is read, never a nested
`.gitattributes`, `.git/info/attributes` or this checkout's own copy, because
the declaration must be one every account shares; reading it is a disk read,
never a fetch. Patterns that set the attribute match case-sensitively;
patterns that unset it match regardless of case, so on a clone that ignores
case nothing is shared that git there would not call generated. A file at or
below a directory that holds its own
`.gitattributes` is never shared, since that file could unset the attribute
there. A directory is never generated, even when every file under it
is, so two directory footprints that share still overlap. When the file is
there but cannot be read (it is not a regular file, is over 256 KiB, holds a
NUL byte, or takes too long to match against the files),
nothing is shared, the refusal adds "generated files were not recognised: …",
and a reservation that is made says the same (`generated_unread`). abcd
shares a generated file only when every line of the root declaration that git
reads (each but a blank or comment line) is ASCII, with no quoting, macros or
checkout conversion (`ident`, `working-tree-encoding`), and otherwise warns
and shares none. A byte-order mark counts as outside ASCII, even before a
comment.
Running the command again to renew is checked the same way, since it names
its footprint anew, so a reservation is never widened onto another; a build's
or a drain's own renewal keeps its footprint and is not checked while the
reservation is live, but is when it revives a lapsed one. Take other
work, or reserve with a footprint that does not overlap. The cap below and this
overlap are judged on the reservations fetched just before the push, and each
reservation is its own branch, so two people reserving at the same moment can
both pass them: they are best-effort under a race. Two reservations of the
same record cannot both land; the second push is refused.

**A path shared with your own other copy warns, and the reservation is
made.** The user's own reservations from this copy are no overlap at all,
since that work is this copy's. One the user holds from another computer or
another checkout that shares a path with this reservation does not refuse it:
the act goes ahead, exit 0, and warns on stderr, `abcd reserve: warning:
"<path>" is also in the footprint of <record>, which you hold from <copy>
until <time>; reserved anyway, since both are yours`, where `<copy>` is "your
worktree … on this machine", "your copy on another computer", or "your other
copy" when the worktrees could not be listed, which the line then ends by
saying (`own_overlap` in `--json`). Tell the user both pieces of work change that path, and where
the other one is. Only this verb
does so, a reserve with `--take-over` included. A build's and a drain's
reservations are automated and still back off such a path, and so does a
drain's pass-over.

**Exit 3 also covers your own other copy.** Each worktree is its own copy,
since it keeps its own key in its local tier. When the same person holds the
record from another worktree of this checkout, the refusal names that worktree
("you are already building … from your worktree … on this machine"), and a
renewal is run from there; from another computer or another clone it says "you
are already building … on another computer". Pass `--take-over` only when the
user confirms the work moves here (a question to the technical facilitator on
auto carries the line `Only you: other-reserved, commands/reserve.md needs your confirmation first`); it moves only the user's own reservation,
and the output names the copy it replaced (`replaced.your_copy` in `--json`).
It never moves another person's.

**Exit 2 when the user is at the cap.** One person may hold at most ten live
reservations by default, counted across every record by whose holds are
theirs (their holder id, any id declared in `~/.abcd.noindex/holder-ids`, and
their username on a reservation made before the holder id), whichever of their
sessions and copies holds them. A reservation past that is refused,
naming the cap and the reservations; a renewal, and a take-over of the user's
own other copy, of a reservation still live are never refused by the cap, while
renewing one that has lapsed counts as a new one. The refusal advises waiting
for one of the user's pull requests to merge, which ends its reservation: most
of them are usually lanes whose pull requests wait on a merge, and releasing
one would free an issue whose work is done. Release one only when its work is
abandoned, if the user agrees. The repository sets the cap with
`reservation.max_live` in its `.abcd/config.json` (a whole number from 1 to
100), read at the commit origin itself names as its default branch's tip,
asked of origin when the reservation is made, and never from a working tree,
another branch or a name this checkout tracks, so every computer of one person
reads the same number (where origin cannot be asked, or that commit cannot be
fetched, the reservation is refused as an unreachable origin is, and is to be
run again: no figure is assumed); changing it is a reviewed
change to that file. The user's own `~/.abcd.noindex/config.json` may lower it
on their computer and never raise it: a higher figure there is ignored and
named. The refusal names which of the two set the cap. A value outside that
range in either file, a misspelt key beside it, or
`reservation.github_username` in the repository's file (a person's username is
never the repository's to say) refuses a new reservation naming the file, and
the repository's at its branch; the cap is read for no release and no renewal
of a live reservation, but an unknown key under `reservation` in the user's own
file, or a file that cannot be read, still stops every act of a user whose git
identity is a person's and whose email is not a GitHub no-reply address, a
release included, even when their
username comes from their token.

**Exit 2 on a fork origin.** A new reservation or a take-over asks GitHub
whether each URL origin pushes to is a fork; a renewal and a release never ask,
except a drain's reservation that renews your lapsed one, which is the drain's
hold afresh and asks as a new one does.
A fork is refused before anything is pushed, since a reservation there is
invisible to everyone working on the repository it was made from. The refusal
names that repository and the `git remote set-url` command that points origin
there; relay it, and run the command only if the user agrees. When the fork is
itself where everyone working on the repository reserves, the repository says
so by setting `reservation.fork_origin` to that fork's `"<owner>/<name>"` in
`.abcd/config.json` (the default is `"refuse"`); never set it to get past the
refusal without the user's word. It allows that one fork only: a fork of it is
refused naming both, and a value that is neither `"refuse"` nor one owner and
one name is refused, naming the file, once origin is a fork.

**Exit 2 on a record under embargo.** A reservation, a renewal and a take-over
consult the embargo store on this machine before anything is pushed, as an
announcement does: a record the store holds, or a footprint that names
something under embargo, is refused with nothing pushed, and so is the act when
a store cannot be read, naming that store and its repair. A release does not
consult it. A build's and a drain's reservations consult it too. Work on such a record goes unreserved; never reserve it
under another id to get past the refusal.

**Exit 2 is every other refusal**: an id that is not an issue, an intent or a
release (`rel-vX.Y.Z`), no footprint for a record or one for a release, a
release already tagged on `origin`, a path that is not repository-relative, a lease out of bounds, a
message over the 4096-byte cap, no GitHub account (the token could not be
asked or did not answer), no local tier (`.abcd/.work.local/`, which `/abcd:ahoy install` creates), no remote
named `origin`, a fetch or a push origin refused. Each refusal ends by saying
nothing was pushed or no reservation was made, and quotes git's own reason with
the home directory redacted. Relay it.

**What a reservation is not.** Reservations coordinate people who share push
access to the repository and act in good faith. They are not an access
control: anyone who can push can append a commit to another holder's
reservation branch, and the holder a reservation names is read from its own
trailer, the holder id that writer's own home keeps, so it is self-declared. The forge's push permissions are the only boundary.

**Clocks.** A reservation's expiry is written by the holder's clock and
judged by the reader's, and the five-minute margin is all the disagreement it
absorbs. A holder whose clock runs behind loses that much of each lease: one
behind by more than half the lease plus the margin (65 minutes for the
default two hours) can be taken over between its own renewals, and a
reservation made once and never renewed by a clock behind by more than its
lease is open to a take-over as soon as another copy fetches it. A
reservation dated more than five minutes ahead of the reader counts from when
that copy first fetched it, so it holds at most a day from then. Keep the
machines that reserve on network time.

**The holder** is named by the user's holder id: `h_` and 32 random lower-case
hex characters, minted the first time one is needed into
`~/.abcd.noindex/holder-id` (owner-only) and kept. No trailer and no branch
name a reservation pushes carries the user's GitHub login. The commit's author
and committer fields carry the user's git identity when it is a person's;
otherwise they carry the login and no-reply address of the account the forge
token resolves to. Holds already pushed under a login are not rewritten. The act that mints an id says so once,
on stderr, naming the id and the file: holds made under an earlier id of the
user's read as someone else's until they lapse, and the cap counts them apart.
Relay it. A holder-id file another account owns or could write, one that holds
no id, and a `~/.abcd.noindex` another account can write are each refused,
never replaced or minted into, and under a HOME inside a git working tree that
is not the account's own no holder id is read or kept, so the act refuses
unless `ABCD_HOLDER_ID` is set to the user's id. A
file left empty is most likely another run minting at that moment: retry, and
look at the file only if it is still empty. The ids of the user's other
machines and accounts (each prints its own with `--holder`) can be listed in
`~/.abcd.noindex/holder-ids`, one per line with `#` comments; a reservation
under one of them is the user's own, from another copy. A line may carry the
GitHub login of the account the id is the user's on after it
(`h_<32 hex> <login>`): a release's commit naming that id then counts as the
user's only when the forge's record of pushes says that account pushed it, and
this copy settles the id's withdrawals that account's own push records. An id
with no login beside it is held to the user's own login, which is all the same
person's other machine under one login needs: a release's commit naming it
counts only when that login pushed it, and this copy settles its withdrawals
only when a reservation under the id that the user's own login pushed first
recorded them. Any other of its withdrawals `abcd peers` and the release list
as stranded, with a note saying how to pair it. The login is
read on this machine only, never pushed, and never echoed: a malformed line is
refused by its number alone.

**A hosted or ephemeral session** starts with a fresh home, so it would mint a
new id every time. Set `ABCD_HOLDER_ID` to the user's id in that environment's
own settings (its environment variables, not a file in the repository): copy
the value `abcd reserve --holder` prints on a machine whose id the user wants
to keep, never invent one. Set, it is the holder id, read before
`~/.abcd.noindex/holder-id` and never written to it; set to anything but one
id, every act that needs the id refuses and nothing is minted in its place.
Without it, each such session mints a new id, its earlier sessions' holds read
as another holder's until they lapse (a take-over of them is refused as
another person's), and the cap counts each session's holds separately.

abcd still works out the user's GitHub username, locally, from the first of
these that names it: `git config user.email` when it is a GitHub no-reply
address; `reservation.github_username` in `~/.abcd.noindex/config.json`; and
the account the session's own GitHub token belongs to, through one call to
GitHub's user endpoint. The repository's own configuration is never read for
it. A reservation made before the holder id names that username in its
trailer, and is still the user's own: renewing or releasing it writes the
holder id. A copy on an older abcd release reads a reservation named by a
holder id as unreadable: it treats the record as held until that reservation's
hold ends, and cannot renew it, so renew from the copy on the new release, or
update the older copy. When git's identity is not a person's (unset, or a machine's, as in
a hosted cloud session), the token alone names the account, and that account
authors the reservation commit; the identity git had is shown nowhere. When
nothing names the account the refusal says why; relay it.

To learn the holder without reserving anything:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" reserve --holder --json
```

It prints `{"login", "id", "noreply", "source", "holder_id", "holder_id_from",
"holder_id_file", "declared_holder_ids", "declared_holder_ids_file",
"holder_ids_refused"}`
(`source` is `git`, `config` or `token`; `id` and `noreply` when known;
`holder_id_from` is `ABCD_HOLDER_ID` or the file; `holder_ids_refused`, when
the guarded read refused `~/.abcd.noindex/holder-ids`, is the class of the
refusal, as `/abcd:peers` names it, with no declared id read and one line on
stderr saying so, naming the class alone; every act refuses until it is
fixed), or as text `would reserve as
<login> (from <source>)`, then `holder id: <id> (kept in
~/.abcd.noindex/holder-id)`, or `(from ABCD_HOLDER_ID)`, with what the id does
and does not keep out of what is pushed, and, when any are declared, `also
yours: <ids>`. This is how to print the id to copy into `ABCD_HOLDER_ID`.
None of it is pushed. It may make that one user-endpoint call in two cases:
git's identity is a person's but carries neither a no-reply address nor a
machine key; or git's identity is not a person's (unset, or a machine's), when
the machine key is skipped. It takes no record id and no other flag, reserves
and pushes nothing, and writes only the holder id, when none is kept yet and
`ABCD_HOLDER_ID` is not set. Exit
0 when the account and the holder id are known, 2 when not. Its `noreply` is the account's address; a person's own git identity still
authors their commits.

## Release when done

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" reserve iss-2609020716570699 --release --json
```

A release pushes a tombstone child and deletes nothing. It takes no footprint,
take-over or lease. Only the holder's own reservation from this copy is
released (exit 2 otherwise); a release already made exits 0 as
`already_released` and pushes nothing. A record that is resolved, won't-fixed,
shipped or superseded on origin's default branch counts as released whatever
its reservation says, and so does a release whose tag is on `origin`. Such a
record is not reserved again: a reservation or take-over of a finished issue or
intent backs off (exit 3) saying it is finished on origin's default branch, with
a tip or without one, and one of a release already tagged on `origin` is
refused (exit 2); neither pushes anything.

**Over a hand-back.** A drain that hands an issue back to a person releases
its reservation with a tombstone naming the hand-back's kind (one of
`user-visible`, `trust-rule`, `design-finding`, `second-package`,
`unachievable`, `stuck`, `closed`; the drain writes `stuck` for a lane that
kept refusing at one stage and `closed` for one whose pull request was closed
unmerged) and
the blob id of the issue's record on
origin's default branch. Every drain backs off that issue until a person
changes the record there, and no drain takes over or renews a reservation you
make over it, lapsed or not. Your own reservation over it is made, and the
result says whose hand-back it was made over, of which kind and when
(`  note: ...` in the text form, `handed_back` in `--json`): read the record's
hand-back before you start, since it names a decision that is a person's.
Releasing it again without changing the record keeps the hand-back: the
release's tombstone carries its kind and blob forward, and the release says so
(`  note: ...`, `hand_back_kept` in `--json`), so no account's drain takes the
issue until a person changes the record. A release whose tombstone cannot mark
the hand-back (the record is in no one file on origin's default branch, that
branch could not be read, or the message would pass its cap) is still made, plain, and says why on a
`  no hand-back: ...` line (`hand_back_unpublished` in `--json`).

**Reopening a record.** The back-off reads origin's default branch alone, so a
record being reopened on a branch (moved from `resolved/` or `wontfix/` back to
`open/`, or an intent from `shipped/` or `superseded/`) still backs off, and no
flag, `--take-over` included, gets past it. Merge the reopen first: once
origin's default branch holds the record open again, reserve it
(dcn-2610161135122294). Tell the user that, rather than retrying.

## Sweep spent reservations

A release deletes nothing, so spent reservation branches stay on origin until
the sweep removes them. To see which it would remove, a dry run that deletes
nothing:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" reserve --sweep --json
```

A branch is spent only when its tip has settled, counting from the latest of
its commit date, its own times and its lease's end plus the five-minute
margin: a plain release, or a hand-back on a record now finished on origin's
default branch, at once, so the next daily sweep deletes it, and any other tip
only once untouched for `--older-than` days (default 7, at least 1) past that.
A release is its holder's own act; a lapse is no one's, and the age gives a
holder whose session stopped time to come back. And either its
record is resolved, won't-fixed, shipped or superseded on origin's default
branch, or every commit on it is a reservation or a plain release, whether or
not any is a release: a lapsed lease already lets any session take the record
over, so a reservation never released is spent once its lapse is that old. An
unreadable tip, or one the sweep cannot classify, keeps the branch whatever its
record; on a record still open, so do a hand-back, any other commit the sweep
cannot classify, and a history it cannot read to its root.

The payload carries `mode` (`dry_run` or `apply`), `as_of`,
`older_than_days`, `spent`, `kept`, `deleted`, `default_branch_unread` when
origin's default branch could not be read (no branch is then judged spent by
its record), and `branches`: each with `record`, `branch`, `commit`, `kind`,
`spent`, `reason` (`terminal`, `released`, `lapsed` or `lapsed_unreleased`
when spent; `recent`, `hand_back`, `unknown_kind`, `history_unread` or
`unreadable` when kept), `why`, `settled_at`, and under `--apply` its
`outcome` (`deleted`, `moved` or `failed`) and `error`.

`--apply` deletes each spent branch with a lease on the exact tip it judged,
so a branch re-reserved meanwhile survives as `moved`. The reservations
ruleset lets only its bypass actor delete these branches, so the scheduled
`reservation-sweep` workflow applies it; a person's `--apply` is refused by
origin, and the committed pre-push hook refuses the deletion before that. Do
not run `--apply` by hand; relay the dry run instead.

`--apply` stands on the dry run, `reserve --sweep` with the same flags: the dry
run leaves one receipt in the checkout's local tier
(`.abcd/.work.local/dry-runs/`), keyed on the checkout's HEAD and on each spent
branch it would delete with the tip it judged as fetched, and carries
`real_run` (the `command` it admits and the instant `before` which it must
run). `--apply` fetches again, judges again, and refuses with
`dry-run/required` (exit 2, nothing deleted) before any deletion when no dry
run of that call is on record, when it is older than 30 minutes, or when the
spent branches or their tips differ from what the dry run listed, naming
which. The workflow runs the dry run, then `--apply`. Exit 0 when the sweep
ran; exit 2 when it could not, or origin refused a deletion.

**Binary resolution.** Run `"${CLAUDE_PLUGIN_ROOT}/abcd"` — a plugin install
provisions the binary into the plugin root, so this is the rung that fires for a
plugin user. If that path does not exist, try `abcd` on `PATH`; if that fails
too, you are in a source checkout of this repo, where — and only there —
`go run ./cmd/abcd` works, the published payload carrying no `cmd/`. To put a
binary on `PATH`, run `ahoy install` through whichever rung just resolved:
`"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install`, `abcd ahoy install`, or
`go run ./cmd/abcd ahoy install` in a source checkout.

<!-- generated: command-facts -->
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain reserve` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd reserve <record-id> [flags]`
  - An example call is `abcd reserve iss-2609010000000001 --footprint internal/core/example/example.go`.
  - What usually follows:
    - `abcd reserve <record-id> --release`, once the work on the record is done.
    - `abcd peers --list`, to see the reservation beside the others.
<!-- /generated -->

**User input:** $ARGUMENTS
