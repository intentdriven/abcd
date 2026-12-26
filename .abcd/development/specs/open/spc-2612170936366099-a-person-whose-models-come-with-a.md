---
id: spc-2612170936366099
slug: a-person-whose-models-come-with-a
intent: itd-2612160144594427
origin: researcher-authored
production_mode: hand-written
---
# A person compares their subscription models with local ones in an experiment

## Summary

Delivers itd-2612160144594427: in `abcd experiment` (itd-2612141509467149,
spc-2612160118357936), a model the person has through their subscription can be
chosen as reviewer and as builder, and each of its tries and reviews runs on the
separate login the person made for an unattended drive, inside the drive's walls.
It adds no second way to run an agent: a subscription cell is the claude runner's
walled launch (`runner.Config.Walled`), the one a drive's stages already use, placed
as a matrix cell. Nothing reads, stores or forwards the login.

**Scope.** The claude runner on its separate login is the only subscription route
(dcn-2612170918259932, dcn-2612170927295470). Any other runner is offered with a
key abcd holds or as a local model; one with neither is grey and never started,
which is the fix of iss-2612170927133953. The lab's own verbs (`abcd lab matrix`)
keep refusing a subscription cell: that part stays with itd-2612131718202044.

### The approach, by package

- **`internal/core/runner`.**
  - *Which login.* A new `ChooseProfile(home, name)` returns the profile and the
    names of the others. With a name it is `DriveProfile`; with none and several
    logins, it returns their names with `ErrSeveralProfiles` and takes none, and the experiment asks the
    person which one, each time (answer 8 of dcn-2612241549285141, in place of the
    first by name of dcn-2612170943024487). `DriveProfile` is unchanged, so a drive
    still refuses to choose.
  - *Raising the walls.* The drive's static wall sequence (`WriteWallSettings`,
    `SetAsideSyncedSkills`, `StageCachesNote`, `CheckWallSettings`, `CheckLogin`)
    moves out of `driveWalls.static` in `internal/surface/cli/drain_drive.go` into
    one runner function, `RaiseWalls(ctx, p, bin)`. The drive keeps calling it, and
    the experiment calls the same one. `ProveWall` stays the live proof.
  - *The route check.* On a walled configuration, `Config.override` (reached through
    `OverrideCell`) admits a claude-runner route of the harness's own vendor
    (`claudeVendor`) that `byName` admits, instead of refusing it because its
    provider has no block.
  - *The key.* `cellKey` hands no key to a claude cell on a walled configuration, and
    still refuses a claude cell with no key outside one.
  - *The environment.* A walled cell's environment is the profile's sealed one
    (`Profile.Env`, which takes every name in `credentialVars` out) over the cell's
    list (`cellEnv`). Its writes are the copy's clone and its hand-off folder
    (`stageWriteDirs`).
  - *Why a launch did not run.* `NotRun` gains `usage_limit`, for a `LimitError` or
    a rate limit the launch showed, and `wall`, for a `WallError` at the launch.
    Neither is `NotRunProvider`, so the matrix never retries either as an outage.
- **`internal/core/matrix`.**
  - *The source.* A new source, `SourceSubscription` (`"subscription"`), which is not
    `Metered`.
  - *What the experiment passes in.* A value `matrix.Subscription{Login
    runner.Profile; Routes []string}` goes to `PlanExperiment`, `PlanExperimentIn`,
    `ExperimentReady`, `StartExperiment` and `LaunchExperiment`.
  - *Planning.* `resolveCell` gains one branch: a claude-runner route of
    `claudeVendor`, with no block for that vendor, named in `Subscription.Routes`,
    is a subscription cell. Without that value, as in `LaunchCopies`, `PlanForLab`
    and every other lab verb, such a route is refused as it is today.
  - *The login in the declaration.* The `Experiment` block gains `login`, a plain
    profile name (`runner.PlainProfileName`). It is required where a subscription
    cell is declared and refused where none is, so the plan's digest covers the
    login.
  - *Launching.* For a subscription pin, `personsCells` gives
    `cfg.Walled(login).WithClassRoutes(routes)` with the cell's route placed by
    `OverrideCell`. `admitClone` scans a subscription cell's clone, since the clone
    goes to the vendor.
  - *One subscription lane.* Every subscription launch of a run, tries and reviews
    alike, runs one at a time, because the login's stage home for this checkout is
    emptied at each launch (`ResetStageHome`). The first launch that ends
    `usage_limit`, `wall` or `login` closes that lane: the rest of the run's
    subscription tries and reviews are recorded as not run with the same reason and
    are not launched (dcn-2612170943170660).
- **`internal/core/experiment`.**
  - *The check before the first question* (`subscriptionCheck`), in the order a
    person can act on: the claude runner is enabled (`runner.Config.Runner`) and
    admitted here (`runner.AdmitClaude`); no variable of `credentialVars` is set
    (`runner.HeldCredentials`); the machine configures no `anthropic` block; a login
    is chosen (`ChooseProfile`); and the harness answers, from disk, that the login
    is signed in (`runner.CheckLogin`, as `driveLoginBefore` asks it). Nothing in
    the check writes or spends. With several logins and none chosen, the check
    reports that as the part that is missing (`no login chosen`), and the rows stay
    grey until one is.
  - *The subscription rows.* They are the routes of `claudeVendor` that the machine's
    class map resolves (`loop.ClassRoutes`, read over roots that hold no repository
    layer), plus `runner.claude.model`. Those routes become `Subscription.Routes`.
  - *The estimate* gains the login's name and the subscription agent runs: the
    subscription builders' tries plus the subscription reviewer's reviews.
  - *Starting.* After the `y`, and only where the plan holds a subscription cell,
    `start` runs `ForCheckout`, then `RaiseWalls`, then `ProveWall`, then
    `ExperimentReady`, then `StartExperiment`. Any failure there records nothing and
    discards the lab, as `prepare` does.
- **`internal/surface/cli`** (the `abcd experiment` command spc-2612160118357936's
  step 9 creates).
  - *The screens.* The check's line before the first question, the rows and the
    line under the list, and the Start plan's subscription row.
  - *Choosing the login.* The `--profile <name>` flag, or, where the only part
    missing is `no login chosen`, a question before the check's line and every
    other question. It lists the logins and, an addition of this spec, the answer
    to go on without the subscription models, which leaves their rows grey with
    `abcd experiment --profile <name>` as the one thing to do. Nothing is marked when it opens, and ENTER alone chooses
    nothing (`ask.ExactlyOne` with a refusal, not `ask.PickOne`). A login that
    `DriveProfile` refuses (a link, a name that is not plain, one another account can
    change) is refused with its reason, and the question is asked again. With a login
    chosen the check runs on with it, and one that is signed out greys the rows as
    `signed out`. ESC at the first question after it comes back to it.
  - *The lock.* The checkout's drive lock (`driveLockRel`) is taken at the `y` and
    held to the run's end (dcn-2612170943291627).

### How each acceptance criterion is met

1. **Checked before the first question, offered on both screens** (steps 1, 5, 7).
   `subscriptionCheck` runs before the first question. When it passes, every
   subscription model is a row that can be chosen on the Reviewer and the Builders
   screens; the matrix's reviewer rule (`judgeUnpinned`) already takes an unpinned
   claude-runner model. When it fails, the line before the first question names
   what is missing. The rows sit below the grey line, each with one short reason
   (`no separate login`, `no login chosen`, `claude not set up`, `a key is set in
   your shell`, `signed out`), and the one thing to do is said once under the list
   (dcn-2612170850473379, dcn-2612170855207979). Where several parts are missing,
   that one thing is the first in the check's order.
2. **A keyed route with no key** (step 5). The runner refuses a keyless launch on a
   keyed runner (iss-2612170927133953's fix), and the catalogue draws that refusal
   as a grey row with its short reason, so the route is never started. As reviewer,
   any runner but claude stays refused by `judgeUnpinned` and `confinedRunners`.
3. **More than one login** (steps 1, 5, 7). `ChooseProfile` takes none, and
   where nothing else is missing the experiment asks the person which login it runs
   on, each time, with none marked beforehand; `--profile <name>` is the same choice, typed with the command.
   Once chosen, the check's line names the login it will use, names the others, and
   gives `abcd experiment --profile <name>` as the one command that chooses another.
   The Start plan names the same login (answer 8 of dcn-2612241549285141).
4. **A key exported only in the shell** (steps 5, 7). A variable of `credentialVars`
   in the environment greys the subscription rows. The line under the list says to
   keep the key in abcd's credential store (`abcd ahoy credential <name>`, named in
   a block of its own) and unset it in the shell. A key held in the store reaches
   only its own keyed cell through `cellKey`, so the paid rows stay usable.
5. **The plan, the proof and the record** (steps 2, 3, 4, 6, 7).
   - The Start plan's subscription row names the route (the claude runner on the
     separate login, by name), the cap on the work (tries times the limit per try,
     the Time row) and the subscription agent runs, tries and reviews alike.
   - Every wall is proved live after the `y` and before `StartExperiment` records
     the run.
   - Each cell runs on its own configuration. A subscription cell runs on the walled
     login's sealed environment, with no key. A keyed cell gets its own key and
     never `CLAUDE_CONFIG_DIR`. A local cell gets neither.
   - The run's record carries `SourceSubscription` on the cell's pin, and the login
     in the declaration.
6. **A wall, a login or a limit** (steps 2, 4).
   - Each of these ends the launch as `wall`, `login` or `usage_limit`. The copy is
     recorded as not run, with the reason.
   - The lane closes, as above. A review that is not made is recorded as unread, so
     it counts neither as a defect nor as clean.
   - Cell mode writes no fallback receipt (`dispatchOn`), so nothing goes to the
     host.
   - Local and keyed lanes go on.
7. **Resuming** (step 8). `abcd experiment resume` (spc-2612160118357936, step 25)
   uses the login its declaration names. It raises and proves every wall again,
   after its `y` and before any copy restarts. A login that has gone is refused by
   name.
8. **A repository's own configuration** (steps 3, 5). Neither the subscription rows
   nor `Subscription.Routes` read the repository's layer. The runner namespace and
   the class map are the machine's alone already. The check reads over roots with
   no repository, and a test holds that a repository's `.abcd/config.json` naming a
   model changes neither. No setting names the login, which only the person
   chooses, in their answer or with `--profile`. A declaration that names a subscription route without
   the value the experiment passes is refused at `resolveCell`.

### Settled in this spec

- **More than one login.** The drive refuses to choose (`DriveProfile`,
  `ErrSeveralProfiles`). The experiment asks the person which one, each time,
  unless they named it with `--profile <name>`; the command already refuses to start
  without a terminal or from an agent's session. It names the chosen login before
  its other questions and in the plan the `y` answers. A resume asks nothing: it
  goes on with the login the run was started on. The login is written into the declaration, so a run never moves from one
  login to another and a resume on another is refused as a changed plan.
  Grounds: criterion 3 and answer 8 of dcn-2612241549285141, which replaces the
  first by name of dcn-2612170943024487. Changed on 24 December 2026; the intent is
  held until the person has marked that decision accepted.
- **Condition 4 for an experiment.** A try or review that meets a usage limit is
  reported as not run, rather than waited through as a drive waits. So is one
  stopped by a failed wall or a refused login. The rest of that run's subscription
  work goes with it, and the person repeats the experiment to try again. The
  amendment of adr-2610222222326104 (step 10) restates condition 4 in those words.
  Grounds: the run is bounded by its tries and its limit per try, a limit is met and
  not predicted (amendment of 2026-11-05), and a wait of days would hold the end
  screen and distort the minutes measured; recorded as dcn-2612170943170660.
- **"No key in the environment"** means the drive's own list, `credentialVars` in
  `internal/core/runner/profile.go`, read by `HeldCredentials`. So an exported
  `OPENROUTER_API_KEY`, or any other provider's variable, greys nothing on the
  subscription rows. Grounds: that list is what a walled launch takes out and what
  the drive refuses on, and scope condition 3 is about billing through the
  harness's own login.
- **The reviewer clause in criterion two.** "Until the sandbox confines a reviewer
  there" names a future event, so no test can check it. The spec treats it as
  today's rule plus a pointer. A reviewer on any runner but claude, keyed or not, is
  grey with its reason and refused at the plan, as `judgeUnpinned` refuses it now,
  and step 5's tests check that. Lifting the rule is itd-2610161621364075's under
  dcn-2612170850460975, and no step here builds or waits on it.
- **Criterion one's wording.** The build reads "one separate login" as at least one;
  more than one falls under criterion three, where the rows are grey only until one is chosen. It reads "where any of
  the three is missing" as "where any of the three conditions does not hold". For the
  key, that means a key is present (a variable of `credentialVars` is set), and the
  row's reason says so in those words. For the login, a profile the harness reports
  signed out counts as missing.
- **Criterion six's other builders.** The other builders whose tries go on are the
  ones on other routes: a local or keyed builder. A wall, login or limit stopping one
  subscription try ends the rest of that run's subscription work too, since they share
  one login and one lane (dcn-2612170943170660), and each is reported not run.
- **The drive's lock.** The experiment takes the checkout's drive lock from its `y`
  to its end whenever its plan holds a subscription cell. While an experiment holds
  it, a drive in the checkout is refused with exit 3, and an experiment is refused
  the same way while a drive holds it. Grounds: a walled launch empties the login's
  stage home for this checkout at each launch, and writes the settings and stage
  files a running drive compares before every stage. Across checkouts, the login's
  settings file is shared as it is between two drives today. Recorded as
  dcn-2612170943291627.
- **What this spec waits on.** The spec's `blocked_by` names nothing: the build's
  start check reads only intents, and an issue there would hold nothing. The order is
  written on the steps instead (dcn-2612170943170783):
  - Steps 2 and 5 wait until the fix of iss-2612170927133953 (a keyless launch on a
    keyed runner) has landed. Step 2 changes the same `cellkey.go` as that fix, and
    step 5 draws the refusal the fix adds.
  - Steps 4, 5, 7 and 8 wait on the steps of spc-2612160118357936 that each of them
    names.
- **iss-2610240932215918.** Shipping this narrows that issue and leaves it open. The
  claude runner then runs on a subscription for an experiment's cells, behind the
  walls. The rest of the issue stays as it is: a role routed outside a drive or an
  experiment (the planning interview, a host-stepped build's roles, the lab's own
  verbs) still runs on a key alone. Step 10 adds a dated note to the issue saying so,
  and no commit carries `Resolves:` for it.
- **The link to itd-2612131718202044.** The intent's own text says it refines the
  third part of itd-2612131718202044, which still lists running a subscription model
  as a cell as its own. No verb writes a `refines` link on an intent that is already
  filed: `abcd intent edge` writes only `blocked_by` and `builds_on`, and the
  `refines` match runs only when a record is filed. So the link stays in prose here
  and in the intent. Step 10 narrows that draft's third part, in its Decomposition,
  to the lab's own verbs.
- **One anthropic block.** Where the machine configures a block named `anthropic`,
  the claude runner's `anthropic/...` routes go through that block's key, as
  `admitModelFor` and `byName` already decide. The subscription rows are then grey
  with `your settings give anthropic a key`. The thing to do is to give the key's
  block another name, whose `base_url` is the vendor's. Grounds: one route cannot be
  both keyed and subscription, and `judgeUnpinned`'s own refusal names that remedy.

## Footprint

- packages: internal/core/runner, internal/core/matrix, internal/core/experiment, internal/surface/cli, commands, docs, .abcd/development/decisions/adrs, .abcd/development/brief/04-surfaces, AGENTS.md
- tests: runner tests through a stand-in harness that prints the names in its environment; matrix tests of a subscription cell planned, launched and stopped with a stand-in runner; experiment tests of the check before the first question and the proof before a run is recorded; pseudo-terminal pictures of the check line, the rows and the Start plan; one run on the person's own subscription (step 9)

## Steps

1. One login chosen, and its walls raised outside the drive
   - builds: `runner.ChooseProfile(home, name)`, which returns the profile and the other names, and where several exist and none is named returns `ErrSeveralProfiles` with the names and takes none, so that the person chooses each time (answer 8 of dcn-2612241549285141); `runner.RaiseWalls(ctx, p, bin)`, the drive's static sequence moved out of `driveWalls.static`, which the drive keeps calling
   - packages: internal/core/runner, internal/surface/cli
   - tests: two logins and no name return `ErrSeveralProfiles` with both names and no profile; a name chooses it; an unknown, non-plain, linked, foreign-owned or group-writable login is refused as `DriveProfile` refuses it, with the value never repeated; `DriveProfile` still refuses two logins; `RaiseWalls` on a stand-in profile writes the settings and returns the lines the drive printed; the drive's own wall tests pass unchanged
   - needs: none
2. A walled claude cell launches on the login, with no key
   - builds: `Config.override` admitting, on a walled configuration, a `claudeVendor` route that `byName` admits; `cellKey` handing no key to a walled claude cell; the walled cell's environment, the profile's sealed one over `cellEnv`, with `stageWriteDirs` the clone and its hand-off folder; `NotRun` values `usage_limit` and `wall`, neither read as `NotRunProvider`
   - packages: internal/core/runner
   - tests: through a stand-in harness that prints the names it was given, a walled cell holds `CLAUDE_CONFIG_DIR` and the cell list and no name in `credentialVars`, even with `ANTHROPIC_API_KEY` set in the parent; a keyed claude cell in the same process holds its key and no `CLAUDE_CONFIG_DIR`; an unwalled claude cell with no key is still refused; a route that neither the class map nor `runner.claude.model` names is refused on a walled configuration; recorded harness output gives `usage_limit` for a limit, `login` for a 401 and `provider` for an outage; a settings file changed before the launch gives `wall`
   - needs: none
   - waits on: the fix of iss-2612170927133953 landed, since both change `internal/core/runner/cellkey.go`
3. The matrix plans and launches a subscription cell for an experiment alone
   - builds: `SourceSubscription`; `matrix.Subscription` passed to `PlanExperiment`, `PlanExperimentIn`, `ExperimentReady`, `StartExperiment` and `LaunchExperiment`; the `resolveCell` branch; the `Experiment` block's `login`; `personsCells` giving a subscription pin `cfg.Walled(login).WithClassRoutes(routes)`; `admitClone` scanning a subscription clone
   - packages: internal/core/matrix
   - tests: an experiment's declaration with a subscription builder and reviewer plans both as `subscription`, unmetered, and the run record's pins say so; the same declaration through `PlanForLab` or `LaunchCopies` is refused as today; `login` missing beside a subscription cell, present with none, or not a plain name is refused; changing the login changes the digest; a route outside `Routes` is refused; a stand-in runner launched for a subscription pin is given the walled configuration and a keyed pin is not; a subscription clone holding a secret is refused by the scan
   - needs: 2
4. Subscription tries and reviews share one lane and stop at the first wall, login or limit
   - builds: every subscription launch of a run, tries and reviews alike, in one lane, one at a time; the first `usage_limit`, `wall` or `login` closes it, and the rest of that run's subscription copies and reviews are recorded as not run with that reason and never launched; no outage retry for those three reasons; a review not made recorded as unread
   - packages: internal/core/matrix
   - tests: with a stand-in runner, never two subscription launches at once at any concurrency, while a local and a keyed copy run beside one; a limit on the second try leaves later subscription tries and reviews not run with the reason and launches none, while the local tries finish; the same for a wall and a refused login; a review not made is neither a defect nor clean in the report; nothing writes a fallback receipt
   - needs: 3
   - waits on: spc-2612160118357936 steps 2 (lanes), 13 (a try that never ran) and 14 (the reviews ask themselves) landed
5. The check before the first question, and the subscription rows
   - builds: `subscriptionCheck` in `internal/core/experiment` in the order above, with one short reason for each part that fails and the one thing to do; the subscription models read from the machine's class map and `runner.claude.model` over roots with no repository layer, as rows that can be chosen as builder and as reviewer; a keyed route with no key, and a reviewer on any runner but claude, drawn grey with their reasons
   - packages: internal/core/experiment
   - tests: each failing part (runner off, claude refused, a key in `credentialVars` set, an `anthropic` block, no login, signed out) gives its reason and greys every subscription row, and two failing give the first one's thing to do; `OPENROUTER_API_KEY` set greys nothing; two logins and none chosen give no login and both names, with every subscription row grey for `no login chosen`; with one chosen, the check runs on with it and names the other; a repository layer naming a model or a class adds no row; an opencode route with no key is grey and is never handed to a launcher; an opencode reviewer with a key is grey with the confinement reason; every row that can be chosen plans without a refusal
   - needs: 1, 3
   - waits on: spc-2612160118357936 step 8 (the catalogue) and the fix of iss-2612170927133953 landed
6. The yes proves every wall before the run is recorded
   - builds: the estimate's login and subscription agent runs; in `start`, where the plan holds a subscription cell, `ForCheckout`, `RaiseWalls` and `ProveWall` before `ExperimentReady` and `StartExperiment`, then the proved profile passed to `LaunchExperiment`; the lab discarded on any failure
   - packages: internal/core/experiment
   - tests: a plan of two intents, one subscription builder with three tries and a subscription reviewer counts twelve subscription runs; a live proof that fails records no run and discards the lab; a settings file edited after the check is rewritten and said; a plan with no subscription cell raises no wall and starts as before
   - needs: 1, 4, 5
7. The screens: the check's line, the rows, the Start plan, `--profile` and the lock
   - builds: the question which login, asked each time the check's only missing part is that none is chosen, before the check's line; the check's line before the first question; the Reviewer and Builders rows with the grey line and the one line under the list; the Start plan's subscription row (route, login, agent runs); the `--profile <name>` flag; the drive lock taken at the `y` and held to the run's end where the plan holds a subscription cell, with exit 3 both ways
   - packages: internal/surface/cli, commands
   - tests: stored pictures at 80 and 40 columns of the line, the rows and the plan, for each failing part and for two logins; a login's name holding an escape sequence is drawn masked; with two logins and no `--profile` the person is asked on every start and never on a resume, ENTER alone chooses nothing, a linked login is refused with its reason and the question asked again, a signed-out one greys the rows, ESC at the next question comes back to it, and the one they choose is on the check line and the Start plan; going on without the subscription models leaves their rows grey; the question is not asked while another part of the check is missing; `--profile` naming the second login asks nothing and shows it on the check line and the Start plan; with the lock held by a stand-in drive, the `y` gives exit 3 and leaves no lab; a drive started during an experiment's run is refused with exit 3
   - needs: 6
   - waits on: spc-2612160118357936 steps 10 (the Manual path) and 14 (the Reviewer step) landed
8. Resuming proves the walls again
   - builds: in `abcd experiment resume`, after its `y` and before any copy restarts, the login the declaration names chosen, its walls raised and proved live and the lock taken; a login that has gone, or is signed out, refused by name with nothing started
   - packages: internal/core/experiment, internal/surface/cli
   - tests: a run stopped mid-try and resumed runs `ProveWall` once before the first subscription launch; a resume whose login was removed is refused naming it; a resume whose proof fails restarts nothing, the local copies included; a resume under `--profile` naming another login is refused as a changed plan
   - needs: 7
   - waits on: spc-2612160118357936 step 25 (coming back to a run) landed
9. A first run on the person's own subscription
   - builds: nothing new but the fixes it calls for, each with a test: one small intent, a subscription builder, a local builder and a subscription reviewer, one try each, started from the command and left to its end; then a start with the login signed out, refused before the first question
   - packages: internal/core/experiment, internal/core/matrix, internal/core/runner, .abcd/development/research/notes
   - tests: the run's records show the subscription pins, the live proof before the run was recorded and every copy reviewed; the end screen and the check's line captured from the live session
   - needs: 8
   - run by: the person, at their own terminal, since the command refuses an agent; a lane prepares it, reads its records and makes the fixes
10. The trust rule written down
    - builds: a dated amendment of adr-2610222222326104 that applies its four conditions to `abcd experiment`: a start typed with one yes per experiment, never remembered, that a repository cannot make; the walled login, with the yes naming the route, the login, the cap and the agent runs, and every wall proved live before the run is recorded and again on a resume; a run bounded by its tries and its limit per try; and condition 4 restated, so that a try or review at a usage limit, at a failed wall or on a refused login is reported as not run rather than waited through, together with the rest of the run's subscription work (dcn-2612170943170660). Also: the runner paragraph of `.abcd/development/brief/04-surfaces/34-build.md` that says the claude runner stays bare on a key alone, rewritten to name the walled login's two uses; the host-delegated boundary in AGENTS.md naming the experiment as a second use of the drive's exception under the same record; a decision recorded with `abcd decide` noting the widening of dcn-2610020000000016 for an experiment; the experiment's command page and user guide saying what a subscription row needs; a dated note on iss-2610240932215918 saying it is narrowed and still open; and itd-2612131718202044's third part narrowed to the lab's own verbs
    - packages: .abcd/development/decisions/adrs, .abcd/development/brief/04-surfaces, AGENTS.md, commands, docs, .abcd/work/decisions, .abcd/work/issues, .abcd/development/intents
    - tests: `abcd lint records` and `abcd lint docs` pass; the doc-fidelity review recorded for the head; each criterion's line in the amendment matched to the step that built it
    - needs: 9
