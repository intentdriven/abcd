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

> **A person's work is copied by itself to a place their agents cannot wipe, and abcd says plainly whether that place is protected.** The person names the place once for their account, in their own settings: a network box, a small second computer, or a disk another account of the same computer looks after. From then on abcd copies their work there whenever the place can be reached, through a finished backup program, encrypted before it leaves. Every copy is a new version, so a damaged file never replaces a good one. The place has a keeper, a login the person's agents do not have, and only the keeper can remove a copy. abcd tests that instead of assuming it: it tries to overwrite and to delete a test copy of its own, and calls the place protected only when both are refused. Anywhere else it says that this is a copy and not protected. The board shows how old the last copy is and when a restore last worked.
>
> "An agent cleaned up the wrong folder on a Friday evening and took three unfinished branches with it," said Alice, a solo founder. "The copies were on the box in the hall, under a login no agent has. I had the branches back before dinner."
>
> "I had pointed it at an ordinary shared folder," said Bob, who runs agents on two projects at once. "abcd told me it had just deleted its own test copy there, so any agent could do the same. I moved the copies to the second computer that weekend."

## Why This Matters

Agents run under the person's own account, so an agent that makes a mistake can remove whatever that account can remove. abcd's guard judges the commands it sees and catches many such mistakes; it is a filter and no wall ([adr-42](../../decisions/adrs/0042-guard-parse-layer-is-a-mistake-filter.md)). On 17 December 2026 a script an agent had written deleted part of a home folder (iss-2612170710530084), and an ordinary backup brought most of it back.

Work under abcd lies in places an ordinary backup does not know: unfinished branches in linked worktrees, private labs and idea verdicts, notes that never reach the shared remote. Beside them lie many gigabytes that can be made again in minutes. A general backup copies all of it or, where it leaves folders out to save room, may leave out the part that exists nowhere else. abcd knows which work exists only here, which can be made again, and which must not be copied without a word from the person.

## Mechanism

We expect copies to survive an agent's mistake because the refusal to delete is made by the side that holds them, under a login the agent does not have, and not by a rule on the side the agent runs on. The claim is wrong if a program under the person's account, using everything that account holds, can change or remove a copy the keeper has accepted. We expect the plain verdict on each place to matter because a person who is told that a place is unprotected can move the copies, and one who is told nothing cannot; the claim is wrong if abcd ever calls a place protected where its own test copy could be overwritten or removed.

## Scope Conditions

- The keeper's login, and administrator rights on the keeper's side, are held by the person and never by an account their agents run under.
- The keeper is a finished receiver that accepts new versions and refuses changes, or storage whose own locked snapshots do the same for a stated time.
- The person's computer runs macOS or Linux.
- The promise covers copies the keeper has accepted. It does not cover a copy not yet made, the theft or failure of the only device that holds the copies, or a keeper whose own login is lost to someone else.

## Acceptance Criteria

- **Given** a person who has named no place, **when** abcd runs, **then** it copies nothing, asks the network nothing for this feature, and the board says in one line that the work is not backed up.
- **Given** a place the person named in their own settings, **when** they confirm it at a terminal, **then** abcd records that place's identity, and a place that later answers with another identity gets no copy until the person confirms it again.
- **Given** a repository file, an environment variable or an agent's session that names a place or changes one, **when** abcd reads its settings, **then** that value is not used for the backup and abcd says so.
- **Given** a confirmed place that can be reached, **when** the next copy is due, **then** abcd makes it without a question, and a place that cannot be reached is passed over without an error and shown with the age of the last copy.
- **Given** a file that changed since the last copy, **when** a new copy is made, **then** the earlier version can still be restored.
- **Given** a place where abcd's test copy can be neither overwritten nor deleted with everything the person's account holds, **when** the check runs, **then** abcd calls the place protected and shows the date of the check.
- **Given** a place where the test copy could be overwritten or deleted, **when** the check runs, **then** abcd calls it a copy and not protected, everywhere it names the place.
- **Given** credentials, session records not yet redacted, unpublished security reports, and files that can be made again, **when** a copy is made, **then** they stay out unless the person added that kind themselves, and the report names each kind left out.
- **Given** a copy on its way, **when** anyone without the recovery key reads it on the network or in the store, **then** they can read neither the names nor the contents of the files.
- **Given** the person's account and home folder are lost, **when** they restore on a fresh account with the recovery key they kept elsewhere, **then** the work comes back without anything from the lost folder.
- **Given** abcd, in any mode and by any command, **when** it is asked to remove, thin or shorten the copies, **then** it has no command that does so and says that this is the keeper's act.
- **Given** copies that have stopped arriving, a store that is filling up, or a restore test that is overdue, **when** the person looks at the board, **then** it says which, and since when.

## Decisions

The product thinker decided on 2026-12-24:

- This is planned as a feature of its own, and is built before handing work over through shared storage ([itd-2610290858096130](itd-2610290858096130-a-person-hands-their-unfinished-and.md)).
- The place is one that can be written to, where only another account can delete.
- The place is set once per account, in the person's own settings, and copies are made by themselves while it can be reached.

Technical choices, with their grounds:

- **abcd drives a finished backup program and writes none.** restic and its receiver, [rest-server](https://github.com/restic/rest-server), already offer encrypted, versioned copies and a mode that only takes additions; writing another adds risk and no gain (adr-22 drives adapters the same way).
- **The keeper refuses, never abcd.** Whether a file may be removed depends on the rights of the account that asks ([POSIX](https://pubs.opengroup.org/onlinepubs/9799919799/functions/unlink.html)), and on macOS an owner can lift a restriction on their own file ([the kernel's source](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/vfs/vfs_subr.c)). So copies must not belong to the person's working account.
- **Thinning goes by age, never by count, and is done on the keeper's side.** restic's own manual names the reason: whoever can only add copies can still add many, and a rule that keeps the newest few would then drop the good ones ([restic](https://restic.readthedocs.io/en/stable/060_forget.html)).
- **Copies are encrypted before they leave**, because file shares do not encrypt what they carry by default ([smb.conf](https://www.samba.org/samba/docs/current/man-html/smb.conf.5.html)).

## Open Questions

- The automatic run asks the network without a command. Brief invariant 7 and [adr-38](../../decisions/adrs/0038-implicit-checks-are-disk-only.md) allow that only by a ruling of its own, as [adr-2611251808065076](../../decisions/adrs/2611251808065076-abcd-asks-for-its-newest-release-on-a.md) gave for the release check. That request reads public metadata; this one sends private work, so its record must say what limits the standing yes. Settle it in an ADR before planning.
- The backup program is new to abcd. The person signs off a dependency, and none is chosen until they have: whether abcd calls a program the person installed, or brings one, belongs to the same question.
- An older network box may have neither locked snapshots nor room for a receiver. Decide whether abcd supports a box that offers only a shared folder with a wastebasket or read-only snapshots, and what it then calls the place.
- On a disk that another account of the same computer looks after, it is not known whether an account without administrator rights can erase the whole disk at once. It has to be tested before such a disk is ever called protected.
- Who thins, and when, on a keeper that nobody visits for months: a time set at the start, or a warning to the person before the store is full.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
