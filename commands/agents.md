---
name: agents
description: "List the agents abcd started for this session and add them up: Writes nothing; refuses when launches are on record and no session or scope says whose."
argument-hint: "[--run <id> | --session <id> | --all | held --session-dir <dir> [--after <duration>] [--watch [--poll <duration>] [--skip <id>]]]"
block: people
---

# `/abcd:agents`

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain agents`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

List the agents abcd started and add them up, from the launch ledger on this
computer (`~/.abcd.noindex/agents/`). The verb reads only: it writes nothing and
changes no entry.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" agents --json              # this session's launches
"${CLAUDE_PLUGIN_ROOT}/abcd" agents --run <id> --json   # one run's, whoever drove it
"${CLAUDE_PLUGIN_ROOT}/abcd" agents --session <id> --json
"${CLAUDE_PLUGIN_ROOT}/abcd" agents --all --json
```

Bare, it lists the session the command runs under: the one the host exports, or
one whose host process the command descends from. The plain form totals the
launches by how they ended, with the spend per key, the estimate, the tokens and
the API time; `--list` shows one row per launch. With nothing on record it shows
`0 launches`, under a session or not, and `--json` gives the same listing with
nothing in it. Under neither session, as in a plain terminal, with launches on
record, it refuses (exit 2) and names the flags, since it cannot say whose to list.
Two scopes at once are refused the same way.

## A sub-agent waiting on a person: `agents held`

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" agents held --session-dir <dir> --json
"${CLAUDE_PLUGIN_ROOT}/abcd" agents held --session-dir <dir> --watch   # run it in the background
```

A sub-agent's tool call that the host holds for a person to confirm stops that
sub-agent, and its lane, until someone answers; in a session nobody is watching,
nothing else says so. `agents held` reads the transcripts in `<dir>/subagents/` and
names each foreground shell call, edit, write or notebook edit with no result for
longer than `--after` (default 12m, at least 11m). The host runs a foreground shell
call for at most 10 minutes by default before it writes the result, and a file edit
takes seconds, so one past that never started: it can only be waiting on a person.
The floor follows the host's default shell limit; on a machine that raises that
limit, raise `--after` to match. A call queued behind another of the same turn,
whatever tool that one is, starts when that one ends. Each hold gives the agent's
transcript, the call's `tool_use` id, how long it has waited, when it started and
the command or file, clipped and made terminal-safe; in the id, every character
but letters, digits and `_ . : -` is shown as `_`. A shell call run in the
background, the agent tool and a server's tools can legitimately run long, so they
are never held.

A stall behind one of those tools is silent. If a server tool, a web fetch or a
read outside the workspace is itself waiting on a person, `agents held` reports
nothing for that agent, and a call queued behind it is not reported either. Every
hold on record was a shell call, and reporting the tools that can run long would
wake a watch on agents that are still working.

`<dir>` is the host session's transcript path with `.jsonl` taken off. abcd cannot
learn it from inside the session, so a call without `--session-dir` is refused
(exit 2) rather than guessed. Each transcript is read from its last 64 MiB (named
when capped). One untouched for a day is still read: a sub-agent held on a person
writes nothing, so its transcript ages while the hold lasts. The read starts from
its last 64 KiB and reaches further back, up to the same 64 MiB, until it holds
the start of the turn its first unanswered call belongs to, since a held write
carries its whole content on one line and can be longer than that. When every
call it holds is answered, it reaches back until it holds the end of a turn,
since the host runs a turn's read-only shell calls side by side and a later one
can be answered while an earlier one is held. A line that
does not decode is passed over, at most 50 holds are listed and
the rest counted, and no link is followed.

With `--watch` it reads again every `--poll` (default 2m, at least 30s) and exits on
the first hold not skipped. Start it in the background from the session that
dispatches sub-agents, and when it wakes you, stop the held agent or answer it:
abcd signals no agent. To re-arm the watch past the calls it reported, pass each
one's id to `--skip` as it was printed, repeated; otherwise it fires again at once on a call still
held. Exit 0 when nothing is held, 1 when a call is held, 2 on a refusal.

`abcd drain --drive` needs no watch: its lanes run the host in print mode, where a
permission question is answered by abcd's guard or refused, never held for a
person.

## What an entry says

One launch per entry: the session or run that asked for it, the role and the
work, the runner, the billing route, the model that answered, the tokens by kind,
the cost, the API time, the wall time and how it ended. A field the harness did
not report is absent, never a guess.

The outcome is `running`, `finished`, `failed` (with its reason), `stopped` (killed
at its time bound or with its step, carrying what its transcript shows it spent),
`handed-to-host` (a placeholder with no figures, since the host counts its own
agent) or `lost`, which a reader judges: an entry marked running whose process is
gone.

## Reading the totals

- **Money is counted for a named key alone.** `spend_usd_by_key` sums the launches
  billed to each key. A launch whose stream shows a subscription's rate-limit
  windows, and one abcd can place in neither, is summed in `estimate_usd`, which is
  the estimated cost of work abcd did not bill to a key it named. It may still be
  billed; say so when you relay it.
- **An estimate is not free.** A launch abcd can place in neither route may have
  used a key abcd did not hand over. Where usage credits are switched on in the
  provider's account (Settings > Usage), work the plan does not cover, such as work
  past its limit, is billed to them; switch them off or cap them there, or ask
  whoever manages the account, before an unattended drive. abcd does not yet read
  whether a launch used them.
- **Every cost is the harness's own estimate** at its price table, and the
  provider's invoice is the final figure; `cost_note` says this and goes with any
  figure you relay.
- **A token total states its basis.** `tokens` counts every count the harness
  reports (`token_basis`), almost all of which are usually cache reads.
- `repeats` names every await two or more launches ran for: the first place a role
  paid for twice shows. Name it to the person.
- `unreadable` names each file the reader could not take as an entry, and `newer`
  each entry a later abcd wrote, read as far as this one can. Relay both: a total
  that passes over an entry is not the whole figure.
- `liveness_unread` says the process table could not be read, so a running entry
  stands as written.

## The store

One file per launch, each holding one line of JSON, written by the process that
launched and replaced when the launch ends. It lives under abcd's home on the
machine that launched, so removing a worktree or a checkout deletes no entry, and
another machine keeps a ledger of its own.

The next launch prunes the oldest whole files past 30 days and 20,000 entries,
and never one inside 32 days, the longest calendar month a key's budget counts
plus a day; the shipped 30 days therefore holds 32. `ledger.retention_days` and
`ledger.retention_count` in `~/.abcd.noindex/config.json` set either figure, up to
36,500 days and 1,000,000 entries, and a days figure below the floor is read as the
floor and named as such. Each launch prunes the whole store by the figures it read,
so only those keys bind every launch. The same keys in a repository's
`.abcd/config.json` hold for launches started from that repository alone, and only
where they are longer, a shorter figure being named and ignored: a launch from
another repository still prunes by its own, so to keep entries longer everywhere,
set the figure in `~/.abcd.noindex/config.json`.

An entry that cannot be written refuses the launch, naming the store: no launch
escapes the record.

**Binary resolution.** Run `"${CLAUDE_PLUGIN_ROOT}/abcd"` — a plugin install
provisions the binary into the plugin root, so this is the rung that fires for a
plugin user. If that path does not exist, try `abcd` on `PATH`; if that fails
too, you are in a source checkout of this repo, where — and only there —
`go run ./cmd/abcd` works, the published payload carrying no `cmd/`. To put a
binary on `PATH`, run `ahoy install` through whichever rung just resolved:
`"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install`, `abcd ahoy install`, or
`go run ./cmd/abcd ahoy install` in a source checkout.

<!-- generated: command-facts -->
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain agents` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd agents [flags]`
  - An example call is `abcd agents --all`.
  - What usually follows:
    - `abcd implement status`, to see the lanes those agents are working.
- `abcd agents held [flags]`
  - An example call is `abcd agents held --session-dir /work/example-session --watch`.
  - Nothing usually follows: a held call is stopped or answered in the host session that started its agent; abcd cannot signal it.
<!-- /generated -->
