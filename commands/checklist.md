---
name: checklist
description: "Count this working copy's checklist items by state, rows with --list: Writes nothing; refuses outside a git checkout."
argument-hint: "[add|set|show|render]"
block: agents
user-invocable: false
---

# `/abcd:checklist`

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain checklist`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

The working copy's checklist: what this session is working on, what it waits
on and what it has promised. It lives in
`.abcd/.work.local/checklist.live.json`, one list per working copy, so a
resumed or a fresh session in the same copy reads the same list, and every
session start, after a compaction too, adds it back to the session's context.
Keep it current as you work, through these verbs only: the file is checked when
it is read, and a hand edit the reader cannot vouch for is passed over.

## An earlier abcd beside this one

Releases from before the move look for the list at
`.abcd/.work.local/checklist.json`. Any of them that met a list it did not
understand started afresh there and in the last good copy. abcd keeps a folder
with one note in it at that name. An older abcd can therefore still show the
copy, while anything it tries to add or change fails and leaves the list, the
copy and what is kept beside them as they were. Do not remove the folder;
update that install instead (`abcd update`).

The first write moves a list still at `checklist.json` to the new name and
makes the folder (a link or other non-file found there is set aside and
named), and so does a session start where every file passes the reader's
checks, the tips file among them. Where the folder was taken away and an
earlier abcd wrote there, the next read shows the entries of both files. The
next write, or a session start where every file passes, puts the folder back
(a start that leaves the old name open over a file it could not take says so,
naming the file); where the two held one entry differently, the version
written later is kept in the list, the other file is copied beside it as
`checklist.kept-<UTC stamp>.json`, and the notice or a line at the session
start names the entries (five by id, the rest as a count), or that line is on
stderr where the context has no room for it beside the open items. A file of
the list that has a drop's commit which `checklist.dropped-heads.json` will not
hold is copied beside and its entry named in the same way. A write
that fails or is stopped part way loses none of this: every file kept beside
the list is recorded in `.abcd/.work.local/checklist.untold.json` before it is
made, and each read's `reason` ends by naming it until a write's notice or a
session start has said it. Where the list, the drop tips' file and the copies
kept beside do not hold all of what a move had taken from `checklist.json`, that
file stays as `checklist.taken-<UTC stamp>.json` and is said the same way, as is
a `checklist.untold.json` that cannot be read; a folder at that name is one to
move away. Where removing that file does not go through and nothing is seen to
be missing, nothing is said and a later write looks at it afresh. Two titles under one id are two entries: where
`checklist.live.json` is one of the two, its entry keeps the id, and the other
goes under the id with `-2`, or the next number that none of the files uses;
where an earlier release has changed that second entry since, it is listed once
more rather than left out. Should a secret pattern catch an id made that way,
`listed-again` takes its place as the stem. Where joining the files would give
something no later read accepts, the join is saved by neither a write nor a
session start: the files are left as they are and their entries shown, with a
note of what to do. A title only
the last good copy holds under an id the list uses for another is
not merged in; the copy is kept beside and named. So is a copy whose own
`updated_at` is later than the list's, under the new name or the old, and which
holds an entry or a drop's tip differently. Before a change takes anything away
it looks that what is to hold it still does. Where another program has written
over that, the thing stays, under its kept name, or in the list or the tips'
file with the change in it, and the message says so; relay it whole.

The tips a drop records are kept beside the list, in
`.abcd/.work.local/checklist.dropped-heads.json`, and never in the list or its
copy: v0.19.0 and v0.19.1, which still read the copy, would then refuse it
whole. A tip that an earlier release recorded inside an item goes to that file
when the list is moved, and where several files are read as one, each file's
tips go with the work that file holds them on. Where the list and the old name
hold different tips for one branch of one item, the higher-ranked file's
stands, and the other file is kept beside and named. A tip recorded under an id that
now stands for another piece of work applies to neither, and the next write
takes it out after keeping a copy of the tips file beside the list, named with
the other copies.

## List it

Bare invocation is read-only. Run:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" checklist --json
```

The payload carries `source` (`checklist`, `last-good` or `nothing`),
`reason` (which files were read, which were passed over, why, and what puts
each right) and `checklist`, absent when there is none. The reader validates
and scans each file; when the list fails, it shows the last copy a checked
write produced, and when both fail it shows nothing. Tell the user the
`reason` whenever `source` is not `checklist`, or it says a file was passed
over or two were read as one.

In a terminal, bare `abcd checklist` counts the open and closed items by
state and names, by id, the items whose next look has passed and the oldest
working ones. `--list` lists every item's id and state, `--state <state>` the
ids in one state, and `show <id>` every field of one item; the payload is the
same whichever is given.

## Add an item

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" checklist add "Regenerate the CLI reference" --json
```

The verb mints the item's id from the title, a short slug with `-2`, `-3`
and so on when it is taken, and prints it as `id`. The id never changes
after: `set` and `show` take it. The item is `working`, or `waiting` when
`--waits-on` names what it waits on: a record id, `pr:<number>`,
`person:<role>` or `slot:<kind>`. `--next-look` is when to look again, an
RFC 3339 timestamp, and `--promise "<trigger> => <act>"` records what you
promise to do when something happens, split at the first `=>`.
`--owner-ref <ref>` names the work the item is about, once per reference:
`branch:<name>`, `pr:<number>` or a record id; a repeat is kept once. The
title is one line of at most 200 characters.

## Change an item

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" checklist set regenerate-the-cli-reference --state done --json
"${CLAUDE_PLUGIN_ROOT}/abcd" checklist set regenerate-the-cli-reference --owner-ref branch:regen-cli-ref --json
```

`--state` sets the state: `working`, `waiting`, `done` or `dropped`.
`--owner-ref` adds a reference after the ones the item holds, once per
reference, a repeat kept once; `--clear-owner-refs` empties the list first, so
with `--owner-ref` it replaces the list. Name at least one of the three; what
you do not name stays as it was. `--state dropped` records the tip of each
`branch:<name>` the item names, which the payload shows as `dropped_heads`;
leaving `dropped` takes it off the item, and changing a dropped item's
references leaves the tip of a branch it still names as it is. The item in the
answer is as stored: a branch deleted here since its drop keeps the commit
recorded then, also when you set `dropped` again. abcd looks a branch's tip up
when you pass `--state dropped`, and when a change gives the item a branch it
lacked. A branch that already stood on the item with no tip is left that way
and stays owed work until abcd looks it up in one of those two ways. Whenever
a look-up finds the branch, what it finds is what stays on record. So if one
change removes a branch from a dropped item and a further change names it
there again, abcd notes the branch's position at that second change, and even
a copy of the list from before the removal is judged against that newer
position. A name added beside one that differs only in case gets no tip, and
the recorded name keeps its own. A recorded name respelt in one change without
`--state dropped`, and restored the same way, gets the drop's tip back; it
applies only while the branch points at that commit.

## Show one item

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" checklist show regenerate-the-cli-reference --json
```

## Render it

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" checklist render
```

Prints the checklist as one block of text: the open items
first, then the done and dropped ones, one line each. With `--json` the text
is the `text` field.

## Refusals

Every write validates the whole checklist against its schema and scans every
field for secrets before anything is written. A refusal names the field and
the rule or the pattern kind, never the value, exits 2, and writes no change. Never paste a credential into the checklist. The schema can
name one an item needs by its kind, scope and expiry only, but no verb writes
that field yet: it is schema-only until one does (dcn-2611281556487425). An
unknown id, an unknown state, a reference that is not `branch:<name>`,
`pr:<number>` or a record id, a `set` that names nothing to change, a
`--promise` without `=>`, no local tier and no checkout are refused the same
way. So is a working copy in a fenced launch, whose list is neither shown nor
changed from outside it until the launch ends, because abcd starts no git
there to ask whether the list is tracked. Where the list could not be read,
`show` and `set` say so, with the reason, rather than that there is no such
item; where it was read but a file was passed over, they say that the file may
hold the item, with the reason. Relay the refusal to the user as it is.

Write the checklist only through these verbs. The host's own file tools are
refused `checklist.live.json`, `checklist.last-good.json`, `checklist.json`,
`checklist.untold.json` and `checklist.dropped-heads.json`, and the refusal
names
the verb to run instead; a path beginning with `~/` is judged with the home
directory in its place too. They are also refused a path the guard cannot finish
reading, since it cannot tell whether the write reaches the checklist: a path,
a link target or any reading of them longer than a fixed 4096-byte limit, a
chain of more than 40 links, a path whose readings would look up too many path
parts, and a path the guard cannot read, because a lookup fails for any reason
but a part that does not exist yet. Name such a file by a shorter, plainer
path. A path whose readings take longer than twenty seconds is refused too:
the machine is slow or busy, so try the call again. A file changed any other way is judged when it is read: one that fails
its checks is set aside for the last good copy.

Before each compaction the host's hook appends the compaction's time and
trigger to `.abcd/.work.local/checklist.events.jsonl`, beside the list; leave
that file to the hook. It never holds up the compaction: a compaction it could
not record goes ahead, with one line on stderr saying so.

Name the work an item is about in its owner_refs, with `--owner-ref` on
`add` or `set`: a branch as `branch:<name>`, a pull request as
`pr:<number>`, a reservation by its record id. A list that could not be read
(no file that may hold it passes the reader) is not an empty one: the note then says so and
why, names the work the session owns, and asks for no write to it until it is
mended. When a turn ends with a branch or reservation of this session's that no
item names, or one that moved after the list was last written, the list is
behind: while the person is away the stop is blocked once per consecutive
set naming them, and
while they are present the next prompt carries the same note. Where the list
can be read, bring it up to date when it is behind, naming each reference the
note lists with `--owner-ref` on `add` or `set`.

A branch of this session's that is superseded, which only the person may
delete, is retired by setting the item that names it as `branch:<name>` to
`dropped` with `set --state dropped`, which records the branch's tip in the
drop tips' file. While that tip is still the branch's tip and no `working` or
`waiting` item names the branch, however it capitalises the name, the stop
check does not count it as owed or as owned work; a dropped item with no tip,
or an older tip, recorded retires nothing and keeps nothing. A commit made on
the branch after the drop makes it owed again; setting the state to `dropped`
again records the tips afresh. Every stop, blocked or allowed and whether or
not anything else is owed, names once the retired branches that still hold
commits not pushed, never as the next item: the first three each with how many
(for example `vertex4-1210 (3 commits not on any remote)`, or `not on its
upstream` where the branch has one), and the rest as a count. Some stops name
none: one blocked because the last message ends on a question, one let go past
the limit on blocks after such a question with nothing owed and a look
scheduled, one where the check cannot finish its reading, a hold that gives
the short text of a set given before, and any stop under an away record while
the home-folder alarm stands, which gives the alarm in place of the owed work.

The hooks read the list within their own deadlines: finding the checkout, the
read's check that git does not track the list, and the secret scanner's
reading of your git identity.
A session start that runs out of time before the list is read shows no list
and says so in one line on stderr. A stop whose reading of owned work runs out
of time does not read the list: it goes through with that reading's own
message saying what was not read, and leaves no note. A stop that runs out of
time at the list's own read says so in one line on stderr, adds no block for
the list and leaves no note. Run the bare verb to see the list then.

A write starts from what the reader returns: when the list is judged bad, or a
lasting cause (a refused permission) hides it, it builds on the last good copy,
first setting the file it replaces aside, unchanged, as
`checklist.unreadable-<UTC stamp>.json` (the same file under a new name, never
over a name already there), and says both (on stderr, or as `notice` with
`--json`); relay that line too. Where the list reads but the last good copy
does not pass, the copy is set aside in the same way before a new one is
written, and until then the read names it. When the reader passed a file over
because it carries a secret, the notice names the file it became, gives the
secret as the reason, and leaves reading and removing it to the person. The
files are judged once more just before the change touches them: where one was
altered since the read, or could not be read then and is another file by now or
holds an entry the change lacks, the change is refused at exit 2 with every
file left as it is, so run it again. So is one where another program saves a
file at a name before the change writes over, renames or removes what is there:
that save stays. Only one landing between abcd's last look and the act that
follows it is written over, moved or removed. A failure to examine or read a file
during the change refuses it too: the message says that file could not be
examined, and does not call it changed. A refusal that could not take a
change to the list back in full names what stays and the files kept beside, so
relay all of it. `add` and `set` also exit 2, altering no file, when a
transient cause cost the read a list or the copy: an open or read that failed
though permission was not at fault, a file replaced at every look, or an
unavailable secret scanner. While some list reads, the error names that file
(under a scanner fault, the drop tips file if it was lost too); otherwise it is
`checklist/unreadable` with the reader's reason. Relay it and run the command
once more. A second refusal means the cause is still there: help find the
program that keeps writing the file, or fix what `abcd lint` reports. Only the
person decides to take the named file elsewhere, and its own entries and states
stop counting if they do. A lasting cause is handled the other way, as no rerun
gets past it: the file is set aside. Any entry or newer state found only there
is then missing from the list, and the notice says to chmod u+r the renamed
file: relay that with the name it gives, and help the person compare what is
marked `done` or `dropped` with it. A last good copy that others may read is
set aside too, and its notice says `chmod u+r,go-rwx` of the new name. Relay a
mode remedy as written: do not turn it into a mode set outright, which on the
folder at `checklist.json` would shut it. If a directory occupies the path of
`checklist.live.json` or of `checklist.last-good.json`, not a byte is written:
abcd turns the change down and asks for the directory to be moved elsewhere.
When a file cannot be set aside, or the folder at `checklist.json` cannot be
made, the change is not written and the refusal says what this account needs. A
change refused while the list is still being moved off its old name leaves
every file as it was; where putting the files back fails too, the refusal names
what is at each name and what to do, so relay it whole. A refusal for the
file's mode, owner or a second name names which, with its own remedy (`chmod
u+r,go-rwx`, the owning account's chown, or a fresh copy renamed over it), and
never says to delete the list. A new list starts only where no checklist file
exists, the folder aside. When a checklist file exists and no list, nor the
last good copy, can be read, `add` and `set` refuse at exit 2
(`checklist/unreadable`), change nothing, and carry the reader's reason. A
field a newer abcd wrote is one cause; a secret scanner that cannot run, a
matched secret, a hard link and a git that did not answer are others. Relay the
reason, which `abcd checklist --json` also shows, and help fix what it names;
suggest updating abcd if a newer one wrote the files. Moving the files the
reason names aside comes last, and only as the person's deliberate choice to
start a new list; the folder at `checklist.json` stays.

The drop tips' file passes the list's checks. One that fails them is passed
over: the list still reads, no tip holds, one the list itself still carries
included. If the working copy has a list, the `reason` gives the cause: pass it
on to the user. The bare verb and `--list` warn that the drop tips were left
out, and `show`, `render` and the text a session starts with each carry one
line about it. A stop that holds for owed work notes it as well, among its
other notes and where they fit, since a branch dropped on the list counts as
owed again. Until a list exists, the fault is named only when `add` or `set`
refuses. `add` and `set` then refuse at exit 2
(`checklist/unreadable`) and change nothing, rather than replace a file they
cannot read. A tips file that git tracks is refused as any tracked checklist
file is: exit 2, with a `git rm --cached` command that untracks what was found.
What is tracked arrived by git and may be someone else's, and once untracked it
is taken as written here: relay that, and leave the command until a person has
read the file and decided. Fix what the reason names, or update abcd if a newer
one wrote it, and leave the list and its copy where they are. Moving the tips
file aside comes last: the list stays; a tip the list itself still carries, as
v0.19.2 wrote one into a list not yet moved, then counts, and every other
dropped branch counts as owed until its item is set to `dropped` again. A tip
whose item is no longer dropped, or no longer names the branch, counts for
nothing and stays in the file: a write keeps it, so a list that is put back
finds what the file holds for its items by then, a later commit where abcd has
read one since. A new item that takes the id of an earlier one, the same title
in a new list for one, can find that item's tip there. Dropping it reads the
branch afresh. Where the branch is gone, or an older release made the drop,
the earlier tip stands, so the branch counts as dropped only while it is at
that commit; drop the item again with this release to record where it is now.
An item dropped with this release, then reopened and dropped with v0.19.2,
is in the same position: what the first drop recorded counts and what v0.19.2
put in the item is not used, so the branch is owed again once its tip differs
from that first commit. To record the present tip, set the item to `dropped`
once more with this release. Where abcd reads a branch's commit under other
capitals than it recorded, the new entry replaces the earlier one. Two
branches of one item that differ only in case, named at once with
no tip recorded, get none, so both count as owed. Releases that store the tip
inside the item ignore this file. To them your dropped branch is owed work
once more, and until the list is moved they may store a tip in the item again.
The move, or the next write by this release, carries it over to the file,
unless the file already has one for that branch.

`updated_by` records the host's session id where the host exports one, and
otherwise the name the away record would give the writer. No verb makes a
network request.

**Binary resolution.** Run `"${CLAUDE_PLUGIN_ROOT}/abcd"` — a plugin install
provisions the binary into the plugin root, so this is the rung that fires for a
plugin user. If that path does not exist, try `abcd` on `PATH`; if that fails
too, you are in a source checkout of this repo, where — and only there —
`go run ./cmd/abcd` works, the published payload carrying no `cmd/`. To put a
binary on `PATH`, run `ahoy install` through whichever rung just resolved:
`"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install`, `abcd ahoy install`, or
`go run ./cmd/abcd ahoy install` in a source checkout.

<!-- generated: command-facts -->
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain checklist` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd checklist [flags]`
  - An example call is `abcd checklist`.
  - What usually follows:
    - `abcd checklist set <id> --state <state>`, to move an item on.
    - `abcd checklist add "<title>"`, to add an item that is missing.
- `abcd checklist add "<title>" [flags]`
  - An example call is `abcd checklist add "Regenerate the CLI reference"`.
  - What usually follows:
    - `abcd checklist set <id> --state <state>`, once the item's state changes.
- `abcd checklist render [flags]`
  - An example call is `abcd checklist render`.
  - What usually follows:
    - `abcd checklist set <id> --state <state>`, to move an item on.
- `abcd checklist set <id> [--state <state>] [--owner-ref <ref>]... [--clear-owner-refs] [flags]`
  - An example call is `abcd checklist set regenerate-the-cli-reference --state done`.
  - What usually follows:
    - `abcd checklist`, to see the checklist with the item moved.
- `abcd checklist show <id> [flags]`
  - An example call is `abcd checklist show regenerate-the-cli-reference`.
  - What usually follows:
    - `abcd checklist set <id> --state <state>`, to change the item's state.
<!-- /generated -->

**User input:** $ARGUMENTS
