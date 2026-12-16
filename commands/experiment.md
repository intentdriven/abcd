---
name: experiment
description: "Refuse whoever cannot start a model comparison, or read one back with report: Writes nothing; refuses an agent's session, no terminal and no check to score by."
argument-hint: "[report [<run-id>]]"
block: people
---

# `/abcd:experiment`

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain experiment`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

A model comparison: the same tasks from this repository, done several times by
each of a few models, so the person can see which ones pass. Reading one back is
yours to run; starting one is the person's.

## Read what a run found

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" experiment report             # the latest run
"${CLAUDE_PLUGIN_ROOT}/abcd" experiment report <run-id>    # one run, by its id
"${CLAUDE_PLUGIN_ROOT}/abcd" experiment report --json      # the same as JSON
```

It finds the run in whichever of this repository's labs recorded it and writes
nothing. The latest is the run started last, whatever started it. First comes
the kind of check that decides whether each task's tries passed: its hidden
tests, the repository's own check (`experiment.check`), or `not recorded` where
the run names neither and holds no result of any. The repository's own check
shows that nothing broke, not that the item was delivered. Then comes the
lab's own report, the one `abcd lab matrix report` prints, with its limitations.
In the JSON, `checks` holds a `task` and a `check` for each task, `run` the lab's
report, `latest` whether no run was named, and `unread_labs` how many labs could
not be read, where a later run may stand.

A try that edited a test, or something the repository's own check rests on, is
counted and flagged: the report names it and its files under its builder's rate,
and in the JSON `run.flagged` lists it. Name those tries with the rate.

Relay the limitations with any figure you quote: a pass rate from few tries has a
wide interval, and the report says when it cannot rank two models.

## Starting one is the person's act

**Never start an experiment for the person.** A run spends their money and their
machine's time, and it runs code the models wrote. Tell them what you would
compare and why, and let them type `abcd experiment` in their own terminal.

The command refuses, with exit 2 and nothing started:

- an agent: an agent host's session marker, or a variable a run's stage sets
  (`ABCD_STAGE_`), is in the environment. It reads no program name, so a wrapper
  script or a renamed copy is refused alike;
- a call with no terminal on standard input or output;
- a call outside a git checkout;
- a repository with no check to score by: no `experiment.check` in the
  `.abcd/config.json` committed at HEAD, and no earlier run that had hidden
  tests;
- an `experiment.check` that is set and cannot run, whatever an earlier run had:
  it is not a list of words, is empty, or names a program this machine or the
  commit does not hold. The message gives the reason.

Past those it starts nothing in this version, and says so with exit 2.

The shell guard also refuses an agent the bare command and a return to a run
(`abcd-experiment-start`, and `abcd-experiment-start-any-program` under other
program names), and any write below a run's records
(`lab-matrix-store-write`). The report is allowed. A help flag on either is
refused too: read the help with `abcd explain experiment` or
`abcd help experiment`.

These checks catch a cooperating agent's mistake and are no more than that. They
prove nothing about who typed the line, and an agent that clears the variables
and opens a terminal of its own is not told apart.

## Exit codes

`abcd experiment report`: 0, 1 when the run's lab is held halted by a gate or its
records cannot be read, or 2 when this repository's labs hold no such run, or
none at all, and outside a checkout. A halted lab's run is never passed over for
an earlier one. `abcd experiment`: 2 on a refusal, or 1 when the repository's
configuration cannot be read.

**Binary resolution.** Run `"${CLAUDE_PLUGIN_ROOT}/abcd"` — a plugin install
provisions the binary into the plugin root, so this is the rung that fires for a
plugin user. If that path does not exist, try `abcd` on `PATH`; if that fails
too, you are in a source checkout of this repo, where — and only there —
`go run ./cmd/abcd` works, the published payload carrying no `cmd/`. To put a
binary on `PATH`, run `ahoy install` through whichever rung just resolved:
`"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install`, `abcd ahoy install`, or
`go run ./cmd/abcd ahoy install` in a source checkout.

<!-- generated: command-facts -->
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain experiment` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd experiment [flags]`
  - An example call is `abcd experiment`.
  - What usually follows:
    - `abcd experiment report`, to read what the latest run found.
- `abcd experiment report [<run-id>] [flags]`
  - An example call is `abcd experiment report mx-260901000000-0a1b`.
  - What usually follows:
    - `abcd lab --list`, to see the labs this repository's runs are recorded in.
<!-- /generated -->
