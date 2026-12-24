---
id: itd-2612141509467149
slug: a-person-runs-a-simple-model-comparison
spec_id: spc-2612160118357936
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612131718202044, itd-2610161733316518]
severity: minor
origin: researcher-authored
production_mode: hand-written
impact: additive
---

# A person runs a simple model-comparison experiment from one command

## Press Release

> A person compares models on their own work with one command, `abcd experiment`. abcd asks what to build, which model reviews and which models build, offering only the models and choices it can run on this machine. It shows the plan, waits for one `y`, and then does the rest: it makes a separate copy of the project for every try, runs each builder on each task, has the reviewer read the results without being told who wrote them, and records what the machine was doing every 15 seconds while the local models ran.
>
> When the last try ends, the same screen shows what was found for each builder: how many tries passed of those tried, what the reviewer made of them, the median minutes a try took, and the peak load on the machine. Nothing is copied from one command to the next, and no script is written by hand. An earlier experiment can be picked from a list and run again with another model in it.

## Why This Matters

Which model should do which job is a question a person can answer for their own project only by trying the models on it. abcd can already run such a comparison (itd-2610161733316518), but the first one that mixed local models took three failed attempts, two hand-written scripts and a run id copied from one command into the next before it started, and then a person had to start a load recorder by hand. Someone who wants to know whether a smaller or local model is good enough for small fixes gives up long before that.

One command that asks, shows the plan and runs it removes that cost, and it removes the mistakes that come with it: a choice the lab would refuse is never offered, and a try that never really started is not counted against the model.

## What It Looks Like

The product thinker approved the screens of `abcd experiment` on 14 Dec 2026 after trying an interactive mock. This section holds the whole of that design, its wording included, so the build needs nothing else. Where the engine's facts changed a line since, "Changes since the approval" lists it.

### Rules for every screen

- **Header.** Each screen opens with `abcd experiment  <version>`, then the steps on the chosen path as a tree (`├─`/`└─`), grey. Only steps on the path taken appear. The current step's value is blue (`…` until answered); answered steps show their value; later steps show `·`.
- **Left edge.** Every line break returns to the margin, on every screen, in raw mode and after it: no line is shifted right by where the line before it ended. The design's own two-space indent is drawn from the margin.
- **No cursor.** The terminal cursor is hidden while the screens run and shown again on every way out.
- **ESC is the only back.** No list has a Back row. Going back keeps every earlier answer: the list cursor starts on the remembered answer and the ticks stay.
- **One key line per screen**, always starting with `ESC back`:
  - a pick-one setting: `ESC back   ↑↓ choose   ENTER select`
  - a tick list (models, work items, sizes, metrics): `ESC back   ↑↓ choose   SPACE select   ENTER done`
  - the Earlier list: `ESC back   ↑↓ choose   d details   ENTER select`
  - Thinking: `ESC back   ↑↓ choose   ←→ level   ENTER done`
  - the details screen: `ESC back`
  - Start: `ESC back   y start`
  - No "Type a number…" footer appears anywhere.
- **The row under the cursor** is marked by a yellow `›` before it, on every kind of list. Its label is yellow too; its grey note stays grey. There is no inverted or highlighted bar.
- **Colours.** Labels are plain; every explanation is grey; only the current step's tree value is blue. Pass counts are green when every try passed, orange when some failed, red when none passed. Errors are a red `✗` line.
- **Only valid keys act.** Any other key does nothing and echoes nothing.
- **A wrong submit** (ENTER with nothing ticked, say) redraws the same screen with one red `✗ <rule>` line above the question.
- **Two kinds of list.** A setting (what to build, how to pick, how many, tries, time) is a pick-one list where ENTER selects. Things (sizes, work items, models, metrics) are a tick list where SPACE ticks or unticks and ENTER is done. The reviewer takes exactly one: SPACE moves the single `●`.
- **A row that cannot be chosen** is drawn wholly grey with its reason as its note, and ↑↓ passes it.
- **Estimates** are written `(~30 h)` and `(~$3.60)`; the Start plan gives each its own row.

### The steps, in order

Each step is given as its tree label, its question, and its rows with their grey notes. A word between asterisks is drawn bold yellow inside the question.

1. **Build**: `What should it build?` (setting)
   - `Issues`: open issues ready to build; grey until the lab takes an issue as a task, as `Both` is
   - `Intents`: planned intents with a ready spec
   - `Both`: issues and intents together
2. **Pick**: `Which issues to build?`, `Which intents to build?` or `Which issues and intents to build?` (setting)
   - `Random`: you choose the sizes and how many
   - `Repeat`: previous experiment with new models
   - `Manual`: select the ones to build
3. The path splits on Pick:
   - **Random:** **Sizes**: `Which sizes may it pick from?` (tick list, at least one; else `✗ tick at least one size`): `Small`: a few files · N ready; `Medium`: a package or two · N ready; `Large`: across packages · N ready. Then **How many**: `How many should it pick?` (setting, starting on 3): `1`, `2`, `3`, `5`, each noted as that number of items, picked at random. A number above the ready items of the ticked sizes is not offered.
   - **Repeat:** **Earlier**: `Which experiment should it repeat?` (setting; see below).
   - **Manual:** **Work**: `Which should it build?` (tick list, at least one; else `✗ tick at least one issue or intent`). Ready items filtered by Build, each labelled `<id>  <short title>` with the size alone in grey.
4. **Reviewer**: `Which model *reviews* every try?` (exactly one, starting on Opus 5.5 when it is on offer; else `✗ choose one reviewer`). When no model can review on this machine, every row is grey with its reason, a grey line under the question reads `no reviewer can run here: the experiment runs without reviews` with what to set up, ENTER goes on, and the tree shows `no reviews`.
5. **Builders**: `Which model(s) *build* every try?` (tick list, at least two; else `✗ select at least two models`). Each builder is compared with every other; none is the baseline. Each model's label is plain and its grey note is `<route> (<detail>)`, such as `local (20 GB)`, `subscription` or `Vertex (~$0.40 a try)`. Subscription models are grey with the reason until itd-2612160144594427 ships.
6. **Local**: `How should the local models run?` Asked only when two or more local models are ticked. (setting, starting on the first row)
   - `One model at a time`: steadiest timings; the slowest
   - `Combine N models`: not available yet; the lab runs one local model at a time
7. **Metrics**: `What should it record while the local models run?` Asked whenever any local model is ticked. (tick list, all ticked by default, any number including none)
   - `GPU use`: how busy the graphics chip is
   - `GPU memory`: how much of its memory the models fill
   - `model server memory`: what the server holding the models takes
   - `free memory`: what is left for everything else
   - `swap`: memory pushed out to disk, which slows every try
   - `CPU load`: how busy the processor is
   - `tokens per second`: how fast each model writes
   - `power draw`: the watts the machine pulls
8. **Thinking**: `How much should each model think?` One row per chosen model, the reviewer first, then each builder, with its role in grey. Left and right cycle its level, shown as `‹ high ›` in yellow on the cursor's row. Only the levels its route accepts are offered. A model with no thinking control shows a grey `not available` and ↑↓ skips it. The reviewer starts at high and the builders at medium; a model with only a switch starts at on; a Repeat takes the earlier experiment's levels.
9. **Tries**: `How many times should each builder try each task?` (setting, starting on 3)
   - `1 try`: quickest; one result per builder
   - `3 tries`: shows whether a builder's result holds up
   - `5 tries`: the firmest comparison, and the longest
10. **Time**: `How long may each try run before it is stopped?` (setting, starting on 60 min)
    - `30 min`: small fixes
    - `60 min`: the usual limit
    - `90 min`: for medium work on local models
    - `2 h`: for large work on slow local models
11. **Start**: `Start the experiment?` The plan is a connected grey tree under the question, its values plain and its qualifiers grey. Only `y` or `Y` starts.

Tree values stay short: `Intents`, `Random`, `Small, Medium`, `3`, `14 Dec` (the Earlier step), `3 picked`, `Opus 5.5`, `3 builders`, `one at a time`, `all 8` or `5 of 8` or `none`, `set per model`, `3 each`, `60 min each`, `y`.

The Start screen of a run of two intents with four local builders, three tries each:

```
  abcd experiment  v0.20.0
  ├─ Build      Intents
  ├─ Pick       Manual
  ├─ Work       2 picked
  ├─ Reviewer   Opus 5.5
  ├─ Builders   4 builders
  ├─ Local      one at a time
  ├─ Metrics    all 8
  ├─ Thinking   set per model
  ├─ Tries      3 each
  ├─ Time       60 min each
  └─ Start      …

  Start the experiment?
  ├─ Tries     24
  ├─ Thinking  reviewer high, builders medium
  ├─ Time      ~24 h (at most, before the reviews)
  ├─ Cost      ~$3.60 (estimated)
  ├─ Check     make test (runs each try's code as you, not in a sandbox)
  ├─ Records   all metrics (every 15 s)
  └─ Account   <the OS user running it>

  ESC back   y start
```

- **Tries** is the work items times the builders times the tries. The reviewer's readings are not tries and are not counted.
- **Time** is a ceiling and not a forecast: the larger of (a) the local builders' tries times the limit, since local models run one at a time, and (b) the busiest remote route's tries times the limit, since remote routes run beside the local one. Two intents, four local builders, three tries and 60 minutes give 24 hours.
- **Cost** is reckoned from the price of one copy the person has set for each metered model on their own machine; a model's grey note shows the same price. A metered reviewer's readings are in it: the example is 24 readings by a reviewer priced at $0.15 a copy, its builders being local. A metered model with no price, or with no spending cap set, cannot be chosen, so there is always a figure. The run ends at the cap: the spending is added up while the tries run, and a try still running when it is reached is stopped and reported as not run. Local models add nothing to it.
- **Check** is the command that decides whether a try passed, word by word, or `hidden tests` when every task has them. It is inside what the `y` approves: a command that changed after the plan was shown starts nothing.
- **Reviews** is a row only where no reviewer can run: `no reviews`, with a grey `(no reviewer can run here)`. The Time row then reads `(at most)`.
- **Thinking** is `reviewer high, builders medium`, or `set per model` when the builders differ.
- **Records** is `all metrics`, `5 metrics` or `nothing`, with a grey `(every 15 s)` after the first two. With no local builder the Metrics step is not asked and the row is `load` with the grey `(every 15 s)`: the processor load, the free memory and the swap.

### The Earlier list and its details screen

- Each row's label is `<date>, <time limit>` (e.g. `14 Dec, 90 min`), with a grey note of the work, models and tries: `2 intents, 3 models, 3 tries`.
- `d` opens a details screen for the row under the cursor, under the same header and tree, headed by the row's label in bold. It shows a connected tree, labels grey and values plain, columns aligned across rows:
  - Run: the id plain, then the date and time grey.
  - Work: each item's short title plain, then its id grey.
  - Builders, and Reviewer, which reads `no reviews` for a run made without them.
  - Settings: one row per model, its thinking level plain, then the other recorded settings grey, for example `Opus 5.5   thinking high` then grey `temperature 1.0 · seed not available`, or `Ornith-1.0-35B   thinking on` then grey `temperature 0.6 · top-p 0.95 · seed 1214 · 4-bit`. Where a row would not fit the terminal, the grey part goes on a line of its own.
  - Tries: `3 tries each` plain, then grey `up to 90 min`.
  - Results: per builder, passed of tried (`6/6`) coloured as above, then grey `(median 18 min)`.
  - Metrics: the peak of each metric recorded, with free memory given as its lowest (`lowest free memory`); `not recorded` in grey where it was not.
- ESC on the details screen goes back to the list with the cursor on that row.

### Recorded model settings

Every try records the settings it ran with, wherever the route reports or accepts them: thinking level, temperature, top-p, top-k, seed, maximum output tokens and context length; for a local model, its quantisation and the model server and its version; for a cloud model, the model version or snapshot id. A setting the route does not expose is recorded as not available, never guessed or filled with a default. Which of these each route actually exposes is not assumed here: the build checks each route against its primary documentation and records what it found.

### The Repeat path

- The chosen experiment supplies the work, which is fixed and not asked again, and the commit it was built from, so the new tries start where the earlier ones did.
- The reviewer is kept, not asked: the Reviewer step is skipped and its tree row shows the earlier reviewer with a grey `(as before)`, so results stay comparable.
- An earlier run made without reviews has no reviewer to keep: the Reviewer step is asked where one can run now, with nothing preselected, and where none can the row reads `no reviews` as for a new run.
- Otherwise the Reviewer step is asked only when the earlier reviewer is no longer available. It then shows a red `✗ <model> is no longer available` line above the question, and nothing is preselected.
- Builders, Thinking, Tries and Time are still shown, filled in from the earlier run (tree values, cursor and ticks), so ENTER through them repeats it exactly and any one can be changed. No grey line names where a prefilled answer came from.

### Endings

- **Started and finished:** the finished tree, then the summary. `Started` is drawn when the run is recorded, and the rest when the last review is in:

```
  ✓ Started   mx-…
              24 tries (~24 h)
  ✓ Finished  mx-…
              took 17 h 40 min

  Ornith-1.0-35B       4/6   (median 52 min · no defect found in 3 · peak GPU memory 61 GB, lowest free memory 45%)
  Qwen3.8-Flash-Next   3/5   (median 48 min · no defect found in 2 · 2 edited existing tests · 1 not run · peak GPU memory 88 GB, lowest free memory 20%)

  Run abcd experiment report mx-…
```

  The second line of each pair is grey, and `✓ Finished` is a red `✗ Failed` when any try failed to run. Each builder's row is laid out as the details screen lays out its Results: the count coloured, the rest grey. The last line is for more detail only: everything the person was promised is already on the screen, and `abcd experiment report` with no id shows the latest run. There is no "you can close this window" line.
- **Too few tries:** whenever the report ranks no pair of builders, a grey line under the rows reads `too few tries to rank the builders`. The lab ranks a pair only when someone declared the smallest difference that matters and the tries are enough to detect it, which this command does not ask, so the line is there at one, three and five tries alike.
- **No reviews:** where no reviewer could run, the builders' rows leave out the reviewer's part and a grey line under them reads `no reviews: no reviewer can run here`.
- **Left while running:** Ctrl-C, or closing the window, stops the running tries and keeps every finished one. Where there is still a terminal it prints `stopped; 7 of 24 tries are kept` and `Run abcd experiment resume`, exit 130. Coming back shows the Start plan again, with what is left of the tries, time and cost, and waits for `y` as the start did.
- **ESC on the first step:** `nothing was started`, exit 0.
- **Ctrl-C at any step:** `interrupted; nothing was started`, exit 130.
- **Not a terminal:** refused, exit 2.

### Changes since the approval

The screens, their order and their keys are as approved on 14 Dec. These lines differ, each because the approved one would have said something untrue:

- `Combine N models` is drawn grey with its reason, because the lab runs one local model at a time.
- The note on `60 min` no longer says what today's local tries took, and the note on `90 min` no longer says it is the longest the lab allows: no valid run has measured a local try, and the lab allows longer.
- Where one paid builder reports its cost only when a try ends, the Time counts every paid builder's tries one after another, in place of the busiest other route's tries that criterion 4 names, because such a try holds up to five times its price of the spending cap until it ends, so near the cap no other paid try starts beside it (dcn-2612161709170966, dcn-2612231237584852).
- The Start plan's Time is marked `(at most, before the reviews)` in place of `(estimated)`. It does not count the time a paid builder waits while a reviewer that reports its cost only at its end holds its part of the cap.
- The Start plan's Time does not count each try's check (up to 30 minutes), a local model's server starting, or a wait at the load gate or while a provider is out, so a run can pass it; the formula, the tries times the limit, is this intent's own and stands. The Cost there is the person's own price times the tries, an estimate; the run stops at the spending cap.
- A row that cannot be chosen is drawn grey with its reason and passed over. The approved screens had no such row; it is used for `Combine N models`, for `Issues` and `Both`, for a model or a metric that cannot run here, and for an earlier run that cannot be repeated.
- After `y`, the check is run once on the frozen commit before the run is recorded or anything paid, which can take up to 30 minutes; the `Check` row says so, a line shows while it runs, and where it fails the person is asked `Go on anyway? (y/N)`, so the run no longer goes on from `y` with nothing more typed (dcn-2612231231276096).
- Where a paid builder reports its cost only when a try ends, the Start plan gains a `Try limit` row with the money each of its tries stops at, five times its price, because a try can now end on a limit the approved screen did not name (dcn-2612231237584852).
- The Start plan gains a `Check` row. This is the technical facilitator's addition to an approved screen, made so that nobody says yes to running model-written code without seeing the command; the product thinker has not seen it.
- Coming back to a stopped run shows the Start plan again and waits for `y`.
- Where no reviewer can run, the Reviewer step, the Start plan and the end screen each say that the experiment runs without reviews. An earlier run made so reads `no reviews` in its details, and repeating it asks for a reviewer, with nothing preselected, where one can run now.
- The end screen gains one row per builder between `Finished` and the `Run` line, because the press release promises the findings there.
- A run that is stopped, and one in which no pair could be ranked, each gain a line.
- Where the reviewer is also a builder's model, the Builders step notes that model's row, the Start plan gains a row naming it and the end screen says it reviewed its own tries, because a model's reading of its own tries is weaker evidence than another's. The plan row is the technical facilitator's addition; the product thinker has not seen it (dcn-2612170042393857).

## Evidence (2026-12-14, read again on 2026-12-16)

The first local-model comparison was run by hand on 14 Dec 2026, on one Apple-silicon machine of the 128 GB class, its local model server running one local copy at a time: two intents, four local models and three tries each, so 24 local copies, plus six copies on the subscription host that were never made.

- **Outcome: none of the 24 local copies passed, and that says nothing about the models.** Run without a person at the keyboard, the harness refuses any file outside its working directory and ends the session on the first refusal, and abcd kept each copy's brief and receipt outside that directory (iss-2612160104546713). 20 of the 24 ended on a refused path, some within 5 to 31 seconds: ten at the copy's own brief, receipt or hand-off folder, and ten at a path the model chose, such as a temporary folder or a misspelled name. Of the other four, one reached the three-hour limit, one stopped to ask whether to go on, and two reached the limit on output length. No reviews were spent.
- **Time per try is not known.** The copies were cut short by the fault, so their lengths are not representative, and an early reading of 1 to 1.5 hours a copy is withdrawn. Until a valid run measures it, a time shown is the limit times the copies and is called a ceiling.
- **Load,** sampled every 15 seconds by a hand-written recorder. In the first four hours free memory stayed above 42%, nothing was swapped out, and the graphics chip ran near 95%. Overnight, with the largest models, GPU memory rose to about 88 GB, free memory fell to 20% and stayed below 30% for about 25 minutes, and the first 128 swap-outs came as the model server loaded another model. One model at a time is safe on that machine, and its largest models sit near the limit. Two at once has never been tried.
- **Context** grew past what the models' pins assume, to about 574 thousand tokens for one model and over a million for another, so a try records the context length it was given and the tokens it used.
- **What a person had to do by hand,** which this intent removes: approve in one command and launch in another with a run id carried between them; work around the lab refusing a second build at the same commit; start a load recorder; and find out that a model had no pin only when the plan was refused.

## Mechanism

We expect one command to be enough because every part of a comparison after the choices is already decided by the lab's rules: the copies, their order, the checks, the blind review and the report need no further judgement from the person, only someone to call them in turn. We expect people to finish the questions because each choice on the screen is one the lab can run. Shown wrong if, after the launch fault is fixed, a person who starts a small experiment has to type a second command or edit a file before its findings appear, or if a plan they approved is refused after the `y`.

## Scope Conditions

- One machine and one person at its terminal: the experiment holds that terminal while it runs, and an agent cannot start one. <!-- cond: cond-2612160118359320 -->
- The models are ones the person has already set up with abcd; this command connects none, downloads none and asks for no key. <!-- cond: cond-2612160118357132 -->
- Each task is an issue or intent the repository already counts as ready to build, at one commit that every try starts from; nothing a try builds is merged. <!-- cond: cond-2612160118358981 -->
- The repository declares a command that checks it, or the task has hidden tests from an earlier run; without either there is nothing to count as passed. <!-- cond: cond-2612160118357689 -->
- Local models run one at a time, on a machine where abcd can read the load without administrator rights; a metric it cannot read there is not offered. <!-- cond: cond-2612160118355805 -->
- A comparison across routes compares a model together with the harness that runs it; only builders on one route compare models alone. <!-- cond: cond-2612160118354278 -->

## Acceptance Criteria

- **Given** a person runs `abcd experiment` in a terminal, **when** they step through every screen on each path (Random, Repeat and Manual), go back with ESC, submit a tick list with nothing ticked, open an earlier run's details, and start, **then** every screen matches the design in "What It Looks Like": the step tree header with only the current value blue, a yellow `›` and yellow label with a grey note on the cursor's row and no inverted bar, no Back row, exactly one key line in that screen's wording, a red `✗` line on the wrong submit, earlier answers kept after ESC, and the reviewer kept on Repeat unless it is gone; every line break returns to the margin on every screen, the end screen included; ESC on the first step ends with exit 0, Ctrl-C with exit 130, and a run with no terminal is refused with exit 2.
- **Given** the Start screen of a plan whose builders are real models, **when** the person types `y`, **then** abcd records the run, makes every planned copy and launches it, has the checks run and the reviewer read every try that can be reviewed, and reaches the end screen, with no second command, no id copied and no copy left for a person or their agent session to make.
- **Given** the models, issues, intents, local modes, metrics and thinking levels on this machine, **when** a step lists them, **then** every row that can be selected is one the lab accepts: a model with no pin, no working route or no permission to run in that role is not offered or is grey with the reason, an issue or intent that is not ready is not offered, and no plan shown on the Start screen is refused after `y` for anything that could have been read before it.
- **Given** two or more local builders and a builder on another route, **when** the run is under way, **then** at most one local model is running a try at any moment, tries on the other route run beside it, each try is stopped at the chosen limit, and the Time on the Start screen is the larger of the local tries times the limit and the busiest other route's tries times the limit, marked as at most.
- **Given** metrics ticked on the Metrics step, **when** a local model runs its tries, **then** each ticked metric is read every 15 seconds and stored with the run, each reading names the try it fell in, an unticked metric is not stored, a reading that could not be taken is stored as missing, and the details screen shows each metric's peak; with no local builder the processor load, free memory and swap are stored instead.
- **Given** an experiment has run to its end, **when** the last review is in, **then** the same terminal shows, for each builder, the tries passed of those tried, how many the reviewer found no defect in, the median minutes of a try and the peak load while it ran, without the person typing anything; where no reviewer can run on this machine the experiment still runs, and the Reviewer step, the Start plan and this summary each say there are no reviews and the step says what to set up; `abcd experiment report` gives more detail, on the latest run when no id is given.
- **Given** a try that the harness or the route ended for a reason that is not the model's (a path abcd itself named refused, a login refused, a program missing, an outage, the spending cap reached), **when** the results are counted, **then** it is shown as not run with its reason, it is in neither the passed nor the tried count, and the finish line is a red `✗ Failed`; a try that reached its limit, that the model ended without a working change, or that ended on a path the model reached for by itself is counted as tried and not passed, the last of these flagged.
- **Given** a task with no hidden tests in a repository that declares its check command, **when** a try ends, **then** abcd runs that command, read from the commit the run froze, on an exported copy of the try and scores it by the result; a try that changed nothing does not pass; a try that edited an existing test, or a file the check command rests on, is counted and flagged beside its result; the Start plan showed the command and a command changed since starts nothing; the report says which kind of check was used; and in a repository with neither, the command refuses before the first question and names the setting to add.
- **Given** a run of one, three or five tries each, **when** it ends and the lab's report ranks no pair of builders, **then** the summary says there are too few tries to rank them, and nothing on the screen or in the report calls one builder better than another.
- **Given** a run under way, **when** the person presses Ctrl-C or closes the window, **then** every process the run started is gone and every finished try is kept; **and when** they run `abcd experiment resume`, it shows what is left of the plan, starts nothing until they type `y`, refuses a plan that is no longer the one they approved, and then continues that run with every finished try kept and every cut-short one made again from the start in a fresh copy, and the record says which were made again.
- **Given** an experiment with a reviewer and builders on different routes, some of whose models take a thinking level and some not, **when** the person sets a level per model and the run completes, **then** the Thinking step offered each model only the levels its route accepts and showed `not available` for a model without one, each model ran at the level chosen, every try's record holds the thinking level, temperature, top-p, top-k, seed, maximum output tokens and context length, plus quantisation and model server version for a local model or the model snapshot for a cloud one, each either as the route reported or accepted it or as not available, and the details screen shows them in a Settings row per model.
- **Given** the Random path, **when** the person ticks sizes and a number, **then** abcd picks that many ready items of those sizes, shows each one's id and title in the Work rows of the report and the details screen, and an item whose size cannot be told is never picked.
- **Given** an earlier run, **when** the person repeats it with another builder, **then** the new run uses the same work at the same commit, and starts even when the lab already built that commit.
- **Given** an agent's shell or file tool, **when** it tries to start or resume an experiment or to write one's records, **then** the guard refuses it, and the command itself refuses to start or resume where the environment carries an agent session's marker or an `ABCD_STAGE_` variable, under whatever name or wrapper it was started, because a run spends the person's machine and money; this filters a cooperating agent's mistakes and is no wall against one that clears the markers.
- **Given** a try on any route, **when** it runs, **then** its environment holds only a named list and that route's own key; and if abcd itself is killed outright, every process of the run ends too.
- **Given** metered models with a price and a spending cap, **when** the cost reported by the running tries and reviews reaches the cap, **then** what is still running is stopped, nothing further that is metered starts, the local tries go on, and the summary says the cap was reached.

## Decisions

Taken by the technical facilitator, 2026-12-16, after a review of the draft. The product thinker approved the screens on 14 Dec and has not yet walked the criteria added since; they may change any of these.

1. **How a run is driven:** by the one command, every copy through a runner; local models one at a time with remote routes beside them; one or two tries as a quick look; left and returned to without losing finished tries; no pair ranked unless the lab's own rule ranks it (dcn-2612160115345506).
2. **What passed means:** the checks abcd itself ran, and a try that never ran is not a try (dcn-2612160115343130).
3. **The report line is optional detail.** The approved end screen closes on `Run abcd experiment report <run id>`; the findings now stand above it, so the press release's promise is kept without it.
4. **Overlapping test runs are not a metric.** The approved Metrics list has eight and this is not one of them, so the press release no longer promises it.
5. **Sizes are derived, since no record holds one.** An intent's size comes from the packages its ready spec names for the work still to do, an issue's from the paths in its `found_at`: one package and a single step is Small, up to two packages is Medium, more is Large. Items naming none have no size: Manual shows them as `size not known` and Random leaves them out.
6. **Ready** means what the rest of abcd means by it, read at the commit the run freezes: an issue the drain rule would take, and a planned intent that `abcd intent ready` accepts with no open question and that no other record blocks.
7. **Issues as tasks** belong to itd-2612131718202044, which this intent builds on and which has no spec yet. Until it ships, the `Issues` and `Both` rows are grey with the reason, and they turn selectable with no change here.
8. **Subscription models** as reviewer and builder have a draft of their own, itd-2612160144594427, which waits for the product thinker's yes (dcn-2612160134342588). Until it ships those rows are grey, and a reviewer needs a route with a key of its own; without one the experiment runs without reviews and says so (dcn-2612160115345506). The lab takes a reviewer only on the one runner it can confine, with a model that is neither pinned nor local.

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| one command that asks, runs and reports a comparison | capability | this intent |
| how a run is driven, and what passed means | decision | dcn-2612160115345506, dcn-2612160115343130 |
| a subscription model as a runner in an experiment | capability and trust rule | itd-2612160144594427, dcn-2612160134342588 |
| issues as tasks, a pin written when a local server is connected | capability | itd-2612131718202044 |
| adding a local model without a hand-written script | plumbing | iss-2612131720077122 |
| the load gate does not see a local model | plumbing | iss-2612131735552461 |

Verdict: FILE-AS-IS. Typed links: builds on itd-2610161733316518 and itd-2612131718202044.

## Open Questions

- **Deferred** to the product thinker: whether `Combine N models` stays as a grey row, is hidden, or is built. It is drawn grey until they say, and no step depends on the answer.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: a person who wants to know whether another model is good enough for a job will run the comparison if one command takes them from the choices to the findings; shown wrong if, with the launch fault fixed, people still stop before the plan or have to leave the command to get a run started
