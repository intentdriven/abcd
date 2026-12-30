# `/abcd:checklist` — Keep the Working Copy's Checklist on Disk

`/abcd:checklist` keeps what a session in this working copy is doing on disk
(itd-2610170638184486, spc-2610230805429429 steps 1 to 7 and 9): what it works
on, what it waits on and what it has promised. A resumed or a fresh session in
the same copy reads the same list, and every session start, a compaction's
included, adds it back to the session's context. The list survives a killed
writer: the crash lab's kill loop killed one at random points of its write
1,000 times, 280 of them inside a write the secret scanner refused, and each
time the reader got the list whole, no older than the last write the writer
had finished, with no byte of the refused write anywhere in the tier ([the crash lab's study](../../research/notes/2026-11-25-checklist-crash-lab-study.md)).
Two steps have not run and are owed in the remainder spec, spc-2611251849050328:
the two hard power cuts, so nothing here shows the list surviving a power cut,
and the live capture in a real session, so the re-injection after a compaction
is shown by the hook's tests, not yet in a live session.
It is an agent's verb, listed in the agents group, and every sub-verb runs in
the process, touching no network.

## Sub-verbs

> _Machine-checked (`surface_coverage`, spc-27): each row records the verb's
> adr-40 bucket (`lint` / `review` / `audit` / `gate`, or `—` for a
> non-assessment verb) and its existence (`shipped` / `staged`). The existence
> fact is verified against the committed command-tree snapshot in both
> directions. The bucket cell is checked for membership of the closed adr-40
> vocabulary only: the snapshot carries no bucket field, so a bucket that is
> wrong but legal passes, and that cell stays a review-grain claim._

| Verb | Bucket | Status |
|---|---|---|
| `add` | — | shipped |
| `set` | — | shipped |
| `show` | — | shipped |
| `render` | — | shipped |

The bare verb counts the items by state and names, by id, those whose next
look has passed and the oldest working ones; its listing names every id, or
those in one state, and none of them writes anything. Adding an item
mints a stable short id made from its title; setting changes an item's state,
its references or both; showing shows one item; rendering prints the list as
one block of text, open items first.

## The file

The list is one JSON file per working copy,
`.abcd/.work.local/checklist.live.json`, under the schema `abcd/checklist/v1`. Each item carries an id, a title of at
most 200 characters, a state (working, waiting, done or dropped), what it waits
on, when to look again, a promise, the references it is about, and an optional
credential named by kind, scope and expiry only (brief invariant 24,
[adr-2610222026265719](../../decisions/adrs/2610222026265719-a-session-s-checklist-names-a-credential.md)).

A second file next to the list,
`.abcd/.work.local/checklist.dropped-heads.json` (schema
`abcd/checklist-dropped-heads/v1`), holds the commit each branch of a dropped
item pointed at when the item was dropped, or when the branch joined that
item. A write puts none of these commits in the list (iss-2612241552008275,
dcn-2612241604318788). The list's readers are strict, and a release that does
not know a key refuses the whole list, so a tip inside an item hid the list
from every session on such a release. The tips' file passes the list's checks:
git does not track it, it is 0600, this account's and under one name, its
decode is strict, and it is validated and scanned for secrets. An older
release that writes the list, before the list is moved, can change an item's
state and leave this file as it was. So an entry is honoured only when its
item is in state `dropped` and still refers to that branch, and the reader
skips every other one. A list that still holds a tip inside an item is read,
and the next write, or the session start that moves the list, takes the tip to
the file; where the file and the list both have a tip for one branch, the
file's stays. A write puts the tips on disk before the list, so a writer
killed between the two does not take a commit in force out of the list before
the file holds it. Should the list's write then fail with an error, the write
puts the tips' file back as it found it, or says that it could not. An entry
is one item id's commit for one branch name, capitals aside, and a write keeps
the ones it finds, save the two that follow below: a new spelling, and an id
that changes hands in a join. A write adds the commits that items of any list
file it read still held and the file lacked. A commit abcd reads from git goes
where the branch's earlier one stood: at a drop, and when a change gives a
dropped item a branch it lacked, as naming a removed one anew does. An entry
that has stopped applying, because its item left `dropped`, stopped naming the
branch or is no longer in the list, retires nothing, and a list that returns,
whether a person put it back or a release wrote it from an older copy, is read
against what the file holds by then: the later commit, where one was read in
between. An item can take an id again, as a new list does with the same title,
and it meets what that id recorded before. A drop that reads a commit replaces
it. Where the branch is not found at the drop, or the drop is made by a
release that does not write this file, the recorded commit stands, one at
which an item of that id was dropped, or was being dropped by a write that was
cut short. v0.19.2 records its drop inside the item, so where the file already
has a commit for that id and branch, nothing uses the one in the item: the
branch is still owed work, except while its tip is the recorded commit or once
it has been looked up anew by a release able to write that file. That meets an
item dropped here, reopened and dropped again with v0.19.2 as much as an id
used again. The file gains one
entry for each item id and branch name that have had a commit recorded;
another capitalisation shares that entry. Its only limit is the 64 MiB read
cap, which several hundred thousand entries reach. From there a write that
would add to it is refused and changes nothing, and a write that adds nothing
goes through. Where the file and the list disagree the file's commit stays, so
a newer one in the list does not take over. abcd asks git for a branch's
commit in two cases: the change drops the item, or it gives the item a branch
it lacked until then. No other change fills in a missing tip, so such a branch
remains owed work until abcd reads it in one of those two ways. The strict
decoder treats two keys as a duplicate when only their capitals differ. So
when the item still lists a branch with a recorded tip, another capitalisation
of its name is given none, and the first keeps its tip. If neither spelling
had a tip recorded, neither gets one, and both stay owed. Reading a commit
under a fresh spelling swaps out the former entry, and the tips' file goes to
disk with that swap ahead of the list. Should the process die between those two
saves, the branch is owed work if the saved list spells it as before; if
instead an earlier change had already saved the new spelling and kept the item
in state dropped, the commit just read is in force at once. A read passes over
a list's tip for a
branch the file holds under another spelling. Respelling a recorded branch in
one change other than a drop keeps the old entry. Put the recorded spelling
back in the same way and the commit from the drop applies once more, for as
long as the branch points at it. Before writing anything, a write checks its
own encoded tips the way a read would: size limit, strict decoding and schema.
A tips' file that fails its checks leaves the list readable with no tip at
all, one the list itself still holds included. That one can be the later of
the two, since v0.19.2 writes a tip into the list without a drop, so where the
file holds the tip of the real drop, using the list's would retire the commits
made since. The tips are taken from disk before the list and scanned for
secrets after it, so a scanner run that fails on them does not hide the list.
Where the file has been written again by the time the list is read, both are
read again, so a move that hands an id to other work never has the older
commit joined onto it; a file written again at every attempt is passed over.
If a list exists, the reason the reader gives notes that it left the tips' file
out, and one line about that appears in a terminal listing, on an item shown
and at session start; before there is any list, none of these mentions it.
Where a session start's output has no room
for that line or the reason, the line goes to stderr. A stop check that reads
the list notes it too, since no branch is then retired: the note goes with the
reading's other notes into the text for owed work. A write refuses with
`checklist/unreadable`, its refusal carrying the reason, and changes nothing.
Where git tracks the tips' file, a write's refusal is the one every tracked
checklist file gets: exit 2, with a `git rm --cached` command for what was
found, after the words that say what running it does. Releases that store the tip inside the item
ignore this file. For them a branch you dropped is owed work once more, and
until the list is moved they may store a tip in the item again.

The references are written by the verbs that add and change an item, once
per reference: a branch as `branch:<name>`, a pull request as `pr:<number>`,
a reservation by its record id, each checked by the schema's rule as the
write validates the item, and a repeat kept once. Changing an item adds a
reference after the ones it holds, or empties the list first so the new ones
replace it; a change may name the state, the references or both, and one
that names nothing to change is refused. The credential is schema-only: the
reader validates it and the list shows it, but no verb writes it until the
remainder spec's item kinds and blocker sweep give it a writer
(spc-2611251849050328, dcn-2611281556487425).

## The old name

A release older than the move looks for the list at
`.abcd/.work.local/checklist.json`. Meeting a list it could not parse, one
with a field from a newer abcd for instance, it began a fresh list there and
then copied that over the last good one (iss-2612241040232726). Its save has
two steps: it renames a new file to that name and, when the rename works, goes
on to the copy. abcd therefore keeps a directory at the name, mode 0700, with
one note inside. The operating system refuses to rename a file onto a
directory, so the older release stops at the first step. It can still show the
copy, while anything it tries to add or change fails and leaves the list, the
copy and every file kept beside them as they were. Before that step it does
clear temporary files more than a minute old, so abcd keeps nothing in one
that is not somewhere else as well. No output of abcd, a refusal and the note
included, tells the reader to remove the directory.

The folder is made before any change to the list is written. The first write
that finds `checklist.json` still a file writes every entry it and the copy
hold to the new name and to the copy, renames the old file to
`checklist.taken-<UTC stamp>.json` and makes the folder. Should joining the
files give something no later read accepts, neither the move nor any write saves
the join: the files are left as they are, their entries are shown, and the
message names the way out. The stem of a second id that a secret pattern would
catch is `listed-again`. A symlink or a FIFO sitting at `checklist.json` is renamed to a `checklist.unreadable-` name, which
the notice gives, rather than deleted to make room. If abcd cannot complete the
move, or cannot afterwards save the requested change, it reverses the move.
Unless another program saved meanwhile, such a refusal alters no file: whatever
was set aside comes back under its own name, the extra copies are deleted, the
list and its last good copy keep their contents, and `checklist.json` turns
back into a file. Each file the move replaces is first copied beside as
`checklist.kept-<UTC stamp>.json`, with its permissions and on record like any
other kept file; the copy goes once the change is written. So taking the move
back renames that copy and needs no room, and a file that no longer reads as it
was judged refuses the move instead. Reversing writes just one file from
scratch: `checklist.untold.json`, where the move found it already present. That
write needs free space; on a full disk the move stays half done, a case covered
further on. Taking it back replaces and removes only what the move itself put
at a name. A file another program has put under a name the move holds, whether
the move had written there yet or not, stays as it is while the others go back.
The refusal names it, names the copy that could not go back, and makes no claim
that nothing changed. The old file is read once more
after it is taken, so a save that landed since the last look refuses the move
and is put back. Where taking it back fails too, the refusal names what is at
each name and says to give this account write access, on a disk with room, and
to run the command again, which finishes the move. A process killed part way,
on the way there or back, takes nothing further back, and what it copied or set
aside is on record for the next read or write to name. Each entry is then in a
file the reader takes, save one in a late save the move had already taken,
which the reader does not look at. So the taken file is removed only once a
change is written, by the move that took it or by a later write that makes no
move, and only where what is left holds all of it: a copy of the whole file made
beside, or the list for each entry and the drop tips' file for each drop's
commit. A list is saved with no commit inside an item, so writing it again holds
none. Each file counted is looked at again as the taken one goes. Until then it
stays on record, so a write that fails or is stopped leaves it for the next to
judge. So does a write that cannot read it: it goes on, says nothing of the
file and leaves it for a later one.
Otherwise it stays under its name and is said, as is one written through a
handle opened before the file was taken and found changed once the change is
written. A write through such a handle after that last read is lost. A session
start does the same where an earlier
release could still write (a list not yet moved, or a folder taken away), and
only where every file passes the reader's checks: a fault, passing or not,
moves nothing. The lists it moves are the ones that check judged: each is read
again just before the move, and where one no longer reads the same the start
changes nothing. Where there is no checklist, nothing is made. A start that
leaves the old name open over a file it could not take says so, in the
session's context and on stderr, and names the file.

Where the folder was away and an earlier release wrote there, one read takes
the entries of the list, of the old name and of the copy. The copy ranks last
and supplies only what neither has, and the list so made is dated by the later
of the two list files, never by the copy. Where the time written inside the copy is later than the one inside the file an entry
is taken from, under either name, which no write that stops between the list
and its copy leaves, that entry or its drop's commit, where the copy holds it
differently, has the copy kept beside and is named too. An
entry the list and the old name hold differently is taken from the file written
later, the list on a tie; the other file is copied beside as
`checklist.kept-<UTC stamp>.json`, and the write's notice, or a line at the
session start, names the entries: the first five by id and the rest as a count,
with the kept files named (the newest five, and a count of any older ones). At
a session start that line gives way to the open items and the reason, and where
the context cannot carry it, it goes to stderr.

Every file a write keeps beside the list is named and recorded in
`.abcd/.work.local/checklist.untold.json` before it is made, so a write that
fails or is stopped part way still has it said: a failure names it itself,
every read ends its reason with it, and the next write or session start says
it. The record gives each its kind: a copy of a list whose version of an entry
was not taken; a copy of the drop tips' file as it was; a copy of a file a move
replaces, as it was before; the file a move takes from the old name, not yet
judged, and then, where the list may not hold all of it, the same file as
one to be said; a file set aside, and one set aside for a secret; and an
earlier record that could not be read. A copy of what a move replaces is removed
once the change is written, from the folder and from the record, so it is said
only where it stayed, after a move cut short or where removing it did not go
through, and the sentence about it leaves open whether the change was saved. What a move
took is removed once a look shows the list holds it, and is named where a look
showed something missing; a removal that fails otherwise leaves it not yet
judged, for a later write. A copy already beside the list that holds the
same bytes is used again, so a write tried again over unchanged files adds
none, the copies a killed move had made apart. What a move has taken and not
yet judged is the one thing on record that no read says. A file leaves the
record once a write's notice or a session start's context has carried it, and a
line that reached stderr alone leaves it there. The record is read through the
same gate as the list, and git is asked about the files it names: only a whole
name abcd gives, of a file that is there and that git does not track, and only
ids the list holds, are said or acted on. Besides what a move has still to
judge, which is outside this count, it holds 64 files at most, and 128 KiB in
all: past either bound the oldest leave it, a sentence says that more is kept
than is on record, and a larger file is not read. A record that fails the gate or does not
decode is said by every read, and the next write gives it a set-aside name
before writing a new one, and says so; no telling removes it. While there is
such a record, a write judges the files under a `checklist.taken-` name, the
latest 64 of them, held to what a recorded file must meet. Setting aside does
not work for a directory sitting where the record belongs. Every read asks for
that directory to be moved elsewhere, and any write with an item to put on
record is refused with the same request. A filesystem that keeps no hard links
can set nothing aside, and the refusal says to move the file away. Two
different titles carrying the same id count as separate entries. If one of the
two files is the list, the list's entry retains that id even when the other
file is newer: `checklist.dropped-heads.json` looks tips up by id, and what it
stores belongs to the work the list names. The other goes under the id with a
number that none of the three files uses. A file may itself hold several
entries of one title, and each stays an entry of its own: one already listed
under such an id counts as that one only where the two differ in nothing but
the id and the commits, and each listed entry counts for one entry of a file.
So an entry changed since it was listed is listed again under a further number,
while unchanged files join to the same list every time. The copy gives only the
entries neither file holds, so a copy a stopped write left behind brings no
finished entry back. Where the copy holds a title under an id that the list has
for another, and no list file holds that title, the copy is not merged in: it
is copied beside and named in the same way before it is written over. A copy
that reads is only ever overwritten by a list that has all of its ids, since a
change that drops any id the read held is refused. A copy that fails the
reader's checks while a list reads is named by the read with what puts it
right. Two sorts of cause can keep a file from the reader. abcd calls a cause
*transient* where it may end with nobody acting: every failed open or read
counts as one except a refused permission, as do a file replaced at every look
and an unavailable secret scanner. A refused permission is a *lasting* cause,
since only a person's act ends it. A copy that was judged bad, or that a
lasting cause hides, is renamed, unchanged, as an unusable list would be,
before the new copy is written. Under a transient cause the change does nothing
([the write and the read](#the-write-and-the-read)).

No list abcd writes holds a commit inside an item, so what the copy holds
stays readable by every release that reads it. A move takes the commits of an
earlier release's list to the tips' file before it rewrites any list, and a
move that is taken back puts that file back with the others; where it cannot,
the refusal names that file too. A session start moves nothing over a tips'
file the reader cannot use, and says which file and why; it reads and scans
that file within the same deadline as the lists.

Where files are read as one, the commits any of them holds inside an item go
with the work that file holds them on, under whatever id the join gives it,
and a commit that one file holds and the other lacks is no difference between
them. Where the list and the old name hold different commits for one branch of
one work, the file that ranks higher supplies it, and the other is copied
beside and named as for any entry the two hold differently. The same is done
for any of the three, the copy alone among them, that holds a commit the tips'
file will not hold once the write has made it, since no list written keeps
one. Files of the same bytes get one copy. The tips' file
knows an id by the work the list has under it, or else the copy, or else the
old name. If joining hands an id to different work, or invents a fresh one,
whatever `checklist.dropped-heads.json` stores for that id is ignored. Before
a write deletes those records it saves the old file next to it, called
`checklist.kept-<UTC stamp>.json`, and lists that copy along with the rest.
From then on the branch is treated as owed, the one exception being a branch
whose commit a list file also recorded.

## The write and the read

"No list was ever written" is said only where nothing speaks of one. Where the
folder at the old name stands and neither the list nor its copy is there, the
read says that a list may have been kept, and the session start and the bare
verb show that. A look-up of one item refuses with that reason rather than
answer that there is no such item, over this and over any list that could not be
read, and a new item starts a new list, which the write says. Where a list was
read beside a file that was passed over, an id that no item read has is
answered with the chance that the file holds it, and with the reason the file
was passed over.

Every write validates the list and scans each field with the native secret
scanner before anything reaches the disk. A refusal names the field and the
rule or pattern kind, never the value, and exits 2. Every change reads,
changes and writes the list under one lock, so two writers in the same copy,
a session and its sub-agents among them, never lose each other's items. The
file is written atomically, and the same checked bytes are kept beside it as
the last good copy, so a file changed by anything other than the verb never
becomes the last good copy.

Just before a change touches any file, each is judged again and held against
the read the change was built on. The change is refused with exit 2, and every
file left as it is, where a list or the copy is no longer as that read found
it, or where one the read could not use is another file by now (but for one in
which this look finds a secret, which is set aside and said), or reads and
holds an entry the change lacks; running it again reads the files as they are.
A finding of unusable belongs to one file: while that file is the one at the
name and holds no such entry, it is still set aside as the read judged it.

Before a write changes any name it looks there once more, at the moment of the
change, with the move or without it. That holds for each name it uses: the list
and its copy, the tips, `checklist.json`, the record and every kept file. It
proceeds only over the content it read, over its own earlier save, or into a
free name. A file another program saved under one of those names meanwhile
is left in place and refuses the change, and the list and the drop tips go
back to what they held. Only what reads as the change saved it is taken back: a
file saved over it, or one that cannot be judged, stays, and the refusal names
it. What the change had already set aside or copied and does not take back
stays, and is named. The one thing no look can see is a save that lands in the
moment between it and the rename or removal that follows: such a save is
written over, moved or removed.

Taking something away also asks whether what holds it still does: the copies
kept beside and the drop tips' file before a file is replaced or a move's own
copies are dropped, the files a taken file was counted in before it is removed,
and on the way back every list the change was made from, before a list or the
drop tips' file with the change in it goes. Each must then still be in one of
the three files a read takes entries from: the old name, the list and its last
good copy. A kept copy is none of these. The last good copy also goes back while the list
holds the very same bytes. Where that is not so, the old file not having gone
back among the causes, what was to go stays, under its kept name, or as the
list or the tips' file with the change in it, and the message says so. Once a change is written and its copies are dropped, a save
over the file that then holds something alone takes it, as a save over any file
does.

When abcd's examining or reading of a file fails, it has learned nothing about
that file, and does not say that anything else wrote it. Such a failure during
a change refuses it, and the command can simply be repeated. During a reversal it ends the
reversing at that step, and the refusal names the file abcd could not examine.

A transient cause stops the change. If the read the change is built on lost a
list's or the copy's content to one, or could not run the secret check over it,
abcd exits 2 and writes nothing at all, even where a second look would succeed.
Nothing is renamed or overwritten, so each entry and commit remains on disk and
in view. Neither a drop tips file nor a pending move makes a difference. While
some list reads, the error points at the first file affected (under a scanner
fault, at the drop tips file if the read lost that too); with none reading, the
code is `checklist/unreadable` and the text is the reader's reason. A rerun is
enough once the cause has gone. Should it go on, the remedy is to end whatever
keeps writing the file, or to fix what `abcd lint` reports about the scanner;
the person may instead take the named file elsewhere, and its own contents then
stop counting.

A lasting cause does not stop the change, or every change would wait on a
person. A list or copy this account is not permitted to read is set aside,
unchanged, its mode as it was, and the change builds on the files that read. An
entry only it holds is then not in the list, and a later state only it holds
does not count: an entry the other files show as `done` or `dropped` counts so,
and a dropped branch still at its recorded commit is retired. A read answers
from those files before any change does, and abcd cannot know what the unread
file holds. The reader's reason says to chmod u+r the file, and the change's
notice says the remedy again of the name the file has been given, so that it
opens the content; both say to check against it what the list shows as done or
dropped. A last good copy that others may read is set aside and spoken of the
same way, with `chmod u+r,go-rwx`.

Every remedy the list gives for a file's mode names the bits to change and never
a whole mode. A person may act on one after a change has put the folder at the
old name ([the old name](#the-old-name)): neither form changes a folder of the
owner's alone, where setting such a folder to 600 would leave one nobody can
enter.

The reader takes only a file this working copy's own write could have made: it
refuses a file git tracks, staged or committed, since that came with the
checkout and need not be this person's, as a write's refusal says ahead of its
command (abcd lists the index from the working tree's top and matches each
path against a checklist path part by part; where two parts differ, the volume
is asked to compare them, on what is on disk or, with neither there, on a
throwaway file in the local tier, and a comparison that cannot be made counts
as a match; two plain ASCII parts that differ by more than letter case, with no
trailing dot or space and no `~`, are taken as two without asking; an index
path that ends part way along a checklist path, or runs on beneath one, matches
too); a file group or others can read, or another account owns, since the write
makes it 0600 as the person; a file with a second name (a hard link), since the
write makes it by a rename; a file under a local tier that is not a plain
directory (a symlink, or a submodule's top, whose files the outer git does not
list); and, inside a git checkout, every file when git cannot say whether they
are tracked, as it cannot for a working copy in a fenced launch, where abcd
starts no git and the reason says so. The file it opens is checked the same
way, not only its path, and must be the file the path named. A file that is
not, or that has no name left, was renamed over while it was being looked at:
that is no fault in the file now at the name, so the look is taken again, and
only a name replaced at every one of eight looks is reported, as replaced each
time, which refuses a change until it is run again. Otherwise it validates and
scans the file. When the list fails, the reader judges the last good copy the
same way and says why it fell back; when both fail, it reads nothing and says
so. A reason names each file passed over, its cause and what puts it right, and
never quotes the file. A change is held to the same gate, so no item is written
that the next read would drop: while git tracks a checklist file it refuses with
exit 2 and prints one `git rm --cached` command that untracks what it found.
The command is printed after a warning: the tracked content arrived by git, so
it may be someone else's; untracked, it is read as written here; so a person
looks through it and chooses before the command runs. The
repository supplies those paths, so the command takes each only down to the
checklist's own file, at most five at once, and spells them so that neither the
shell nor git reads more into one than a path. The reason a read or a session
start gives carries no path; it refuses with
exit 2 a working copy in a fenced launch; it refuses a tier the reader refuses;
and it refuses with exit 2 a list the reader refuses for its mode, its owner or
a second name, and a working copy whose filesystem does not keep the owner-only
mode or the owner, which a write shows. That refusal names which of the three
failed and its own remedy (`chmod u+r,go-rwx` as the owner; the owning
account's chown; a fresh copy renamed over the file, or the other name
removed), says when the files were already written, and never says to delete
the list. A write builds on the last good copy when the list is found bad or
may not be read, first setting the file it replaces aside, unchanged, as
`checklist.unreadable-<UTC stamp>.json`: the file is renamed, not its bytes
copied (a hard link, made and taken away first, shows the new name is free), so
a program without the lock that saves over the name meanwhile loses nothing. A
file renamed over the name since it was read is not set aside: the change is
refused, to be run again. So nothing is read, no space is needed, no partial
file is left, a name already there is never replaced, and a retry after a
failed write finds nothing left to set aside, except that a write still moving
the list puts the file back with the rest ([the old name](#the-old-name)). A
link or a pipe at the list's name or its copy's is set aside the same way. The
notice names the file, and gives the reason for each one that the reader found
a secret in; a file abcd cannot rename out of the way stops the write before the
list is saved, and a file handled earlier in that write can already carry its new
name.
A folder where the list or its last good copy goes refuses the write before
anything is written, and both that refusal and the read say to move that folder
away. A write starts a new list only where no checklist file exists, and an
existence check that fails for any cause but absence counts as a file there,
the folder at the old name aside: when a file exists and the reader can use
none, a write refuses with exit 2 (`checklist/unreadable`), changes nothing,
and carries the reader's reason. A field a newer abcd wrote is one possible
cause among several (a scanner that cannot run, a matched secret, a hard link,
a git that did not answer); the refusal says to read the reason first, to
update abcd if a newer one wrote the files, and only last, as the deliberate
way to start a new list, to move the files the reason names aside; the folder
stays.

The guard refuses the host's own file tools any path ending in one of five
names in a local tier: the list, its last good copy, the old name, the record
of entries still to be told of and the drop tips' file,
`checklist.dropped-heads.json`, wherever it is, in a working copy or not,
whatever case the path is spelled in, and names the verbs to use instead. Git
is asked about the same five: while it tracks the record of entries, the record
is not read and a change is refused. A path
beginning with `~` or `~/` is judged both as written and with the home
directory in place of the tilde, as a shell expands it. It reads each
path as written, cleaned and then through the links of the folders on it that
exist, and as the volume resolves it; when a reading ends in a link, it reads
that link's target the same ways, and so on down the chain. It refuses outright
a path it cannot finish reading: a path, a link target or any reading of them
longer than a fixed 4096-byte limit, a chain of more than 40 links, a path
whose readings would hand the link lookups too many path parts, and a path the
guard cannot read, because a lookup fails for any reason but a part that does
not exist yet: a name too long for the system, a loop of links in a folder on
the path, a folder the guard may not search. It also refuses a path whose
readings take longer than twenty seconds, which only a slow or busy machine
reaches, and that refusal says to try the call again.
That refusal only catches a mistake: a shell line still reaches the file, and the
reader is what holds, since a file written past the verbs is judged like any
other and a failing one gives way to the last good copy.

## At every session start

Every session start, whether a startup, a resume, a clear or a compaction,
adds the list's rendering to the session's context, so what the session wrote
down outlives the compaction that drops it from memory. The rendering shares
the host's cap of 10,000 characters on the start's whole output with the away
block and the update notices the same start prints: those stay whole, and the
list gets what they leave, less a margin of 500. Past that, it keeps the open
items, newest first, and says how many it left out and how to see them all.
That count is kept whatever else is said: a reason too long to stand beside it
is cut, then left out, and where not even the count fits, the hook's error
stream says the items were not shown. Where the list did not read, or reads only
from its last good copy, and no part of the reason fits, the error stream
carries the reason.
When the list fails the reader, the last good copy is added with one line
saying why; when both fail, that line alone. The start also
[blocks the old name](#the-old-name) where an earlier release could still write
over the list, and adds a line naming the entries the files held differently. A working copy that never had a
list is given nothing, and the list never fails a start. The start sets a
deadline of one minute at its own start, and these reads of the list's part
run within it: finding the checkout, the checklist read's tracked check and
the secret scanner's reading of the person's git identity, and every scan and
merge of the files, whether to read the list or to move it, and before a move
the questions to git and the reading of the files on record. The start's other
reads are not yet bound to it (iss-2611100548341325). A deadline spent before
the list's part runs none of those reads; one spent during it ends the part
there. Either way nothing is added and no move of the files is begun after it; a move
already begun is finished or taken back. Where the
checkout holds abcd's folder the start says on the hook's error stream that the
list was not read, and, where a move was cut off, that nothing was moved; the
start goes on.

## At every compaction

No hook can make a session bring its list up to date before the host compacts
its context: the hook that runs then may run a command or block the
compaction, and nothing more. So the list is kept current as the session
works, the next start adds it back, and the compaction itself is recorded.
Each one appends a line to `.abcd/.work.local/checklist.events.jsonl` under
the schema `abcd/checklist-events/v1`: the time and the trigger, `manual` for
a compaction the person asked for, `auto` for one a full context set off, and
`other` for any trigger the host does not document, so nothing else the host
sends is copied in. The file is made 0600 in a plain local tier; a file at
that path that is not a plain file this account owns, with one name and
readable by it alone, is left as it is and not added to, and the file opened
for the line is checked the same way, not only its path. The record
never blocks: a compaction that could not be recorded still goes ahead, and the
hook says so in one line on its error stream. Outside a managed checkout, and
on a drive's walled stage, nothing is recorded.

## When the list is behind

The list is behind when the work the session owns holds something no item
names, or moved after the list was last written; a list that could not be read
counts every owned reference as behind, and its note says that it could not be
read and why, and asks for no write to it (iss-2612230853262038). The stop check reads that
work as it reads owed work: each branch of the session's own, each live
reservation under this working copy's key that no other live session's run
holds, and, while the person is away and the forge is read, each own
branch's open pull request, which an item may name in place of its branch.
An item names work in its owner_refs, which the verbs write; a branch whose
head was committed after the list's updated_at has moved.

A dropped item retires the branches it names (iss-2612162309243963). A session
that has recorded a branch as superseded cannot clear it from the owed work
itself, since deleting a branch is the person's act, so the stop check reads
the list as it reads the owed work: a branch of the session's own that an item
in state `dropped` names as `branch:<name>`, whose tip equals the commit noted
for it (taken at the drop, or when a branch joined the item afterwards), and
that no `working` or `waiting` item names, in these capitals or others, is
neither owed nor counted as owned work; a `done` item or another dropped item
naming it keeps nothing. Setting an item to `dropped` records the tip of each
branch it names, in the drop tips' file. On leaving that state, or when a
reference is taken off, the tip counts no longer, though the file keeps it;
changing a dropped item's references leaves the tip of a branch it still names
as it is, records one only for a branch newly named, and reads none for a name
that had none. So a commit made on the branch after the recorded one makes it
owed again, and a dropped item with no tip recorded retires nothing. The stop
names the retired branches that still hold commits not pushed, once, at most
three by name with how many (`vertex4-1210 (3 commits not on any remote)`, or
`not on its upstream` for a branch that has one) and the rest as a count,
whether or not anything else is owed: in the reason it gives the agent, except
where it holds the stop for a question or gives the short text of a set given
before; in the person's line on a stop it allows; and, where nothing is owed,
in the recorded stop when the cap lets one go; never as the next item. A stop
made under an away record with the home-folder alarm up reads no owed work, so
it names no retired branch and gives the alarm instead
([26-mode](26-mode.md)). The list is read through its own reader, within the
stop check's deadline and only while an own branch remains; a read the
deadline ends retires nothing, and the behind check uses the same read rather
than reading the list again.

While the person is away, a turn's end with the list behind is blocked once
per consecutive set of references, naming them: on a stop the away check already
blocks, the note is added to its reason, and on one it allows, the note is a
block of its own, counted toward the host's cap on consecutive continuations
as every block is and never past it. Only the set last blocked on is kept, so
the same set does not block again on the stops that follow it, while a
different set blocks, and so does a set that comes back after another; the
cap bounds the blocks either way. While the person is present, the stop is never
blocked for it, and the stop check reads disk alone, calling no forge; a
stop's message reaches the person, not the model, so the note is kept in the
session's stop state and the next prompt carries it into the model's context,
once, under a CHECKLIST heading, and a set is noted once per consecutive
set, on the same terms. These reads of the stop check run within its one
deadline: finding the checkout and the session's copy, the checklist read,
the secret scanner's identity probe, the session's identity and holder, the
default branch, the last-fetch stamp, the landing-receipt read, this copy's
key and the reservations' view as last fetched, which the deadline cut short
reads as not read, never as no reservation. The stop check's other reads are
not yet bound to it (iss-2611100548341325). The away session's state, read
once that deadline may be spent, runs under a two-second bound of its own. How
a spent deadline shows depends on where it is spent. When the reading of
owned work is cut short, the list is not read: the stop goes through with that
reading's own message to the person, saying what was not read, adds no block
for the list, leaves no note and writes no line about the list. Only a
deadline spent at the list's own read writes one line on the hook's error
stream; the stop then goes as judged without the list, adds no block of its
own and leaves no note. A deadline spent before the checkout is named allows
the stop, with one line on the error stream saying so where the checkout holds
abcd's folder, and nothing anywhere else.
A step the session never wrote down and that left no branch or reservation
behind cannot be seen.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd checklist`

Sub-verbs: `abcd checklist add`, `abcd checklist render`, `abcd checklist set`, `abcd checklist show`.

| Flag | Type |
|---|---|
| `--list` | bool |
| `--state` | string |

### `abcd checklist add`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--next-look` | string |
| `--owner-ref` | stringArray |
| `--promise` | string |
| `--waits-on` | string |

### `abcd checklist render`

Sub-verbs: none.

Flags: none.

### `abcd checklist set`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--clear-owner-refs` | bool |
| `--owner-ref` | stringArray |
| `--state` | string |

### `abcd checklist show`

Sub-verbs: none.

Flags: none.

<!-- surface-appendix:end -->
