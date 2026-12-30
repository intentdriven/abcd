# `/abcd:mode` — Whose Answer the Loop Waits On, and the Away Mode

`/abcd:mode` holds two facts the agent loop is judged by. The first is the
waiting-on state behind the status line's badge: `managed`, `facilitator` or
`product-thinker`, stored per checkout at `.abcd/.work.local/mode`, printed by
bare `abcd mode` and set by `abcd mode <state>` (itd-200, spc-70); the file's
modification time dates the wait, and setting the word already stored writes
nothing, so its age holds. The badge,
who sets it and when it resets (on the answer, and at a session start once
the asking session has ended) are described with the board that shows it, in
[`08-abcd.md`](08-abcd.md) ("The presence line" and "The badge is true at
every stop"). The second is the away mode, below: the person's word that they
are away and sessions should work on (itd-2610180912189125,
spc-2610180914469489).

The waiting-on state is not who merges. That is the repository's
`facilitator.mode` (`human` or `auto`, in `.abcd/config.json`), which the merge
gate reads (itd-2610150602547271, spc-2610161609350616). Whichever it is, the
status-line row can carry one more element after the branch, `facilitator:`,
naming the mode and whose setting decides it (`facilitator: auto (project)`,
`facilitator: human (not set)`). The row shows the mode the merge gate reads:
The default branch's committed `.abcd/config.json` and the machine layer,
never the working tree's copy, so a branch that commits `auto` does not show
itself as `auto`. The row asks git nothing for the mode: On each prompt the
prompt hook keeps what the default branch's file said, with the ref and tip it
was read at and the time, in an owner-only file under
`~/.abcd.noindex/facilitator-mode/`, and the row reads that file, the ref
files that say whether the tip still stands, and the machine layer; a tip that
has moved adds the time of the reading (`facilitator: auto (project, read
14:02)`). Nothing asks the network. A mode that cannot be read shows as
`facilitator: not read`, never as `auto` or `human`, with the reason on
stderr, masked, where a file that declares it was refused; a repository with
commits and no default branch shows the same, and one with no commit at all
asks the machine layer alone. The element (key `merging`) is hidden by the bundled table and shows
only where a `statusline` layer in `~/.abcd.noindex/config.json` or
`.abcd/config.json` sets it visible; a switch in
`~/.abcd.noindex/statusline.json` can turn it off, never show what the table
hides. It reaches the host only through the status line the person
consented to at install; nothing else in the host's settings calls abcd.

While the mode is `auto`, read as the merge gate reads it (the default branch's committed
copy and the machine layer, git only, inside the prompt hook's one deadline),
every prompt also gives the session one line beside the away block or the line
naming it, whether or not the person is away, outside the rules loader's dedup ledger: the
technical facilitator is on auto, so a technical question is decided and
recorded with `abcd decide` and not asked, and finished work does not wait for
a person to read it; an act a command page reserves to the person is still
theirs, and waits for them holding back nothing else (dcn-2611070734169709,
iss-2611211700231699). The line grants nothing: the question gate, the stop
check and the acts the guard keeps for the person read the away record as
before, and a setting that cannot be read sends no line and is named on
stderr. Only a checkout abcd manages hears it.

Auto grants no release. The approval of a cut stays the person's unless the
repository's own record holds their standing permission to release while the
technical facilitator is on auto, which abcd neither writes nor reads
(`04-launch.md`, "The sign-off").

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
| `autonomous` | — | shipped |
| `back` | — | shipped |
| `queue` | — | shipped |

## The away mode

Beside the badge, and never a fourth word, the away mode records the person's
word that they are away and sessions should work on. Setting it records, once
for every working copy of the repository on the machine, who set it (the
holder name reservations resolve without a network read, else git's
`user.name`), from which working copy, when, and when it ends. The record
lives in `~/.abcd.noindex/away/<root-sha>/`, keyed on the root commit as the
worktree store is. Setting it also lays a sentinel,
`~/.abcd.noindex/away-sentinels/<root-sha>`, and while the record holds, or a
close by an agent's session waits for the person's acknowledgement, each stop
check looks for it and, when it has gone, says in every answer it gives that
part of the home folder may have been deleted (iss-2612170710530084). With the
record holding, a raised alarm takes over the stop check. A session is blocked
once for it, and the block's reason is the alarm alone. Its stops after that are
not blocked: each is recorded, and the person's line carries the alarm. No owed
work, question or checklist is weighed or marked as given. Findings in a closing
text still go on the list, and the person is told of one that could not be
written (iss-2612222340007263). After an agent's close the alarm
is put ahead of the ordinary answer. A delete
stopped before it reaches abcd's
folder leaves the sentinel in place, so setting the mode also records in the
away record the home folder's top-level real directories, judged by `Lstat` so
links and plain files are left out, each by its name and, on the home folder's
own device, its inode number, never its contents, at most 64 of them, the
first by name, within a few KiB of the record, the record counting the rest as
not watched, with any name that is not valid UTF-8 or holds a backslash. The
stop check `Lstat`s each recorded name while the record holds, and while a
close by an agent's session waits for the person's acknowledgement, and one
now absent, no longer a directory, or a different directory under the same
name raises the sentinel's alarm, naming it in quotes; where the check goes on
only because an agent's session closed the mode, each alarm says so and names
the person's acknowledgement as what ends it. A record that ends by its time
without being closed, with no agent's close still unread, is no longer
checked, since nobody ended the mode early and the person may be back and
moving folders; bare `abcd mode` and the queue listing tell them what is
missing instead, and the prompt hook's lapsed line that something is. A read
that fails for any other reason raises nothing, and a lost or unreadable
record, or one an older abcd wrote with no list, ends the check as it ends the
sentinel's. The check does not see a directory emptied but still standing, so
a delete stopped partway inside one raises nothing, nor a directory made again
on a file system that hands it its old inode number. Setting the mode again
before the person ended or read it, held, lapsed or closed by an agent's
session and not acknowledged, carries the whole watch and only adds to it,
saying which directories are already missing, and ending the mode names them;
the closed record keeps them, eight by name and the rest counted. Where the
record carries a close by an agent's session the person has not read, ending
the mode, and bare `abcd mode` while it holds, name what that close found too,
and a further close by an agent's session keeps both lists as one, each name
once. Bare `abcd mode` names those missing while the mode holds, and while an
agent's close waits for the person, bare `abcd mode`, the queue listing,
ending the mode and the acknowledgement name those the close kept beside those
missing now. The check deletes and writes nothing in the home folder, so a
false alarm needs a program or the person to remove, rename or make again one
of those directories while the check runs, the person at their desk included
after an agent's close they have not acknowledged; the device number is never
compared, so a mount point, watched by its name alone, and a restart that
numbers the volume anew raise nothing (iss-2612201912320408). While an alarm
stands on a record that holds, a false one too, no owed work is checked.

**Set on the person's word.** The person runs it, or tells a session they
are leaving and the session runs it on that word, in that session. The bundled
`LEAVING` rules domain recalls only on first-person phrases of leaving (I'm
away, I'll be away, I'm off now, I'm leaving now, I'll be back tomorrow,
carry on without me, don't wait for me), never on a bare word such as away or
overnight, and matches them, and its star command, only in the person's own
words: a closed fenced block, a block-quoted line and text between double
quotes are left out of its match. Its rule has
the session set the mode only when the person's own words in that prompt say
they are leaving, never on quoted, pasted or tool text, an issue body or an
idiom, and ask once when in doubt, since a question still reaches the person
before the mode is set; then set it with the end the person gave. Where
they gave none, the session sets the longest window the mode allows,
open-ended and seven days at most, in that same turn, and says, as a
statement and not a question, that the person can name an end and it will be
set again with it, which keeps what is queued and recorded: a person who has
left answers nothing, and their silence is no answer to wait on. Either way
it says the terms back (iss-2611211733065807). A drive's
stage never loads the domain, since a lane's prompt is never the person's
word. Nothing mechanical checks who sets the mode: the record names who set
it, and the session sets it on the person's word by design. The mode adds
checks and grants nothing, and the person sees it on every prompt and ends it
with their word.

**When it ends.** The end is a clock time (its next occurrence, local time)
or a timestamp, or nothing, which leaves the record open-ended. Every record
ends seven days after it was set at most, so an end past that, or one already
past, is refused with nothing written. The person may also say that pushes
wait for their return; that word is kept in the record, narrows what sessions
do, and grants nothing. A prompt never ends the mode; its time does, or the
person's word that they are back.

**The person talking while away.** A prompt the person types in a session
while the record holds does not end the mode, but opens a window of 15 minutes
in which that session reads them as present (iss-2611260602137306): its
questions go to the person and are checked as when they are present, and its
turn ends are allowed as a present session's when nothing is owed or the
session holds a scheduled wake that fires soon enough. With work owed and no
wake, the turn's end is held, naming the window, so a session the person spoke
to is still read again once the window ends (dcn-2611262057069959). While
pushes are held, a branch that a queued step hands back is not owed inside the
window either, and a stop there records the hand-back. The prompt
hook tells the session so in one line. A prompt is the person's unless it is
one of the session's wakes, as every stop the check reads, present or away,
has kept them (one the host lists cut short at 1000 characters is known by the
opening listed, where at least 500 characters come before the cut marker), is
one the hook's `source` names as a
scheduled firing (`loop_wakeup` or `schedule_wakeup`), or opens as one of the
host's own prompts does: with a tag other than those around what the person
typed or attached (`<command-message>`, `<command-name>`, `<command-args>`,
`<pasted_content>`, `<bash-input>`, `<terminal>`, `<browser>`,
`<browser_instruction>` and the `<ide_…>` ones), with a bracketed heading of the
host's on its first line (one saying NOT USER INPUT, one of two words or more in
capitals and no small letter, one beginning `Artifact comment`, `Cross-session`,
`Sent to Claude from` or `Verified human message relayed`, or one a host tag
follows), or with one of the host's sentences, such as another session's
message, a usage-limit resumption or, in brackets, a sub-agent's hand-back.
So a prompt the person begins
with a tag of their own opens nothing, and their next one does. No such list is
complete: a prompt of the host's that opens with no tag, no heading of these
kinds and none of the host's sentences reads as the person's. A prompt the
person types with exactly the words of a remembered wake, blank ends aside,
reads as that wake. A hook whose one second is spent before it has judged a
prompt opens nothing and says so in one line on its error output. In a session
holding more wakes than its state keeps, a wake listed
cut with under 500 characters once its blank ends are off, or a wake whose
prompt the host turns into other text when it fires (a slash command, expanded,
or a loop's sentinel opening `<<`, resolved to the loop's instructions;
dcn-2611262236204687), no prompt is. No stop ends that, since a one-shot wake
already queued may be off the list and still to be submitted behind other
prompts. Once a stop lists the session's wakes without one, the first prompt
submitted that is not empty, not one of the host's own and not a known wake ends
it; that prompt opens no window, since it may be the queued wake, so the
person's next one does. A wake gone while the person was present costs their
first prompt under a later away record the same way (dcn-2612231018377961). Two
cases are not covered, a second such wake queued behind the first and a wake
still queued when the person types a prompt, which ends the mark, so that the
queued wake then reads as the person's. A stop the check allows before reading
its wakes keeps none, so a wake made in that turn reads as the person's once, at
its first firing. The window is read only under the record it was opened under,
so a prompt typed under one record opens nothing under the next. Every other
session stays away, and the window closes on its own, so the person can add to
a conversation without ending the mode and setting it again. Anything running
as the same account can write the session's state or run the prompt hook by
hand, so the window holds against other accounts and stale state, not against
this account's own agent; nothing enforces more: it is a convenience for the
person, not a boundary against the agent.

**What a held turn's end names.** The first hold for an owed set names first an
owed item that can move, where there is one, then the others by the state each
is in: what can move, what is owed only if this session made the branch, and
what waits and for what. That text is kept within 2000 bytes. A later hold over
that set names only the count, the next item and what to do about it, until
another set is given whole. After a compaction, or under a new away record,
the next hold gives the whole text again (iss-2612242131400579). While a
scheduled wake fires soon enough, two wakes let the set go after that first
hold, and from then it is held once after each wake that fires; while live work
stands for every item the session can do itself, wakes release it for up to 18
hours (iss-2612231207304103). A stop another check then holds is no release and
counts no wake (iss-2612230851374779). An unread source of owed work is named in
the answer when the check finds nothing owed. Two answers differ: a block for a
question leaves it out, and after a reading that ran out of time only what it
never reached is named (iss-2612230851399298). A branch
inside the commit of another branch's queued or running preflight waits for that
run and is asked for none of its own; once the wait has lasted 18 hours, the
first such branch is named and may run its own (iss-2612200214065900,
iss-2612201444191976).

**The queue and the return.** While the record holds, a session keeps a step
for the person's return instead of asking them: an act only the person may
approve. On their return the record is ended by word, which prints one plain
line per queued step, per item handed back and per recorded stop (a stop at
the host's cap labelled "possibly forced by the cap"), records who ended it and
from which working copy, and closes the record, on a record whose time has
passed as on one that holds.

A queued step may name its class of act, one of a closed list that the explain
verb prints in full for the queue verb (the queue verb's own help cuts it
short); while `facilitator.mode` is auto a step with no class is
refused, exit 2. A step of the class for any other reserved act is refused the
same way unless its words name the command page or the brief invariant that
reserves it. The list also holds two classes that queue a matter rather than an
act: `asked-for`, for what the person wanted to be consulted on, and
`critical`. Such a step gives its reason in three words or more, and a critical
one uses the word "harm" to name what is at stake; in any mode, a step that
falls short of this is refused, exit 2. An open step is marked settled by its handle and the words
that settle it: anyone may settle a step queued with no class, and only the
person one with a class, or one whose class cannot be known.

**Settled steps and the record's two other files.** A step settled with the
queue verb leaves the queue: under the record's lock it moves whole (its
words, time, copy, class, handle and settling) out of `record.json` into
`settled.json` beside it. Settling therefore frees the queue's room, and no
settled step is ever let go: bare `abcd mode` counts them, and its list form,
the listing of settled steps, the ending of the mode and the JSON of each read
every settled step's words from there, so the person can check each settling on their return. A
settling that would take `settled.json` past 63 KiB (the last KiB of the
file's bound is left for the printed marker and a longer stamp) is refused,
exit 2, naming the file; the step stays open and nothing is written. Once
the person's own ending of the mode, or their acknowledgement, has printed the
settled steps, setting the mode again starts the file afresh; until then they
are carried into the new record. Settled steps a build
before this let go are still counted in one line where settled steps are
listed, and nothing adds to that count. The fields added to the record since
v0.19.1 (a step's class, handle and shown mark, a hand-back's note, the
closing's session id, agent mark, acknowledgement and missing directories, the
sentinel and home-folder watch, a carried closing, and that count) live in
`extras.json`, read back over `record.json`. `record.json` keeps the shape
v0.19.1 reads, at `schema_version` 1, with the open steps alone: a v0.19.1
build rewrites it with the fields it knows and never touches a file it does
not know, so its write erases nothing the other two hold. The number is never
raised, because ending the mode in every release up to v0.19.1 replaces a
record of another number with an empty closed one, and the whole queue would
go with it. A record written before the split is read whole and moved on its
next write. `settled.json` carries a `printed` marker, set when the person's
own ending of the mode (or acknowledgement) has printed the settled steps and
cleared by a new settling; a v0.19.1 build never reads the file as it ends the
mode, so a record it closed lacks the marker, and setting the mode again
carries those settled steps into the new record until this build prints them
as it ends the mode. Each write goes `settled.json`, then `extras.json`, then
`record.json`, so one cut short leaves at most a settled step also open in
`record.json`, read as settled. A write that gives the record a new stamp
keeps the earlier record's fields inside the new `extras.json` until
`record.json` carries that stamp, so a set cut short leaves the earlier record
reading whole. A printed marker that cannot be written refuses nothing: the
steps are shown again. With `record.json` absent the two files are read by
themselves, and the settled steps and closings the person has not seen are
shown and carried. A side file gone though its traces say it existed (the
other file, the sentinel, or the count of settled steps) is named on the
record; without `extras.json` a closed record's closer is not known, so it
waits for the person's acknowledgement, as does a record with steps still open
that an older abcd closed where this one had written an away record before. An
agent's unacknowledged close that an older abcd's set replaced is named on the
new record, with how many open steps' words are gone, and the unread record's
notes go with it. A set over an agent's close is said by bare `abcd mode` and
by the person's ending of the mode; a set that asks for an earlier end or
drops the hold on pushes is noted on the record. A note on a record the person
closed is printed once, as they end the mode. A step whose class cannot be
known (no handle and no class: an older abcd queued it, or `extras.json` was
lost) is never settled by an agent. A `settled.json` or `extras.json` that
fails the record's checks or does not parse is refused as the record is;
ending the mode names it and still ends the mode, keeping an unreadable
`extras.json` aside before it writes over it and leaving `settled.json` as it
stands, and setting the mode again is refused while an unreadable side file is
in the folder. Over a record an agent's session closed, the person's ending of
the mode then prints its open steps and names the file to move out before they
acknowledge it.

**A sentinel gone at a set is told.** Setting the mode again over a record
the person has not ended or read lays the sentinel file anew; one that had
gone is said at the set and kept as a note on the new record. So is one found
gone as the mode is ended or the record acknowledged, and a record an agent's
session closes keeps that.

**What an agent's close would replace is kept first.** Where an agent's
session ends the mode and a file it would write over cannot be read, or the
closed record cannot be written whole, `record.json` and `extras.json` are
renamed aside before anything is written, and the closed record names the
copies. Where no copy can be kept, or the closing's agent mark cannot be
written or read back, the agent's close is refused (exit 2) and every file is
put back; the person's own close goes through. A later close that finds no
record it can read names the copies kept before.

**A record an agent's session closes stays in front of the person**
(iss-2612222328489228). Ending the mode is not refused to a session, which
runs it on the person's word, but the closing also records the host's session
id where the environment set a valid one and whether it was an agent's: a
process with a host's session marker or a run stage's variable set, or whose
standard input and standard output are not both a terminal, as marking a
decision reviewed judges its caller. Until the person acknowledges such a
record at their own terminal, bare `abcd mode` and the queue listing (and its
settled form) show what it held: its open, classed and settled steps, its
items handed back, its stops and who closed it, from which copy and when
(`closed_by_agent` in the JSON), and a step listed there may still be settled.
Setting the mode again carries all of it into the new record, as it carries a
record not yet closed, and the new record keeps a mark of the agent's closing,
so if it lapses unread the same view returns until the person ends it or
acknowledges it. The acknowledgement records who gave it, from which copy and
when, and closes such a lapsed record as the person's in the same write, so
nothing of it is listed or carried again; while a carried record still holds
it acknowledges nothing and names the person's own ending of the mode as what
ends it. From an agent's session, a process with no terminal included, it is
refused, exit 3, and writes nothing. The answers log takes a step's line only
when the person first sees it, at their own ending of the mode or their
acknowledgement, once per step, and before the write that marks the step
shown. A record the person closed needs no acknowledgement. A known limit
remains: a process at a terminal with none of the markers set looks like the
person, so its close is recorded as the person's and its acknowledgement
passes.

**What the sessions are told, and when it ends.** While the record holds,
the session-start hook (every source, a compaction included) gives the session
the away block. The prompt hook gives it, outside the rules loader's dedup
ledger, on a session's first prompt, and on each later one a single line of at
most 300 characters in its place: the mode still holds and until when, never
ask the person, queue what the block reserves to them and decide and record the
rest, the block sent earlier stands, and bare `abcd mode` with its list flag
shows it again (iss-2612230853209315). The hook
sends the block whole again when its words or its window have changed (another
end, the facilitator's mode, the mode set again), after a compaction or a new
start, on the dedup ledger's refresh backstop (at least every 15th prompt: the
repository's configured interval may bring it back sooner and never thins it
out), and on every prompt with no session id or whose session state cannot be
kept. A block counts as sent only once the hook has written it and its
transcript step is over, so a hook the host ends before then sends it whole on
the next prompt. A prompt for which git does not name the repository within 2
seconds gets neither the block nor the line and opens no window, and the next
prompt that names it gets the block whole.
What the line leaves of the hook's budget goes to the rules. A host counts a
notification, a wake and another session's message as prompts, so the block
repeated on each of them was paid on every turn of an unattended session. The
prompt hook also shows the person one line on every prompt naming the verb that
ends the mode. Once its time has passed while the record is not yet closed
and holds a queued step, a settled step, a recorded stop or a note, or a
watched home-folder directory is missing, the person's line says what is
unread and that sessions ask and stop again, and every prompt gives the
session one line as well: the window ended, the checks the away mode adds (a
question refused, a turn's end checked) no longer hold, and the mode is set
again only on the person's word (iss-2611211733085834). A record that ended
with nothing unread shows the person nothing. Once an agent's session has ended
the mode, each prompt tells the session so and that the checks no longer hold,
and shows the person who ended it, when and how many steps are queued, until
they acknowledge the record or the mode is set again. A session that was sent
the block, by a prompt or at its start, is told once that the mode has ended,
when the person ends it or when its time passes with nothing unread, at its
next prompt in this repository: the mark is kept by repository
(iss-2612231933142767). While the away record cannot be read, each prompt tells
the session and the person so.

**Reading it without ending it.** While the record holds, bare `abcd mode`
prints a second line under the badge's state saying when the away mode ends
and how many steps are queued, and its JSON carries both under `away`.
Asking for the queue without naming a step lists the queued steps of a record
not yet ended, one per line, oldest first, and writes nothing: it takes no
lock and the away mode holds as before. With no record, or one already ended, it counts none,
unless an agent's session ended it and the person has not yet acknowledged it
(above). So
the person, or a session, can read what waits without ending the mode to see
it (iss-2611220942578412). The listing of the steps and prompts, asked for
with the list flag, ends with the away block as the hooks send it.

**The approval prompts that met nobody.** While the person is away, or a build
or drain runs, the host's approval prompts have nobody to answer them
(iss-2611290852012305). Each one abcd's `PermissionRequest` hook refuses, and
each one the host still shows (its `permission_prompt` notification, which the
`Notification` hook reads), is appended to a list beside the record, under the
same lock and checks: when, the session, the tool, a summary, why nobody was
there, and whether it was refused or left waiting. Of a refused command, the
program and up to two plain words after it are kept, nothing else. Leading
`NAME=value` assignments are skipped, and so is an `env`, `sudo` or `command`
prefix, but only when no flag follows it (`sudo -u x psql` keeps `sudo`). The
program is kept as its base name. The words after it are kept while each is a
plain word (a letter, then letters, digits, `.`, `_` or `-`; never a flag), the
first that is not ending them. No word is kept after `echo`, `printf`, `print`
or `yes`, whose words are data, wherever it stands among the kept words
(`xargs echo hunter2` keeps `xargs echo`), nor after a word with a part, split
on `-`, `_` and `.`, that names a credential (`auth`, `pass`, `passwd`,
`password`, `token`, `secret`, `key`, `login`, `apikey`, `credential`,
`credentials`, `authtoken`, `privatekey`, `accesskey` or `passphrase`, in any
case), so `redis-cli AUTH pass` keeps `redis-cli AUTH` and
`mytool set-password x` keeps `mytool set-password`. `…` marks anything
left out. The command ends at the first `&&`, `;` or `|` on its first line,
and `(and more)` marks a line holding one; the split does not read quotes, so a
separator inside quotes, such as `grep -E 'foo|bar'`, also ends the command and
shows `(and more)`. The words kept still pass the repository's redactor. Of a
waiting prompt, the host's message is kept only in its known shape, `<name>
needs your permission to use <tool>` with the tool one plain word, and the
tool is recorded from it; a message of any other shape is not kept, leaving
the summary empty and only a tool name the hook was given. The
newest 50 within seven days are kept. Bare `abcd mode` counts those of the last
24 hours under the badge's state, by whether they waited for an answer or were
refused, and names its full listing as the next move; the full listing shows
them newest first, one plain line each, and the JSON carries them under
`prompts`. abcd does not see a waiting prompt being
answered, so the line says it is still waiting unless someone answered it.
Every waiting notification is recorded, so a prompt the hook refused may also
be listed as waiting when the host announces it. The status line counts the
same 24 hours' prompts, waiting and refused, as its `prompts` element (`2
prompts waited, 1 refused`, in the past tense, since abcd does not see a prompt
answered), read through the store's checks and inside the
row's time budget, and says nothing while there are none
(iss-2611300053442453). Bare
`abcd mode` and the status line are the file's only readers: The dashboard's
list of what waits on the person, planned to read it (spc-2610040741034208,
P9), is not built.

**It grants no rights.** The person's own standing instruction stays what
decides whether a session commits, pushes, or opens or merges a pull request.

**The lock and the checks.** Every change to the record holds a lock file
beside it and re-reads the record inside the lock, so two writers never lose
an update and a check that read the record before the person came back never
writes it back; only ending the mode goes around a lock it cannot have
(below). The record and the lock are used only when each is a regular file
this account owns that no one else can write, within 64 KiB: one that fails
those checks, or does not parse, reads as not away, and queueing a step or
listing the queue refuses it, naming the file. Setting the mode refuses the same, except that it
carries a record merely past 64 KiB, letting its oldest lines go.

**Ending never refuses on the record.** The person's word that they are back
ends the mode whatever state the record or its lock is in. A record past
64 KiB is printed whole and kept with its oldest lines let go; one that does
not parse, or is not safely this account's, is first kept as `record.json.unreadable-<UTC time>` beside it, `extras.json` kept with it, each named on its own line, and then replaced by a closed record,
printing nothing from it but the settled steps no close had printed; and a lock not had within two seconds, or not safe
to take, is gone around, closing without it. Each is named on its own line.

**The badge while away.** While the record holds, parking the badge on the
product thinker or the technical facilitator is refused, naming
`abcd decide`, since a stop parked on a person who is away is a question
nobody answers.

Two acts are the person's alone and exit 3, writing nothing, from an agent's
session, a process with no terminal included: acknowledging a record, and
settling a step queued under a class of act or whose class cannot be known.
Every other refusal of the away verbs exits 2 with nothing written: an unreadable
or past end, one past seven days, a checkout without the local tier (checked
only when setting the mode), no checkout, no home folder or no root commit to
key the record on, a queued step with no record holding, with no words or over
500 characters, a full queue (it is never cut to make room), a settling
`settled.json` has no room for (the step stays open), and, when setting
the mode or queueing a step, a lock not had within two seconds, a record or
lock that fails the checks, and a record the write would take past 64 KiB.
Listing the queue refuses a record or lock that fails the checks or does not
parse, and where there is no checkout, no home folder or no root commit to key
the record on. Ending the mode refuses only where there is no checkout, no home folder or no
root commit to key the record on, and, from an agent's session, where what the
close would replace cannot be kept or its mark cannot be written or read back. None makes a network request.

## A session off a profile

The away mode says sessions work on unattended. A session the person started is
warned when it reads as off a profile and never refused (dcn-2611041550129278),
since no host shows a session's tools to any hook. With the facilitator on auto,
such a session starts builds, runs their lanes and lands its own built and
reviewed work while the person is away: the person ruled so on
2026-12-08 (dcn-2612081019379088), refining dcn-2611031722512037, whose rule that
a session coordinating unattended work starts on a profile no longer stops it.
Whether that covers a session holding the person's connectors and memory is the
recorder's reading, queued for the person to confirm. The ruling is read as the
person's standing instruction for that landing, and a hold on
pushes still holds. A stage run as a host sub-agent still gets file and shell
tools only. The other acts the away mode names as the person's stay theirs, and
the drive stays the unattended start on a separate login.

Setting the away mode warns; so does a build or a drain move while the mode
holds ([`34-build.md`](34-build.md), [`35-drain.md`](35-drain.md)), a first
session's join in any mode ([`27-implement.md`](27-implement.md)), and any of
those moves when the away state cannot be read. A managed build or drain move
whose away state can be read prints nothing. A drive's moves print no such line: it
starts from a plain terminal, not from a session of the person's
(dcn-2611050931219213).

The warning is one line on stderr whatever the output form, printed after the
move, opening `WARNING:`, worded as the setting's reading, naming what abcd cannot
check, asking to be passed on to the person, and saying it is not a stop; where
the facilitator is on auto it adds that the session carries on with the work
(dcn-2612081019379088). What remains owed about the line is
in dcn-2611050931229356. The exit code and the verb's behaviour do not change, and
a refused verb started nothing and owes no line.

**What decides.** One setting in the session's environment, resolved through its
links (`runner.SessionOnProfile`, in the core, which writes nothing; the front door
prints the line). A host that reports no such setting reads as off a profile. Every
doubt falls towards the line, since a line printed once too often costs a line: an
away record or store that cannot be read warns as if the mode held, and says why. A
repository with no root commit can hold no away record, and reads as not away.

**What it does not say.** This reads one setting and proves no wall, and the
setting's value changes nothing the session holds. A session on a profile could
hold other tools, and abcd has no way to see them. A host's report of a session's
tools would show the tools and still not bound its shell; what the account cannot
reach is a later step (itd-2610161621364075). A profile is a separate login and
settings on one operating-system account, and a stage's shell reads what the account
can. `abcd start` ([`43-start.md`](43-start.md)), typed by the person in a plain
terminal, starts a session on a profile. The drain's drive
([`35-drain.md`](35-drain.md)) is the unattended start: it runs agents of its own on a
separate login, with named tools, checked at its start.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd mode`

Sub-verbs: `abcd mode autonomous`, `abcd mode back`, `abcd mode queue`.

| Flag | Type |
|---|---|
| `--list` | bool |

### `abcd mode autonomous`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--hold-pushes` | bool |
| `--until` | string |

### `abcd mode back`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--ack` | bool |

### `abcd mode queue`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--act` | string |
| `--by` | string |
| `--settle` | string |
| `--settled` | bool |

<!-- surface-appendix:end -->
