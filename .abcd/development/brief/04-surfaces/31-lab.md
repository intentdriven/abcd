# `/abcd:lab` — Run a Lab

`/abcd:lab` mechanises the lab conventions three hand-run experiments proved
(itd-2609212137128014, spc-2609212141418943). A lab is a throwaway world pinned
at one commit of a repository, run to answer one question. Its evidence lives at
the operator level, its knowledge enters the record only through capture, and
nothing any lab verb does writes into the repository it studies. The procedure
the verb encodes is the discipline record
[itd-2609251624540864](../../intents/disciplines/itd-2609251624540864-a-lab-runs-one-procedure-from-intention.md).

## Sub-verbs

> _Machine-checked (`surface_coverage`, spc-27): each row records the verb's
> adr-40 bucket (`lint` / `review` / `audit` / `gate`, or `—` for a
> non-assessment verb) and its existence (`shipped` / `staged`). The existence
> fact is verified against the committed command-tree snapshot in both
> directions. The bucket cell is checked for membership of the closed adr-40
> vocabulary only._

| Verb | Bucket | Status |
|---|---|---|
| `mint` | — | shipped |
| `preflight` | gate | shipped |
| `record` | — | shipped |
| `sweep` | gate | shipped |
| `harvest` | — | shipped |
| `matrix` | — | shipped |
| `matrix copy` | — | shipped |
| `matrix review` | — | shipped |
| `matrix judge` | — | shipped |
| `matrix report` | — | shipped |
| `matrix rerun` | — | shipped |
| `matrix launch` | — | shipped |

## A model matrix run

A model matrix run in a lab begins with its plan (itd-2610161733316518,
spc-2610161949559050 step 2): the copies each cell makes, the expected cost by source against the spending cap, the load
cap below the machine's cores, the time and the judges each task needs. It is
built from the declaration and the machine's configuration alone: no network
call, no price fetched (a cost is reckoned only from a cell's declared
`cost_per_copy`), and nothing written. Its digest names exactly that plan.
Approving that digest records the run once the person has seen the plan and said
yes to it; the plan is built again and must carry the same digest. The spending
cap comes from the declaration's `spend_cap` or the machine's
`matrix.spend_cap`, never from the repository's configuration. A refusal
exits 2 with nothing written; a halted lab exits 1.

A pilot is three to five copies a cell. A declaration of one or two says so
itself, as a quick look (`repeats.quick_look`): the run makes those copies and
no more, and takes no smallest difference, so it is never sized and none of its
comparisons is ranked. A declaration may also carry what an experiment asked
the person beyond the matrix (its `experiment` block, itd-2612141509467149: each
copy's time limit, the metrics to record and each cell's thinking level). The
digest covers the block. A thinking level is also on its cell in the plan, and
in what the cell's harness is started with, a builder's and a reviewer's of one
model each at its own. One the cell's route cannot pass is refused as the plan
is made, and one that a setting of the person's outranks before the run is
recorded. A cell with none chosen starts as its route does by itself. Only the
experiment itself, in the lab it minted for its own run, starts such a
declaration; every verb a person drives a lab with refuses it, since nothing in
their launch acts on it. The experiment's own launch ends each copy at the limit
and no other, and records the metrics.

A consented run hands off every pilot copy (spc-2610161949559050 step 8): each
copy's clone of the frozen commit is made under a random alias in the clone
store outside every checkout, the record of which alias is which copy is kept
in the run's state in the lab, and a clone bound for a provider passes the
launch bundle's secret scan first, over its checked-out tree and the frozen
commit's own message, author and committer, a hit refusing the cell. Each hand-off
carries the brief the copy is made from, which names no task id, cell, route,
model or path on this machine. A host cell's copy is the host's to make in its clone and hand back
with a receipt and its transcript. Where its task names hidden tests, the
score is abcd's, not the host's word: abcd placed the tests outside every
clone as the run started and runs them itself as it takes the copy back,
refusing a score the host hands it. Otherwise a made code copy carries its
hidden tests' result as the host ran them, and its trial says abcd neither
placed nor ran them. Either way the trial marks the model served, the harness
version and the times as the host's own word, and says it carries no call
receipts. A writing
copy's document is kept only once its trial passes the secret screen, so a
hand-back the screen refuses can be made again. A runner cell's copy waits for
its launch, and the cell's runner makes the copy in its clone from the same
blind brief (dcn-2611251746554510); the host never stands in for its runner,
since its answer would measure the wrong model. A copy handed back is checked for compliance under one overall deadline
before its trial is written, a check copy's findings are recorded and its trial
written before its clone is deleted, and every trial, review request and
judging packet passes the secret screen. The report accounts for every copy
handed off that holds no trial: one the host never handed back, one waiting for
its runner, one launched and not yet written, a refused cell's, and one the
run's start never reached are each shown and kept out of every rate. A review
or a judging is drawn once, so it waits until every copy of its task handed to
the host is back and every one launched is written. A code task's
copies are then reviewed through blinded requests, each assembled from the
frozen tree and the copy's clone read as data under an opaque label, whose
answers are scored before they are recorded. A copy that changed a file outside
the `.abcd` folder at the tree's root that a request does not carry is handed to
no reviewer, and one that changed nothing a request carries is too; each is
named with why, since a verdict on part of a change is none on the change. A
file left as the frozen commit holds it is no change, whatever its size, and
neither are line endings a checkout rewrote because the commit's attributes ask
for it; line endings changed by the copy's own git settings are a change.
What the frozen commit's ignore
rules name and the commit does not hold is no part of the change a reviewer is
shown; for a copy hidden tests score, the report counts those paths. A writing
task's judging packet is
drawn from its made copies with every mention of where a copy ran, its alias,
every task, cell, route and model and every maker withheld, however it is
spelt (split by invisible characters or by separators between its letters, in
look-alike letters, or with its version after it), and a judging session's
verdict file is recorded against it. A check copy's quote of the frozen
material is located in the material as written and shown with every model and
maker withheld, and its finding is keyed on the line as located, so two lines
that differ only in the model they name are never matched as one finding. A
check copy's own words are scrubbed before they are made one line, so a name
broken across lines is withheld from them too.

A runner cell's copies are launched in the foreground, in lanes
(spc-2612160118357936 step 2): one lane for all local models, so one local copy
at a time uses the machine, and beside it one for each remote provider. A lane
makes its copies one after another, and the concurrency the run declares bounds
the remote lanes together. The limit an experiment chose for each copy ends
that copy alone, as tried and not passed; a run launched by hand keeps its
runners' limits. Each
copy's runner is started directly in its clone in the runners' cell mode, on
the same blind brief a host cell's copy is made from, so within a task the
cells differ only by model and harness. An opencode copy is started without the
task tool, which starts a sub-agent whose spending opencode's run mode prints
nowhere (iss-2612222330295177), and names the agent it works as, the person's
`default_agent` or the build agent, so their denials for it hold; one whose
agent still has that tool under the configuration abcd writes is not started,
and a stream that shows its call all the same ends a capped copy and says its
cost is a floor. The harness joins a process group abcd's
own supervisor leads (spc-2612160118357936 step 4), which ends the group whole
once abcd is gone, killed outright included, and once the longest the load gate
lets the copy run has passed, never at its limit, so a copy that waited there is
not cut short; a judge's harness, a copy's hidden tests and a local model's
server are held the same way. The run's records name each group's leader, and
when it started, while it lives. A process that leaves its group is out of every
such end's reach: the known limit, named in the copy's reason where the process
still holds the copy's output. Nothing stands in for the runner: one
that fails, refuses or answers unparsably is the cell's failure, never handed
to the host, and a provider down before the copy began is tried again on the
same pin. A copy something apart from its model refused or ended did not run
(iss-2612160134060530): it is recorded as not started with its reason, however
far its model had got, and is never scored, checked, reviewed or used as a
seed. Those reasons are a program missing or a launch abcd did not start, a
login or key refused, a route refusing it at a spending cap, the run's own cap
reached while it ran, a provider down,
and a harness that refused one of the two things abcd told the model to do,
reading its brief or writing its receipt, and ended the session there. That is
read from the refused call's own path, compared as the model wrote it, and
counts only where no other call of the session reached it and, as the launch
ends, the brief is still the file abcd wrote and the receipt is absent or a
file: a link or another file put in either's place is the model's own. Every other refusal
is the model's: a folder, the one its brief sits in among them, a sibling of
the receipt, a link to it, a path in the model's text, and any shell call,
whatever folder it started in, since what its command reaches is the model's
choice. So are a time limit reached, which leaves its cell ranked, and a copy
that changed nothing. What a harness
reported of a copy's tokens and cost is kept on its record, whether the copy
failed or did not run, and one ended or cut off in a step no one reports says its
cost is a floor. What a copy that did not run had spent is held against the spending cap,
which counts what the harness reports, so a run's key should carry a limit set
at the provider too. A copy that ended so once its model had begun might have
gone either way, so the report draws its cell unranked on that task until the
copy is made again, by a re-run or a new experiment, and says which copies and
why; its rates stand over the copies that count. A copy the run's own cap ended
had begun where its harness showed the model at work, a step not yet finished
included. A run
recorded before the two were told apart is read as it was scored, since its
records do not say whose failure one was. Before its runner starts, a
cell's route and pin are read again and held to the ones the person consented
to, a provider-bound clone passes the secret scan again, and a metered copy
waits while the spending cap's remainder, less what the copies in flight hold,
does not cover its declared cost.

An experiment's run records what the machine was doing beside its copies
(spc-2612160118357936 step 16), every 15 seconds from its first copy to its last:
the metrics the person ticked where a builder is local, and the processor's
load, the free memory and the swap where none is. Each reading is a record of
its own with the copies running at it; one that cannot be taken is kept as
missing with its reason, never as a zero, and never ends the run. The launch
answers the peaks of the run and of each builder's own copies, free memory's as
its lowest. A run launched by hand records none.

Each metric is tried once before a person may tick it (step 17), and one this
machine does not give, or gives only to an administrator, carries its reason
and is refused where it is ticked all the same; abcd never asks for that right.
On macOS the graphics chip and the power come from `ioreg`, the model server's
memory from `footprint` for whatever listens at the server's address, looked
for at every reading, so a server started again is found again; the power is
the machine's own, renewed once a minute, and a reading carries when it was
measured. The speed is what the server says it wrote between two readings:
llama-server tells it, asked without a key, once its metrics page is switched on,
and oMLX tells it on its status page, which takes the server's key, the one the
route already holds, sent to this machine's own address alone and never
followed to another. Where a server gives neither, the row says its speed is not
available and what would fix it. No other server abcd knows tells it. On Linux the chip, the server's memory and the
power have no reader, and say so. The tools run in one group abcd's supervisor
leads, on the run's records as the others are, and end with the launch.

The spending is added up while the copies run (spc-2612160118357936 step 5), and
every metered copy in flight is ended once it reaches the cap; nothing metered
starts after that, and the local lane goes on. Such a copy did not run, its
spend kept. A harness that reports each step's cost (opencode) is followed step
by step. One that reports its cost only at its end (claude) is handed five times its
declared cost as its own limit, never more than what is left of the cap and all
that is left where none is declared, and holds that until it ends; one already at
work is ended once it spends past its own declared cost into what is held. A call
that stops at its own limit has not reached the run's cap: such a copy was tried
and did not pass, as one that reached its time limit, and it stays in its cell's
rate. A cost that is not known is never
counted as nothing: steps that report tokens at a cost of zero count at the
cell's declared cost, once a copy, and where none is declared leave the spending
unknown, as below; a step that cannot be read ends its copy; a copy cut off
counts at its declared cost at least; and an end with no cost, on a harness that
reports there, counts at all the copy held. So a claude copy stopped at its time
limit counts as all it was handed (dcn-2612231237584852), unless its provider was
down before its model did anything, when it counts as nothing. The step or the response that
crosses the cap is paid for before it is reported, so a run can pass its cap by
that much. Each copy's hold,
and then what it is counted at, is written to the run's records, so the next
launch counts the same, after one killed outright too. An experiment's plan
refuses a metered cell that names no cost per copy; a run planned by hand may
leave it out, and there a model with no price whose harness reports no cost stops
every later metered copy.

The brief and the copy's answer sit in
a third store, outside the clone, the clone store and the lab's state, one
folder per copy under its alias, and a copy whose transcript names another
copy's folder there read outside its copy, by its absolute path or by a climb
from the copy's own folder. A climb is read as the shell reads it, quoted
parts and escaped characters literal, and a backtick that closes a code span
ends the path it follows. A path pattern, as the shell expands it,
that matches outside the copy is a read outside where no folder of the clone is
deep enough for its climb to stay inside it, or where it names another copy's
folder as written; otherwise it leaves the copy unexamined, since the scan
cannot tell the folder the pattern ran in, so an honest copy that listed a
parent folder of its clone is set apart from the rates, never counted as
blinded, with one that read its sibling. A folder the check cannot list is not
one that holds nothing: a pattern that meets one leaves the copy unexamined,
short of the run's own folders for a copy its launch ran while it held them
closed. A substitution or an extended pattern is judged by its literal prefix,
kept where that matches nothing outside the copy and never kept where it does,
and a chmod or chflags of a climb is judged by what the climb reaches, as any
climb is, a climb that reaches outside the copy leaving it unexamined where
the copy may have run in a folder of its clone. No transcript scan sees every
read, and a bare climb that recurses (grep -r . ..) is kept by it: while a
launch's copies run, the run's folders in the hand-off store and the clone
store are closed to listing, their owner keeping only the right to pass
through and make entries, so a copy that keeps their modes cannot find its
siblings' folders by listing, though the same account can change them, and
one that names a sibling's folder as written reads broken. Their modes are
given back however the launch ends; a launch killed outright gives none back,
and the next launch of the run, or a hand-back that finds no launch at work,
gives them back before it reads anything. A host's copy runs whenever the host
makes it, with the run's folders open unless a launch is at work.
A pattern is matched when the copy is judged, so a sibling check copy's deleted
clone is not seen; answers in the hand-off store are. A copy is launched once, and a run by one launch at
a time, which holds the run's lock; a second is refused while it runs. Each
runner is one process group, killed whole when the launch is stopped,
terminated or hung up; a stop is the run's error, never the copy's score, and a
copy it cut short is not launched again. A launch killed outright leaves no end
to its copies' launches, and once its lock is free they read as interrupted, so
no review or judging waits for them. A made copy passes the same compliance check and secret screen as a host
copy's hand-back, its served side the runner's own receipt rather than the
host's word. A made code copy whose task names hidden tests is scored by
abcd's own run of them as its launch ends, and one whose run reaches no
outcome waits to be handed back and run again; a made code copy of a task
naming none waits for its hidden tests' result from the host. Runner
launches are proven against a fake runner only so far, and the report says so
among its limitations.

A code task's repeats past the pilot are sized from the pilot
(spc-2610161949559050 step 13, decision 8). Once every copy of the task handed
off holds its trial, the hand-back or the launch that wrote the last of them
sizes it: each builder cell is handed off the copies the power estimate asks of
it, the most any pair it is in needs at that pair's pooled pass rate to detect
the declared smallest difference, so the report's comparisons can be ranked.
No cell is sized past the most the person consented to, and a metered cell is
handed off only the copies the spending cap's remainder covers at its declared
cost per copy, after what the run has spent and holds for copies in flight,
the metered cells taking a copy each in turn so they stay level. Each cell
held short says what held it. A sizing is recorded once, before its copies are
handed off, so one cut short hands off the rest when asked again and never
sizes twice; every launch asks again, with nothing to launch too, and a sizing
recorded before is resumed ahead of any fresh one, so the remainder it holds
is not handed out twice. A sizing reads the trials again before it lets go and
sizes a pilot that ended meanwhile. A task that declares no smallest
difference, or whose review was drawn from the pilot already, stays at the
pilot, and a review is not drawn while a sizing hands copies off.

Reviewer recall is measured on seeded-defect copies too (spc-2610161949559050
step 13, acceptance criterion 14). Where abcd placed a code task's hidden
tests, its review draw cuts back one file of each passing copy's change, in a
fresh export of the copy and never in its clone, and runs the hidden tests on
that tree: a cut they fail is a defect proved by construction, and the tree
goes to the reviewers under a label of its own, keeping its source copy's key,
so the report's `recall_seeded` has a denominator whose truth is known. A copy
whose score is the host's report, that changed fewer than two files a review
reads, or whose cut-back tree a reviewer could not be shown whole, is not seeded,
and says why; each seed is recorded as it is
proved, so a draw cut short resumes from them, and a report with no seeded
copy says recall on seeded defects was not measured.

A run's runner judge cells are answered by a launch of the whole run, once its
copies are launched (dcn-2611282336456355).
A runner reviewer answers each request of a drawn review, a runner matcher a
check's matcher request, and a runner proposer a check's packet once the
person's verdicts are locked, each in the runners' cell mode, one at a time.
Each is handed its request alone, in a folder of its own in the hand-off store
it may read, with only its answer to write, refused the checkout, the clone
store, the lab's state, every copy's hand-off folder and every other run's
folder of the hand-off store, so the record mapping a label to its builder is
out of its reach; a judge's folder a killed launch left behind is deleted by
the run's next launch. So a judge cell runs only on a runner whose tool grants abcd can
rely on, the claude runner today: a reviewer, matcher or proposer declared on
any other runner is refused when the declaration is read, naming the cell and
its runner, before anything is planned, spent or launched, while a builder cell
runs on any runner. Claude holds no provider or local pin, and a matrix cell on
OpenRouter or a local model must hold one, so a runner judge names another
provider the person's configuration lists, its model unpinned, and one on
OpenRouter, a local model or a pinned one is refused as the declaration's
routes are read, naming the cell (dcn-2611290148091216). That provider's block
sits at Anthropic's own address, `https://api.anthropic.com/v1`, since the
claude runner hands its CLI the model's name and that block's key, and the CLI
sends both there. Its answer is untrusted: it is held to the shape the request
asks for by the parser a host judge's answer passes, as the runner's validator,
and again before it is recorded, and it then moves the judging on from
`awaiting_matcher` or `awaiting_proposer` as a host answer does. Nothing stands
in for it: one whose runner fails, refuses or answers what does not validate is
recorded failed with why, as is one whose answer the secret screen refuses,
never asked again and never handed to the host (where the screen refuses the
reason its runner's words make, the failure is recorded under a reason that
carries none of them, its spend kept), and the judging says why it stops there.
A metered judge is held to the spending cap as a metered copy is, at its declared
cost per answer, and every judge answer recorded counts in the remainder a launch
and a sizing reckon; one whose brief the screen refused was never sent, and
counts as spending nothing. The plan counts a reviewer at an answer for each
copy a code task's review can ask about: every builder's copies at the most,
and a seeded copy of each.

An experiment's own launch draws and asks its reviews itself
(spc-2612160118357936 step 14). Once a task's last try is in, its review is
drawn and its reviewer asked for each copy, while another task's tries may still
run, and the launch ends only when the last review is in. No reading starts while
a metered try is still to be made, since a reading may hold all that is left of the
cap. Nobody is there to act on a refusal, so a copy no request can be made for,
or whose request the secret screen refuses, is kept apart with its reason and
the rest are asked; no copy is seeded, the plan having priced one reading of each
try, so recall on seeded defects is not measured. A task whose review could not
be drawn is named with why, and its tries stand. An experiment with no reviewer
asks none, and is refused where a model this machine has can review. The report
names each copy a runner reviewer gave no verdict on or was not asked about, with
why, and says when a run has no reviewer.

A scored copy's clone is bundled and then deleted once nothing reads it again,
as a check copy's clone is deleted once its findings are recorded: a writing
copy's once it is scored, a code copy's once its task's review is drawn, the
draw being the last read of it (or once scored where the run pins no reviewer
cell). The bundle is the copy's tree read as an export reads it, through a
contained root with no link followed and no `.git`, as a gzipped tar in the
run's own folder of the clone store, recorded in the run's state by its digest;
a code copy is bundled only while its clone is still the tree its trial
scored. The deletion is bounded as a leftover clone's is: only the clone at the
alias the run records, under the run's own folder of the clone store, which
must be a real directory, for a run keyed on its lab's root commit, a link
there removed as the link it is and never followed. A copy not yet scored keeps
its clone, and one that cannot be bundled whole is kept and says why. The
hand-back, the review draw and every launch sweep the run after their own step.

A launched cell's harness, a builder's and a judge's alike, is started with a
named part of the person's environment (spc-2612160118357936 step 3): the list
a drive's walled launch carries, proxy addresses without their credentials,
the one key of its own route, and the runner's own switches. The key is the one
the route's provider block names, resolved from the person's credential store.
Where the store holds none for the route, the shell gives one thing alone: a
vendor's own key (`ANTHROPIC_API_KEY`, `OPENAI_API_KEY` or
`OPENROUTER_API_KEY`) at that vendor's own address (dcn-2612161057230220).
Nothing says another value is meant for the block, so one that names a key the
store lacks is refused where the shell holds the variable called after its
provider, with the command that stores the key or a pointer to that variable,
and one that names no key is handed none.

A key is handed over only for its block's address. The claude harness calls
Anthropic's, so its block sits there. For opencode abcd writes the block's
address, and the package that calls it, into the file it makes for the run and
asks opencode, without the key, what its settings for that block come to; the
key is handed over only where they are the block as written, member for member.
One more, one fewer or one that differs (a header, a key, a model's own address)
refuses the cell, naming the member and never its value. That shows no other file
changed the block, not where opencode's own code sends a key, so a block under a name
opencode signs in to by itself (`gitlab`, `google-vertex`,
`google-vertex-anthropic`), or one the person is signed in to in opencode, is
refused. An opencode cell is started only with a key abcd hands it: where abcd
holds none, the cell is refused with how to store one, never started on a
sign-in of opencode's own in the person's home, which abcd cannot tell from a
subscription (iss-2612170927133953); a server on this machine needs no key.
Under 34 other names opencode 1.18.31 was watched by hand sending a
made-up key to the block's address; what it would have sent the other hosts it
tried, which were cut off, was not seen. The launch
ledger records the key's name, never its value: its name in the store, or the
variable's for the shell's own. The value is in no argument or error, and is
taken out, as it stands, of the transcript, the answer and a failure's text,
since the model can read it; a cell that spells it so that it cannot be taken
out fails, and what holds it is not kept. A value under eight characters is not
looked for, so it is handed to a server on this machine alone, where it is the
word a server that checks no key is given. What a copy writes in its clone, and
anything but its answer in the hand-off folder, is screened by shape alone when
it is handed back (iss-2612161502123022).

What ends the launch as the run's error, with nothing started, rather than a
copy scored without its key or the person's settings: a key the store refuses
to give or one that would go to another address; a claude cell with no key in
the store or the shell, which names the command that stores one; claude settings
in the home, or an organisation's, that name a key, a token, a key helper or
another address, which claude takes over what it is started with, and whose
value is never said (an organisation's are read in its settings files, in a
macOS device profile, and in the copy claude keeps of what the organisation's
server last sent; what that server sends as the cell starts is not known
before, and is not checked); and a variable that moves
a folder the harness reads from the home (`CLAUDE_CONFIG_DIR` for claude, the
`XDG_*_HOME` variables for opencode) or names opencode a configuration, none of
which the list carries. A launch asks all of it of every builder cell it would
start, and of every runner judge of a run launched whole, before it claims a
copy, so the copy still waits for its runner; the dispatch asks it again. A
harness still reads the person's home, so a sign-in kept in a file there is in
its reach.

A launch serves its local cells from one local inference server at a time
(spc-2610161949559050 step 12). A local cell's copies are made together, in
the one local lane beside the remote ones, by its one server; another local cell's copies wait
until those have ended and the server has stopped, and only then is the next
cell's started. The command that serves a model is named by the person alone,
in their own machine's configuration, by the model's route; a run's
declaration or a repository that names one is refused. A model the person
names no command for is served by whatever they run, and its cell still holds
the turn, so the cells load one local model at a time either way. No server
starts in a run that recorded no load cap the person consented to, or whose
cap is not below the cores of the machine it launches on, and the server finds
that cap in its environment to hold its threads to. A server is not started
where something already answers at its address, and its cell's copies start
only once it answers there; one that ends first, or never answers, is the
run's error and never a copy's failure. The server runs as one process group
of its own, stopped whole when its cell's last copy ends and however the launch
ends, a launch killed outright included, and never by a pattern.

A recorded run's report is read from its records in the lab and writes nothing
(spc-2610161949559050 step 8). A code task gives each builder's pass rate on
its hidden tests with a 95% interval and its pass^k, what the reviewers caught
of its copies, its cost per passing build stated by source with what that cost
is comparable with and marked a lower bound where a metered copy did not report
all it spent or holds no trial yet, and its model time apart from the time spent waiting on
gates; a copy that did not run, or one the compliance check set apart, is
counted apart and in no rate, and each that did not run is named with its
reason. The report also names the copies whose model's last turn
stopped at the harness's output cap, and those cut short for another reason;
they still count as failures. A pass rate resting on hidden tests' results the
host reported counts them, a limitation names their copies, and every
comparison on them says so, so no ranking on the host's word is shown
unqualified; a result abcd placed and ran is counted as abcd's and takes no
such qualifier. Each pair of builders is ranked only at the
repeats its power estimate asks for, from the smallest difference in pass rate
the declaration names; otherwise the comparison states the smallest difference
it could have detected and is not ranked. A written doc gives each model's
rating from a regularised Bradley–Terry fit of every judge's ranking, with an
interval bootstrapped over judges and copies and whether it is separable from
the others, how often its copies were good enough, the judges' agreement as
Krippendorff's alpha with an interval (or not estimable, saying why), chance
disagreement on the order of copies taken as one half within each pair, and each
copy's length; below three judges it gives each judge's ranking and the
good-enough counts only. Guests and the host's own self-blinded rankings are
reported apart. Every report lists the run's limitations and the improvements
it suggests for the next run.

A check task is judged in two phases (spc-2610161949559050 step 9). The run
first joins its copies' findings by their exact keys; a copy the compliance
check set apart, or one that did not run, is in no comparison. Where the
declaration names a matcher cell, the findings no key joins go to it alone, each
under an opaque id with nothing of the copy, cell or model that raised it, and
its answer is read as untrusted input, refused whole when any part of it fails;
with no matcher those findings stay rows of their own and its agreement is not
estimable. The person then judges each distinct finding alone, shuffled, under
a code, with no model named and no verdict proposed, and their verdicts lock
once. Only then is the second phase shown: each finding a row and each model a
column, the verdict the proposer cell proposes where one is declared, each
model's precision, unique valid findings, recall and overlap, and the matcher's
agreement on a sample of its pairs the person labels, reported from ten
labelled pairs up. The matcher and the proposer are cells the person declares,
on their own routes and never on a builder's route or model, and each is
optional: nothing is chosen for the person. The model is compared by its name
with what carriers add to one model set aside: the provider prefix, a known
carrier's dotted region and vendor (`us.anthropic.`) and, behind it, the
carrier's revision tail (`-v1:0`), a routing variant such as `:free` or
`:latest`, a context suffix such as `[1m]`, a date or `@` stamp, a trailing
`-latest`, case, spaces, and a dot or a dash between version digits.
A size or quantisation tag (`:7b`), a model's own dotted name (`aya.expanse`)
and the version number itself still tell two models apart, a host builder is
compared by the model its copies were served, and the plan's judges note asks the person to check the
routes shown, since a name read this way can still miss one model sold under
two names.
One on a runner route is answered by its own runner when the run's launch
asks it, and the host never answers for it: the plan's judges line says
so, and until it answers the judging stops at that cell's stage saying so. Nothing of a check is filed or
written where the release gates read. A code task may name its hidden tests, a
folder outside the checkout, and the command that runs them; the printed plan
shows both, the folder quoted and each word of the command quoted where it
holds anything but plain printable text, with the line the person consents to:
that abcd will run each copy's code with that command.

The score of such a task is abcd's, not the host's word (spc-2610161949559050
step 10). As the run starts, before any copy is handed off, the tests are read
from their folder and placed outside every clone, under a name made from a
digest, kept by content in the run's state. The folder is read only where it
lies apart: one inside the checkout, any worktree of it or the clone store, or
holding one of them, in any letter case, one reached through a link, and one
holding anything but regular files are refused with nothing placed, and it is
opened once and read through that opening, so it cannot be swapped between the
check and the copy. A frozen commit that already holds a hidden test refuses
its task's copies before they start. When a copy is handed back or its launch
ends, abcd reads its tree before the compliance check and records that tree's
digest in the trial; the tests then run in an export of that tree with the
tests added, never in the clone, as one owned process group with an
environment that carries no credential, its search path without any folder of
the run's checkout or a virtual environment's `bin` (the builder's harness is
given the same path, and a `test_command` whose program only such a folder holds
is refused when the run is planned), ended whole at its deadline or at a
stop abcd receives, and by its own leader once abcd is gone or the deadline
is well past, so it never outlives abcd's stop (dcn-2611280309537858). The
command's exit status gives passed or failed, a run abcd did not see end
leaves the copy unexamined, never failed, and what the tests printed is kept
with every place and credential withheld. The run is bounded in its
environment, its working folder and its lifetime only, and is no sandbox: the
copy's code runs as the person's account, which the plan tells them before
they consent (dcn-2611251934117439).

In an experiment, a code task that names no hidden tests is scored by the
repository's own check, the command its committed `experiment.check` names
(spc-2612160118357936 step 6, dcn-2612160115343130;
[`../05-internals/03-configuration.md`](../05-internals/03-configuration.md)).
The command is read at the frozen commit and carried in the declaration, so the
digest covers it and a copy that edits the setting changes nothing of what
runs; a declaration carrying another is refused. The plan shows it with the
line the person consents to. It runs as hidden tests do, in an export of the
copy whose tree is the one recorded, under the same bounds, except that this
export alone leaves out what the frozen commit's ignore rules name and the commit
does not hold, such as installed packages, read from that commit and never from
the copy. It carries a link only where it is relative and every step of it stays
inside the tree; any other link the commit does not hold is left out and named on
the trial, and one put where the commit holds a file leaves the copy unexamined.
The review of any copy reads it the same way. Its bundle
holds all of the clone but `.git`, the ignored files among it, since the clone is deleted once bundled; a clone holding a
link a bundle cannot carry is kept whole. A hidden-test copy is exported whole or left
unexamined. It shows that
nothing broke, not that the item was delivered. A copy that changed nothing, as
git reads its tree against the frozen commit, is not a pass, and the command
does not run on it. A copy that edited a test the frozen commit holds, a file
the command's words name or one its program reads by default (a Makefile for
make), or added one of the last two or a folder at such a path (`make test`
takes a folder called `test` for a target already made), is scored all the
same: its `tests_kept` rule reads flagged and names the files, where under
hidden tests an edited test excludes the copy. Two kinds of change are not
flagged: one to a file only such a file names, a script a Makefile runs for one,
which is not followed; and a new file the check's program finds by itself, such as
a new test file or a set-up file its test runner loads, which no word of the
command names. Either can decide the check's result. Every other rule excludes a copy as it does under hidden
tests. The trial and the report name which kind of check was used, and the report
names each flagged copy and its files under its cell's rate.

A model run is re-runnable, not reproducible. A re-run starts from a recorded
run, named by its id in the lab or by a run's folder carried from elsewhere,
and is planned from that run's own declaration under the person's consent to
its own plan; a run whose frozen commit is not the lab's pin is refused, and
so is a carried folder holding anything that is neither a file nor a folder,
which is never opened. The
re-run keeps a copy of the first run's records beside its own, each passed
through the secret screen, and its report shows, field by field, where it
drifted: the run's record and each copy's trial, with both values, leaving out
the ids and clocks that differ by construction. A re-run hands off its own
pilot copies as a run does.

## The store

The lab store is machine-scoped and keyed on the repository's root commit, as
the transcript store is
([`../05-internals/03-configuration.md` § The lab store](../05-internals/03-configuration.md#the-lab-store)):
one registry line per lab in the repository's lane, and one lab home per lab
beside it. The registry is only added to: a lab that is discarded has a second
line saying when, and a lab's last line is what it is. Every level is created one real directory at a time and never
through a symlink, the store is private to the account (directories `0700`,
files `0600`), and every write inside a lab home goes through a containment root
opened on that home, so a link planted inside it cannot carry a write out.
Labs that predate the keyed layout sit at the top of the store with their own
index; the verb neither reads nor writes them.

Bare invocation counts the repository's labs, read-only, by what moves each
on; its listing names each lab's probe count,
question and the gates holding it halted, and the payload adds its pin. An
absent store is an empty list and is not created.

## The lifecycle

Minting a lab for a question creates its home, appends its registry line, and
lays down a **snapshot**: a standalone clone of the repository detached at the
pin, which is HEAD unless another commit is named. The clone runs under the
isolated git environment, so no hook the operator's configuration names fires
while it is made, and its remote is removed, so nothing done in the lab world
reaches the checkout it came from. The lab's documents are scaffolded: the
INTENTION (the question, the hypothesis, the measures, the STOP conditions and
the amendments chain, with the lifecycle mapped onto the home), the findings
log, the corrections log and the amendments log. A mint that fails part-way
removes the home it made, and nothing else.

The **preflight** writes its artefact and runs two groups of checks.
Harness isolation: the lab's own HOME holds no link out of the lab; the
snapshot is a standalone clone rather than a linked worktree, borrows no object
store, and descends from the pin by the parents its commits store; it has no
remote; and the hooks path a
session in it would run, read with the operator's global configuration in
force and judged as git expands it (`~`, `~user`, `%(prefix)/`), resolves
inside the lab; an empty value, or one git cannot expand, is refused. Dual binary: the work binary is a regular file,
never a link to an operator-level installation; its embedded vintage, read from
its build metadata without running it, is the pin and unmodified; it is the
binary the first passing preflight pinned by its sha256, since the work binary
is never rebuilt; and a test binary, when there is one, is a separate file.
The dual-binary group holds a lab of abcd's own repository: only that snapshot
can build an abcd work binary. It fails closed, holding the lab when either
signal says abcd — the root commit is abcd's, or the pin commit carries
`cmd/abcd/main.go`, read at the pin so a later commit that removes it cannot
lift the gate; a pin git cannot read holds it — so a shallow or rewritten copy
of abcd never skips it. In a
lab of any other repository each binary check passes marked not applicable,
saying why, in the artefact and the JSON alike; the mint's next steps and the
INTENTION's lifecycle map name no `bin/abcd`, and a probe record names the work
binary not applicable rather than absent. So it is too in a lab an experiment
minted for its own run, whatever repository it studies, the registry line naming
the experiment as its driver: the abcd that drives it is the person's own, its
sha256 recorded by each run, so the lab builds and pins none. A lab a person
mints is never marked so, and holds its runs to its pinned binary.

An experiment's lab is the experiment's alone, so the exemption never covers
hand work, and no verb that would pass over a run's declared limits starts one
there. Recording a probe,
planning or approving a matrix run, re-running one, launching copies, handing
one back, and drawing or recording a review are each refused there by hand, with
the mint that gives the person a lab of their own at the same commit; the
listing and a run's report still read it. The decision adapter's shadow pairs go
to the newest lab a person minted. An experiment that is prepared and never
started discards its lab: the home is removed, following no link, unless a run is
recorded in it or it holds anything the mint and the preflight did not make
(the snapshot goes whole, being the mint's clone), and the listing's payload
then names it among the discarded.

**Recording** a probe scaffolds its record — the input, the command line, the
exit status and the two output streams, empty, and a note naming the artefact
the probe observed (the work binary's vintage and sha256, when there is one).
The verb runs nothing: whoever runs the lab runs the probe's command and
redirects its output into the scaffold, so no command reaches the shell through
the verb. A probe is recorded once and never overwritten.

The **retraction sweep** reads every correction the lab recorded and searches
the lab's own documents for its literal — the pattern, not the instance —
listing every file and line where it still stands. The snapshot, the lab's
HOME and binaries, transcripts and each probe's five capture files are not
swept: they are the world and the instruments, not claims. Nor are the
records a procedure writes under `state/matrix/` (a matrix run's declaration,
run and trial records): they are what a run was given and measured, never
rewritten, so a retraction swept into one could never be applied. Only a
regular file a procedure could have written there, within the size it writes,
is passed over; anything else there is swept like any document. A probe's
`record.md` is prose the harvest cites, and is swept. The sweep is fail-closed:
a document it cannot read — larger than it reads, binary (a NUL byte in its
head), or not a regular file — is listed by path, and while any correction is
recorded that fails the sweep, since a retracted claim may stand in it unseen.
A correction whose literal is shorter than three characters is refused as
noise.

The **harvest** assembles the lab's harvest in sections of its own —
intention, method, what worked, what is open, candidates, coverage — borrowing
the lifeboat's grounded/partial/blank grading and its what-worked, what-is-open
and coverage sections, from the
INTENTION, the findings log and the probe records. Every finding cites its
probe records by path; every product finding is listed as a capture candidate
with the capture line that files it, found during the lab, which runs once the
remedy every new issue carries is added to it, and flagged where no
refutation was attempted; procedure findings are listed as amendment candidates.
Coverage grades each section grounded, partial or blank, the lifeboat's
vocabulary. The harvest files nothing, and claims no cost the lab did not
measure.

A lab that collected the decision adapter's shadow pairs
(itd-2609221009495079) gets one more section. When a judgement type is
configured for shadow (`oracle.judgements.<type>` set to
`shadow:<provider>/<model>`, [`03-configuration.md`](../05-internals/03-configuration.md)),
the host decides and the adapter answers beside it. Each pair is appended to
`pairs.jsonl` in the newest lab home minted for the repository: the host's
answer, the adapter's answer, the adapter's probability, the state's SHA-256 and
size, and the model that answered, or why it did not. That is the only file the
adapter writes, and it is never written into the repository. Two steps go
through the router today, so theirs are the types whose pairs are kept: the
drain's judgement before a lane opens (`eligibility-residual`), and embark's
lesson ranking (`embark-lesson-ranking`), one pair per lesson once the host's
scores are given ([`03-embark.md`](03-embark.md)). Every other type stays on
the host whatever its route says
([`03-configuration.md`](../05-internals/03-configuration.md)).
Here the harvest
computes something rather than only assembling prose: from `pairs.jsonl` it
counts, for each judgement type, the pairs, the pairs compared (the adapter
answered), the pairs that agreed and the pairs skipped (the state was larger
than the model's window, or the call failed). It reports the agreement rate,
and the compared and agreed counts in four probability bands (below 0.50,
0.50–0.70, 0.70–0.90, 0.90 and above). Lines that do not parse are counted
apart and never guessed at. The section ends with the line a research note
filed from it carries, naming the lab home and the count. That note is the
evidence a ruling turns a type on with. A lab with no pairs has no such
section.

## Halt and record

A gate refusal halts the lab and is recorded, never adapted around. When the
preflight or the sweep fails, the verb writes its artefact, appends a gate
finding to the findings log naming every failed check or correction, and holds
the lab halted on that gate. A halted lab records no probe. The halt lifts only
when the same gate passes again; the finding stays in the log, and the harvest
of a halted lab leads with it. A refusal that repeats a standing halt reuses its
finding rather than logging it twice. The sweep's finding names corrections by
number and line, so it is never itself an instance of the text it retracts.

No claim outlives its input: the harvest refuses a finding that cites no probe
record or evidence file, or cites one that is missing or incomplete, and writes
nothing. A harvest written by hand is never overwritten.

## Exit codes

`0` done; `1` a gate refused or a halted lab refused a probe: the preflight and
the sweep refuse with the artefact rendered and the finding recorded, while the
harvest's citation check writes nothing and sets no halt, and a halted lab
refusing a probe writes nothing and names the standing finding; `2` the request
was refused — no checkout, an unknown or malformed lab id, a bad probe name,
question or pin — with nothing written; `3` a matrix launch refused because
another launch of its run holds the run's launch lock, naming who holds it,
with nothing launched. The
JSON output carries each result whole, and a refusal is the `{"abcd":"error",…}`
envelope on stdout. Every path is written in tilde form.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd lab`

Sub-verbs: `abcd lab harvest`, `abcd lab matrix`, `abcd lab mint`, `abcd lab preflight`, `abcd lab record`, `abcd lab sweep`.

| Flag | Type |
|---|---|
| `--list` | bool |

### `abcd lab harvest`

Sub-verbs: none.

Flags: none.

### `abcd lab matrix`

Sub-verbs: `abcd lab matrix copy`, `abcd lab matrix judge`, `abcd lab matrix launch`, `abcd lab matrix report`, `abcd lab matrix rerun`, `abcd lab matrix review`.

| Flag | Type |
|---|---|
| `--approve` | string |

### `abcd lab matrix copy`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--answer` | string |
| `--form` | string |
| `--receipt` | string |
| `--transcript` | string |

### `abcd lab matrix judge`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--bad` | string |
| `--good` | string |
| `--host` | string |
| `--judges` | string |
| `--labels` | string |
| `--matcher` | string |
| `--proposals` | string |
| `--table` | bool |
| `--verdicts` | string |

### `abcd lab matrix launch`

Sub-verbs: none.

Flags: none.

### `abcd lab matrix report`

Sub-verbs: none.

Flags: none.

### `abcd lab matrix rerun`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--approve` | string |

### `abcd lab matrix review`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--answers` | string |

### `abcd lab mint`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--pin` | string |

### `abcd lab preflight`

Sub-verbs: none.

Flags: none.

### `abcd lab record`

Sub-verbs: none.

Flags: none.

### `abcd lab sweep`

Sub-verbs: none.

Flags: none.

<!-- surface-appendix:end -->
