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
starts, and real models build real copies that are checked. Steps 8 to 12 close it
with going back, the reviews, the findings and a proof on real models. The rest widen it. A
step of the design that is not built yet is absent from the step tree, and its row
from the Start plan, never drawn as a screen that does nothing.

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
  lifetime, and is no sandbox (dcn-2611251934117439). A try that edited a test file
  the frozen commit holds is set aside with its reason, as the matrix already does,
  and the summary counts it apart.
- *Size.* From the packages of the spec's steps that have not landed (its footprint
  when no step names any), or from an issue's `found_at`: one package and one step
  is Small, up to two packages Medium, more Large, none no size.
- *Routes.* A remote route is the provider block a model runs through. Each has one
  lane; all local models share one.

**What this spec does not build.** Issues as tasks, the pin written when a local
server is connected, and a subscription model as a runner outside a drive are
itd-2612131718202044's. The steps here read the lab's own answer to what can run, so
those rows turn from grey to selectable when that work lands, with no change here.
Adding a local model is iss-2612131720077122's, and the load gate's blindness to a
local model iss-2612131735552461's. Running two local models at once is nobody's
until the product thinker asks for it.

**Follow-ups of the first run, and where they go.** Approving and launching apart:
step 1. The lab refusing a second build at one commit: step 1, proven by step 18.
Adding a local model by script: iss-2612131720077122. No load recording: steps 14 and 15.
A model with no pin refused only at the plan: step 5. The plan naming one ready
command: gone, since the command is the start.

## Acceptance criteria and the steps that meet them

| Criterion, in the intent's order | Steps |
| --- | --- |
| 1. every screen as designed | 4, 7, 8, 11, 13, 16, 17, 18, 19, 21 |
| 2. one `y` runs everything | 1, 7, 10, 12 |
| 3. nothing offered that the lab refuses | 5, 7, 13, 15, 20, 21 |
| 4. one local model at a time, remote beside, limits kept | 2, 7 |
| 5. load read every 15 seconds and stored | 14, 15, 16, 19 |
| 6. findings on the same screen | 6, 10, 11, 16 |
| 7. a try that never ran is not a failure | 9, 11 |
| 8. declared checks | 3, 6 |
| 9. too few tries | 1, 11 |
| 10. left and returned to | 23 |
| 11. thinking levels and recorded settings | 20, 21, 22 |
| 12. Random | 5, 17 |
| 13. Repeat | 1, 18 |
| 14. an agent cannot start one | 6, 23 |

## Footprint

- packages: internal/core/experiment, internal/core/matrix, internal/core/runner, internal/core/lab, internal/core/machineload, internal/core/guard, internal/surface/cli, internal/surface/cli/ask, commands, .abcd/development/brief/04-surfaces, docs
- tests: pseudo-terminal tests that drive every screen key by key, core tests over runs recorded in a lab with a stand-in runner, and two proofs on real models (steps 12 and 24)

## Steps

1. A set of answers becomes a recorded and launched run in one act
   - builds: `experiment.Answers` (tasks, reviewer, builders, tries, limit, metrics, levels) and `experiment.Start`, which writes the declaration, mints and checks the lab at a given commit, shows the plan's digest to its caller for consent, records the run and calls the launcher; the count of tries, the time ceiling and the cost for the Start screen; one or two tries accepted in a declaration marked as a quick look, three to five otherwise as now; a run whose driving abcd is not the lab's own build recorded with its digest in place of a refusal
   - packages: internal/core/experiment, internal/core/matrix, internal/core/lab
   - tests: answers for two intents, two builders and three tries record one run whose copies number twelve, with no id passed in by the caller; a changed plan between showing and starting is refused; a declaration of two tries is refused unless it is a quick look; two experiments at one commit both start; the ceiling of two intents, four local builders, three tries and 60 minutes is 24 hours
   - needs: none
2. Local tries run one at a time, remote ones beside them, each to its limit
   - builds: lanes in the launcher in place of the one loop: one lane for all local models, one for each remote route, the run's own concurrency bounding the remote lanes together; the chosen limit carried into each copy's request, ending that copy and no other
   - packages: internal/core/matrix, internal/core/runner
   - tests: with a stand-in runner, never two local copies at once at any concurrency, and a remote copy starts while a local one is running; a copy past its limit is stopped, recorded as tried and not passed, and the next one starts; a run the lab's own verbs launch keeps its runner's limits
   - needs: 1
3. The repository's own check scores a try
   - builds: the committed setting `experiment.check`, read and validated at the frozen commit; the command run in an export of the copy where the task has no hidden tests, under the bounds hidden tests have; an unchanged copy scored as not passed, one that edited an existing test set aside; the kind of check stored with the trial
   - packages: internal/core/matrix, internal/core/experiment
   - tests: a failing, a passing, an unchanged and a test-editing copy each score as expected; a setting or check changed inside a copy is not the one run; a setting that is empty, not a list of words or over its bounds is refused by name; hidden tests win where a task has them
   - needs: 1
4. The shared question code draws the approved lists
   - builds: in `internal/surface/cli/ask`, for every caller: the yellow pointer and yellow label in place of the inverted bar, a grey row that cannot be chosen and is passed over, a pick-one and a pick-exactly-one list, the key line, remembered answers, ESC and the interrupt, the hidden cursor, and a writer whose every line break returns to the margin
   - packages: internal/surface/cli/ask
   - tests: in a pseudo-terminal, no reverse-video code on any list and the connect questions still pass; a grey row is never under the cursor; a key with no meaning changes no byte on the screen; the cursor is shown again after ENTER, ESC, the interrupt and a panic; replaying the output gives every line the column the design gives it, in raw mode and after
   - needs: none
5. What each step may offer is read from the lab's own checks
   - builds: the catalogue of models (name, route, detail, whether it can review, whether it can build, and the reason when it cannot), asked of the matrix's plan checks one model and role at a time, so that a missing pin, a route with no key, a model the allowlist refuses and a reviewer the lab does not confine each give their reason; the catalogue of ready issues and intents at a commit with their short titles and derived sizes; issues carried as a kind the lab does not yet accept
   - packages: internal/core/experiment, internal/core/matrix
   - tests: each refusal of the plan has a model that draws it and is not selectable; every selectable pair of reviewer and builders plans without a refusal; the size rule over one, two and three packages, a landed step left out and no package named; an intent with an open question or an unshipped blocker, and an issue the drain rule would not take, are absent
   - needs: 1
6. The verb, its report and its guard
   - builds: the `abcd experiment` command with `report [<run id>]`, which finds a run in any of the repository's labs, the latest when no id is given, and prints the lab's report with the kind of check each task used; the command page, the brief's surface chapter and the help group; guard entries that refuse an agent the start, its resumption and any write of an experiment's records; the refusal, exit 2, where there is no terminal or no check to score by, naming `experiment.check`
   - packages: internal/surface/cli, internal/core/experiment, internal/core/guard, commands, .abcd/development/brief/04-surfaces
   - tests: the report of a recorded run by id and as the latest; an unknown id is exit 2; the guard refuses the bare command, the resumption under any program name and a write below an experiment's records, and allows the report; the surface and reach audits pass with the new verb
   - needs: 1
7. The Manual path, from the first question to a real run
   - builds: the header and step tree; Build, Pick, Work, Reviewer, Builders, Tries, Time and Start with their wording; Pick offering Manual alone until the Random and Repeat steps land; the Start plan; the `Started` line when the run is recorded and the `Finished` or `Failed` line with the time taken when the last try ends; until the next step lands, ESC leaves at any question with nothing started
   - packages: internal/surface/cli, internal/core/experiment
   - tests: in a pseudo-terminal, every screen against a stored picture of it at 80 columns in colour; any key but y at Start starts nothing; y starts one run through a stand-in runner and the end screen follows with nothing typed; exits 0, 130 and 2
   - needs: 2, 3, 4, 5, 6
8. Going back, wrong submits and narrow terminals
   - builds: ESC to the question before with every answer, cursor row and tick kept, and answers that rest on a changed one dropped; the red line on each wrong submit; long values broken under their row; the plain-text marks where there is no colour or no Unicode
   - packages: internal/surface/cli
   - tests: ESC from each screen back to the first and forward again changes no answer; each wrong submit draws its one red line and loses no tick; changing Build drops only the work it no longer covers; stored pictures at 40 columns, without colour and in plain ASCII
   - needs: 7
9. A try that never ran is told apart
   - builds: a trial status for a copy the harness ended before the model could work, with its reason, read from what the runner reports (a program missing, a login or a path refused, the route's outage); such a copy is in no rate, seeds nothing and is not reviewed
   - packages: internal/core/matrix, internal/core/runner
   - tests: each reason gives not run, a limit reached and an unchanged copy do not; a recorded session that ended on a refused path, as 20 of the 14 December copies did, reads as not run; an older run's records still read
   - needs: 2
10. The reviews ask themselves
   - builds: when a task's last try is in, its review drawn and the reviewer asked for each copy with no second command; a reviewer's failure reported beside the copies it left unread; the run finished only when the last review is in
   - packages: internal/core/matrix, internal/core/experiment
   - tests: a run started once ends with every reviewable copy read; nothing in a request names the builder; a reviewer that fails on one copy still reads the rest; a run in which nothing could be reviewed ends and says so
   - needs: 3, 9
11. The findings on the end screen
   - builds: per builder, the tries passed of those tried with the count coloured, the median minutes, how many copies the reviewer found no defect in, the tries not run or set aside, and the peak load where the run holds readings; the line saying there are too few tries to rank; `Failed` in red when any try did not run; no pair ranked in the report of a quick look
   - packages: internal/core/experiment, internal/core/matrix, internal/surface/cli
   - tests: figures over a recorded run with an odd and an even number of tries, one not run, one set aside and one unread; a builder with no try run shows 0/0 and no median; green, orange and red; a quick look ranks nothing; stored pictures of the end screen, every line from the margin
   - needs: 7, 10
12. A first experiment on real models
   - builds: nothing new but the fixes it calls for, each with a test: one small intent, two builders and one try each, one builder local, started by the person from the command and left alone to its end, once the harness launch fault of 14 December is fixed; a note of what was measured, with the minutes per try and the context length each model was given and used
   - packages: internal/core/experiment, internal/core/matrix, .abcd/development/research/notes
   - tests: the run's own records show every planned copy launched, checked and read from one `y`; none is not run for a refused path; the end screen captured from the live session
   - needs: 8, 11
   - waits on: a reviewer on a route with a key of its own, or itd-2612131718202044's subscription runner
13. The Local step
   - builds: the step asked when two or more local builders are ticked, One model at a time chosen at the start, and Combine as a grey row with its reason; its value in the tree
   - packages: internal/surface/cli
   - tests: absent with one local builder, present with two, gone again when one is unticked after going back; the grey row is never reached by the arrow keys; a stored picture
   - needs: 8
14. The run records the processor, free memory and swap
   - builds: a recorder the run owns, started and stopped with it, that reads every 15 seconds, appends each reading to the run's records with the tries running then, and gives the peaks per run and per builder; its first three readers
   - packages: internal/core/matrix, internal/core/machineload, internal/core/experiment
   - tests: readings keep their times over a fake clock and name the running try; a reader that fails stores a missing value and never stops the run; nothing is left running after the run ends or is stopped; free memory is given as its lowest; a run with no local builder holds these three
   - needs: 2
15. The run records the graphics chip, the model server and the power
   - builds: readers for graphics chip use and memory, the model server's memory, tokens per second and power draw, each tried once before it is offered, with the reason when this machine gives it only to an administrator or not at all; abcd asks for no such right
   - packages: internal/core/machineload, internal/core/matrix, internal/core/experiment
   - tests: each reader over recorded output of the system's own tools, a malformed and an empty one included; one that cannot be read gives its reason and is never stored as zero; a model server that restarts during a run is found again; an unticked metric is not stored
   - needs: 14
16. The Metrics step and the Records row
   - builds: the step asked when a local builder is ticked, all selectable metrics ticked, none allowed; a metric this machine cannot read as a grey row with its reason; the tree's value and the Start plan's Records row in its four forms; the peak load in the end screen's rows
   - packages: internal/surface/cli, internal/core/experiment
   - tests: all, some and none reach the recorder as ticked and give their tree value and Records row; with no local builder the step is absent and the row reads `load` with the grey interval; the peak of each builder's own tries only
   - needs: 8, 11, 15
17. The Random path
   - builds: Sizes with the number ready of each, How many with no number above what is ready, and the draw, made once when the plan is shown, stored with the run and shown as its work
   - packages: internal/surface/cli, internal/core/experiment
   - tests: a draw holds only ready items of the ticked sizes, each once; an item of no size is never drawn; going back and changing the sizes draws again and going forward unchanged does not; the report names the items drawn; stored pictures
   - needs: 8
18. The Repeat path
   - builds: the list of earlier runs across the repository's labs, newest first, those made by the lab's own verbs included; the earlier run's work, commit, hidden tests where it kept them, reviewer, builders, tries and limit as the starting answers; the Reviewer step skipped, or asked with its red line when that model is gone; an earlier run whose commit this checkout no longer has drawn grey with the reason
   - packages: internal/surface/cli, internal/core/experiment, internal/core/matrix
   - tests: ENTER through every prefilled step records the same declaration; another builder changes only the builders; a second run at one commit starts; a missing reviewer, builder or commit; a run recorded before this spec; stored pictures
   - needs: 8
19. An earlier run's details
   - builds: the details screen on `d`: run, work, builders, reviewer, tries, results and metrics, its columns aligned across rows; ESC back to the same row of the list
   - packages: internal/surface/cli, internal/core/experiment
   - tests: the details of a run with all readings, with some and with none, which reads not recorded; a run with tries that never ran; a run's text holding control characters is drawn masked; stored pictures, one at 40 columns
   - needs: 11, 15, 18
20. A thinking level reaches each model
   - builds: the levels each route accepts, held in one table with the page of primary documentation each rests on, checked again when the step is built; the level carried into every copy's request and the reviewer's, and passed by each runner that can pass it
   - packages: internal/core/runner, internal/core/matrix, internal/core/experiment
   - tests: for each runner, the level chosen is in the command or configuration it starts with; a level it cannot pass is refused before the run is recorded; a builder and a reviewer of one model keep two levels; a run with no level chosen starts as it does now
   - needs: 1
21. The Thinking step
   - builds: the step with left and right, its defaults, its grey `not available`; the Thinking row of the Start plan in its forms; the Repeat path's levels
   - packages: internal/surface/cli, internal/core/experiment
   - tests: only the levels of the model's route are reached by left and right; a model with a switch only starts at on; a model with no control is skipped by the arrow keys, and a list of none still takes ENTER; levels survive ESC and back; a Repeat starts from the earlier levels; stored pictures
   - needs: 18, 20
22. Every try's settings are recorded and shown
   - builds: the settings on the trial's record (thinking level, temperature, top-p, top-k, seed, maximum output, context length, and the quantisation with the server's version, or the model's snapshot), each with whether it was set, reported or not available, read from each route's own report after a check against its documentation; the Settings rows of the details screen
   - packages: internal/core/matrix, internal/core/runner, internal/surface/cli
   - tests: recorded reports of each route give the settings they hold; one a route does not expose is stored and shown as not available and never as a default; an older trial with none reads; the rows wrap when the terminal is narrow
   - needs: 19, 20
23. Leaving a run and coming back
   - builds: Ctrl-C, a closed window and a lost terminal stop the running tries and the recorder and keep every finished try; the stopped line where a terminal is left; `abcd experiment resume`, on the one unfinished run or a named one, at a terminal only, which makes each cut-short try again in a fresh copy, records that it did, carries on the recorder and ends on the same end screen
   - packages: internal/core/matrix, internal/core/experiment, internal/surface/cli, commands
   - tests: a run stopped in the middle of a try, resumed, ends with every try present once and the cut-short one marked as made again; no process of the run outlives it; a second resume while one runs is refused, exit 3; a finished run and no run at all each say so; two unfinished runs are listed by id
   - needs: 11, 14
24. The whole command proven, and its guide
   - builds: the fixes a full run calls for, each with a test: two intents, two local builders and one on another route, three tries, all metrics, stopped once and resumed, then repeated with another builder; the user guide page with what passed means and what a comparison across routes does not show; the time notes and the 60 minute default looked at again against the minutes measured
   - packages: internal/core/experiment, internal/surface/cli, docs, commands, .abcd/development/research/notes
   - tests: the run's records answer each of the intent's criteria one by one, listed in the note; the docs check passes on the guide; the live screens captured from the session
   - needs: 12, 13, 16, 17, 21, 22, 23
   - waits on: the same routes as step 12
