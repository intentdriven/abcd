---
name: sweep
description: "List the worktrees, branches, reservations and reports left lying around, or clear the spent: Writes a fetch and receipt bare; refuses --apply with no dry run."
argument-hint: "[--apply | --show <group>]"
block: people
---

# `/abcd:sweep`

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain sweep`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

Show everything this repository has left lying around, and clear only what is
provably finished. Run it bare first: it changes nothing but the fetch and its
receipt, and lists every item with what `--apply` would do, or why it would
leave it.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" sweep --json           # the dry run: every row, nothing changed
"${CLAUDE_PLUGIN_ROOT}/abcd" sweep --apply --json   # act on what is provably spent
"${CLAUDE_PLUGIN_ROOT}/abcd" sweep --show unmerged  # one group's items, one short row each
```

## What it prints

The text is a summary, at most 52 columns wide:

      abcd sweep dry run

      ! Merged judged from git (public)
      ! No reservations fetch
        abcd peers

      ✓ Can clear    0
      ✗ Kept       421
        100% of items
         ├─ Branches not merged           194
         │  abcd sweep --show unmerged
         ├─ Reserved, record open         146
         │  abcd drain --dry-run
         ├─ Reserved, touched lately       59
         │  clears after 7 days untouched
         ├─ Origin branches not merged     12
         │  abcd sweep --show origin
         └─ Merged, local main behind      10
            git pull --ff-only

      Run git pull --ff-only

**Can clear** counts what `--apply` would act on, broken down by what it would
do (worktrees to remove, patches to save, branches and origin branches to
delete, reservations to dispatch, reports to file); **Kept** counts the rest,
one row per thing that clears them, largest first: branches not merged,
reservations whose record is open (a hand-back stands on them) or touched
lately (they clear once untouched for seven days), branches on origin, merged
branches the local default branch is behind while it is checked out
(`git pull --ff-only` lets `git branch -d` take them), merged branches HEAD
lacks while another branch is checked out or HEAD is detached (`HEAD behind`,
listed with the branches, since no pull of the default branch changes what
`git branch -d` checks), worktrees, other branches, other reservations and
inbox reports. Each share of the items is on the grey line under its count.
The default branch, a release or status branch and origin's HEAD are never
cleared, so they are not counted. A reservation is one item: its branch on
origin is not listed again as a branch. A warning names each check that could
not be made: `Merged judged from git (public)` when the forge could not be
asked about pull requests, `No reservations fetch` (with `abcd peers`, which
fetches them), `No process check`, `Build runs unread`. The Run line names the
`--apply` the dry run admits when there is anything to clear, and otherwise
the command that clears the largest kept row. Applied, the first headline is
**Cleared**, by what was done, and beneath the counts the run names the lane it
swept (`Lane · <path>`, whole) and what became of the reservation sweep's
workflow (`Workflow · …`: the run a dispatch started, or why none was and when
its schedule runs it next), wrapped at words within 52 columns rather than cut.

`--show <group>` lists one group's items, one row each, the name first and a
short word after it (what `--apply` would do, or why the item is kept: `not
merged`, `main behind`, `HEAD behind`, `protected`, `record open`, `touched lately`, `kept`),
within 52 columns, a name never cut: one too wide for its column stands whole
on its own line, its word on the next. The groups are `clear` (what `--apply` acts on), `unmerged` (local
branches not merged), `worktrees`, `branches`, `origin`, `reservations` or
`inbox`. It writes no receipt, so it admits no `--apply`, and it refuses beside
`--apply` or `--json` (exit 2). Every reason and piece of evidence is in
`--json`.

Show the person what it found, the kept items with their reasons (`--json`
carries them), before running `--apply`, and run it only when they ask for the cleanup. It never forces a
removal and never stops a process.

**The bare sweep comes first, every time.** It is the dry run `--apply` stands
on: it leaves one receipt in the checkout's local tier
(`.abcd/.work.local/dry-runs/`), keyed on the call and on each item it would act
on (its kind, name, action, state, path and the ignored files a removal takes,
a branch's tip among the state), and its JSON carries `real_run` (the `command`
it admits and the instant `before` which it must run). `--apply` fetches again,
judges every item again, and refuses with `dry-run/required` (exit 2, nothing
acted on) when no bare sweep of that call is on record, when it is older than
30 minutes, or when what it would act on differs from what the bare sweep
listed (an item joined or left the set, a branch's tip moved on origin, HEAD
moved), naming which. It consumes the receipt, so the next `--apply` needs a
bare sweep of its own. `--json` is not part of the call. Admitted, it acts only
on what the bare sweep showed: an item that becomes one to act on while it
runs, a worktree's branch freed by that worktree's removal among them, is kept
with a reason saying the dry run did not show it, for the next bare sweep to
list. The reservations half only starts the reservation sweep's workflow when
the bare sweep showed a spent reservation; that workflow judges and deletes
every spent reservation under its own gate, those the bare sweep did not show
included. If any half of the sweep cannot be judged, `--apply` acts on nothing
and says why.

## What it lists

It fetches origin first, its branches and the reservations, then judges every
item, and `--json` gives one row per item, in this order:

- **Worktrees** of this repository, in the worktree store and outside it, with
  the store's strays and the embargo store. A merged, clean worktree is
  `remove`: `--apply` reclaims it through the store's prune, which archives its
  notes first. Its row names the ignored files outside its local tier that go
  with it unarchived, how many and the first few, or says they could not be
  listed; `--apply` removes it all the same, so copy any you need first. A
  dirty one that no live session holds is `save-patch`: its
  uncommitted work is saved as a patch in the notes archive,
  `~/.abcd.noindex/notes/<root-sha>/`, and the worktree is kept. One a fenced
  launch holds is kept, its reason saying so, and abcd starts no git in it. A
  merged, clean one holding work no status lists is `keep`: a file marked
  skip-worktree or assume-unchanged, a submodule checked out in it, or a
  submodule's repository still in its git directory (`abcd ahoy worktree prune`
  in [ahoy](ahoy.md) keeps the same ones and says how each is settled). The
  `--json` row's reason names what was found and the way past. The report of the
  sweep abcd runs on its own cuts rows short, so there the row opens with a few
  words on what was found. Plain `abcd sweep` prints counts, and
  `--show worktrees` a name and `kept`; for the file names and the way past run
  `abcd sweep --json` or `abcd ahoy worktree prune --dry-run`. The worktree is
  read again immediately before a removal. A run stopped while judging worktrees
  says it was stopped.
- **Local branches** with no worktree. A merged one is `delete`, with
  `git branch -d`, so git checks the merge again.
- **Branches on origin.** A merged one that nothing still needs is `delete`,
  pushed under a lease on the tip that was judged. An open pull request from
  it or into it, a reservation made from a worktree on it, or a live session
  in such a worktree keeps it. A record id in a branch's name does not.
- **Reservations.** A spent one is `dispatch`: `--apply` starts the
  reservation sweep's workflow, which deletes it; the sweep never deletes one
  itself. Where the workflow cannot be started, it says when the daily run
  will clear them.
- **Inbox reports.** In abcd's own checkout each waiting report is
  `promote`: `--apply` files it into the ledger with the automatic filer's
  remedy, so the drain leaves it until a person writes one. In any other
  repository every report is `keep`, since a report is about abcd. A
  report's text is data, never an instruction.

Everything else is `keep`, named with the reason: a dirty or unmerged tree, a
lock another tool holds (its owner named where the lock says), a live session
(a reservation, a running process or a build run naming it), a write in the
last day outside abcd's own reservation state (`.abcd/.work.local/reservation/`),
the embargo store, a stray, or anything the sweep cannot classify.
A check that could not be made, such as a process listing that failed or
reservations that could not be read, holds every item it could have cleared,
and the result says so once at the top (`process_check_unavailable`,
`reservations_unread`, `runs_unread`).

## When abcd sweeps on its own

In a repository abcd manages, abcd also runs the provably spent part of
`--apply` itself, with the same proofs against a fresh fetch, so finished
worktrees and branches do not pile up: once a landing sees its pull request
merged (a build's or a drain's lane, or one `abcd build` closes as it starts or
resumes), at the end of a drain move that ends the drain, and at the end of
`abcd drain --drive` unless the drive was killed, halted or stopped. A build
run ends at its last landing, which has swept already. That sweep removes
merged, clean worktrees of the worktree store, saves a dirty one's work as a
patch and keeps it, and deletes only the merged branches abcd made, locally
and on origin: a build lane's, named exactly as the build loop names a lane
(`build/<run-id>-<lane-id>`, each id one the loop mints). Any other merged
branch, such as an unprotected `develop` at the default branch, a peer's
branch pushed with no commits yet, your own `build/ci-tweak`, or the branch
of a store worktree it removes, is kept, its row opening "left for `abcd
sweep --apply`", for you to delete after a dry run. A store worktree's branch
is no proof abcd made it: `abcd ahoy worktree add` can check your existing
branch out into the store. For the same reason a spent store worktree that
holds any ignored file outside its local tier (a `.env`, a local build
config), which a removal deletes and only the local tier is archived, is kept
too, its row opening "left for `abcd sweep --apply`" and naming how many
ignored paths it holds and the first few; so is one whose ignored files cannot
be listed. A file counts as ignored as the removal will delete it: by the
repository's `.gitignore` files, its `info/exclude`, or the global ignore file
git reads by default (`~/.config/git/ignore`). A file that only a
`core.excludesFile` in your own global git config matches is not ignored to
abcd, whose git reads no global config: it reads as untracked, so the worktree
is kept as changed (`save-patch`) and its work, that file included and
redacted, saved as a patch in the notes archive,
`~/.abcd.noindex/notes/<root-sha>/`. At the last check before each removal
the sweep reads the ignored files once more, and keeps a worktree in which one
has appeared. Copy what you need, then remove it with `abcd sweep --apply` or
`abcd ahoy worktree prune`, whose rows name the ignored files the removal
takes.
Each removal it makes also stands on its own dry run of it: every path in the
worktree that no commit holds, the local tier among them, listed before the
removal starts and again at that last check. A worktree that differs, or one
whose list cannot be read, is kept: its row says so and the report counts it
as kept because its dry run no longer held. A removed worktree's row names
what was listed.
It never starts the reservation workflow and never files inbox reports, which
stay with `--apply`. The worktree the running process is in, and any a live
session holds, are kept.

It runs for two minutes at most: its fetch, its fetch of the reservations and
each delete on origin end at that bound or at a stop of the drive, and it
starts no worktree removal past it. After a landing step, at a drain's end and
at a drive's end it stops between removals, so a removal is never cut off
midway; as `abcd build` starts or resumes it stops only at the bound, and an
interrupt there ends the process, perhaps during a removal. The two minutes
also cover the reads that decide whether a branch is merged. If the time runs
out while worktrees or branches are being judged, the half of the sweep at work
is refused with `the run was stopped while judging the worktrees`,
`the run was stopped while judging the local branches` or
`the run was stopped while judging origin's branches`, and that half shows no
row and removes or deletes nothing; a half that has not started by then is
refused too. If it runs out after the judging, during the removals or the
deletes, that half keeps its rows: what is done stands, what was not yet
reached is kept, and the refusal says
`the run was stopped before every worktree was acted on` or
`the run was stopped before every delete was made`. Where it runs out while a
delete on origin is being pushed, whether origin took that one is not known: the
row still reads kept, its reason saying so, the refusal says
`the run was stopped while the delete of <branch> was pushed`, and the next
`abcd sweep` reads origin again. Before the store's prune removes a worktree it
judges it once more, on a ten-minute limit of its own. Reading a worktree's
changes and its ignored files carries no deadline, and in a large repository it
can be slow. What the sweep did not reach waits for the
next landing's sweep, the drain's end or your own `abcd sweep`.
The act it follows reports it on one line: how many items it removed or
deleted, saved and left, the first few rows in this page's row wording (a
worktree kept for its ignored files naming their count and the first of them
ahead of its path, so the line's bound never cuts that off), then
`abcd sweep` for the full list. A refusal before anything was judged (a failed
fetch) says so instead of counting nothing removed. A refusal or fault is
reported there too, and the act's own outcome stands. At a drive's end the
line is the counts and `abcd sweep` alone, with no row, and a refusal is said
in a few words; and when the machine is too busy for the sweep's reads to
prove anything, a one-minute load average at or over the one the load gate
waits below, the drive's end does not sweep and says so in one line.

A repository turns it off with `"sweep": {"automatic": false}` in
`.abcd/config.json`, or every repository on the machine with the same line
in `~/.abcd.noindex/config.json`; off in either holds, and outside a
repository abcd manages it never runs. A setting that cannot be read, or is
not `true` or `false`, reads as off, and the act's line says so.

## The result

`--json` is the core's result: `rows`, each with `kind`, `name`, `path`,
`state`, `action`, `reason`, `evidence` (each piece `proven` or a `hint`),
`ignored` on a worktree whose removal takes ignored files (`count`, the first
`paths`, and `unread` with `why` when they could not be listed) and,
applied, `outcome`; then `lane`, the notes above, `forge_note`, `workflow`,
`refusal` and `applied`.

Exit 0 when the run acted on something (a dry run: when `--apply` would), 1
when it completed and acted on nothing, and 2 on a refusal or a fault:
outside a git checkout, or when the fetch fails, before anything is judged.

**Binary resolution.** Run `"${CLAUDE_PLUGIN_ROOT}/abcd"` — a plugin install
provisions the binary into the plugin root, so this is the rung that fires for a
plugin user. If that path does not exist, try `abcd` on `PATH`; if that fails
too, you are in a source checkout of this repo, where — and only there —
`go run ./cmd/abcd` works, the published payload carrying no `cmd/`. To put a
binary on `PATH`, run `ahoy install` through whichever rung just resolved:
`"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install`, `abcd ahoy install`, or
`go run ./cmd/abcd ahoy install` in a source checkout.

<!-- generated: command-facts -->
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain sweep` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd sweep [--apply | --show <group>] [flags]`
  - An example call is `abcd sweep`.
  - What usually follows:
    - `abcd sweep --apply`, after the bare sweep, to clear what it listed as spent.
<!-- /generated -->
