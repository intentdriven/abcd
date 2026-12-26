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
on and what it has promised. It lives in `.abcd/.work.local/checklist.json`,
one file per working copy, so a resumed or a fresh session in the same copy
reads the same list, and every session start, after a compaction too, adds it
back to the session's context. Keep it current
as you work, through these verbs only: the file is checked when it is read,
and a hand edit the reader cannot vouch for is passed over.

## List it

Bare invocation is read-only. Run:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" checklist --json
```

The payload carries `source` (`checklist`, `last-good` or `nothing`),
`reason` (one sentence saying which file was read and why) and `checklist`,
absent when there is none. The reader validates and scans checklist.json;
when it fails, it shows the last copy a checked write produced, and when both
fail it shows nothing. Tell the user the `reason` whenever `source` is not
`checklist`.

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
reference, a repeat kept once; `--clear-owner-refs` empties the list first,
so with `--owner-ref` it replaces the list. Name at least one of the three;
what you do not name stays as it was. `--state dropped` records the tip of
each `branch:<name>` the item names, as `dropped_heads`; leaving `dropped`
clears it.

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
the rule or the pattern kind, never the value, exits 2, and leaves both files
as they were. Never paste a credential into the checklist. The schema can
name one an item needs by its kind, scope and expiry only, but no verb writes
that field yet: it is schema-only until one does (dcn-2611281556487425). An
unknown id, an unknown state, a reference that is not `branch:<name>`,
`pr:<number>` or a record id, a `set` that names nothing to change, a
`--promise` without `=>`, no local tier and no checkout are refused the same
way. So is a working copy in a fenced launch, whose list is neither shown nor
changed from outside it until the launch ends, because abcd starts no git
there to ask whether the list is tracked. Relay the refusal to the user as it
is.

Write the checklist only through these verbs. The host's own file tools are
refused `checklist.json` and `checklist.last-good.json`, and the refusal names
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
(neither file passes the reader) is not an empty one: the note then says so and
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
item as `dropped_heads`. While that tip is still the branch's tip and no
`working` or `waiting` item names the branch, the stop check does not count it
as owed or as owned work; a dropped item with no tip, or an older tip,
recorded retires nothing and keeps nothing. A commit made on the branch after
the drop makes it owed again; setting the state to
`dropped` again records the tips afresh. Every stop, blocked or allowed and
whether or not anything else is owed, names once the retired branches that still
hold commits not pushed, never as the next item: the first three each with how
many (for example `vertex4-1210 (3 commits not on any remote)`, or `not on its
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

A write starts from what the reader returns: when checklist.json fails its
checks it builds on the last good copy, first setting the checklist.json it
replaces aside, unchanged, as `checklist.unreadable-<UTC stamp>.json` (the same
file under a new name, never over a name already there), and says both (on
stderr, or as `notice` with `--json`); relay that line too. When the reader
passed checklist.json over because it carries a secret, the file set aside
still holds it, and the notice says reading and removing it are the person's
to do. When checklist.json cannot be set aside, the write is refused and
nothing is written; the refusal says what this account needs. A refusal for
the file's mode, owner or a second name names which, with its own remedy
(chmod 600, the owning account's chown, or a fresh copy renamed over it), and
never says to delete the list. A new list starts only where no checklist file
exists. When a checklist file exists and neither it nor the last good copy can
be read, `add` and `set` refuse at exit 2 (`checklist/unreadable`), change
nothing, and carry the reader's reason. A field a newer abcd wrote is one cause;
a secret scanner that cannot run, a matched secret, a hard link and a git that
did not answer are others. Relay the reason, which `abcd checklist --json` also
shows, and help fix what it names; suggest updating abcd if a newer one wrote
the files. Moving the two files aside comes last, and only as the person's
deliberate choice to start a new list.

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
