# `/abcd:experiment` — Compare Models on a Repository's Own Work

`/abcd:experiment` is the front door of a model comparison: the same tasks from
this repository, done several times by each of a few models, scored by one check
(itd-2612141509467149, spc-2612160118357936). Reading a run back is anyone's.
Starting one is the person's own act, because a run spends their money and their
machine's time and runs code the models wrote. It is a person's verb, listed in
the checks group beside the lab verb, whose labs hold its runs
([`31-lab.md`](31-lab.md)).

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
| `report` | — | shipped |
| `resume` | — | shipped |

## The report

The report finds a run by its id in any of the repository's labs, or takes the
latest when no id is given, and writes nothing. A run's id opens with the moment
it started, so the latest is the run started last, whether an experiment or the
lab's own verbs started it. It prints the kind of check that decides whether each
task's tries passed, then the lab's own report of the run, unchanged: one set of
figures, wherever it is read. The kind is the lab's own report's: hidden tests
where the run's declaration gave the task some or a try holds a hidden tests'
result, the repository's own check where the declaration carries one for the task
([`31-lab.md`](31-lab.md)), and not recorded where the run has neither.

An id no lab holds, and a repository with no run, are refused with exit 2, and
the text given is not repeated. A run in a lab a gate holds halted is refused as
the lab's own report refuses it, with exit 1, and no earlier run is shown in its
place. Labs that cannot be read are counted, since a later run may stand in one.

## Starting is the person's act

The bare command refuses, with exit 2 and nothing started, in this order:

1. **An agent.** One of the agent hosts' session markers
   (`AgentSessionMarkers`), or a variable beginning `ABCD_STAGE_`, which a run's
   stage sets for the agent abcd launched, is in the environment. No program name
   is read, so a renamed build, a wrapper script and a `go run` are refused alike,
   before any question.
2. **No terminal** on standard input or standard output.
3. **No checkout.**
4. **No check to score by:** the configuration committed at HEAD does not set
   `experiment.check`, and no earlier run had hidden tests. The refusal names the
   setting. Only the committed file is read, as everything else that decides what
   a run may execute is.
5. **A check that cannot run:** `experiment.check` is set and is refused where a
   run would be prepared
   ([`../05-internals/03-configuration.md`](../05-internals/03-configuration.md)).
   It is refused here for the same reason and never read as no check, whatever an
   earlier run had.

Past those it asks the person, at that terminal.

## The questions

Each question is one screen, under a tree of the steps with the answers so far:
what to build, how to choose it, which work, which model reviews every try, which
models build it, how much each model thinks, how many times each, and how long a try
may run. The commit
checked out when the command was typed is the one the work is read at and every try
starts from; a repeat instead takes the commit and the hidden tests of the run it
repeats. Work that is not ready is not listed. Work the lab cannot take, and a
model that cannot have the part asked about, is drawn grey with the reason the lab
would give, and cannot be chosen.
Work is chosen in one of three ways. By hand: the person ticks it. At random: the
person ticks the sizes to draw from (a size with nothing ready cannot be ticked) and how
many, and the work drawn is shown as the work of the plan. Or by repeating an earlier
experiment of this repository: the list shows each, up to the newest forty, by its date and limit, d opens its
details (what it ran, each builder's results and the peaks of what was recorded of the
machine, or that none was), and the one chosen supplies the work, which is not asked
again, and the reviewer, which is asked only where it is no longer on offer or the run
had none; the builders, what to record, the tries, the limit and the thinking levels
are answers the person can still change. A model of the earlier run that is no longer available is named in red where its
step is asked, and a run that cannot be repeated is grey with the reason. A lab or run
that cannot be read is left out with a note and never stops the command.

The Thinking step has a row for each model that runs, the reviewer first. Left and right
change a row's level among those its route takes, a model with no such control says so and
is passed over, and the levels start at high for the reviewer and medium for a builder (on
for a model with a switch alone).

The reviewer is exactly one model, and the question opens on the usual one where it
can review. Where no model can, every row is grey with its reason, the question
says that the experiment runs without reviews and what would have to be set up,
and it is passed without an answer. The plan and the last screen say it again. It
is never a choice: where a model can review, an experiment without one is refused.

One model may be both the reviewer and a builder, by decision dcn-2612170042393857:
the intent gives a model a thinking level for each role and asks for no separation.
It is said wherever the person decides or reads a result, since a model's reading
of its own tries is weaker evidence than another's: in grey, on that model's row in
the Builders step, in a row of the plan under Start naming it, and on the end screen
beside the line for no reviews. One model reached by two routes counts as the same.

Two questions are asked only of local builders. With two or more, how they run: one
at a time is the only answer, and running them together is shown grey, since the lab
does not. With any, what to record of the machine meanwhile: every metric is read
once before it is offered, one that cannot be read is grey with the reason, and the
rest start ticked. Any number is an answer, none included. The plan says what is
recorded, and with no local builder it is the processor's load, the free memory and
the swap, which the plan calls load.

ESC goes back to the question before, and at the first one leaves. Every answer,
tick and cursor row is as the person left it, and only what rests on a changed
answer goes: building another kind of work drops the work it does not cover. An
answer that breaks a question's rule, such as no work or one model, draws the rule
in red above the question and loses nothing. In a narrow window a long value is
broken under its own row and never cut, and where there is no colour or no Unicode
the marks are plain text.

The last screen shows the plan: the tries, the most time they take, the cost (an estimate; the run stops at the spending cap), the
repository's own check with the fact that it runs each try's code as the person's
account and not in a sandbox, and that account. The lab is made, and the plan
checked in it, before the screen is drawn, so what is shown is what starts; a plan
that changed since, as when the person's configuration did, is refused. One key
starts it. Every other way out before the run is recorded clears the lab away: ESC
to the question before, an interrupt (exit 130), a termination, a closed terminal,
or a start refused after the yes (exit 2).

## The try limit

Where a metered builder's harness reports its cost only at a try's end, the Start
plan gains a `Try limit` row under `Cost` with the amount each of its tries stops
at, five times its price, read from the value the run enforces
(dcn-2612231237584852); the resume plan has it too. No builder of that kind, no
row.

## The check's first run

After the yes, where the repository's own check scores the tries, it is run once
on the frozen commit,
before anything is recorded, launched or paid (dcn-2612231231276096). It runs as
a try's check does, in a fresh copy with no installed packages, no `.git`, the
short list of environment variables and the same search path and time limit, so
it can take up to 30 minutes: the Start plan's `Check` row says so, and a line
says it while it runs. A pass
goes on with nothing said. A failure shows the status and the last screened
lines, or a line saying that all the check printed is withheld, says what the
copy lacks, and asks `Go on anyway? (y/N)`: Enter means no, and no run is
recorded. Where the frozen commit cannot be exported, the screen says that the
check could not run and that a try whose copy still holds what stops it will not
be scored, and asks the same. Where the question cannot be answered, or the check
cannot be run to an end, nothing is started. A pass does not show that a try can
pass. A resume does not run it again.

## The run

The run is recorded, then said to have started, with its id. Every try is then
launched with nothing more typed, each held to its time limit and the run to the
spending cap. The reviewer reads a task's tries once they are all in, and once the
last try of the run is, a grey line says that it is reading. When the last review
is in, the command says `Finished`, or `Failed` where at least one try never ran or
the run broke off, with the time taken and the line that reads the run back. It
exits 0 where the run came to its end, whatever its tries came to, which is the
report's to say; one that broke off, or whose findings cannot be read, exits 1.

An interrupt, a termination and a closed terminal each stop every runner with its
process group and keep the tries that had ended. The first two say how many, and
exit 130. Ctrl-Z does nothing while the tries run: the terminal's suspend key is
switched off for the run and put back after, since stopping the command would
leave the runners, the hidden tests and the local server running with nothing
watching their costs or their limits, so Ctrl-C is the one way to stop. The terminal's stop
signal (SIGTSTP) is not ignored, only its key is off; the key session still ignores
SIGTTIN, and what the run starts inherits that.

The last screen's time is the tries of the longest lane (the local ones, one
provider's, or every paid one where a paid builder's cost is known only at a try's
end) times the longest one may run, and leaves out the reviews,
each try's check (up to 30 minutes), a local model's server starting, and any wait at
the load gate or while a provider is out.

The end screen then gives each builder a row, from the lab's own records: the
tries passed of those that counted, coloured by whether all, some or none did; the
median time of a try; how many of the tries the reviewer read it found no defect
in; how many edited an existing test or a file the check rests on; and how many did
not run, were set aside by a rule of the run, or were not reviewed, which a try
a reviewer cannot be shown whole is ([`31-lab.md`](31-lab.md)). The reasons
stand under the row, those alike together, each masked as any text abcd did not
write is, and so do the reasons of the tries that failed. Where the check printed
something on a failed try, the folder that keeps it is named. Calls that ended
without saying what they cost are counted in one line with what they are counted
at. The spending cap is said once for the whole run and on no builder's row.
A line says so where the tries were too few to rank any two builders, where nothing
could be reviewed, where there was no reviewer, and where readings of the machine's
load were lost. The counts and the ranking are the report's, so the two agree. A
local builder's row ends with the peak of the graphics memory and the least memory
left while its own tries ran, or where neither was recorded, with two of the others;
a builder that ran elsewhere has none, since the load is not its own.

Last, the lab bundles the clone of each try that has its score and, where there is a
reviewer, whose task's review was drawn, and deletes it ([`31-lab.md`](31-lab.md)).
Every other try's clone stays whole, and so does every clone of a run that was
stopped. One that cannot be bundled is kept and named, and does not fail the run.

## Coming back

Coming back to a stopped run is for the person at a terminal only, as the
start is, and is refused wherever the start is. With no id it takes the one unfinished
run; where several are unfinished it lists them by id and starts nothing, and a run
that is finished, one no lab holds, and no run at all each say so.

It first shows the Start plan again, with what is left of the tries, the time and the
cost, what is left under the spending cap, counted from the spending records, the
tries that will be made again and the copies kept unscored, and waits for `y`. ESC,
Ctrl-C and the end of input start nothing. The plan is rebuilt from the run's records
and must give the digest first approved, which the run keeps: where it does not, the
refusal names what changed (a check, a route, a price, a cap or the commit) and
nothing runs. It is rebuilt again at the `y`, under the run's lock, so a change made
while the plan was on the screen is refused the same way. Where what is left under the
cap cannot cover one copy of any metered model that still has work left, the resume is
refused by name before the `y`, since every such try would be refused.

Before a copy is made, every process group the run recorded is proved gone, by its
leader's process id and the time that leader started, on the boot clock where the
platform records one and on the wall clock where it does not. A group is the run's only
where the two match: an id another program now holds is neither ended nor taken for the
run's, and where that cannot be told (an unreadable process table or record, or, where ages come from the boot
clock (Linux), a number that still leads a group of its own and misses the
wall-clock time is refused by name, never taken for another program's; on macOS such a miss means another program holds the
number, and a group is recorded with the boot session, so a reboot ends it) the resume is refused by name. Nothing is ever signalled. A
refusal after the `y` reads nothing, packs nothing and writes nothing: a group that
lives is named, exit 2, and a run held by another resume or launch is exit 3. A try
that finished is kept and never made again, and so is a try whose model finished and
was paid for and whose check did not reach an outcome: it is scored under the run's
lock the way a copy is handed back where that can run unattended, and a run counts as
unfinished while any such copy is unscored, so the resume is the way to score it (the
by-hand hand-back refuses a lab an experiment minted). Where no resume can score it
unattended its clone is kept, the try is counted as present and unscored, it does not
hold the run unfinished, and it is
named on the plan, the end screen and the refusal of a finished run. A try that was cut
short is made again in a fresh copy of its own and marked as made again in its record,
and what it spent before still counts against the cap; a clone a killed abcd left for
that copy is made again too. A copy packed away before the stop stays packed. Two
resumes, or a resume beside a running launch, never both run: the second is refused,
exit 3. The
run then goes on with its recorder and ends on the end screen the start ends on,
saying `Resumed` where the start says `Started`. The stopped line of a start that is
cut short names this command, with the run's id, and says what a call cut short
is counted at. Where a resume would be refused, over the spending cap or with
nothing left to do, it says why and names the report instead.

## Who may not start one

The shell guard refuses an agent the same act
([`17-guard.md`](17-guard.md)): the bare command and a return to a run, through
the registry as `abcd-experiment-start` and under other program names as
`abcd-experiment-start-any-program`, and a write below a run's records as
`lab-matrix-store-write`, since an experiment's runs are recorded where every lab
run is. The report is allowed, with any word after it. A help flag on the command
or on a return is refused with them; an agent reads the help through
the explain and help commands.

Both are a filter for a cooperating agent's mistakes and no more (adr-42). An
agent of the same account that clears the variables, or opens a pseudo-terminal
under a name the guard does not read, is not told apart by any check a process
can make.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd experiment`

Sub-verbs: `abcd experiment report`, `abcd experiment resume`.

Flags: none.

### `abcd experiment report`

Sub-verbs: none.

Flags: none.

### `abcd experiment resume`

Sub-verbs: none.

Flags: none.

<!-- surface-appendix:end -->
