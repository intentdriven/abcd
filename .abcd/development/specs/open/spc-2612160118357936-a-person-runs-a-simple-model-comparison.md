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

**Order.** Steps 1 to 10 give a usable path: a person picks intents by hand,
starts, and real models build real copies that are checked, each in an environment
of its own, held to the cap and stopped cleanly. Step 11 runs it on real models
before anything is built on its results. Steps 12 to 15 close it with going
back, the reviews and the findings. The rest widen it. A step of the design that is
not built yet is absent from the step tree, and its row from the Start plan, never
drawn as a screen that does nothing. Until step 10 calls them, the new package's
functions stay unexported, since the reach audit refuses an exported core function no
front door uses.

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
subscription model as a reviewer or a builder is itd-2612160144594427's, a draft that
waits for the product thinker's yes (dcn-2612160134342588); until it ships the
subscription rows are grey with the reason, and an experiment's reviewer needs a
route with a key of its own; without one it runs without reviews and says so.
Adding a local model is iss-2612131720077122's, and the load gate's blindness to a
local model iss-2612131735552461's. Running two local models at once is nobody's
until the product thinker asks for it.

**Follow-ups of the first run, and where they go.** Approving and launching apart:
step 1. The lab refusing a second build at one commit: step 1, proven by step 20.
Adding a local model by script: iss-2612131720077122. No load recording: steps 16 and 17.
A model with no pin refused only at the plan: step 8. The plan naming one ready
command: gone, since the command is the start.

## Acceptance criteria and the steps that meet them

| Criterion, in the intent's order | Steps |
| --- | --- |
| 1. every screen as designed | 7, 10, 12, 14, 15, 18, 19, 20, 21, 23 |
| 2. one `y` runs everything | 1, 10, 11, 14 |
| 3. nothing offered that the lab refuses | 5, 8, 10, 17, 18, 22, 23 |
| 4. one local model at a time, remote beside, limits kept | 2, 10 |
| 5. load read every 15 seconds and stored | 16, 17, 18, 21 |
| 6. findings on the same screen | 9, 14, 15, 18 |
| 7. a try that never ran is not a failure | 13, 15 |
| 8. declared checks, shown before the yes | 6, 9, 10, 15 |
| 9. too few tries | 1, 15 |
| 10. stopped cleanly, and returned to | 4, 10, 14, 25 |
| 11. thinking levels and recorded settings | 22, 23, 24 |
| 12. Random | 8, 19 |
| 13. Repeat | 1, 20 |
| 14. an agent does not start one | 9, 25 |
| 15. each try's environment, and nothing left running | 3, 4 |
| 16. the cap | 5, 8, 15 |

## Footprint

- packages: internal/core/experiment, internal/core/matrix, internal/core/runner, internal/core/lab, internal/core/machineload, internal/core/guard, internal/procgroup, internal/surface/cli, internal/surface/cli/ask, commands, .abcd/development/brief/04-surfaces, docs
- tests: pseudo-terminal tests that drive every screen key by key, core tests over runs recorded in a lab with a stand-in runner, and two proofs on real models the person runs (steps 11 and 26)

## Steps

1. A set of answers becomes a recorded and launched run in one act
   - builds: the answers (tasks, reviewer, builders, tries, limit, metrics, levels) and the start, which writes the declaration, mints and checks the lab at a given commit, shows the plan's digest to its caller for consent, records the run and calls the launcher; the count of tries, the time ceiling and the cost for the Start screen; one or two tries accepted in a declaration marked as a quick look, the lab's own pilot of three to five otherwise as now; no name exported before a front door calls it; an answer refused when it is empty, too long or carries a control, bidirectional or zero-width character, as the declaration refuses a command's word; a run whose driving abcd is not the lab's own build recorded with its digest in place of a refusal
   - packages: internal/core/experiment, internal/core/matrix, internal/core/lab
   - tests: answers for two intents, two builders and three tries record one run whose copies number twelve, with no id passed in by the caller; a changed plan between showing and starting is refused; a declaration of two tries is refused unless it is a quick look; two experiments at one commit both start; each kind of answer is refused with such a character in it; the ceiling of two intents, four local builders, three tries and 60 minutes is 24 hours
   - needs: none
2. Local tries run one at a time, remote ones beside them, each to its limit
   - builds: lanes in the launcher in place of the one loop: one lane for all local models, one for each remote route, the run's own concurrency bounding the remote lanes together; the chosen limit carried into each copy's request, ending that copy and no other
   - packages: internal/core/matrix, internal/core/runner
   - tests: with a stand-in runner, never two local copies at once at any concurrency, and a remote copy starts while a local one is running; a copy past its limit is stopped, recorded as tried and not passed, and the next one starts; a run the lab's own verbs launch keeps its runner's limits
   - needs: 1
3. A cell's environment holds only what it needs
   - builds: one function that gives every matrix cell its environment: the named list the drive's walled launch already carries, proxy addresses without their credentials, and the one key its own route names, and nothing else; the walled launch keeps using the same function and list, and the fence (spc-2610161751056096) sets its own variables over what this function returns; what a cell can reach on disk stays the fence's
   - packages: internal/core/runner, internal/core/matrix
   - tests: a cell of each route started through a stand-in harness that prints the names it was given holds exactly the list and its own route's key; a key for another route, a forge token and an unknown variable are absent, for a builder and a reviewer; a local cell holds no key but its own server's; a walled launch's environment is unchanged
   - needs: none
4. Nothing a run started outlives it
   - builds: the supervisor the hidden tests' run already has, moved to one place and put around every cell's harness, so that the group ends when abcd's end of its pipe closes or its backstop passes, the backstop being the longest run the load gate allows for the limit chosen (`LongestRun`) and a margin, never the limit itself; each group's leader and its start time written to the run's records while it lives; the local model server abcd started for the run held the same way
   - packages: internal/core/runner, internal/core/matrix, internal/procgroup
   - tests: abcd killed with SIGKILL in the middle of a try leaves neither the harness nor its child alive, and the same for a review and for the model server; a harness's exit status, output and limit are read through the supervisor as before; a try that waited at the load gate past its limit is not ended by the backstop; the hidden tests' own cases still pass; a process that left the group is named as the known limit it is
   - needs: 3
5. The spending stops at the cap
   - builds: the run's spending added up while its copies run, from the cost each harness reports step by step, and every metered copy in flight ended when the total reaches the cap; a harness that reports its cost only at its end given five times its declared price, never more than what is left of the cap and all that is left where none is declared, as its own budget limit (dcn-2612231237584852), that remainder held as reserved while it runs and counted as spent where it ends without a cost reported, where its primary documentation offers one, and its models not selectable where it does not; the reviewer's readings held back and counted as a builder's copies are; a step that reports tokens and a cost of zero counted at the person's price for the copy, once, or the copy ended where that passes the cap; an experiment's start refused for a metered cell with no price or no cap, while the lab's own plan keeps its rule
   - packages: internal/core/experiment, internal/core/matrix, internal/core/runner
   - tests: a stand-in that reports a step over the cap is ended in the middle of its copy and nothing metered starts after it, while a local lane goes on; two copies in flight are counted together; beside a copy that reports by step, one that reports at its end holds its remainder, so the first cannot spend it, and an end with no cost settles at that remainder; a step with tokens and a cost of zero is never counted as free; a reviewer's answer that would pass the cap is not asked; each harness's way of reporting is covered by its recorded output, one unreadable step included, which ends the copy; an experiment with an unpriced builder or reviewer is refused, and the lab's own verbs plan as before
   - needs: 2
6. The repository's own check scores a try
   - builds: the committed setting `experiment.check`, read and validated at the frozen commit; its command carried in the declaration, so that the plan's digest covers it, with the consent line the lab gives hidden tests; the command run in an export of the copy where the task has no hidden tests, under the bounds hidden tests have; an unchanged copy scored as not passed; a copy that edited a test file the frozen commit holds scored all the same and flagged with the files, as is an edit to a file the check command's words name or its program reads by default (a Makefile for make), while under hidden tests it stays excluded; the kind of check stored with the trial
   - packages: internal/core/matrix, internal/core/experiment
   - tests: a failing, a passing and an unchanged copy score as expected; a copy that edited an existing test is counted and flagged under the declared check and excluded under hidden tests; a copy that edited the Makefile or the script the command names is flagged; the other rules of the compliance check still exclude under both; a check changed between showing and starting changes the digest and is refused; a setting changed inside a copy is not the one run; a setting that is empty, not a list of words or over its bounds is refused by name
   - needs: 1
7. The shared question code draws the approved lists
   - builds: in `internal/surface/cli/ask`, for every caller: the yellow pointer and yellow label in place of the inverted bar, a grey row that cannot be chosen and is passed over, a pick-one and a pick-exactly-one list, the key line, remembered answers, ESC and the interrupt, the hidden cursor, and a writer whose every line break returns to the margin and which masks every escape, control, bidirectional and zero-width character in text that is not the screen's own
   - packages: internal/surface/cli/ask
   - tests: a label, a note, a red line and a tree value each holding an escape sequence are drawn masked in raw mode and move nothing; in a pseudo-terminal, no reverse-video code on any list and the connect questions still pass; a grey row is never under the cursor; a key with no meaning changes no byte on the screen; the cursor is shown again after ENTER, ESC, the interrupt and a panic; replaying the output gives every line the column the design gives it, in raw mode and after
   - needs: none
8. What each step may offer is read from the lab's own checks
   - builds: the catalogue of models (name, route, detail, whether it can review, whether it can build, and the reason when it cannot), asked of the matrix's plan checks one model and role at a time, so that a missing pin, a route with no key, a model the allowlist refuses and a reviewer the lab does not confine each give their reason; the catalogue of ready issues and intents at a commit with their short titles and derived sizes; issues carried as a kind the lab does not yet accept, whose rows are grey with the reason; the person's own price for one copy of a metered model, read from the machine setting `matrix.cost_per_copy` by model and put in the declaration, and a metered model with no price or no spending cap set grey with the reason; subscription models grey with the reason
   - packages: internal/core/experiment, internal/core/matrix
   - tests: each refusal of the plan has a model that draws it and is not selectable; every selectable pair of reviewer and builders plans without a refusal; the size rule over one, two and three packages, a landed step left out and no package named; an intent with an open question or an unshipped blocker, and an issue the drain rule would not take, are absent; a price in the repository's own configuration is ignored; a model with no price, or with no cap, cannot be chosen
   - needs: 1
9. The verb, its report and its guard
   - builds: the `abcd experiment` command with `report [<run id>]`, which finds a run in any of the repository's labs, the latest when no id is given, and prints the lab's report with the kind of check each task used; the command page, the brief's surface chapter and the help group; guard entries that refuse an agent the start, its resumption and any write of an experiment's records; the command's own refusal, exit 2, to start or resume wherever the environment carries one of `AgentSessionMarkers` or a variable beginning `ABCD_STAGE_`, whatever program name it was started under, a filter for a cooperating agent's mistakes and said to be no more in the page and the chapter; the refusal, exit 2, where there is no terminal or no check to score by, naming `experiment.check`
   - packages: internal/surface/cli, internal/core/experiment, internal/core/guard, commands, .abcd/development/brief/04-surfaces
   - tests: the report of a recorded run by id and as the latest; an unknown id is exit 2; the guard refuses the bare command, the resumption under any program name and a write below an experiment's records, and allows the report; with a session marker set and a pseudo-terminal given, the start refuses before its first question when run through `go run`, from a renamed build and from a wrapper script, and a typed y reaches nothing; the surface and reach audits pass with the new verb
   - needs: 1
10. The Manual path, from the first question to a real run
   - builds: the header and step tree; Build, Pick, Work, Builders, Tries, Time and Start with their wording; Pick offering Manual alone until the Random and Repeat steps land, and no Reviewer step until the reviews land; the Start plan with its Check row; the `Started` line when the run is recorded and the `Finished` or `Failed` line with the time taken when the last try ends; an interrupt, a termination and a hangup caught as the lab's launch catches them, which stop every runner with its process group, keep the finished tries and print the stopped line; until the next screens land, ESC leaves at any question with nothing started
   - packages: internal/surface/cli, internal/core/experiment
   - tests: in a pseudo-terminal, every screen against a stored picture of it at 80 columns in colour; any key but y at Start starts nothing; y starts one run through a stand-in runner and the end screen follows with nothing typed; Ctrl-C and a closed terminal in the middle of a try each leave no process of the run alive, a runner's own child included, and every finished try kept; an item's title holding an escape sequence is drawn masked on the Work and Start screens; exits 0, 130 and 2
   - clears away: the lab `prepare` minted, through its `discard`, on every way out before a run is recorded: any key but y at Start, ESC, an interrupt, a termination or a hangup at Start, and a start refused after the y
   - needs: 2, 3, 4, 5, 6, 7, 8, 9
11. A first run on real models, builders only
   - builds: nothing new but the fixes it calls for, each with a test: one small intent, two builders, one of them local, and one try each, started from the command and left alone to its end; a note of what was measured, with the minutes per try and the context length each model was given and used
   - packages: internal/core/experiment, internal/core/matrix, .abcd/development/research/notes
   - tests: the run's own records show both copies launched and checked from one `y`, neither ended on a refused path; the end screen captured from the live session
   - needs: 10
   - waits on: nothing now. The opencode launch that could not reach its own receipt is fixed (iss-2612160104546713); its run with a real local model is still owed (iss-2612160308178690), and this step can supply it
   - run by: the person, at their own terminal, since the command refuses an agent; a lane prepares it, reads its records and makes the fixes
12. Going back, wrong submits and narrow terminals
   - builds: ESC to the question before with every answer, cursor row and tick kept, and answers that rest on a changed one dropped; the red line on each wrong submit; long values broken under their row; the plain-text marks where there is no colour or no Unicode
   - packages: internal/surface/cli
   - tests: ESC from each screen back to the first and forward again changes no answer; each wrong submit draws its one red line and loses no tick; changing Build drops only the work it no longer covers; stored pictures at 40 columns, without colour and in plain ASCII
   - needs: 10
13. A try that never ran is told apart
   - builds: the lab's `not_started` status, which covers a route's outage today, widened to every copy the harness or the route ended for a reason that is not the model's (a program missing, a login refused, the spending cap, or a refusal of what abcd itself told that copy to do, the read of its brief or the write of its receipt, and never of a folder or a shell call, dcn-2612161359197988), each with its reason; such a copy is in no rate, seeds nothing and is not reviewed, and is shown to the person as not run; a copy that ended on any other refused path tried, not passed and flagged with that path
   - packages: internal/core/matrix, internal/core/runner
   - tests: each reason gives not run, a limit reached and an unchanged copy do not; a recorded session that ended on its own receipt's path reads as not run however many steps the model had made; one that ended on a path the model chose, a sibling of the receipt and a link to it among them, is tried and flagged; a path in the model's own text never counts as one abcd named; an outage is retried on its pin as now; an older run's records still read
   - needs: 2, 5, 11
14. The reviews ask themselves
   - builds: the Reviewer step, with its wording and its default; where no model can review on this machine, a run without reviews, said on the Reviewer step with the reasons and what to set up, in the Start plan and in the summary; when a task's last try is in, its review drawn and the reviewer asked for each copy with no second command; a reviewer's failure reported beside the copies it left unread; the run finished only when the last review is in
   - packages: internal/core/matrix, internal/core/experiment, internal/surface/cli
   - tests: a run started once ends with every reviewable copy read; nothing in a request names the builder; a reviewer that fails on one copy still reads the rest; a run in which nothing could be reviewed ends and says so; none ticked draws the red line; with no reviewer to choose, ENTER goes on, y starts a run that ends with no review asked, and the step, the plan, the summary and the report each say so; with one to choose, the step cannot be passed without it; an interrupt during a review leaves no process alive; a stored picture of the step
   - needs: 6, 10, 11, 13
15. The findings on the end screen
   - builds: per builder, the tries passed of those tried with the count coloured, the median minutes, how many copies the reviewer found no defect in, the tries not run, set aside, or flagged for editing an existing test, and the peak load where the run holds readings; the line saying there are too few tries to rank the builders, drawn whenever the lab's report ranks no pair; `Failed` in red when any try did not run; no smallest difference declared by the command, so the lab ranks no pair until a person declares one in the lab's own verbs
   - packages: internal/core/experiment, internal/core/matrix, internal/surface/cli
   - tests: figures over a recorded run with an odd and an even number of tries, one not run, one set aside and one unread; a builder with no try run shows 0/0 and no median; green, orange and red; the line is there at one, three and five tries where no pair is ranked and gone where one is; a not-run reason holding an escape sequence is drawn masked; the cap reached is said once; stored pictures of the end screen, every line from the margin
   - needs: 10, 11, 14
16. The run records the processor, free memory and swap
   - builds: a recorder the run owns, started and stopped with it, that reads every 15 seconds, appends each reading to the run's records with the tries running then, and gives the peaks per run and per builder; its first three readers
   - packages: internal/core/matrix, internal/core/machineload, internal/core/experiment
   - tests: readings keep their times over a fake clock and name the running try; a reader that fails stores a missing value and never stops the run; nothing is left running after the run ends or is stopped; free memory is given as its lowest; a run with no local builder holds these three
   - needs: 2
17. The run records the graphics chip, the model server and the power
   - builds: readers for graphics chip use and memory, the model server's memory, tokens per second and power draw, each tried once before it is offered, with the reason when this machine gives it only to an administrator or not at all; abcd asks for no such right
   - packages: internal/core/machineload, internal/core/matrix, internal/core/experiment
   - tests: each reader over recorded output of the system's own tools, a malformed and an empty one included; one that cannot be read gives its reason and is never stored as zero; a model server that restarts during a run is found again; an unticked metric is not stored
   - needs: 16
18. The Local and Metrics steps and the Records row
   - builds: the Local step, asked when two or more local builders are ticked, with Combine as a grey row and its reason; the Metrics step, asked when one is, all selectable metrics ticked and none allowed, a metric this machine cannot read as a grey row with its reason; both values in the tree; the Start plan's Records row in its four forms; the peak load in the end screen's rows
   - packages: internal/surface/cli, internal/core/experiment
   - tests: Local absent with one local builder and gone again when one is unticked after going back; a grey row is never reached by the arrow keys; all, some and none reach the recorder as ticked and give their tree value and Records row; with no local builder both steps are absent and the row reads `load` with the grey interval; the peak of each builder's own tries only; stored pictures
   - needs: 12, 15, 17
19. The Random path
   - builds: Sizes with the number ready of each, How many with no number above what is ready, and the draw, made once when the plan is shown, stored with the run and shown as its work
   - packages: internal/surface/cli, internal/core/experiment
   - tests: a draw holds only ready items of the ticked sizes, each once; an item of no size is never drawn; going back and changing the sizes draws again and going forward unchanged does not; the report names the items drawn; stored pictures
   - needs: 12
20. The Repeat path
   - builds: the list of earlier runs across the repository's labs, newest first, those made by the lab's own verbs included; the earlier run's work, commit, hidden tests where it kept them, reviewer, builders, tries and limit as the starting answers; the Reviewer step skipped, asked with its red line when that model is gone, or asked with nothing preselected when the earlier run had no reviews and one can run now; an earlier run whose commit this checkout no longer has drawn grey with the reason
   - packages: internal/surface/cli, internal/core/experiment, internal/core/matrix
   - tests: ENTER through every prefilled step records the same declaration; another builder changes only the builders; a second run at one commit starts; a missing reviewer, builder or commit; an earlier run without reviews, where a reviewer can run now and where none can; a run recorded before this spec; an earlier run's text holding an escape sequence is drawn masked in the list; stored pictures
   - needs: 12, 14
21. An earlier run's details
   - builds: the details screen on `d`: run, work, builders, reviewer, tries, results and metrics, its columns aligned across rows; ESC back to the same row of the list
   - packages: internal/surface/cli, internal/core/experiment
   - tests: the details of a run with all readings, with some and with none, which reads not recorded; a run made without reviews, whose Reviewer row reads `no reviews`; a run with tries that never ran; a run's text holding control characters is drawn masked; stored pictures, one at 40 columns
   - needs: 15, 17, 20
22. A thinking level reaches each model
   - builds: the levels each route accepts, held in one table with the page of primary documentation each rests on, checked again when the step is built; the level carried into every copy's request and the reviewer's, and passed by each runner that can pass it
   - packages: internal/core/runner, internal/core/matrix, internal/core/experiment
   - tests: for each runner, the level chosen is in the command or configuration it starts with; a level it cannot pass is refused before the run is recorded; a builder and a reviewer of one model keep two levels; a run with no level chosen starts as it does now
   - needs: 1
23. The Thinking step
   - builds: the step with left and right, its defaults, its grey `not available`; the Thinking row of the Start plan in its forms; the Repeat path's levels
   - packages: internal/surface/cli, internal/core/experiment
   - tests: only the levels of the model's route are reached by left and right; a model with a switch only starts at on; a model with no control is skipped by the arrow keys, and a list of none still takes ENTER; levels survive ESC and back; a Repeat starts from the earlier levels; stored pictures
   - needs: 20, 22
24. Every try's settings are recorded and shown
   - builds: the settings on the trial's record (thinking level, temperature, top-p, top-k, seed, maximum output, context length, and the quantisation with the server's version, or the model's snapshot), each with whether it was set, reported or not available, read from each route's own report after a check against its documentation; the Settings rows of the details screen
   - packages: internal/core/matrix, internal/core/runner, internal/surface/cli
   - tests: recorded reports of each route give the settings they hold; one a route does not expose is stored and shown as not available and never as a default; an older trial with none reads; the rows wrap when the terminal is narrow
   - needs: 21, 22
25. Coming back to a run
   - builds: `abcd experiment resume`, on the one unfinished run or a named one, for the person at a terminal only as the start is, which first shows the Start plan with what is left of the tries, time and cost and waits for `y`, refuses when the plan rebuilt from the run no longer gives the digest first approved, proves every process group the run recorded gone, by its leader and start time, before it makes a copy, makes each cut-short try again in a fresh copy, records that it did, carries on the recorder and ends on the same end screen; the stopped line gaining the command to come back
   - packages: internal/core/matrix, internal/core/experiment, internal/surface/cli, commands
   - tests: a run stopped in the middle of a try, resumed, ends with every try present once and the cut-short one marked as made again; a run whose abcd was ended with SIGKILL resumes with every recorded group proved gone first, and is refused by name while one lives; any key but y starts nothing; a check, a route, a price or a cap changed since the approval is refused naming it; a recorded number now held by another program is not taken for the run's; a second resume while one runs is refused, exit 3; an agent's session is refused; a finished run and no run at all each say so; two unfinished runs are listed by id
   - needs: 4, 9, 15, 16
26. The whole command proven, and its guide
   - builds: the fixes a full run calls for, each with a test: two intents, two local builders and one on another route, three tries, all metrics, a reviewer, stopped once and resumed, then repeated with another builder; the user guide page with what passed means, what the declared check runs as, that a try can read files under the person's home folder until the fence (spc-2610161751056096) ships, and what a comparison across routes does not show; the time notes and the 60 minute default looked at again against the minutes measured
   - packages: internal/core/experiment, internal/surface/cli, docs, commands, .abcd/development/research/notes
   - tests: the run's records answer each of the intent's criteria one by one, listed in the note; the docs check passes on the guide; the live screens captured from the session
   - needs: 18, 19, 23, 24, 25
   - waits on: a reviewer the lab takes, which is a model on the claude runner with a key of its own and no pin, and a builder on a remote route with a key; a subscription serves for both once itd-2612160144594427 ships
   - run by: the person, at their own terminal, as the first run is
