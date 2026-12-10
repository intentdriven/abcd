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
ships ahead of this plan, as its own urgent change on branch haikufix-1209
resolving iss-2612092109501194: every hand-out walks with the skip, the rule <!-- record-lint: forward-looking -->
dcn-2612092236434695 records, and the change's stored-state check, which that <!-- record-lint: forward-looking -->
decision does not record, accepts the class either walk gives, with or
without the skip, so a state written before it still reads. That change lands
on the default branch first, and the default branch is then merged into this
branch (dcn-2612092314186032, revised by dcn-2612100007243389): a rebase
would replay the commits here that add, edit and delete the issue record
that change resolves, and stop at a conflict whose replayed side deletes the
resolved record, while a merge reads the branch's net diff, which holds no
copy of it. The merge is tried first in a copy on the real refs. Step 1
builds on that change and keeps the rest. This branch carries no copy of
iss-2612092109501194, which arrives from haikufix-1209, and the intent's <!-- record-lint: forward-looking -->
`related_issues` leaves it out until then, since the drift gate refuses an id
no ledger record carries. A commit of its own after the merge restores the
link both ways, never the merge commit: it adds that id to the intent's
`related_issues` and itd-2612092118041024 to `related_intents` on the record
where it then sits, and carries the `Refs:` and `Assisted-by:` trailers,
which the attribution gate does not read on a merge commit, so the merge
holds nothing neither parent holds (dcn-2612100047172465). The intent names neither
iss-2612092138550090 nor iss-2612092234042672 in `related_issues`, and neither
names it back, since it delivers neither and an intent naming an unresolved
issue cannot ship (dcn-2612100007141332).

### Approach

**Step 1, the fallback floor and the aliases.**

- A new leaf package, `internal/core/modelname`, importing the standard
  library alone (dcn-2612092233426169): `matrix` imports `runner` and `loop`
  imports `runner`, so `runner` can import neither, while the denylist's line
  match and alias admission below need the family reader and the alias list
  inside `runner`. It holds (a) the
  family reader from `matrix/samemodel.go`: `readModel` and its helpers
  (`readSegment`, `versionAfter`, `tokens`, `splitDigits`, `isDigits`, the
  `readName` and `nameToken` types), `modelFamilies`, `oSeries`,
  `maxComparedModel` and `maxVersionDigits`, exported as `Read` (returning a
  `Name` with its `Family` and `Version`), `OtherModel`, `KnownModel`,
  `Families()` (a copy of the family list), `OSeries` and `MaxComparedModel`.
  `matrix` keeps `OtherModel` and `KnownModel` as one-line calls into it, and
  its own `isDigit`, which `checkcopy.go` uses; `checkcopy.go` reads
  `modelname.Families()` where it ranges over and clones `modelFamilies`
  (:482, :517) and `modelname.OSeries` where it reads `oSeries` (:695);
  `reviewscore.go` reads `modelname.Read` and `modelname.OSeries` (:49, :60,
  :71-72, :251). The tests move with them: `samemodel_test.go`'s cases move to
  `modelname` as they stand, the overlong row reading `MaxComparedModel`;
  `reviewscore_test.go` (:246) reads `modelname.Families()` and
  `modelname.OSeries`; and `matrix` keeps one short test that its two calls
  answer as `modelname` does. No answer changes. It also holds (b) the
  harness aliases Claude Code documents, each with its
  line: `fable`, `opus`, `sonnet` and `haiku`, each its own, and `default`,
  `best` and `opusplan`, with none, and `Alias(route)`, which reads an
  `anthropic/` route as one of them after normalising it as the denylist's
  matcher does (lower-cased, a leading `~` dropped, a `:variant` or bracketed
  suffix such as `[1m]` dropped), so `anthropic/opus[1m]` and `anthropic/Opus`
  are `opus`'s alias for every alias rule below (dcn-2612092314314830). There
  is one normaliser: oracle's `normalizeModel` moves to `modelname` as
  `Normalize`, and `oracle/config.go`'s matcher calls it, so the denylist and
  the alias reader cannot read one spelling two ways (dcn-2612100007346683,
  for the reason dcn-2612092233426169 keeps one family list). `runner` and `loop` import it; step 3's
  vendor table builds its Anthropic row from the same list.
- Shipped ahead, and step 1's precondition (haikufix-1209's change,
  resolving iss-2612092109501194, on the default branch before step 1 starts; <!-- record-lint: forward-looking -->
  dcn-2612092236434695 records the skip, and the stored-state check below is <!-- record-lint: forward-looking -->
  in the change alone): `otherClass`'s walk never steps down to `small`
  unless the role's entry is itself `small`, so a reviewer is moved only among
  `research`, `top` and `default`, and a reviewer a configuration list names at
  `small` is still asked there (dcn-2612092139074540); the stored-state check
  (`modelsWritten`) accepts a stored reviewer at the class the skipping walk
  gives or at the one the walk without the skip gives, so a run that moved a
  reviewer to `small` before the fix still reads. Step 1 starts from
  `otherClass` and that check as the change left them and does not build the
  skip again.
- `ReviewSet` gains `Floor string` (`json:"floor,omitempty"`), set to
  `default` by `resolveReviewSet` for every new run (dcn-2612092314085883).
  Every hand-out walks with the floor, a floor-less set included: the walk
  passes over every class after `default` in `Classes` order (today only
  `small`), as the shipped skip does, so a run started before step 1, on the
  release between the two changes included, hands its next reviewer out at
  `research`, `top` or `default` and never at `small`. The floor decides the
  stored-state check alone: a set with `Floor` empty, as in every state an
  abcd before this step wrote, accepts a stored reviewer at the class either
  walk gives, as the shipped check does; a set with `Floor` of `default`
  accepts the class the walk with the floor gives and nothing else, so a
  floored run's state edited to hold a reviewer at `small` from another entry
  is refused.
- `SchemaVersion` moves to 34 with a version note in `state.go`: version 33 is
  its strict subset, read as a run whose set has no floor and written back at
  34; a file of version 33 or lower carrying `floor` is refused naming it
  (`unwritten()`), and a version-34 file with no floor is a migrated run and is
  accepted, so the stored floor is never required.
  `modelsWritten` recomputes the walk from the stored set, by its floor as
  above. The checked form
  of the set is `ReviewSet.written()` in `reviewset.go` (asked by `state.go`
  of a stored state and of its masked form): it accepts `Floor` as `""` or
  `default` alone, and any other value reads as unwritten, so a state edited
  to `"floor": "small"` or to an unknown word is refused rather than switching
  the floor off. The masked form (`ReviewSet.masked` in `state_mask.go`)
  carries the field.
- `chooseReviewerModel`'s hand-back (`noOtherModelHandBack`) keeps its kind
  and home, and its reason, which the shipped change already writes with the
  writers' model and each class at or above `default` with its model, now
  also names `models.classes` in the machine's file, so the person sees which
  classes collided and where to change them. Its home keeps its place and
  its three ways out, and its first way out says the class to change is one
  at or above `default`, since giving `small` another model never reaches a
  code reviewer.
- The class-map line `abcd build` prints (`ReviewSet.ClassMapPhrase` in
  `reviewset.go`), the reviewer-walk package comment at the head of
  `reviewers.go`, and the build command page each say the walk skips
  `small` for the two code-review roles, so none of them still describes a
  walk without the floor (the reviewer-floor change that shipped ahead of
  this plan deferred these three texts and the home's wording here).
- A reviewer asked at a versionless alias keeps the model its return names
  (dcn-2612092314319551). Where the asked model is an alias with a line
  (`modelname.Alias`) and the model the return names reads, by
  `modelname.Read`, as a versioned model of that line, `recordReviewerModel`
  keeps it as `ReviewerNamed` beside the asked alias, which `OtherModel`
  alone never does (an alias with no version is never told apart from a
  model of its line), and `modelsWritten` accepts that pair as it accepts a
  named model the comparison tells apart. So a host-run review at
  `anthropic/haiku` whose return names `claude-haiku-5-5` records both, and
  step 3's `abcd ahoy models` has a model to report for the class.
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
  launch (dcn-2612092314326697). It cannot pass inside a drive's lane: a drive
  refuses to start with a credential in its environment and a walled lane
  carries none, so it skips there, as it does in a shell on a subscription
  alone. It is run by the technical facilitator's own session, outside any
  drive lane, in a shell where the harness holds a credential; a run that
  skips (no harness, no credential) is recorded as skipped and is not a pass,
  and step 1 does not land until a run passes.
- Alias admission (dcn-2612092139092397, dcn-2612092314314830): a model that
  `modelname.Alias` reads as an alias, launched on any target but the claude
  runner or the host, is refused in `admitModelFor`, naming the class's
  route, the target and `models.classes` in the machine's file as where to
  set a full id. `admitModelFor` is the check the dispatch, `CanLaunch` and
  the fallback launch (`runOn`, which a claude launch that failed falls back
  through to `runner.fallback_host`) all pass, so no path launches an alias on
  opencode or an API provider; `admitRequest` keeps calling it. On a drive's
  walled claude launch, `byName` admits
  such a route that the class map resolved whether or not the machine
  configures an Anthropic block (of `ownVendorUnblocked`'s legs, the block
  leg alone is lifted for an alias, the walled-claude legs kept), the denylist
  still applied; an unwalled launch keeps the block's
  list, and the refusal names the alias. This lifts a control the brief's
  configuration page states today: a drive now launches a bundled alias
  whatever an Anthropic block's model list excludes, and `oracle.denylist` is
  the control that still holds it (dcn-2612092143446360).
- A run started on the old bundled map (dcn-2612092233528334,
  dcn-2612092314175405): `loop` holds
  `retiredBundledClasses`, the four ids `BundledClasses` named before this
  change (`anthropic/claude-fable-5`, `anthropic/claude-opus-5-5`,
  `anthropic/claude-sonnet-5-5`, `anthropic/claude-haiku-4-5`), compiled in.
  They are seeded where every drive start seeds its routes: `loop.ClassRoutes`
  returns the class map's routes in class order followed, for each class whose
  route at this start is the bundled Anthropic alias for that class (the
  route itself compared, never its `MapLayer` alone), by the id the old
  bundled map named for that class, where the map does not already name it
  (dcn-2612100007250779, keyed on the route by dcn-2612100047053716);
  a class the machine's file maps to another route seeds no retired id, so a resumed run's
  stored id of a class the person has since mapped elsewhere is refused with
  `noClassMapNames`, as the tree refuses it today, and `drain_drive.go`'s `driveWalled` hands
  that to the walled configuration (`WithClassRoutes`) as every drive starts,
  a drive that re-executes itself onto a new release (`--after-update`)
  included, which resumes its run and resolves no review set before it
  dispatches (`loop.go` returns a resumed run before `resolveReviewSet`).
  `resolveReviewSet` hands `ClassMapRead` that same list, the one
  `ClassRoutes` returns, never the four ids whole, so the hand-off as each
  new run resolves its review set on a drive (`walled.AddClassRoutes`, into
  the set the lanes share, which only grows) adds no retired id the start's
  seeding left out (dcn-2612100047053716). So a drive that resumes such a run keeps launching its
  pinned ids by name, where `byName` admits a class route today and nowhere
  else. Nothing reads a route from a run's stored state: the rule that a
  walled launch takes by name only what the machine's map resolved during the
  process (`loop.go`'s `ClassMapRead`, `runner`'s `noClassMapNames`,
  `TestAModelNoClassMapNamesIsRefusedNamingTheClassMap`) stands, and a stored
  route neither the map nor those seeded ids name is refused as today. A run
  started on a machine-mapped id resumes while the machine's map still names
  it.
- Denylist over an alias (dcn-2612092139106219, dcn-2612092234187482,
  dcn-2612092314314830): in `admitModelFor`, ahead of both its branches (the
  by-name admission and the provider list), so it holds on an unwalled launch
  whose block lists the alias too, at every launch abcd makes on a runner,
  before a launch at a model `modelname.Alias` reads as an alias (so
  `anthropic/haiku`, `anthropic/Haiku` and `anthropic/haiku[1m]` alike): for
  an alias with a line, an
  `oracle.denylist` entry naming one model whose family `modelname.Read` reads
  as that line (an entry for `anthropic/claude-haiku-4-5` against `haiku`)
  refuses the launch; for an alias with none (`default`, `best`, `opusplan`),
  any entry naming a model of an Anthropic family (`opus`, `sonnet`, `haiku`,
  `fable`, `mythos`), any entry whose provider part is `anthropic`, the
  harness's vendor, whatever model it names (so a line newer than the
  binary's family list still holds it), and any entry with no provider part
  (which `Refuses` matches against the model alone) whose model
  `modelname.Read` reads as no known family, refuses it, since abcd cannot say
  which model the harness resolves it to. Each refusal names the entry and
  says to set that class to a full id the entry does not match. `deniedFor`
  judges both rules as `admitModelFor` does, so `CanLaunch`, which a drive's
  precondition asks, ends with its denylist remedy (remove the entry, or set
  `models.classes` to a model it does not match) and never with `set
  oracle.api.anthropic listing haiku`, which would not lift the refusal. A
  vendor entry (`anthropic/*`) already refuses an alias as written. The match
  is made before launch because the
  harness names its model only once it is running. A reviewer the loop hands
  to the host session's own agent tool is not held to the denylist today, for
  a full id or an alias (`drive.go` returns the await to the host without
  asking the runner configuration); that gap predates this intent, the switch
  does not widen it, and it is deferred to iss-2612092234042672.
- Docs: `commands/build.md`'s model section (the bundled map names aliases, the
  fallback never takes `small`, the floor line and where each front door shows
  it), `commands/implement.md`'s reviewer-move paragraph, the brief's
  configuration page (the class map paragraph; the denylist paragraph,
  whose caveat that a full-id entry does not reach an alias is replaced by the
  line match, the line-less rule and the host hand-out the denylist does not
  reach yet; and the walled-launch sentence of `05-internals/03-configuration.md`
  (:544-545) that a vendor the machine configures still holds the launch to
  its list, which now says a drive launches a bundled alias by name whatever
  an Anthropic block's model list excludes and that `oracle.denylist` still
  holds it), and the brief's build surface page,
  `04-surfaces/34-build.md` (the state paragraph at :412, which says schema
  version 34, what the `floor` field holds and how a version-33 file reads;
  the review set paragraph at :1097-1108, which gains the stored floor).

**Step 2, the repository floor** (dcn-2612092139255462).

- `review.floor`, added to the `review` namespace's claim in
  `loadClassNames`, a string, `warn` or `refuse`, bundled `warn`. Every layer
  that holds it is read with `Lookup`, as `resolveClassMap` reads its layers,
  and `refuse` from any of them holds (a restriction under adr-2611011332427073 and brief invariant
  31). Any other value, or a non-string, is refused at the `review` stage naming
  the key, the value, the file and the two accepted values; the value is a
  repository's string and the line reaches stderr, a drive's consent screen
  and its log, so it is printed quoted and bounded, `%q` over
  `layered.BoundKey`, as the judge refusal in the same file prints its value
  (`reviewset.go`:643-644), never cut alone (dcn-2612100007346683, worded by
  dcn-2612100047201809): of the effort refusal's three print sites only one quotes
  (:989), and the other two (:981, :997) cut alone, which is no model here.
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
  section), and the brief's build surface page, `04-surfaces/34-build.md`
  (the review set's key list at :1097-1108 gains `review.floor`).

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
  override). Every class a row fills reads as bundled, so step 1's retired-id
  seed stays keyed on the class's route being the `anthropic` row's alias for
  that class, never on the bundled layer: a machine whose `models.vendor` names
  another row seeds no retired Anthropic id (dcn-2612100047053716). A vendor with no row is refused naming the vendors the table holds
  and saying to leave `models.vendor` unset and set every class in
  `models.classes`.
- `abcd ahoy models`, a new sub-verb, core in `internal/core/ahoy/models` with
  a CLI front door and `commands/ahoy.md` section. Bare, it reads disk only:
  the vendor, each class's route and layer, and per class the model the newest
  run record in the checkout's run store reports for a launch at that class
  (`Route.Model`) or, for a host-run reviewer, the model its return named
  (`ReviewerNamed`, step 1), or `none recorded`, reading each run record
  through `loop.ReadRecord`, never by a reader of its own. `--check` is the
  explicit network ask (adr-38 tier 2): it requires a machine-layer provider
  block whose `base_url` matches the row's list address on scheme, host and
  port; two such blocks are refused, naming both, never chosen between. It
  reads that block's key from the credential store and sends the request to
  the block's own pinned address (brief invariant 29), refusing, before any
  request, a block whose pinned address is not the table's list address; it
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
- Precondition, before step 3 is built (dcn-2612092314326697): one request of
  the vendor's model list, `GET https://api.anthropic.com/v1/models?limit=1`
  with the key in the provider block's own header (the bearer header of the
  `openai` kind), made by hand outside any test, the header passed from
  standard input or a file of the account's own, never an expanded variable
  on the command line, which every account on a shared machine can read in
  the process table, and the key never printed; its status, and whether the entries carry `line` and
  `lifecycle`, are recorded as a decision, as step 1 records its live check.
  A refused header or missing fields replan step 3 before it starts, since the
  httptest fake below proves only what the fake was told to answer.
- Docs: `commands/ahoy.md`, `commands/build.md`'s model section (the vendor
  key and the worked map), the brief's configuration page (`models.vendor`, the
  table, the lookup), the brief's build surface page, `04-surfaces/34-build.md`
  (the class map's key list at :1097-1108 gains `models.vendor`), the brief's
  `04-surfaces/01-ahoy.md` through the surface generator, and
  `docs/reference/cli`.

### How each criterion is met

1. No move to `small`; the hand-back names the setting and the collided classes: the skip shipped ahead (dcn-2612092236434695), then step 1's `Floor` and `noOtherModelHandBack`. <!-- record-lint: forward-looking -->
2. A configured `small` reviewer is asked there: step 1, the entry class is never judged against the floor.
3. The floor-unmet line before the first lane, from a build, a drain and a drive's consent: step 1, `floorUnmet` in `resolveReviewSet` and the front doors that print it.
4. A version-33 state with a reviewer at `small` reads and resumes, on a drive too: step 1, the empty-`Floor` check that accepts either walk, the version note, and the retired bundled ids that `loop.ClassRoutes` seeds at every drive start, and `resolveReviewSet` hands `ClassMapRead`, for each class whose route is still the bundled Anthropic alias for it.
5. The bundled aliases and `--model=fable`: step 1, `BundledClasses` and `askedModel`.
6. An alias through opencode or an API provider is refused, on a fallback launch too: step 1, alias admission in `admitModelFor`.
7. A drive launches the alias despite an Anthropic block that does not list it: step 1, `byName` for aliases.
8. A full-id denylist entry refuses the alias of its line, however it is spelled, and any Anthropic entry, or one with no provider naming no known family, refuses a line-less alias: step 1, the match in `admitModelFor` and `deniedFor` through `modelname`.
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

- packages: internal/core/modelname, internal/core/oracle, internal/core/matrix, internal/core/implement/loop, internal/core/runner, internal/adapter/openaiapi, internal/core/ahoy/models, internal/surface/cli, commands/build.md, commands/implement.md, commands/ahoy.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/brief/04-surfaces/34-build.md, .abcd/development/brief/04-surfaces/01-ahoy.md, docs/reference/cli
- tests: internal/core/modelname (the moved samemodel cases, `Alias`, `Normalize`), internal/core/oracle (the denylist matching tests, unchanged), internal/core/matrix (samemodel_test.go's delegation test, reviewscore_test.go), internal/core/implement/loop (reviewers_test.go, reviewset_test.go, modelset_test.go, state tests), internal/core/runner (subscription_model_test.go, config tests, dispatch tests, live_effort_test.go), internal/adapter/openaiapi, internal/core/ahoy/models, internal/surface/cli (drain, drive, drive re-execution, build and ahoy models surface tests)

## Steps

1. **The fallback never takes the small class; the bundled classes are aliases**
   Precondition: haikufix-1209's change, the small-class skip and its
   either-walk stored-state check for iss-2612092109501194 <!-- record-lint: forward-looking -->
   (the skip recorded by dcn-2612092236434695), is on the default branch and <!-- record-lint: forward-looking -->
   the default branch is merged into this branch before the step starts
   (dcn-2612100007243389, revising dcn-2612092314186032); the step neither
   repeats nor resolves it. The
   `modelname` leaf package, the set's floor and the check it decides, state version 34, the hand-back reason, a host-run reviewer's named model, the floor line
   and its front doors, `BundledClasses` as aliases, alias admission, the
   retired bundled ids seeded at every drive start, the denylist's line match, and the docs above.
   - packages: internal/core/modelname (new), internal/core/oracle (config.go: `normalizeModel` calls `modelname.Normalize`), internal/core/matrix (samemodel.go, checkcopy.go, reviewscore.go, samemodel_test.go, reviewscore_test.go), internal/core/implement/loop (reviewset.go, reviewers.go, state.go, state_mask.go, terminal.go), internal/core/runner (config.go, claude.go, live_effort_test.go), internal/surface/cli (drain.go, drain_drive.go, drain_drive_reviewset_test.go, drain_drive_update_test.go, build_reviewset_surface_test.go), commands/build.md, commands/implement.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/brief/04-surfaces/34-build.md
   - tests: watched failing before the change and passing after: `TestTheHandBackNamesTheCollidedClasses` (reviewers_test.go: research, top and default at the writer's model, small another; the lane hands back stuck, and its reason names models.classes, the writer's model and each collided class); `TestACollapsedReviewSetSaysSoAtStart` (reviewset_test.go: the line names the model, the classes and models.classes; a role whose own list names small at another model draws none); `TestAVersion34StateCarriesTheFloor` (today a version-34 file is newer than the reader and refused; after, it reads, and a version-33 file carrying floor, or a version-34 one whose floor is `small` or an unknown word, is refused); `TestAFlooredSetAcceptsTheFlooredWalkAlone` (state tests: a version-34 state with floor default whose reviewer is stored at the class the walk with the floor gives reads, and the same state with that reviewer at small from another entry is refused; a version-34 state with no floor, a migrated run, accepts either; today every version-34 file is refused, so the first half fails); `TestAVersion33StateMovedToSmallStillReads` (a fixture of a version-33 state whose reviewer the walk without the skip moved to small reads and resumes, its next reviewer is handed out at a class at or above default, and it is written back at version 34 with no floor and reads again; on the precondition base the read already passes, and the write-back at 34 fails before the change); `TestAHostReviewAtAnAliasKeepsTheModelItNamed` (reviewers_test.go: a host-run reviewer asked at `anthropic/haiku` whose return names `claude-haiku-5-5` records both, and the state reads; today the named model is dropped); `TestTheBundledClassesAreAliases` (modelset_test.go, replacing the pinned-id assertion at line 35) and a claude argv test showing `--model=fable`; `TestAnAliasIsRefusedOffTheHarness` (runner: opencode and an API block, and a claude launch that fails and falls back through `runOn` to `runner.fallback_host` of opencode with a block listing the alias; rows for `anthropic/haiku`, `anthropic/opus[1m]` and `anthropic/Haiku`; today refused by the provider list or launched on the fallback, so it fails on the reason, which must name the alias and models.classes); `TestAFullIdDenylistEntryRefusesItsLinesAlias` (runner, on the claude runner's walled launch and on an unwalled one whose block lists the alias: `anthropic/claude-haiku-4-5` refuses `anthropic/haiku`, `anthropic/Haiku` and `anthropic/haiku[1m]`, not `anthropic/opus`, and refuses `anthropic/best`; an entry `anthropic/claude-opus-5-5` refuses `anthropic/opus[1m]`; an entry `anthropic/claude-newline-1`, of no family the binary lists, refuses `anthropic/best`, and so does an entry `claude-newline-1` with no provider part, while an entry `gpt-6-luna` with no provider part does not; and `CanLaunch`'s text ends with the denylist remedy, never `oracle.api.anthropic listing`); `TestADriveLaunchesAnAliasDespiteABlockList` (runner: a walled launch with an Anthropic block listing full ids only; and an unwalled launch of the alias with that block is still refused, naming the alias, so the alias admission lifts the block leg of `ownVendorUnblocked` on a walled launch alone); `TestADrainStartPrintsTheFloorLine` and `TestTheDriveConsentNamesTheFloorLine` (surface/cli: the line on a drain's stderr and on the drive's consent screen before it asks); `modelname`'s own tests of `Alias` and `Normalize` (case, a bracketed and a `:variant` suffix, a leading `~`, and a non-`anthropic/` route that is no alias; `Normalize` fails before the change, since it does not exist). Moved with the switch, failing if the retired list is left out: `TestClassRoutesCarriesTheRetiredBundledIds` (reviewset_test.go: the map's routes in class order, then the retired id of each class whose route is still the bundled Anthropic alias for it, where the map does not name it, none twice; a row whose machine file maps `research` to another model carries no `anthropic/claude-fable-5`) and `TestAResumedDriveKeepsTheRetiredBundledIds` (internal/surface/cli, drain_drive_update_test.go: a drive re-executed with `--after-update` resumes a run whose stored reviewer is at `anthropic/claude-fable-5`; the walled configuration `driveWalled` built admits it by name with no review set resolved, while a stored id outside the list and the machine's map, and a stored `anthropic/claude-fable-5` once the machine's file maps `research` elsewhere, are still refused with `noClassMapNames`). Failing if the review set's hand-off carries the four ids whole: `TestAResolvedReviewSetHandsOnNoRetiredIdTheStartLeftOut` (internal/surface/cli, drain_drive_reviewset_test.go: on a drive whose machine file maps `research` to another model, after a new run resolves its review set, `ClassMapRead` (`walled.AddClassRoutes`) was handed no `anthropic/claude-fable-5`, and a resumed run's stored reviewer at that id is still refused with `noClassMapNames`). Regression guards, passing before and after on the precondition base: haikufix-1209's own tests that the walk never steps down to small, kept as they stand; oracle's denylist matching tests, unchanged, now answered through `modelname.Normalize`; `TestAConfiguredSmallReviewerIsAskedThere` (`otherClass` already returns a differing entry class); `TestAModelNoClassMapNamesIsRefusedNamingTheClassMap`, unchanged; `samemodel_test.go`'s cases, moved to `modelname` as they stand, and `reviewscore_test.go`, reading the moved list. Brought to the floor (dcn-2612100007241913): haikufix-1209's `TestAReviewerStoredAtSmallBeforeTheFloorStillReads` (reviewers_floor_test.go) starts a fresh run, which after step 1 stores floor default and refuses a reviewer at small from another entry, so it fails after the change as it stands; its state edit also drops the stored floor, so the state reads as a migrated version-34 run with no floor, which accepts the class either walk gives, the case it guards, and `TestAVersion33StateMovedToSmallStillReads` keeps the version-33 case. Brought to the aliases: `subscription_model_test.go`'s `testClassRoutes`, `TestTheConsentNamesTheReviewPair` (drain_drive_reviewset_test.go:18) and the two expectations in build_reviewset_surface_test.go (:59, :162-163), which hard-code the pinned ids and the old fallback wording. Live evidence: `TestEachBundledClassLaunchesAtItsEffort` through the load gate, run outside any drive lane with a credential, as above; a skip is not a pass.
   - needs: none
2. **A repository's reviewer floor refuses a run that cannot meet it**
   `review.floor`, `warn` or `refuse`, a restriction from both layers, checked
   at the end of `resolveReviewSet`, and its docs.
   - packages: internal/core/implement/loop (reviewset.go), commands/build.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/brief/04-surfaces/34-build.md
   - tests: each fails before the change and passes after. `TestARepositoryFloorRefusesAnUnmeetableMap` (nothing written; the refusal names review.floor and its file, models.classes in the machine's file, the classes and their model); `TestTheFloorRefusesASmallReviewer`; `TestRefuseFromEitherLayerHolds` (table: machine refuse with repository warn, and the reverse); `TestABadFloorValueIsRefused` (also: a string value of more than 80 bytes holding a control character JSON passes unescaped, a C1 or bidi rune such as U+0085 or U+202E, is printed quoted and bounded, and so is a non-string value holding the same rune, an array); `TestAMetFloorChangesNothing` (the resolved set equals the set with no floor key; today the key is unknown under the claimed namespace and refused); `TestTheFloorWithAndWithoutAnImplementerModel` (the implementer on a runner with a model and on the host).
   - needs: 1
3. **A per-vendor alias table, the machine's vendor, and the freshness lookup**
   `vendors.go`, `models.vendor`, `abcd ahoy models` and `--check`, and their docs.
   - packages: internal/core/implement/loop (vendors.go, reviewset.go), internal/core/modelname (read: the row's aliases and lines), internal/adapter/openaiapi (models.go: the listing that keeps line and lifecycle), internal/core/ahoy/models, internal/surface/cli, commands/ahoy.md, commands/build.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/brief/04-surfaces/34-build.md, .abcd/development/brief/04-surfaces/01-ahoy.md, docs/reference/cli
   - tests: watched failing before the change and passing after: `TestTheVendorRowFillsTheClasses` (anthropic row plus a machine override of small; each class's layer); `TestAnUnknownVendorIsRefused`; `TestARepositoryVendorIsSkipped`; `TestAhoyModelsBareOpensNoConnection` (under the zero-network harness the citation gate uses, with a run record reporting a model per class); `TestAhoyModelsCheckNamesANewerModel` (also: the advice names the remap for the host session and a full id in models.classes for a drive), `TestAhoyModelsCheckNamesALineWithNoActiveModel` and `TestAhoyModelsCheckSendsTheKeyToTheListHostAlone` (an httptest fake of the list API: it asserts the key arrived as the block kind's bearer header on the one request and in no other header, a redirect to another host is refused unfollowed, and an error body echoing the key is scrubbed); `TestAhoyModelsCheckNamesAnUnreportedClassUnchecked`; `TestAhoyModelsReportsAnUnreadableRecordAsNoneRecorded` (a run record whose state `ReadState` refuses is reported as `none recorded` for its classes, since every record is read through `loop.ReadRecord`); `TestAnotherVendorsRowSeedsNoRetiredId` (a second row the test sets in-package, named by `models.vendor` in the machine's file: every class reads as bundled, and `ClassRoutes` carries none of the four retired Anthropic ids); `TestAhoyModelsCheckWithNoBlockAsksForNoKey`; `TestAhoyModelsCheckSaysWhenTheHeaderIsRefused` (the fake answers 401: exit 2, naming the block and its kind, no second request); `TestAhoyModelsCheckMatchesTheBlockOnSchemeHostAndPort` (a block at the list host on another scheme or port is not taken; two blocks at the list address are refused naming both; a block whose pinned address is not the list address is refused before any request); the fake's address reaches the check through an in-package value the test sets, never an environment variable or a configuration key; openaiapi's listing keeps `line` and `lifecycle` and scrubs the key from them. Regression guard, passing before and after: the surface wiring test that every verb is reachable from the CLI and the command page, which the new sub-verb must keep passing.
   - order: after step 2, the person's delivery order (dcn-2612092130585221); the code does not depend on step 2
   - needs: 2

## Open Questions

_All resolved in the intent's decisions; none is open._
