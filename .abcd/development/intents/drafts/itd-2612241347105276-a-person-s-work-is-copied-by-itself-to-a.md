---
id: itd-2612241347105276
slug: a-person-s-work-is-copied-by-itself-to-a
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: major
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A person's work is backed up where their agents cannot delete it

## Press Release

> **A person's work is copied by itself to a place their agents cannot wipe, and abcd says plainly whether that place is protected.** The person names the place once for their account, in their own settings: a network box, a small second computer, or a disk another account of the same computer looks after. From then on abcd copies their work there whenever the place can be reached, through a finished backup program, encrypted before it leaves. Every copy is a new version, so a damaged file never replaces a good one. The place has a keeper, a login the person's agents do not have, and only the keeper can remove a copy. abcd tests that instead of assuming it: it tries to overwrite and to delete a test copy of its own, and calls the place protected only when the test copy survives and the person has confirmed that no agent's account holds the keeper's login. It shows what it tried and when. Anywhere else it says that this is a copy and not protected. The board shows how old the last copy is and when a restore last worked.
>
> "An agent cleaned up the wrong folder on a Friday evening and took three unfinished branches with it," said Alice, a solo founder. "The copies were on the box in the hall, under a login no agent has. I had the branches back before dinner."
>
> "I had pointed it at an ordinary shared folder," said Bob, who runs agents on two projects at once. "abcd told me it had just deleted its own test copy there, so any agent could do the same. I moved the copies to the second computer that weekend."

## Why This Matters

Agents run under the person's own account, so an agent that makes a mistake can remove whatever that account can remove. abcd's guard judges the commands it sees and catches many such mistakes; it is a filter and no wall ([adr-42](../../decisions/adrs/0042-guard-parse-layer-is-a-mistake-filter.md)). On 17 December 2026 a script an agent had written deleted part of a home folder (iss-2612170710530084), and an ordinary backup brought most of it back ([retrospective](../../research/notes/2026-12-17-home-folder-delete-retrospective.md)).

Work under abcd lies in places an ordinary backup does not know: unfinished branches in linked worktrees, private labs and idea verdicts, notes that never reach the shared remote. Beside them lie many gigabytes that can be made again in minutes. A general backup copies all of it or, where it leaves folders out to save room, may leave out the part that exists nowhere else. abcd knows which work exists only here, which can be made again, and which must not be copied without a word from the person.

## Mechanism

We expect copies to survive an agent's mistake because the refusal to delete is made by the side that holds them, under a login the agent does not have, and not by a rule on the side the agent runs on. The claim is wrong if a program under the person's account, using everything that account holds, can change or remove a copy the keeper has accepted. We expect the plain verdict on each place to matter because a person who is told that a place is unprotected can move the copies, and one who is told nothing cannot; the claim is wrong if abcd ever calls a place protected where its own test copy did not survive the test.

## Scope Conditions

- The keeper's login, and administrator rights on the keeper's side, are held by the person and never by an account their agents run under. abcd cannot see that for itself, so it asks the person to confirm it.
- The keeper is a finished receiver that accepts new versions and refuses changes, or storage whose own locked snapshots do the same for a stated time.
- The person's computer runs macOS or Linux.
- The promise covers copies the keeper has accepted. It does not cover a copy not yet made, new copies refused because the store is full, damage noticed only after the time copies are kept, the theft or failure of the only device that holds the copies, or a keeper whose own login is lost to someone else.
- A program running as the person can still change the settings, imitate a confirmation, stop the copies, or falsify the board. It cannot remove a copy the keeper has accepted. The keeper's own side shows when the last copy arrived, and that is the answer to trust.

## Acceptance Criteria

**The place**

- **Given** a person who has named no place, **when** abcd runs, **then** it copies nothing, asks the network nothing for this feature, and the board says in one line that abcd keeps no backup of this work.
- **Given** a place the person named in their own settings, **when** they confirm it at a terminal, **then** the confirmation lists the place, the projects and the kinds of work that will be copied, abcd records the place's identity, and a place that later answers with another identity gets no copy until the person confirms it again.
- **Given** a project added later, **when** the next copy is made, **then** that project is not in it until the person confirms it, and the board says so.
- **Given** a repository file or an environment variable that names or changes the place, the projects, the kinds copied, the key or the timing, or an abcd command run in an agent's session that would, **when** abcd reads it, **then** abcd does not use it and says so.
- **Given** any confirmed place, **when** the person looks at the board, **then** it shows the place in use, when it was confirmed, and what is copied there.

**The copies**

- **Given** branches not on the shared remote, changes not committed, files not tracked, private labs, and the notes of each worktree, in any project the person confirmed, **when** a copy is made, **then** all of them are in it, and a piece that could not be read is named.
- **Given** a confirmed place that can be reached, **when** the next copy is due, **then** abcd makes it without a question, and a place that cannot be reached is passed over without an error and shown with the age of the last copy.
- **Given** a file that changed since the last copy, **when** a new copy is made, **then** the earlier version can still be restored for as long as the keeper keeps copies.
- **Given** what abcd recognises as credentials, session records, private idea verdicts, and files that can be made again, **when** a copy is made, **then** they stay out, and the report names each kind left out and says that a secret inside other work may not be recognised. Adding a kind takes the same confirmation at a terminal as the place. Session records and private idea verdicts cannot be added until the open questions on them are settled.
- **Given** the store of unpublished security reports, **when** a copy is made, **then** it is never in it, whatever the settings say, and the report says so.
- **Given** a copy on its way, **when** anyone without a key to the copies reads it on the network or in the store, **then** they can read neither the names nor the contents of the files.

**The word "protected"**

- **Given** a place where abcd's test copy could still be read back unchanged after abcd tried to overwrite it and to delete it by every route it knows, and a person who confirmed at a terminal that no account their agents run under holds the keeper's login or administrator rights there, **when** the check runs, **then** abcd calls the place protected, and shows what it tried, what rests on the person's word, and the date.
- **Given** storage with locked snapshots, **when** the check runs, **then** it asks whether the locked version can still be read back and whether the person's account can shorten or lift the lock, and a copy counts as accepted only once a locked snapshot holds it.
- **Given** a disk kept by another account of the same computer, **when** the person's own account has administrator rights there, **then** abcd never calls it protected.
- **Given** a place that does not meet every condition above, that was never checked, or whose last check is older than the limit shown beside the verdict, **when** abcd names the place anywhere, **then** it says that this is a copy and not protected.

**Getting work back**

- **Given** the person's account and home folder are lost, **when** they restore on a fresh account with the recovery key, the place's address and a login for it, all kept elsewhere, **then** the work comes back without anything from the lost folder.
- **Given** a place for which the person has not confirmed that they keep those three outside this account, **when** abcd names the place, **then** it says that a lost home folder could not be restored.
- **Given** a restore, **when** the person picks a copy by its date, **then** the work lands in a new folder, abcd runs nothing from it, git hooks and content filters are off while the work is laid out, and hooks, tool settings and instruction files are listed and stay inactive until the person accepts them. abcd says that a copy is only as clean as the account was on that day.
- **Given** a restore test made with the recovery key kept elsewhere, **when** it runs, **then** abcd brings back a sample of each kind of work into an empty folder, compares it with what was copied, and records the date and the result. A test made with any other key does not count.

**Keeping and thinning**

- **Given** abcd, in any mode and by any command, **when** it is asked to remove, thin or shorten the copies, **then** it has no command that does so and says that this is the keeper's act.
- **Given** copies that have stopped arriving, that are much smaller than earlier ones or arrive unusually often, a store that is filling up, or a restore test that is overdue, **when** the person looks at the board, **then** it says which, and since when.

## Decisions

The product thinker decided on 2026-12-24:

- This is planned as a feature of its own, and is built before handing work over through shared storage ([itd-2610290858096130](itd-2610290858096130-a-person-hands-their-unfinished-and.md)).
- The place is one that can be written to, where only another account can delete.
- The place is set once per account, in the person's own settings, and copies are made by themselves while it can be reached.

Technical choices, with their grounds:

- **abcd drives a finished backup program and writes none.** restic and its receiver, [rest-server](https://github.com/restic/rest-server), already offer encrypted, versioned copies and a mode that only takes additions; writing another adds risk and no gain. [adr-22](../../decisions/adrs/0022-bundled-deps-as-pluggable-adapters.md) expects a native default behind every adapter. There is none here, so this needs a declared exception, as the sandbox program has one: with no program installed, abcd copies nothing and says so.
- **The keeper refuses, never abcd.** Whether a file may be removed depends on the rights of the account that asks ([POSIX](https://pubs.opengroup.org/onlinepubs/9799919799/functions/unlink.html)), and on macOS an owner can lift a restriction on their own file ([the kernel's source](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/vfs/vfs_subr.c)). So copies must not belong to the person's working account.
- **Thinning goes by age, never by count, and is done on the keeper's side.** restic's manual gives the reason: whoever can only add copies can still add many, and a rule that keeps the newest few would then drop the good ones ([restic](https://restic.readthedocs.io/en/stable/060_forget.html)). Age alone is not enough, as the same page says, because damage nobody notices within the time kept loses the good copies too. So the time kept is longer than the longest time the person may take to notice, every copy within it is kept, and nothing is thinned while copies have stopped arriving, are much smaller than earlier ones, or arrive unusually often.
- **Copies are encrypted before they leave**, because file shares do not encrypt what they carry by default ([smb.conf](https://www.samba.org/samba/docs/current/man-html/smb.conf.5.html)). The account that copies unattended holds a key that opens the copies, older ones included, so an agent under it can read them. The recovery key is another key, and abcd never shows it in an agent's session.

## Open Questions

- **For the product thinker: do private idea verdicts belong in the backup?** dcn-2612021650326908 says a private verdict is never exported, so they stay out until this is ruled on. Copied, they are encrypted and only the keeper's store holds them; left out, they are lost with the home folder.
- **For the product thinker: may abcd read its own copies back?** The keeper is another account, and dcn-2610140000000004 says that abcd never reads a file another account can write. A restore and a restore test cannot do without it. The narrow form: only copies made by this account, or by the lost account whose recovery key the person enters, only to check or restore them, and only after the backup program has found them unchanged.
- The automatic run asks the network without a command. Brief invariant 7 and [adr-38](../../decisions/adrs/0038-implicit-checks-are-disk-only.md) allow that only by a ruling of its own, as [adr-2611251808065076](../../decisions/adrs/2611251808065076-abcd-asks-for-its-newest-release-on-a.md) gave for the release check. That record limits a yes kept on the account to a notice, because anything running as the account can write such a yes. This request sends private work, so its record must say what limits the standing yes instead. Settle it in an ADR before planning.
- The backup program is new to abcd. The person signs off a dependency, and none is chosen until they have: whether abcd calls a program the person installed, or brings one, belongs to the same question.
- Session records stay out for now. Copying the redacted ones would make the backup a new reader of the transcript store, which needs a change to brief invariant 15.
- What starts a copy when nobody is using abcd: a scheduled job on the computer, or only the next use of abcd.
- An older network box may have neither locked snapshots nor room for a receiver. Decide whether abcd supports a box that offers only a shared folder with a wastebasket or read-only snapshots.
- On a disk that another account of the same computer looks after, it is not known whether an account without administrator rights can erase the whole disk at once. It has to be tested before such a disk is ever called protected.
- Who thins on a keeper that nobody visits for months: a time set at the start, or a warning to the person before the store is full.
- Other work may mention an unpublished security report. What looks for such a mention before a copy is made, and what happens when one is found.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
