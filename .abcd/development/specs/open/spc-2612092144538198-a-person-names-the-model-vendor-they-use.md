---
id: spc-2612092144538198
slug: a-person-names-the-model-vendor-they-use
intent: itd-2612092118041024
origin: researcher-authored
production_mode: hand-written
---
# a-person-names-the-model-vendor-they-use

## Summary

The design record for itd-2612092118041024, built in the three deliveries
dcn-2612092130585221 sets, in order, all by this account: first the fallback
floor and the bundled Anthropic aliases, then
the repository reviewer floor (dcn-2612092117512052), then the per-vendor alias
table and the explicit freshness lookup (dcn-2612092117521242). Each step lands
alone and leaves the tree shippable. The fallback's skip of the small class
has shipped ahead of this plan, as its own urgent change on branch
haikufix-1209 resolving iss-2612092109501194, by dcn-2612092236434695; <!-- record-lint: forward-looking -->
step 1 builds on it and keeps the rest.

### Approach

**Step 1, the fallback floor and the aliases.**

- A new leaf package, `internal/core/modelname`, importing the standard
  library alone (dcn-2612092233426169): `matrix` imports `runner` and `loop`
  imports `runner`, so `runner` can import neither, while the denylist's line
  match and alias admission below need the family reader and the alias list
  inside `runner`. It holds (a) the
  family reader, moved whole from `matrix/samemodel.go` (`readModel`,
  `modelFamilies`, the version reading) and exported as `Read`, `OtherModel`
  and `KnownModel`; `matrix` keeps `OtherModel` and `KnownModel` as one-line
  calls into it and `reviewscore.go` reads through `Read`, so no answer
  changes; and (b) the harness aliases Claude Code documents, each with its
  line: `fable`, `opus`, `sonnet` and `haiku`, each its own, and `default`,
  `best` and `opusplan`, with none. `runner` and `loop` import it; step 3's
  vendor table builds its Anthropic row from the same list.
- Shipped ahead (dcn-2612092236434695, on branch haikufix-1209, resolving <!-- record-lint: forward-looking -->
  iss-2612092109501194): `otherClass`'s walk never steps down to `small`
  unless the role's entry is itself `small`, so a reviewer is moved only among
  `research`, `top` and `default`, and a reviewer a configuration list names at
  `small` is still asked there (dcn-2612092139074540). Step 1 starts from
  `otherClass` as that change left it and does not build the skip again.
- `ReviewSet` gains `Floor string` (`json:"floor,omitempty"`), set to
  `default` by `resolveReviewSet` for every new run, and `otherClass` takes
  the set's floor in place of the shipped change's fixed skip: with `Floor`
  set, the walk passes over every class after the floor in `Classes` order
  (today only `small`), as the shipped skip does; with `Floor` empty, as in
  every state an abcd before this step wrote, it walks as that run started, so
  a stored reviewer moved to `small` before the shipped change still reads.
- `SchemaVersion` moves to 34 with a version note in `state.go`: version 33 is
  its strict subset, read as a run whose set has no floor and written back at
  34; a file of version 33 or lower carrying `floor` is refused naming it
  (`unwritten()`), and a version-34 file with no floor is a migrated run and is
  accepted, so the stored floor is never required.
  `modelsWritten` recomputes `otherClass` from the stored set, so a stored
  reviewer moved to `small` before the change still reads. The checked form
  of the set is `ReviewSet.written()` in `reviewset.go` (asked by `state.go`
  of a stored state and of its masked form): it accepts `Floor` as `""` or
  `default` alone, and any other value reads as unwritten, so a state edited
  to `"floor": "small"` or to an unknown word is refused rather than switching
  the floor off. The masked form (`ReviewSet.masked` in `state_mask.go`)
  carries the field.
- `chooseReviewerModel`'s hand-back (`noOtherModelHandBack`) keeps its kind
  and home, and its reason now names `models.classes` in the machine's file,
  the writers' model and each class at or above the floor with its model, so
  the person sees which classes collided and where to change them.
- At the end of `resolveReviewSet`, one predicate, `floorUnmet(rs, implementer)`,
  shared with step 2: for each code-review role, the classes compared are the
  role's own configured entry classes and the classes at or above the floor
  that the role may be handed out on (its `Unlaunchable` classes left out),
  compared with `modelname.OtherModel`. The floor is unmet for the role when
  they hold no model it tells apart from the implementer's model, or, where
  that model is not known at the start, fewer than two models it tells apart;
  so a role whose own list names `small` at another model is asked there and
  draws no line. The implementer's model is the configured model of the runner
  `RouteFor(implementer)` names; an implementer on the host has none known at
  the start. When unmet, one diagnostic line is returned (`review: the review
  floor cannot be met for <roles>: <classes> resolve to <model>; a lane that
  model writes is handed back at review rather than reviewed at small; give
  one of those classes another model in models.classes in
  ~/.abcd.noindex/config.json`, and with the implementer on the host
  `<classes> resolve to one model, <model>`). Writers a run start cannot see
  (a fix round's, a conflict resolver's) stay covered by the per-lane
  hand-back.
- The line reaches every front door that starts a run
  (dcn-2612092233526825). `abcd build` prints the start's diagnostics already
  (`build.go`, `printReviewDiagnostics`). `abcd drain` prints
  `res.Start.Diagnostics` on stderr the same way when its move started a run
  (`drain.go`). A drive's start reads them with the set: `loop.ReviewSetFor`
  returns the set and its diagnostics, and `drain_drive.go` shows them on the
  consent screen before it asks to start, where the person is present, and
  writes them, and each lane start's, to the drive's log.
- `BundledClasses` becomes `anthropic/fable`, `anthropic/opus`,
  `anthropic/sonnet`, `anthropic/haiku` (dcn-2612092139092397). The claude
  runner's `askedModel` already passes the part after the slash, so a launch at
  `research` passes `--model=fable`. A host-run reviewer is asked for the same
  alias, which the host's agent tool takes. The live check
  `TestEachBundledClassLaunchesAtItsEffort` (`runner`, tag `live`), which
  already launches each bundled class, also asserts that the model the launch
  reports reads, by `modelname.Read`, as the alias's line; the builder runs it
  after the switch through the load gate (`scripts/abcd.sh implement load
  --wait --narrow -- go test -trimpath -tags live -count=1 -run
  TestEachBundledClassLaunchesAtItsEffort ./internal/core/runner`) and records
  its result in the step's receipt as the evidence that the bundled aliases
  launch; a run that skips (no harness, no key) is recorded as skipped, never
  as a pass.
- Alias admission (dcn-2612092139092397): a request whose model is
  `anthropic/<alias>`, the alias one of `modelname`'s list, to any target but
  the claude runner or the host is refused in `admitRequest`, naming the
  class's route, the target and `models.classes` in the machine's file as
  where to set a full id. On a drive's walled claude launch, `byName` admits
  such a route that the class map resolved whether or not the machine
  configures an Anthropic block (`ownVendorUnblocked` no longer required for
  an alias), the denylist still applied; an unwalled launch keeps the block's
  list, and the refusal names the alias.
- A run started on the old bundled map (dcn-2612092233528334): `loop` holds
  `retiredBundledClasses`, the four ids `BundledClasses` named before this
  change (`anthropic/claude-fable-5`, `anthropic/claude-opus-5-5`,
  `anthropic/claude-sonnet-5-5`, `anthropic/claude-haiku-4-5`), compiled in,
  and `resolveReviewSet` hands them to `ClassMapRead` with the map's own
  routes, so a drive that resumes such a run keeps launching its pinned ids by
  name. Nothing reads a route from a run's stored state: the rule that a
  walled launch takes by name only what the machine's map resolved during the
  process (`loop.go`'s `ClassMapRead`, `runner`'s `noClassMapNames`,
  `TestAModelNoClassMapNamesIsRefusedNamingTheClassMap`) stands, and a stored
  route neither the map nor that list names is refused as today. A run
  started on a machine-mapped id resumes while the machine's map still names
  it.
- Denylist over an alias (dcn-2612092139106219, dcn-2612092234187482): in
  `admitModelFor`, at every launch abcd makes on a runner, before a launch
  asked for `anthropic/<alias>`: for an alias with a line, an
  `oracle.denylist` entry naming one model whose family `modelname.Read` reads
  as that line (an entry for `anthropic/claude-haiku-4-5` against `haiku`)
  refuses the launch; for an alias with none (`default`, `best`, `opusplan`),
  any entry naming a model of an Anthropic family (`opus`, `sonnet`, `haiku`,
  `fable`, `mythos`) refuses it, since abcd cannot say which model the harness
  resolves it to. Each refusal names the entry and says to set that class to
  a full id the entry does not match. A vendor entry (`anthropic/*`) already
  refuses an alias as written. The match is made before launch because the
  harness names its model only once it is running. A reviewer the loop hands
  to the host session's own agent tool is not held to the denylist today, for
  a full id or an alias (`drive.go` returns the await to the host without
  asking the runner configuration); that gap predates this intent, the switch
  does not widen it, and it is deferred to iss-2612092234042672.
- Docs: `commands/build.md`'s model section (the bundled map names aliases, the
  fallback never takes `small`, the floor line and where each front door shows
  it), `commands/implement.md`'s reviewer-move paragraph, and the brief's
  configuration page (the class map paragraph, and the denylist paragraph,
  whose caveat that a full-id entry does not reach an alias is replaced by the
  line match, the line-less rule and the host hand-out the denylist does not
  reach yet).

**Step 2, the repository floor** (dcn-2612092139255462).

- `review.floor`, added to the `review` namespace's claim in
  `loadClassNames`, a string, `warn` or `refuse`, bundled `warn`. Every layer
  that holds it is read with `Lookup`, as `resolveClassMap` reads its layers,
  and `refuse` from any of them holds (a restriction under adr-2611011332427073 and brief invariant
  31). Any other value, or a non-string, is refused at the `review` stage naming
  the key, the value, the file and the two accepted values.
- Under `refuse`, `resolveReviewSet` returns a refusal at the `review` stage,
  before anything is written, (a) when a role's list names `small`, naming
  `review.reviewers` and `review.floor` with each file; (b) when step 1's
  `floorUnmet` holds. The refusal names `review.floor` and the
  file that set it, `models.classes` in `~/.abcd.noindex/config.json`, and the
  classes that collided with their model. Under `warn`, case (b) is step 1's
  diagnostic line and case (a) is allowed.
- The repository layer is admitted for this key because it selects no model,
  no effort and no route; `models.*` stays machine-only.
- An earlier abcd refuses a repository that names `review.floor` as an unknown
  key under the claimed `review` namespace; `commands/build.md` says so, as it
  says for the class names.
- Docs: `commands/build.md` (the key, its values, the refusal text, the
  restriction), the brief's configuration page (the restriction keys
  paragraph, the machine-layer key list near the end, and the class-map
  section).

**Step 3, the vendor table and the lookup** (dcn-2612092139262664,
dcn-2612092139278558).

- `vendorTables map[string]vendorTable` in a new
  `internal/core/implement/loop/vendors.go`, each `vendorTable{Classes
  map[string]string; Tested bool; ListURL string; Line map[string]string}`;
  one row, `anthropic`, tested, built from `modelname`'s alias list (step 1),
  holding each class's alias, the list address
  `https://api.anthropic.com/v1/models` and each class's line (`fable`, `opus`,
  `sonnet`, `haiku`). `BundledClasses` becomes the `anthropic` row's classes.
  `runner` is unchanged: it reads the same list from `modelname`, so the
  table and the alias admission cannot disagree, and `runner` never imports
  `loop`.
- `models.vendor`, claimed in the `models` namespace, a string read from the
  machine's file alone (a repository's skipped with one line, as
  `models.classes` is), bundled `anthropic`. `resolveClassMap` fills each class
  from the named row, then lets `models.classes.<class>` replace it; each class
  keeps `MapLayer`/`MapOrigin` (bundled for a row's alias, machine for an
  override). A vendor with no row is refused naming the vendors the table holds
  and saying to leave `models.vendor` unset and set every class in
  `models.classes`.
- `abcd ahoy models`, a new sub-verb, core in `internal/core/ahoy/models` with
  a CLI front door and `commands/ahoy.md` section. Bare, it reads disk only:
  the vendor, each class's route and layer, and per class the model the newest
  run record in the checkout's run store reports for a launch at that class
  (`Route.Model`), or `none recorded`. `--check` is the explicit network ask
  (adr-38 tier 2): it requires a machine-layer provider block whose `base_url`
  host is the row's list host, reads its key from the credential store, and
  makes `GET /v1/models?lifecycle[]=active&limit=1000` there alone through
  `internal/adapter/openaiapi`'s guarded client, extended with a listing that
  keeps each entry's `line` and `lifecycle` beside its `id` under the client's
  rules (one request, redirects refused, a timeout, a bounded body, the key
  scrubbed from every kept field and every error) (dcn-2612092234187215). The
  key travels in the one header the block's kind defines (brief invariant 29:
  `Authorization: Bearer` for the `openai` kind, the kind a block addressed to
  `api.anthropic.com` has today), never in a second header; if the vendor's
  list refuses that header, `--check` says it cannot check, naming the block
  and its kind, and exits 2, and a native `anthropic` kind is a decision under
  adr-2612081302311943, outside this intent. It reports per class: `current`, `newer`
  (an active model of the line newer than the one last reported, both named),
  `no line` (no active model of the class's line: the alias no longer
  resolves), or `unchecked` (no model recorded, the newest of the line named).
  A machine override of a class to a full id is reported against the list by
  id: listed active, or not. The output names the list it read (adr-38 tier
  2). A class whose alias resolves on the person's provider to an older model
  of its line (`haiku` is Haiku 4.5 on Bedrock) is reported `newer` every time,
  with two ways on named: the `ANTHROPIC_DEFAULT_<LINE>_MODEL` remap, which
  reaches the host session and an unwalled launch, and a full id in
  `models.classes`, the only one that reaches a drive, whose walled launch
  carries no `ANTHROPIC_` variable (`runner/proc.go`'s `stageEnvNames`) and
  reads only abcd's settings. It writes nothing and exits 0 when every class is
  current or unchecked, 1 when any is `newer` or `no line`, 2 on a fault. With
  no such block it says it cannot check, names `abcd ahoy connect`, asks for no
  key and exits 2.
- Docs: `commands/ahoy.md`, `commands/build.md`'s model section (the vendor
  key and the worked map), the brief's configuration page (`models.vendor`, the
  table, the lookup), the brief's `04-surfaces/01-ahoy.md` through the surface
  generator, and `docs/reference/cli`.

### How each criterion is met

1. No move to `small`; the hand-back names the setting and the collided classes: the skip shipped ahead (dcn-2612092236434695), then step 1's `otherClass` with `Floor` and `noOtherModelHandBack`. <!-- record-lint: forward-looking -->
2. A configured `small` reviewer is asked there: step 1, the entry class is never judged against the floor.
3. The floor-unmet line before the first lane, from a build, a drain and a drive's consent: step 1, `floorUnmet` in `resolveReviewSet` and the front doors that print it.
4. A version-33 state with a reviewer at `small` reads and resumes, on a drive too: step 1, the empty-`Floor` walk, the version note, and the retired bundled ids.
5. The bundled aliases and `--model=fable`: step 1, `BundledClasses` and `askedModel`.
6. An alias through opencode or an API provider is refused: step 1, alias admission in `admitRequest`.
7. A drive launches the alias despite an Anthropic block that does not list it: step 1, `byName` for aliases.
8. A full-id denylist entry refuses the alias of its line, and any Anthropic entry refuses a line-less alias: step 1, the match in `admitModelFor` through `modelname`.
9. A repository `refuse` with an unmeetable map is refused with nothing written: step 2.
10. `refuse` with a list naming `small` is refused: step 2.
11. `refuse` from any layer holds: step 2.
12. A bad `review.floor` value is refused: step 2.
13. A met floor changes nothing: step 2.
14. `models.vendor` plus a class override: step 3, `resolveClassMap` over the table.
15. An unknown vendor is refused: step 3.
16. A repository's `models.vendor` is skipped: step 3.
17. `ahoy models` bare reads disk only: step 3.
18. `--check` names a newer model and its list, and sends the key to that host alone: step 3.
19. `--check` names a line with no active model: step 3.
20. `--check` names an unreported class as unchecked with the newest of its line: step 3.
21. `--check` with no provider block asks for no key: step 3.

## Footprint

- packages: internal/core/modelname, internal/core/matrix, internal/core/implement/loop, internal/core/runner, internal/adapter/openaiapi, internal/core/ahoy/models, internal/surface/cli, commands/build.md, commands/implement.md, commands/ahoy.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/brief/04-surfaces/01-ahoy.md, docs/reference/cli
- tests: internal/core/modelname, internal/core/matrix (samemodel_test.go, unchanged), internal/core/implement/loop (reviewers_test.go, reviewset_test.go, modelset_test.go, state tests), internal/core/runner (subscription_model_test.go, config tests, live_effort_test.go), internal/adapter/openaiapi, internal/core/ahoy/models, internal/surface/cli (drain, drive, build and ahoy models surface tests)

## Steps

1. **The fallback never takes the small class; the bundled classes are aliases**
   Builds on the small-class skip shipped ahead for iss-2612092109501194
   (dcn-2612092236434695), which this step neither repeats nor resolves. The <!-- record-lint: forward-looking -->
   `modelname` leaf package, `otherClass` with the set's floor, state version 34, the hand-back reason, the floor line
   and its front doors, `BundledClasses` as aliases, alias admission, the
   retired bundled ids, the denylist's line match, and the docs above.
   - packages: internal/core/modelname (new), internal/core/matrix (samemodel.go, reviewscore.go), internal/core/implement/loop (reviewset.go, reviewers.go, state.go, state_mask.go, terminal.go), internal/core/runner (config.go, claude.go, live_effort_test.go), internal/surface/cli (drain.go, drain_drive.go, drain_drive_reviewset_test.go, build_reviewset_surface_test.go), commands/build.md, commands/implement.md, .abcd/development/brief/05-internals/03-configuration.md
   - tests: watched failing before the change and passing after: `TestTheHandBackNamesTheCollidedClasses` (reviewers_test.go: research, top and default at the writer's model, small another; the lane hands back stuck, and its reason names models.classes, the writer's model and each collided class); `TestACollapsedReviewSetSaysSoAtStart` (reviewset_test.go: the line names the model, the classes and models.classes; a role whose own list names small at another model draws none); `TestAVersion34StateCarriesTheFloor` (today a version-34 file is newer than the reader and refused; after, it reads, and a version-33 file carrying floor, or a version-34 one whose floor is `small` or an unknown word, is refused); `TestTheBundledClassesAreAliases` (modelset_test.go, replacing the pinned-id assertion at line 35) and a claude argv test showing `--model=fable`; `TestAnAliasIsRefusedOffTheHarness` (runner: opencode and an API block; today refused by the provider list, so it fails on the reason, which must name the alias and models.classes); `TestAFullIdDenylistEntryRefusesItsLinesAlias` (runner, on the claude runner's walled launch: `anthropic/claude-haiku-4-5` refuses `anthropic/haiku`, not `anthropic/opus`, and refuses `anthropic/best`); `TestADriveLaunchesAnAliasDespiteABlockList` (runner: a walled launch with an Anthropic block listing full ids only); `TestADrainStartPrintsTheFloorLine` and `TestTheDriveConsentNamesTheFloorLine` (surface/cli: the line on a drain's stderr and on the drive's consent screen before it asks). Moved with the switch, failing if the retired list is left out: `TestAResumedDriveKeepsTheRetiredBundledIds` (a drive resuming a run whose stored classes are the four old bundled ids launches them, while a stored id outside the list and the machine's map is still refused). Regression guards, passing before and after: the shipped change's own test that the walk never steps down to small, kept as it stands; `TestAConfiguredSmallReviewerIsAskedThere` (`otherClass` already returns a differing entry class); `TestAVersion33StateMovedToSmallStillReads` (a fixture of a version-33 state with a reviewer at small passes the check and resumes); `TestAModelNoClassMapNamesIsRefusedNamingTheClassMap`, unchanged; `matrix`'s `samemodel_test.go`, unchanged, through the moved reader. Brought to the aliases: `subscription_model_test.go`'s `testClassRoutes`, `TestTheConsentNamesTheReviewPair` (drain_drive_reviewset_test.go:18) and the two expectations in build_reviewset_surface_test.go (:59, :162-163), which hard-code the pinned ids and the old fallback wording. Live evidence: `TestEachBundledClassLaunchesAtItsEffort` through the load gate, as above.
   - needs: none
2. **A repository's reviewer floor refuses a run that cannot meet it**
   `review.floor`, `warn` or `refuse`, a restriction from both layers, checked
   at the end of `resolveReviewSet`, and its docs.
   - packages: internal/core/implement/loop (reviewset.go), commands/build.md, .abcd/development/brief/05-internals/03-configuration.md
   - tests: each fails before the change and passes after. `TestARepositoryFloorRefusesAnUnmeetableMap` (nothing written; the refusal names review.floor and its file, models.classes in the machine's file, the classes and their model); `TestTheFloorRefusesASmallReviewer`; `TestRefuseFromEitherLayerHolds` (table: machine refuse with repository warn, and the reverse); `TestABadFloorValueIsRefused`; `TestAMetFloorChangesNothing` (the resolved set equals the set with no floor key; today the key is unknown under the claimed namespace and refused); `TestTheFloorWithAndWithoutAnImplementerModel` (the implementer on a runner with a model and on the host).
   - needs: 1
3. **A per-vendor alias table, the machine's vendor, and the freshness lookup**
   `vendors.go`, `models.vendor`, `abcd ahoy models` and `--check`, and their docs.
   - packages: internal/core/implement/loop (vendors.go, reviewset.go), internal/core/modelname (read: the row's aliases and lines), internal/adapter/openaiapi (models.go: the listing that keeps line and lifecycle), internal/core/ahoy/models, internal/surface/cli, commands/ahoy.md, commands/build.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/brief/04-surfaces/01-ahoy.md, docs/reference/cli
   - tests: watched failing before the change and passing after: `TestTheVendorRowFillsTheClasses` (anthropic row plus a machine override of small; each class's layer); `TestAnUnknownVendorIsRefused`; `TestARepositoryVendorIsSkipped`; `TestAhoyModelsBareOpensNoConnection` (under the zero-network harness the citation gate uses, with a run record reporting a model per class); `TestAhoyModelsCheckNamesANewerModel` (also: the advice names the remap for the host session and a full id in models.classes for a drive), `TestAhoyModelsCheckNamesALineWithNoActiveModel` and `TestAhoyModelsCheckSendsTheKeyToTheListHostAlone` (an httptest fake of the list API: it asserts the key arrived as the block kind's bearer header on the one request and in no other header, a redirect to another host is refused unfollowed, and an error body echoing the key is scrubbed); `TestAhoyModelsCheckNamesAnUnreportedClassUnchecked`; `TestAhoyModelsCheckWithNoBlockAsksForNoKey`; `TestAhoyModelsCheckSaysWhenTheHeaderIsRefused` (the fake answers 401: exit 2, naming the block and its kind, no second request); openaiapi's listing keeps `line` and `lifecycle` and scrubs the key from them. Regression guard, passing before and after: the surface wiring test that every verb is reachable from the CLI and the command page, which the new sub-verb must keep passing.
   - order: after step 2, the person's delivery order (dcn-2612092130585221); the code does not depend on step 2
   - needs: 2

## Open Questions

_All resolved in the intent's decisions; none is open._
