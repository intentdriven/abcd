---
id: spc-2612160118357936
slug: a-person-runs-a-simple-model-comparison
intent: itd-2612141509467149
origin: researcher-authored
production_mode: hand-written
---
# A person runs a simple model-comparison experiment from one command

## Summary

Delivers itd-2612141509467149: `abcd experiment`, one command that asks what to
build and with which models, shows the plan, and on one `y` runs the whole
comparison and prints its findings. It is a front door onto the model matrix
(itd-2610161733316518) and adds no second engine: the answers become a matrix
declaration, the run is a matrix run in a lab, and its records stay where the
matrix keeps them. A new core package, `internal/core/experiment`, turns answers
into a run and reads runs back; the matrix gains what one command needs and does
not have (lanes, a limit per try, declared checks, tries that never ran, load
readings, resuming); the screens live in `internal/surface/cli`.

The screens, their wording, their order and their keys are the ones the intent's
"What It Looks Like" holds in full. That section is the builder's source; nothing
outside the repository is needed. They were approved as a mock on 14 Dec 2026.

**What the product thinker has and has not seen.** They approved the screens.
They have not walked the acceptance criteria added on 2026-12-16 after the review,
nor the lines the intent lists under "Changes since the approval". Planning went
ahead on the technical facilitator's word; both are the product thinker's to
confirm or change.

**Order.** Steps 1 to 7 give a usable path: a person picks intents by hand,
starts, and real models build real copies that are checked, with a clean stop. Step
8 runs it on real models before anything is built on its results. Steps 9 to
12 close it with going back, the reviews and the findings; steps 13 and 14 bring
the subscription models. The rest widen it. A step of the design that is not built
yet is absent from the step tree, and its row from the Start plan, never drawn as a
screen that does nothing. Until step 7 calls them, the new package's functions stay
unexported, since the reach audit refuses an exported core function no front door uses.

**How the pieces fit.**

- *One act.* The plan's digest is still checked between showing and starting: the
  `y` is the consent to the plan on the screen, and the command passes that digest
  itself. The lab verbs stay as they are for a person who wants each part apart.
- *The lab.* Each experiment mints its own lab at the checked-out commit, or at the
  earlier run's commit on Repeat. The run records the digest of the abcd that drives
  it; where the repository is abcd's own, that need not be the lab's build.
- *Which checks.* A task's hidden tests where an earlier run wrote them, else the
  command in the committed setting `experiment.check`, a list of words run without
  a shell. It is bounded as hidden tests are, by its environment, its folder and its
  lifetime, and is no sandbox (dcn-2611251934117439). It runs code a model wrote, so
  the Start plan shows the command and the approved digest covers it. A try that
  edited a test file the frozen commit holds is excluded under hidden tests, as the
  matrix does now, and under the declared check is counted and flagged, since most
  real changes here edit one (dcn-2612160115343130).
- *Size.* From the packages of the spec's steps that have not landed (its footprint
  when no step names any), or from an issue's `found_at`: one package and one step
  is Small, up to two packages Medium, more Large, none no size.
- *Routes.* A remote route is the provider block a model runs through. Each has one
  lane; all local models share one.

**What this spec does not build.** Issues as tasks, and the pin written when a local
server is connected, are itd-2612131718202044's, a draft with no spec yet: until it
ships, the Issues and Both rows are grey with the reason, and they turn selectable
with no change here, since the steps read the lab's own answer to what can run. A
subscription model as a reviewer or a builder is built here, in steps 13 and 14,
under the drive's conditions (dcn-2612160134342588). Those two wait for the product
thinker's yes; until they land the subscription rows are grey with the reason.
Adding a local model is iss-2612131720077122's, and the load gate's blindness to a
local model iss-2612131735552461's. Running two local models at once is nobody's
until the product thinker asks for it.

**Follow-ups of the first run, and where they go.** Approving and launching apart:
step 1. The lab refusing a second build at one commit: step 1, proven by step 19.
Adding a local model by script: iss-2612131720077122. No load recording: steps 15 and 16.
A model with no pin refused only at the plan: step 5. The plan naming one ready
command: gone, since the command is the start.

## Acceptance criteria and the steps that meet them

| Criterion, in the intent's order | Steps |
| --- | --- |
| 1. every screen as designed | 4, 7, 9, 11, 12, 17, 18, 19, 20, 22 |
| 2. one `y` runs everything | 1, 7, 8, 11, 13, 14 |
| 3. nothing offered that the lab refuses | 5, 7, 14, 16, 17, 21, 22 |
| 4. one local model at a time, remote beside, limits kept | 2, 7 |
| 5. load read every 15 seconds and stored | 15, 16, 17, 20 |
| 6. findings on the same screen | 6, 11, 12, 17 |
| 7. a try that never ran is not a failure | 10, 12 |
| 8. declared checks, shown before the yes | 3, 6, 7, 12 |
| 9. too few tries | 1, 12 |
| 10. stopped cleanly, and returned to | 7, 11, 24 |
| 11. thinking levels and recorded settings | 21, 22, 23 |
| 12. Random | 5, 18 |
| 13. Repeat | 1, 19 |
| 14. an agent cannot start one | 6, 24 |

## Footprint

- packages: internal/core/experiment, internal/core/matrix, internal/core/runner, internal/core/lab, internal/core/machineload, internal/core/guard, internal/surface/cli, internal/surface/cli/ask, commands, .abcd/development/brief/04-surfaces, .abcd/development/decisions/adrs, docs
- tests: pseudo-terminal tests that drive every screen key by key, core tests over runs recorded in a lab with a stand-in runner, and two proofs on real models the person runs (steps 8 and 25)

## Steps

1. A set of answers becomes a recorded and launched run in one act
   - builds: the answers (tasks, reviewer, builders, tries, limit, metrics, levels) and the start, which writes the declaration, mints and checks the lab at a given commit, shows the plan's digest to its caller for consent, records the run and calls the launcher; the count of tries, the time ceiling and the cost for the Start screen; one or two tries accepted in a declaration marked as a quick look, the lab's own pilot of three to five otherwise as now; no name exported before a front door calls it; a run whose driving abcd is not the lab's own build recorded with its digest in place of a refusal
   - packages: internal/core/experiment, internal/core/matrix, internal/core/lab
   - tests: answers for two intents, two builders and three tries record one run whose copies number twelve, with no id passed in by the caller; a changed plan between showing and starting is refused; a declaration of two tries is refused unless it is a quick look; two experiments at one commit both start; the ceiling of two intents, four local builders, three tries and 60 minutes is 24 hours
   - needs: none
2. Local tries run one at a time, remote ones beside them, each to its limit
   - builds: lanes in the launcher in place of the one loop: one lane for all local models, one for each remote route, the run's own concurrency bounding the remote lanes together; the chosen limit carried into each copy's request, ending that copy and no other
   - packages: internal/core/matrix, internal/core/runner
   - tests: with a stand-in runner, never two local copies at once at any concurrency, and a remote copy starts while a local one is running; a copy past its limit is stopped, recorded as tried and not passed, and the next one starts; a run the lab's own verbs launch keeps its runner's limits
   - needs: 1
3. The repository's own check scores a try
   - builds: the committed setting `experiment.check`, read and validated at the frozen commit; its command carried in the declaration, so that the plan's digest covers it, with the consent line the lab gives hidden tests; the command run in an export of the copy where the task has no hidden tests, under the bounds hidden tests have; an unchanged copy scored as not passed; a copy that edited a test file the frozen commit holds scored all the same and flagged with the files, while under hidden tests it stays excluded; the kind of check stored with the trial
   - packages: internal/core/matrix, internal/core/experiment
   - tests: a failing, a passing and an unchanged copy score as expected; a copy that edited an existing test is counted and flagged under the declared check and excluded under hidden tests; the other rules of the compliance check still exclude under both; a check changed between showing and starting changes the digest and is refused; a setting changed inside a copy is not the one run; a setting that is empty, not a list of words or over its bounds is refused by name
   - needs: 1
4. The shared question code draws the approved lists
   - builds: in `internal/surface/cli/ask`, for every caller: the yellow pointer and yellow label in place of the inverted bar, a grey row that cannot be chosen and is passed over, a pick-one and a pick-exactly-one list, the key line, remembered answers, ESC and the interrupt, the hidden cursor, and a writer whose every line break returns to the margin
   - packages: internal/surface/cli/ask
   - tests: in a pseudo-terminal, no reverse-video code on any list and the connect questions still pass; a grey row is never under the cursor; a key with no meaning changes no byte on the screen; the cursor is shown again after ENTER, ESC, the interrupt and a panic; replaying the output gives every line the column the design gives it, in raw mode and after
   - needs: none
5. What each step may offer is read from the lab's own checks
   - builds: the catalogue of models (name, route, detail, whether it can review, whether it can build, and the reason when it cannot), asked of the matrix's plan checks one model and role at a time, so that a missing pin, a route with no key, a model the allowlist refuses and a reviewer the lab does not confine each give their reason; the catalogue of ready issues and intents at a commit with their short titles and derived sizes; issues carried as a kind the lab does not yet accept, whose rows are grey with the reason; the person's own price for one copy of a metered model, read from the machine setting `matrix.cost_per_copy` by model and put in the declaration, and no price where it names none; a metered model with no spending cap set grey with the reason
   - packages: internal/core/experiment, internal/core/matrix
   - tests: each refusal of the plan has a model that draws it and is not selectable; every selectable pair of reviewer and builders plans without a refusal; the size rule over one, two and three packages, a landed step left out and no package named; an intent with an open question or an unshipped blocker, and an issue the drain rule would not take, are absent; a price in the repository's own configuration is ignored; a model with no price gives no cost
   - needs: 1
6. The verb, its report and its guard
   - builds: the `abcd experiment` command with `report [<run id>]`, which finds a run in any of the repository's labs, the latest when no id is given, and prints the lab's report with the kind of check each task used; the command page, the brief's surface chapter and the help group; guard entries that refuse an agent the start, its resumption and any write of an experiment's records; the command's own refusal, exit 2, to start or resume wherever the environment carries a host session's marker or a stage's variable, read as every other act of the person's reads them, whatever program name it was started under; the refusal, exit 2, where there is no terminal or no check to score by, naming `experiment.check`
   - packages: internal/surface/cli, internal/core/experiment, internal/core/guard, commands, .abcd/development/brief/04-surfaces
   - tests: the report of a recorded run by id and as the latest; an unknown id is exit 2; the guard refuses the bare command, the resumption under any program name and a write below an experiment's records, and allows the report; with a session marker set and a pseudo-terminal given, the start refuses before its first question when run through `go run`, from a renamed build and from a wrapper script, and a typed y reaches nothing; the surface and reach audits pass with the new verb
   - needs: 1
7. The Manual path, from the first question to a real run
   - builds: the header and step tree; Build, Pick, Work, Builders, Tries, Time and Start with their wording; Pick offering Manual alone until the Random and Repeat steps land, and no Reviewer step until the reviews land; the Start plan with its Check row; the `Started` line when the run is recorded and the `Finished` or `Failed` line with the time taken when the last try ends; an interrupt, a termination and a hangup caught as the lab's launch catches them, which stop every runner with its process group, keep the finished tries and print the stopped line; until the next screens land, ESC leaves at any question with nothing started
   - packages: internal/surface/cli, internal/core/experiment
   - tests: in a pseudo-terminal, every screen against a stored picture of it at 80 columns in colour; any key but y at Start starts nothing; y starts one run through a stand-in runner and the end screen follows with nothing typed; Ctrl-C and a closed terminal in the middle of a try each leave no process of the run alive, a runner's own child included, and every finished try kept; exits 0, 130 and 2
   - needs: 2, 3, 4, 5, 6
8. A first run on real models, builders only
   - builds: nothing new but the fixes it calls for, each with a test: one small intent, two builders, one of them local, and one try each, started from the command and left alone to its end; a note of what was measured, with the minutes per try and the context length each model was given and used
   - packages: internal/core/experiment, internal/core/matrix, .abcd/development/research/notes
   - tests: the run's own records show both copies launched and checked from one `y`, neither ended on a refused path; the end screen captured from the live session
   - needs: 7
   - waits on: iss-2612160104546713, the opencode launch that cannot reach its own receipt, being fixed on a branch of its own <!-- record-lint: forward-looking -->
   - run by: the person, at their own terminal, since the command refuses an agent; a lane prepares it, reads its records and makes the fixes
9. Going back, wrong submits and narrow terminals
   - builds: ESC to the question before with every answer, cursor row and tick kept, and answers that rest on a changed one dropped; the red line on each wrong submit; long values broken under their row; the plain-text marks where there is no colour or no Unicode
   - packages: internal/surface/cli
   - tests: ESC from each screen back to the first and forward again changes no answer; each wrong submit draws its one red line and loses no tick; changing Build drops only the work it no longer covers; stored pictures at 40 columns, without colour and in plain ASCII
   - needs: 7
10. A try that never ran is told apart
   - builds: the lab's `not_started` status, which covers a route's outage today, widened to every copy the harness or the route ended for a reason that is not the model's (a program missing, a login refused, a path refused), each with its reason; such a copy is in no rate, seeds nothing and is not reviewed, and is shown to the person as not run
   - packages: internal/core/matrix, internal/core/runner
   - tests: each reason gives not run, a limit reached and an unchanged copy do not; a recorded session that ended on a refused path, as 20 of the 14 December copies did, reads as not run however many steps the model had made; an outage is retried on its pin as now; an older run's records still read
   - needs: 2, 8
11. The reviews ask themselves
   - builds: the Reviewer step, with its wording and its default; when a task's last try is in, its review drawn and the reviewer asked for each copy with no second command; a reviewer's failure reported beside the copies it left unread; the run finished only when the last review is in
   - packages: internal/core/matrix, internal/core/experiment, internal/surface/cli
   - tests: a run started once ends with every reviewable copy read; nothing in a request names the builder; a reviewer that fails on one copy still reads the rest; a run in which nothing could be reviewed ends and says so; none ticked draws the red line; an interrupt during a review leaves no process alive; a stored picture of the step
   - needs: 3, 7, 8, 10
12. The findings on the end screen
   - builds: per builder, the tries passed of those tried with the count coloured, the median minutes, how many copies the reviewer found no defect in, the tries not run, set aside, or flagged for editing an existing test, and the peak load where the run holds readings; the line saying there are too few tries to rank the builders, drawn whenever the lab's report ranks no pair; `Failed` in red when any try did not run; no smallest difference declared by the command, so the lab ranks no pair until a person declares one in the lab's own verbs
   - packages: internal/core/experiment, internal/core/matrix, internal/surface/cli
   - tests: figures over a recorded run with an odd and an even number of tries, one not run, one set aside and one unread; a builder with no try run shows 0/0 and no median; green, orange and red; the line is there at one, three and five tries where no pair is ranked and gone where one is; stored pictures of the end screen, every line from the margin
   - needs: 7, 8, 11
13. A subscription model runs a try on its walled login
   - builds: a subscription source for a cell of the claude runner, admitted by the models the machine's class map names; a copy or a review of such a cell launched on the drive's walled configuration and profile, with every other cell of the run on its own route; the route recorded as a subscription harness; a wall that fails, a refused login or a spent limit making that try not run, with nothing handed to the host
   - packages: internal/core/matrix, internal/core/runner
   - tests: one run holds a subscription, a local and a key cell, each started with its own route's arguments and environment and none with another's; the subscription cell's environment holds no key and its arguments every switch the drive's do; a launch that loads anything outside the expected set is stopped and not run; the reviewer is held to its request's folder; the lab's own verbs still refuse such a cell
   - needs: 2, 10
   - waits on: the product thinker's yes to dcn-2612160134342588
14. Subscription models are offered, and their walls proved before the start
   - builds: subscription models selectable as reviewer and builder where the harness is enabled, one walled login exists and no key is in the environment, and grey with the reason and the command to run where not; every wall proved live after the y and before the run is recorded, and checked again before each try; the brief, the runner's chapter and the drive's decision record amended to name this second command
   - packages: internal/core/experiment, internal/core/runner, internal/surface/cli, commands, .abcd/development/brief/04-surfaces, .abcd/development/decisions/adrs
   - tests: each missing precondition gives its own grey reason; a failed wall after y records nothing and names the wall; a wall that fails between two tries stops the subscription lane and leaves the others running; a repository's configuration can neither offer nor start one; one live try on the walled login, started by the person
   - needs: 5, 7, 13
   - waits on: the product thinker's yes to dcn-2612160134342588
15. The run records the processor, free memory and swap
   - builds: a recorder the run owns, started and stopped with it, that reads every 15 seconds, appends each reading to the run's records with the tries running then, and gives the peaks per run and per builder; its first three readers
   - packages: internal/core/matrix, internal/core/machineload, internal/core/experiment
   - tests: readings keep their times over a fake clock and name the running try; a reader that fails stores a missing value and never stops the run; nothing is left running after the run ends or is stopped; free memory is given as its lowest; a run with no local builder holds these three
   - needs: 2
16. The run records the graphics chip, the model server and the power
   - builds: readers for graphics chip use and memory, the model server's memory, tokens per second and power draw, each tried once before it is offered, with the reason when this machine gives it only to an administrator or not at all; abcd asks for no such right
   - packages: internal/core/machineload, internal/core/matrix, internal/core/experiment
   - tests: each reader over recorded output of the system's own tools, a malformed and an empty one included; one that cannot be read gives its reason and is never stored as zero; a model server that restarts during a run is found again; an unticked metric is not stored
   - needs: 15
17. The Local and Metrics steps and the Records row
   - builds: the Local step, asked when two or more local builders are ticked, with Combine as a grey row and its reason; the Metrics step, asked when one is, all selectable metrics ticked and none allowed, a metric this machine cannot read as a grey row with its reason; both values in the tree; the Start plan's Records row in its four forms; the peak load in the end screen's rows
   - packages: internal/surface/cli, internal/core/experiment
   - tests: Local absent with one local builder and gone again when one is unticked after going back; a grey row is never reached by the arrow keys; all, some and none reach the recorder as ticked and give their tree value and Records row; with no local builder both steps are absent and the row reads `load` with the grey interval; the peak of each builder's own tries only; stored pictures
   - needs: 9, 12, 16
18. The Random path
   - builds: Sizes with the number ready of each, How many with no number above what is ready, and the draw, made once when the plan is shown, stored with the run and shown as its work
   - packages: internal/surface/cli, internal/core/experiment
   - tests: a draw holds only ready items of the ticked sizes, each once; an item of no size is never drawn; going back and changing the sizes draws again and going forward unchanged does not; the report names the items drawn; stored pictures
   - needs: 9
19. The Repeat path
   - builds: the list of earlier runs across the repository's labs, newest first, those made by the lab's own verbs included; the earlier run's work, commit, hidden tests where it kept them, reviewer, builders, tries and limit as the starting answers; the Reviewer step skipped, or asked with its red line when that model is gone; an earlier run whose commit this checkout no longer has drawn grey with the reason
   - packages: internal/surface/cli, internal/core/experiment, internal/core/matrix
   - tests: ENTER through every prefilled step records the same declaration; another builder changes only the builders; a second run at one commit starts; a missing reviewer, builder or commit; a run recorded before this spec; stored pictures
   - needs: 9, 11
20. An earlier run's details
   - builds: the details screen on `d`: run, work, builders, reviewer, tries, results and metrics, its columns aligned across rows; ESC back to the same row of the list
   - packages: internal/surface/cli, internal/core/experiment
   - tests: the details of a run with all readings, with some and with none, which reads not recorded; a run with tries that never ran; a run's text holding control characters is drawn masked; stored pictures, one at 40 columns
   - needs: 12, 16, 19
21. A thinking level reaches each model
   - builds: the levels each route accepts, held in one table with the page of primary documentation each rests on, checked again when the step is built; the level carried into every copy's request and the reviewer's, and passed by each runner that can pass it
   - packages: internal/core/runner, internal/core/matrix, internal/core/experiment
   - tests: for each runner, the level chosen is in the command or configuration it starts with; a level it cannot pass is refused before the run is recorded; a builder and a reviewer of one model keep two levels; a run with no level chosen starts as it does now
   - needs: 1
22. The Thinking step
   - builds: the step with left and right, its defaults, its grey `not available`; the Thinking row of the Start plan in its forms; the Repeat path's levels
   - packages: internal/surface/cli, internal/core/experiment
   - tests: only the levels of the model's route are reached by left and right; a model with a switch only starts at on; a model with no control is skipped by the arrow keys, and a list of none still takes ENTER; levels survive ESC and back; a Repeat starts from the earlier levels; stored pictures
   - needs: 19, 21
23. Every try's settings are recorded and shown
   - builds: the settings on the trial's record (thinking level, temperature, top-p, top-k, seed, maximum output, context length, and the quantisation with the server's version, or the model's snapshot), each with whether it was set, reported or not available, read from each route's own report after a check against its documentation; the Settings rows of the details screen
   - packages: internal/core/matrix, internal/core/runner, internal/surface/cli
   - tests: recorded reports of each route give the settings they hold; one a route does not expose is stored and shown as not available and never as a default; an older trial with none reads; the rows wrap when the terminal is narrow
   - needs: 20, 21
24. Coming back to a run
   - builds: `abcd experiment resume`, on the one unfinished run or a named one, for the person at a terminal only as the start is, which makes each cut-short try again in a fresh copy, records that it did, carries on the recorder and ends on the same end screen; the stopped line gaining the command to come back
   - packages: internal/core/matrix, internal/core/experiment, internal/surface/cli, commands
   - tests: a run stopped in the middle of a try, resumed, ends with every try present once and the cut-short one marked as made again; a run whose process was killed outright resumes too; a second resume while one runs is refused, exit 3; an agent's session is refused; a finished run and no run at all each say so; two unfinished runs are listed by id
   - needs: 6, 12, 15
25. The whole command proven, and its guide
   - builds: the fixes a full run calls for, each with a test: two intents, two local builders and one on another route, three tries, all metrics, a reviewer, stopped once and resumed, then repeated with another builder; the user guide page with what passed means, what the declared check runs as, and what a comparison across routes does not show; the time notes and the 60 minute default looked at again against the minutes measured
   - packages: internal/core/experiment, internal/surface/cli, docs, commands, .abcd/development/research/notes
   - tests: the run's records answer each of the intent's criteria one by one, listed in the note; the docs check passes on the guide; the live screens captured from the session
   - needs: 17, 18, 22, 23, 24
   - run by: the person, at their own terminal, as the first run is
