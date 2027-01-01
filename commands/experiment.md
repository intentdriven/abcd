---
name: experiment
description: "Start a model comparison on a typed y, or read one with report: Writes a lab and its results; refuses an agent's session, no terminal and no check to score by."
argument-hint: "[report [<run-id>] | resume [<run-id>]]"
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

## Coming back to a stopped run is the person's act

`abcd experiment resume [<run-id>]` goes on with a run that was stopped: by Ctrl-C,
a closed window, or abcd ended outright. It is the person's own act, as the start
is: **never run it for them.** Where a stopped run's end screen says
`abcd experiment resume <run-id>`, relay that line and let them type it.

It refuses, with exit 2 and nothing started, wherever the start does (an agent's
session, no terminal, outside a checkout), and for a run that is finished, one this
repository's labs do not hold, and no run at all. With no id it takes the one
unfinished run; where several are, it lists them by id and starts nothing. It shows
the plan again with what is left of the tries, the time, the cost and the spending
cap (counted from the spending records), and only `y` starts anything; ESC, Ctrl-C and the end of input start nothing. The plan is rebuilt
from the run and must give the digest the person first said yes to: a changed check,
route, price, cap or commit is named and the run is not resumed; it is rebuilt again
at the `y`, under the run's lock, so a change made while the plan was shown is
refused the same way. Where what is left under the cap cannot cover one copy of any
metered model that still has work left, it is refused by name before the `y`. Before
a copy is made, every process group the run recorded is proved gone by its leader
and the time that leader started (on the boot clock where the platform records one);
one that lives is named, exit 2, and nothing is made, and a recorded number another
program holds is neither ended nor taken for the run's. Where process ages come from
the boot clock (Linux), a number that still leads a group of its own and misses the
wall-clock time is refused by name, never taken for another program's; on macOS such
a miss means another program holds the number, and a group is recorded with the boot
session, so a reboot ends it. A refusal after the `y` reads, packs and writes nothing. A try that
finished is kept as it is. A try whose model finished and was paid for and whose
check did not reach an outcome is never made again: the resume scores it where that
can run unattended, and a run with such a copy still unscored is unfinished, so
`abcd experiment resume <run>` is how it is scored (the by-hand `abcd lab matrix copy`
refuses a lab an experiment minted). Otherwise no resume can score it: it keeps the
clone, counts the try as present and unscored, does not hold the run unfinished, and
names it on the plan, the end screen and the refusal of a finished run. A try that was cut
short is made again in a fresh copy and marked as made again, and what it already
spent still counts against the cap.
A second resume, or one beside a running launch, is refused with exit 3. It ends on
the same end screen as the start, and Ctrl-C stops it as the start is stopped, exit
130.

## Starting one is the person's act

**Never start an experiment for the person.** A run spends their money and their
machine's time, and it runs code the models wrote. Tell them what you would
compare and why, and let them type `abcd experiment` in their own terminal.

An experiment's agents follow `runner.sandbox.off` in the person's own
`~/.abcd.noindex/config.json`. `false` asks for a fence, which abcd cannot give
yet, so no model is one it can start and nothing is run. `true` runs them
unfenced, and the run says so once, on stderr, as it starts. The switch is the
person's own setting, never one to write for them.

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
  it is not a list of words, is empty, names a program this machine or the
  commit does not hold, or names one found only in a virtual environment's `bin`
  folder or inside the checkout, where it would test the project installed there
  and not the try (name `uv run pytest`, or a committed script that builds its
  own environment). The message gives the reason.

Past those it asks the person, one screen at a time: what to build, which intents
(by hand, drawn at random from the sizes ticked, or repeating an earlier experiment of
this repository, whose details d shows), which model reviews every try, which models
build each, how much each model thinks, how many tries, and how long each may run. With a local model among the builders it also asks what to record
of the machine while it runs, and with two or more, how they take turns. Where no model
can review on this machine, the reviewer's step says so and what to set up, and the
experiment runs without reviews. One model may be both the reviewer and a builder:
that stays allowed, and the Builders step, the last screen and the end screen say
so, since a model's reading of its own tries is weaker evidence than another's.

The last screen shows how many tries that comes to, the most time they take (not counting
each try's check, a local model's server starting, or any wait at the load gate or
while a provider is out), what they cost (an estimate: the run stops at the spending
cap), which account they run as and the repository's own check, which runs each
try's code as the person and not in a sandbox. Only `y` there starts anything. ESC
goes back to the question before, with every answer kept, and at the first one
leaves. Ctrl-C leaves at any. The lab made for the last screen is cleared away on
every way out of it.

A model or an item that cannot be chosen is grey, with the reason beside it. The
tries start from the commit that was checked out when the command was typed; a
repeat's start from the commit of the run it repeats, with that run's hidden
tests where it had any.

After the `y`, where the repository's own check scores the tries, it is run once
on that commit, before any model is asked and anything is paid. It can take up to 30 minutes. It runs as a
try's check does, in a fresh copy with no installed packages, no `.git`, only a
short list of environment variables, and a search path without the checkout's own
folders or any virtual environment's `bin`. Where it fails, its last lines are shown, or a line saying
that all it printed is withheld, and abcd asks `Go on anyway? (y/N)`: Enter means no, and nothing is
spent. Where the commit cannot be copied for it, as with a committed absolute link, abcd says that the
check could not run and that a try whose copy still holds that will not be scored, and asks the same. Where the question
cannot be answered, nothing is started. A pass there does not show that a try can
pass: a try may add what needs a package its copy lacks. An editable install
reached another way, such as in the system's Python, still tests the checkout.

A try's check and its review leave out what the frozen commit's ignore rules name
and the commit does not hold, such as the packages a model installed, so a check
installs what it needs itself. A link is carried only where it is relative and
stays inside the copy. Any other link the commit does not hold is left out and
named on the try; one put where the commit holds a file leaves the try unscored.
The pack holds the installed files too.

A reviewer reads a try only where it can be shown every file the try changed outside the `.abcd`
folder at the project's root: Go, Markdown, JSON, YAML and TOML files, `go.sum`, `go.mod` and
`Makefile`, each up to 1 MiB and in no folder named `agents` or `evals`. Any other try stands under
not reviewed, naming the first file left out.

A try or a review on a harness that reports its cost only at its end is handed
five times its declared price as its own limit, never more than what is left of
the spending cap, and holds that until it ends. The last screen shows the amount
each such paid try stops at, in its `Try limit` row. One that ends without saying
what it cost (its time limit, Ctrl-C, or killed) is counted at all it was handed,
which the end and stop screens say with the amount. The one exception: a call
ended at its time limit while its provider was down, before its model did
anything, counts as nothing. A try stopped at its own limit was tried and did not
pass; one stopped because less than that was left of the cap did not run.

Once the check has passed, or the person has said to go on, the run needs nothing
more typed, and waits for the last review as it does for
the last try. It ends with the run's id, the time taken, a row for each model that
built, and the line that reads the run back. `Failed` there means that at least one
try never ran, or that the run broke off; a try that ran and did not pass is a
result, not a failure. Ctrl-C while it runs stops every runner and keeps the
finished tries, says how many are kept and the command that comes back to the run, and
draws no rows. Where a resume would be refused, over the spending cap or with
nothing left to do, it says why and names `abcd experiment report` instead.
Ctrl-Z does nothing while it runs.

A row says
how many tries passed of those that counted, the median minutes a try took, in how
many of those the reviewer read it found no defect, and how many edited an existing
test, edited a file the check rests on, did not run, were set aside or were not
reviewed. Under it stand the reason for each try that did not run, was set aside,
was not reviewed or failed, and the names of the files edited. Where the check printed something on a
failed try, the screen names the folder that keeps it.
Below the rows it says where there were too few tries to rank the models
and where the spending cap was reached. A local model's row also gives the peak of
the memory it filled and the least that was left beside it.

Each try works in a copy of the project of its own. When the run has ended, the copy
of every try that has its result, once its task's review has been asked for, is packed
into one file and deleted:
`~/.abcd.noindex/matrix/<root-commit>/<run-id>/bundles/copy_<hex>.tar.gz`, which
`tar -xzf` unpacks. It holds the files as the try left them, without the git history.
Which file is which try is in the run's records, under the lab's
`state/matrix/<run-id>/bundles/<task>/<builder>/<n>.json`. A try whose review did not
come is packed too, and its files are in the pack. A try that did not run or
was set aside keeps its copy whole beside `bundles/`, and so does every try of a
run that was stopped; so does one that could not be packed, which a line names, such as one holding a
link a pack cannot carry, as a virtual environment's do. Ctrl-C
while the copies are packed stops there too: what was packed stays packed, the copy
being packed and the rest stay whole, and the run ends stopped.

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
an earlier one. `abcd experiment`: 0 when the run ended, whatever its tries came
to, and when the person left with ESC; 130 on Ctrl-C, before the run or during it;
2 on a refusal, with nothing started; 1 when the repository's configuration cannot
be read, or when a recorded run could not be carried through.
`abcd experiment resume`: the same, and 3 when another resume or a launch holds the run.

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
- `abcd experiment resume [<run-id>] [flags]`
  - An example call is `abcd experiment resume mx-260901000000-0a1b`.
  - What usually follows:
    - `abcd experiment report <run-id>`, to read what the resumed run found once it ends, by the id the resume named.
<!-- /generated -->
