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
floor and the bundled Anthropic aliases (resolving iss-2612092109501194), then
the repository reviewer floor (dcn-2612092117512052), then the per-vendor alias
table and the explicit freshness lookup (dcn-2612092117521242). Each step lands
alone and leaves the tree shippable.

### Approach

**Step 1, the fallback floor and the aliases.**

- `ReviewSet` gains `Floor string` (`json:"floor,omitempty"`), set to
  `default` by `resolveReviewSet` for every new run. `otherClass` takes the
  set's floor: with `Floor` set, the walk (which wraps round) passes over every
  class after the floor in `Classes` order (today only `small`), so `small` is
  never a fallback target and a reviewer is moved only among `research`, `top`
  and `default`; with `Floor` empty, as in every state
  an earlier abcd wrote, it walks as today. The entry class is never judged
  against the floor: a reviewer a configuration list names at `small` is asked
  there (dcn-2612092139074540).
- `SchemaVersion` moves to 34 with a version note in `state.go`: version 33 is
  its strict subset, read as a run whose set has no floor and written back at
  34; a file of version 33 or lower carrying `floor` is refused naming it
  (`unwritten()`), and a version-34 file with no floor is a migrated run and is
  accepted, so the stored floor is never required.
  `modelsWritten` recomputes `otherClass` from the stored set, so a stored
  reviewer moved to `small` before the change still reads, and the masked and
  checked forms of the set (`state_mask.go`, `check.go`) carry the field.
- `chooseReviewerModel`'s hand-back (`noOtherModelHandBack`) keeps its kind
  and home and its reason now names, beside the writers, each class at or above
  the floor with its model, so the person sees which classes collided; the home
  already names `models.classes` in the machine's file.
- At the end of `resolveReviewSet`, one predicate, `floorUnmet(rs, implementer)`,
  shared with step 2: for each code-review role, the classes at or above the
  floor that the role may be handed out on (its `Unlaunchable` classes left
  out) are compared with `matrix.OtherModel`; the floor is unmet when they hold
  no model it tells apart from the implementer's model, or, where that model is
  not known at the start, fewer than two models it tells apart. The
  implementer's model is the configured model of the runner
  `RouteFor(implementer)` names; an implementer on the host has none known at
  the start. When unmet, one diagnostic line is returned (`review: the review
  floor cannot be met: research, top and default resolve to <model>; a lane
  that model writes has no other reviewer and is handed back; give a class of
  models.classes in ~/.abcd.noindex/config.json another model`). The front
  doors already print the set's diagnostics on stderr before the first lane.
  Writers a run start cannot see (a fix round's, a conflict resolver's) stay
  covered by the per-lane hand-back.
- `BundledClasses` becomes `anthropic/fable`, `anthropic/opus`,
  `anthropic/sonnet`, `anthropic/haiku` (dcn-2612092139092397). The claude
  runner's `askedModel` already passes the part after the slash, so a launch at
  `research` passes `--model=fable`. A host-run reviewer is asked for the same
  alias, which the host's agent tool takes.
- Alias admission (dcn-2612092139092397): `runner` gains `harnessAliases`
  (`fable`, `opus`, `sonnet`, `haiku`, `default`, `best`, `opusplan`, as
  Claude Code documents them; step 3 derives the first four from the vendor
  table). A request whose model is `anthropic/<alias>` to any target but the
  claude runner or the host is refused in `admitRequest`, naming the class's
  route, the target and `models.classes` in the machine's file as where to set
  a full id. On a drive's walled claude launch, `byName` admits such a route
  that the class map resolved whether or not the machine configures an
  Anthropic block (`ownVendorUnblocked` no longer required for an alias), the
  denylist still applied; an unwalled launch keeps the block's list, and the
  refusal names the alias. A drive that resumes a run adds the run's stored
  `Review.Classes` routes through `AddClassRoutes`, so a run started on pinned
  ids keeps launching them.
- Denylist over an alias (dcn-2612092139106219): in `admitModelFor`, for every
  target the host included, before a launch asked for `anthropic/<alias>`, an
  `oracle.denylist` entry naming one model whose family `matrix` reads as the
  alias's line (an entry for `anthropic/claude-haiku-4-5` against `haiku`)
  refuses the launch, naming the entry and saying to set that class to a full
  id the entry does not match. A vendor entry (`anthropic/*`) already refuses
  it as written. The claude runner reads its event stream only after the run
  ends, so no post-launch check is relied on.
- Docs: `commands/build.md`'s model section (the bundled map names aliases, the
  fallback never takes `small`, the collapse line), `commands/implement.md`'s
  reviewer-move paragraph, and the brief's configuration page (the class map
  paragraph and the denylist paragraph).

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
  one row, `anthropic`, tested, holding step 1's aliases, the list address
  `https://api.anthropic.com/v1/models` and each class's line (`fable`, `opus`,
  `sonnet`, `haiku`). `BundledClasses` becomes the `anthropic` row's classes.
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
  host is the row's list host, reads its key from the credential store, makes
  `GET /v1/models?lifecycle[]=active&limit=1000` there alone (redirects refused,
  the key scrubbed from every error), and reports per class: `current`, `newer`
  (an active model of the line newer than the one last reported, both named),
  `no line` (no active model of the class's line: the alias no longer
  resolves), or `unchecked` (no model recorded, the newest of the line named).
  A machine override of a class to a full id is reported against the list by
  id: listed active, or not. The output names the list it read (adr-38 tier
  2). A class whose alias resolves on the person's provider to an older model
  of its line (`haiku` is Haiku 4.5 on Bedrock) is reported `newer` every time,
  with the `ANTHROPIC_DEFAULT_<LINE>_MODEL` remap named as the harness's way to
  point it at the newer one. It writes nothing and exits 0 when every class is
  current or unchecked, 1 when any is `newer` or `no line`, 2 on a fault. With
  no such block it says it cannot check, names `abcd ahoy connect`, asks for no
  key and exits 2.
- Docs: `commands/ahoy.md`, `commands/build.md`'s model section (the vendor
  key and the worked map), the brief's configuration page (`models.vendor`, the
  table, the lookup), the brief's `04-surfaces/01-ahoy.md` through the surface
  generator, and `docs/reference/cli`.

### How each criterion is met

1. No move to `small`; the hand-back names the setting and the collided classes: step 1, `otherClass` with `Floor`, `noOtherModelHandBack`.
2. A configured `small` reviewer is asked there: step 1, the entry class is never judged against the floor.
3. The floor-unmet line before the first lane: step 1, `floorUnmet` in `resolveReviewSet`.
4. A version-33 state with a reviewer at `small` reads and resumes, on a drive too: step 1, the empty-`Floor` walk, the version note, and the resumed run's routes.
5. The bundled aliases and `--model=fable`: step 1, `BundledClasses` and `askedModel`.
6. An alias through opencode or an API provider is refused: step 1, alias admission in `admitRequest`.
7. A drive launches the alias despite an Anthropic block that does not list it: step 1, `byName` for aliases.
8. A full-id denylist entry refuses the alias of its line: step 1, the family match in `admitModelFor`.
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

- packages: internal/core/implement/loop, internal/core/runner, internal/core/matrix, internal/core/ahoy/models, internal/surface/cli, commands/build.md, commands/implement.md, commands/ahoy.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/brief/04-surfaces/01-ahoy.md, docs/reference/cli
- tests: internal/core/implement/loop (reviewers_test.go, reviewset_test.go, modelset_test.go, state tests), internal/core/runner (subscription_model_test.go, config tests), internal/core/ahoy/models, internal/surface/cli (build and ahoy models surface tests)

## Steps

1. **The fallback never takes the small class; the bundled classes are aliases**
   Resolves iss-2612092109501194. `otherClass` with the set's floor, state
   version 34, the hand-back reason, the collapse line, `BundledClasses` as
   aliases, alias admission, the denylist family match, and the docs above.
   - packages: internal/core/implement/loop (reviewset.go, reviewers.go, state.go, check.go, state_mask.go), internal/core/runner (config.go, claude.go), commands/build.md, commands/implement.md, .abcd/development/brief/05-internals/03-configuration.md
   - tests: each fails before the change and passes after. `TestFallbackNeverTakesTheSmallClass` (reviewers_test.go: research, top and default at the writer's model, small another; today the reviewer moves to small, after the lane hands back stuck naming models.classes and each collided class); `TestAConfiguredSmallReviewerIsAskedThere`; `TestACollapsedReviewSetSaysSoAtStart` (reviewset_test.go: the diagnostic names the model, the classes and models.classes); `TestAVersion33StateMovedToSmallStillReads` (a fixture of a version-33 state with a reviewer at small passes the check and resumes; a version-33 file carrying floor is refused); `TestTheBundledClassesAreAliases` (modelset_test.go, replacing the pinned-id assertion at line 35) and a claude argv test showing `--model=fable`; `TestAnAliasIsRefusedOffTheHarness` (runner: opencode and an API block); `TestAFullIdDenylistEntryRefusesItsLinesAlias` (runner: `anthropic/claude-haiku-4-5` refuses `anthropic/haiku`, not `anthropic/opus`, on the claude runner and the host alike); `TestADriveLaunchesAnAliasDespiteABlockList` (runner: a walled launch with an Anthropic block listing full ids only); `TestAResumedDriveKeepsItsPinnedRoutes` (a drive resuming a run whose stored classes are pinned ids launches them); `subscription_model_test.go`'s `testClassRoutes` brought to the aliases.
   - needs: none
2. **A repository's reviewer floor refuses a run that cannot meet it**
   `review.floor`, `warn` or `refuse`, a restriction from both layers, checked
   at the end of `resolveReviewSet`, and its docs.
   - packages: internal/core/implement/loop (reviewset.go), commands/build.md, .abcd/development/brief/05-internals/03-configuration.md
   - tests: each fails before the change and passes after. `TestARepositoryFloorRefusesAnUnmeetableMap` (nothing written; the refusal names review.floor and its file, models.classes in the machine's file, the classes and their model); `TestTheFloorRefusesASmallReviewer`; `TestRefuseFromEitherLayerHolds` (table: machine refuse with repository warn, and the reverse); `TestABadFloorValueIsRefused`; `TestAMetFloorChangesNothing` (the resolved set equals the set with no floor key); `TestTheFloorWithAndWithoutAnImplementerModel` (the implementer on a runner with a model and on the host).
   - needs: 1
3. **A per-vendor alias table, the machine's vendor, and the freshness lookup**
   `vendors.go`, `models.vendor`, `abcd ahoy models` and `--check`, and their docs.
   - packages: internal/core/implement/loop (vendors.go, reviewset.go), internal/core/ahoy/models, internal/surface/cli, commands/ahoy.md, commands/build.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/brief/04-surfaces/01-ahoy.md, docs/reference/cli
   - tests: each fails before the change and passes after. `TestTheVendorRowFillsTheClasses` (anthropic row plus a machine override of small; each class's layer); `TestAnUnknownVendorIsRefused`; `TestARepositoryVendorIsSkipped`; `TestAhoyModelsBareOpensNoConnection` (under the zero-network harness the citation gate uses, with a run record reporting a model per class); `TestAhoyModelsCheckNamesANewerModel`, `TestAhoyModelsCheckNamesALineWithNoActiveModel` and `TestAhoyModelsCheckSendsTheKeyToTheListHostAlone` (an httptest fake of the list API: it asserts the key arrived in the auth header on the one request, a redirect to another host is refused unfollowed, and an error body echoing the key is scrubbed); `TestAhoyModelsCheckNamesAnUnreportedClassUnchecked`; `TestAhoyModelsCheckWithNoBlockAsksForNoKey`; the surface wiring test that every verb is reachable from the CLI and the command page.
   - order: after step 2, the person's delivery order (dcn-2612092130585221); the code does not depend on step 2
   - needs: 2

## Open Questions

_All resolved in the intent's decisions; none is open._
