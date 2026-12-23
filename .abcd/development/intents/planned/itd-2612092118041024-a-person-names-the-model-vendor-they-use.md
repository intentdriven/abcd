---
id: itd-2612092118041024
slug: a-person-names-the-model-vendor-they-use
spec_id: spc-2612092144538198
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2611101419006280]
related_intents: [itd-2612230820598786]
related_adrs: [adr-2611011332427073, adr-38]
related_issues: []
severity: minor
impact: breaking
origin: researcher-authored
production_mode: hand-written
---

# A person names their model vendor once, and code review never falls to the small class

## Press Release

> A person on Anthropic's models names that vendor once, and every class abcd runs (research, top, default, small) runs that vendor's current model through the vendor's own alias, so a build is reviewed by the strongest reviewer the vendor offers without the person keeping model ids up to date; an alias runs only where a harness resolves it, and a model the person denied stays denied behind its alias wherever abcd launches it (a reviewer handed to the host session's own agent tool is not yet held to the denylist, by full id or alias). A code reviewer is never moved down to the small class: when no stronger class holds a model other than the one that wrote the lane, the lane is handed back naming the setting to change, and a run whose review classes all resolve to one model says so before its first lane. A repository can require that floor, so a run that cannot meet it is refused rather than reviewed by the writer's own model or the weakest one. When the person wants to know whether the vendor has moved on, one command they run asks the vendor's published model list and says which alias now points somewhere newer or nowhere at all.

## Why This Matters

On 2026-12-09 two build runs had their code reviewed at the small class while Opus 5.5 wrote the lanes: the machine's class map gave research and default the writer's model, and the fallback that moves a reviewer off the writer's model walked down to the only class left (iss-2612092109501194). One run asked all 16 of its code reviews at small, for `anthropic/claude-haiku-4-5`; 14 returns named `claude-haiku-5-5` and 2 named `claude-sonnet-5-5`, so the host had resolved the pinned id to newer models, and nothing said so until the run record was read. A repository could not prevent it, since the class map is the machine's alone. <!-- record-lint: forward-looking -->

The bundled map had also gone stale on its own: it pinned `claude-fable-5` and `claude-haiku-4-5` while the vendor's current models are Fable 5.2 and Haiku 5.5. Pinned ids age every time a vendor ships, and the person finds out only by reading a run record. The vendor's own aliases move with the vendor, and an explicit check covers the cases where they do not. (Current models as the vendor's models overview and Models API list them on 2026-12-09: see the SOTA section.)

## Mechanism

We expect no code review to land on the small class after this change, because the fallback walk in `otherClass` is the only path by which a reviewer reaches a class nobody configured for it, and the walk will never take the small class as a target. We expect the aliases to keep the bundled classes current because Claude Code resolves `fable`, `opus`, `sonnet` and `haiku` to the provider's current model of each line on every launch, so a vendor release changes what runs without a change to abcd. This would be shown wrong if a run started after the change records a code-review verdict from the small class that no configuration list named, or if a run whose review classes all resolve to one model starts without the collapse line, or one with `review.floor` of `refuse` and such a map reaches its first lane, or if the model a claude launch at a bundled class reports is older than the newest active model of its line on the Anthropic API while no `ANTHROPIC_DEFAULT_*_MODEL` remap or provider limit explains it.

## Scope Conditions

- The bundled vendor table holds Anthropic's row alone; OpenAI and Gemini rows wait on iss-2612092138550090, or, if its tier-word fix lands before step 3, on the issue that fix files for the rows, and that fix repoints each line here naming the rows' issue to it; a person on another vendor keeps setting every class in `models.classes`. <!-- cond: cond-2612092144535024 -->
- An alias resolves only inside a harness (the claude runner and the host session); a route through opencode or a provider block under `oracle.api` needs a full model id. <!-- cond: cond-2612092144535218 -->
- The floor tells models apart only as the model comparison does: it holds while the comparison reads an alias with no version (`opus`) as the same model as any model of its line, and has no tier words for OpenAI or Gemini (iss-2612092138550090). <!-- cond: cond-2612092144539882 -->
- A repository that commits `review.floor` is read only by an abcd from the second step on; an earlier one refuses the unknown key. <!-- cond: cond-2612092144533034 -->
- The freshness lookup needs a provider block for the vendor's own API, with its key, on the machine; it runs only when the person asks for it. <!-- cond: cond-2612092144535613 -->
- A run started before the change, on the release between the shipped small-class skip and step 1 included, keeps every reviewer already stored, small class included, since its stored-state check accepts the class either walk gives, and hands its next reviewer out with the skip, never at small; it keeps the pinned model ids it started on until it ends, and on a drive, a re-executed one included, that holds for the id the old bundled map named for each class whose route at the drive's start is still the bundled Anthropic alias for it, and for ids the machine's map still names. <!-- cond: cond-2612092144537028 -->

## SOTA

Read on 2026-12-09 from each vendor's own documentation.

| Vendor | Floating aliases | How the model reaches a runner | Model list |
| --- | --- | --- | --- |
| Anthropic | Claude Code takes `fable`, `opus`, `sonnet` and `haiku` (also `default`, `best`, `opusplan`), resolved per provider (Opus 5.5 everywhere; `haiku` is Haiku 5.5 on the Anthropic API and Haiku 4.5 on Bedrock and Google Cloud), remappable with `ANTHROPIC_DEFAULT_{OPUS,SONNET,HAIKU,FABLE}_MODEL` ([model-config](https://code.claude.com/docs/en/model-config)). On the API every id, dateless ones included, is a pinned snapshot and the alias row repeats the id ([models overview](https://platform.claude.com/docs/en/about-claude/models/overview)). | the claude CLI's model flag, or the host's agent tool by the same names | `GET /v1/models` with a key, newest first, each model carrying its `line` (`haiku`, `sonnet`, `opus`, `fable`, `mythos`) and `lifecycle` ([list models](https://platform.claude.com/docs/en/api/models/list)) |
| OpenAI | none published: Codex and the API name concrete ids (`gpt-6.2-astra`, `gpt-6.2-sol`, `gpt-6.1-terra`, `gpt-6-luna`) ([models](https://developers.openai.com/api/docs/models), [Codex models](https://learn.chatgpt.com/docs/models)) | Codex's `--model`, or an API model field | `GET /v1/models` with a bearer key: `id`, `created`, `owned_by`, `shutdown_date` ([list](https://developers.openai.com/api/reference/resources/models/methods/list)) |
| Google Gemini | a `-latest` alias per model variation, hot-swapped with two weeks' notice by email; the page lists it for some variations only ([models](https://aistudio.google.com/docs/models)) | the Antigravity CLI's `--model` takes an id from `agy models` ([CLI reference](https://antigravity.google/docs/cli/reference)), or an API model field | `GET /v1beta/models`: `name`, `baseModelId`, `version`, `displayName` ([API reference](https://aistudio.google.com/api-reference/models)) |

Elsewhere, Claude Code's own aliases and LiteLLM's alias table are the pattern this follows: a name the person or the vendor owns, pointed at a model at the last moment. None of the tools read keeps a floor on which model may review another's work.

Path taken: 2, a native floor with a seam. The table is per vendor and abcd's own; the vendor's alias does the moving; the lookup is the explicit check adr-38 allows.

## Acceptance Criteria

Step 1, the fallback floor and the aliases:

- **Given** a machine class map that gives `research`, `top` and `default` the writer's model and `small` another, **when** a code reviewer of a lane that writer wrote is handed out, **then** it is not moved to `small`, and the lane is handed back to the person with a reason that names `models.classes` in `~/.abcd.noindex/config.json`, the writer's model and each class that collided with it.
- **Given** a configuration list that names `small` as a reviewer and no `review.floor` of `refuse`, **when** the review set resolves, **then** the reviewer is asked at `small`, as configured.
- **Given** a class map under which a code-review role's classes at or above `default` hold no model other than the implementer's configured model, or, with the implementer on the host, only one model, **when** a run starts with no `review.floor` set, by `abcd build`, `abcd drain` or a drive, **then** one line before the first lane (on stderr, and on a drive's consent screen before it asks to start) says the floor cannot be met, naming that model, the classes concerned and `models.classes` in `~/.abcd.noindex/config.json`; a role whose own list names a class at another model draws no line.
- **Given** a run state written at version 33 with a reviewer moved to `small`, **when** a newer abcd reads it, **then** the run goes on with the reviewers already stored and the pinned model ids it started with, its next reviewer handed out at a class at or above `default`, on a drive as well, one that re-executed itself onto the new release included (the id the old bundled map named for each class whose route is still the bundled Anthropic alias for it, and any id the machine's map still names), rather than being refused; a model only the run's stored state names, a retired id of a class the machine's file has since mapped elsewhere included, is still refused on a drive.
- **Given** no `models` configuration, **when** a run resolves its class map, **then** the classes are `anthropic/fable`, `anthropic/opus`, `anthropic/sonnet` and `anthropic/haiku`, and a claude launch at `research` passes `--model=fable`.
- **Given** a class whose route is an alias, in any spelling the harness takes (`anthropic/opus[1m]`, `anthropic/Opus`), **when** it would be launched through opencode or an `oracle.api` provider, a fallback launch after a failed claude launch included, **then** the launch is refused before it starts, naming the class, the alias and `models.classes` as where to set a full id.
- **Given** a machine with an Anthropic provider block whose model list names no alias, **when** a drive launches a reviewer at a bundled class on the claude harness, **then** the alias is launched, and an `oracle.denylist` entry still refuses it.
- **Given** an `oracle.denylist` entry for `anthropic/claude-haiku-4-5`, **when** abcd would launch a role on a runner at a class whose route is `anthropic/haiku` in any spelling (`anthropic/Haiku`, `anthropic/haiku[1m]`), or at `anthropic/default`, `anthropic/best` or `anthropic/opusplan`, **then** the launch is refused before it starts, naming the entry, the class and `models.classes` as where to set a full id the entry does not match, and a drive's precondition names the same remedy, while a class at `anthropic/opus` still launches; any entry whose provider is `anthropic`, and any entry with no provider part whose model is of no family the binary knows, refuses the line-less aliases.

Step 2, the repository floor:

- **Given** `"review": {"floor": "refuse"}` in a repository's `.abcd/config.json` and a machine class map that cannot meet the floor, **when** a run starts, **then** it is refused at the `review` stage with nothing written, naming `review.floor` and the file that set it, `models.classes` in `~/.abcd.noindex/config.json`, and the classes that collided with their model.
- **Given** `review.floor` of `refuse` in either layer and a review list naming `small`, **when** the review set resolves, **then** it is refused naming both keys and their files.
- **Given** `refuse` in the machine's file and `warn` in the repository's, **when** the floor is read, **then** it is `refuse`, and the same holds the other way round, since `refuse` from any layer that holds the key stands.
- **Given** `review.floor` set to anything but `warn` or `refuse`, **when** the configuration is read, **then** it is refused naming the key, the value, the file and the two accepted values.
- **Given** `review.floor` of `refuse` and a machine class map that meets it, **when** a run starts, **then** it starts with the same reviewers, models and efforts as with no floor set.

Step 3, the vendor table and the lookup:

- **Given** `"models": {"vendor": "anthropic", "classes": {"small": "anthropic/claude-sonnet-5-5"}}` in the machine's file, **when** the class map resolves, **then** `research`, `top` and `default` take Anthropic's aliases from the bundled table, `small` takes the machine's route, and each class names the layer that set it.
- **Given** `models.vendor` naming a vendor the table has no row for, **when** the configuration is read, **then** it is refused naming the vendors the table holds and saying to set every class in `models.classes` instead.
- **Given** `models.vendor` in a repository's `.abcd/config.json`, **when** the class map resolves, **then** it is skipped with one line naming the machine's file, as `models.classes` is.
- **Given** `abcd ahoy models` with no flag, **when** it runs, **then** it prints the vendor, each class's route and the layer that set it, and the model the latest run record reports for each class, and opens no network connection.
- **Given** `abcd ahoy models --check` and a machine provider block for `api.anthropic.com` with a key, **when** the vendor's list has a newer active model of a class's line than the one last reported for that class, **then** that class is named with both models and the list it was read from, nothing is written, and a fake of the list API sees the key on its one request while a redirect to another host is not followed.
- **Given** `abcd ahoy models --check` and a class whose alias's line has no active model in the vendor's list, **when** it runs, **then** that class is named as no longer resolving, with the line.
- **Given** `abcd ahoy models --check` and a class no run has recorded a model for, **when** it runs, **then** the class is named as unchecked with the newest active model of its line.
- **Given** `abcd ahoy models --check` and no provider block for the vendor's own API, **when** it runs, **then** it says it cannot check without one, names `abcd ahoy connect`, and asks for no key.

## Open Questions

- resolved: How the fallback is bounded and what an in-flight run keeps. Settled on 2026-12-09 by dcn-2612092139074540.
- resolved: What the bundled classes name and how an alias reaches each runner. Settled on 2026-12-09 by dcn-2612092139092397.
- resolved: How a denylist entry for a full id still holds once the bundled classes are aliases (checked before launch, by the alias's line). Settled on 2026-12-09 by dcn-2612092139106219.
- resolved: The floor key's name, values, layers, check point and refusal, and why the repository layer may set it. Settled on 2026-12-09 by dcn-2612092139255462.
- resolved: Which vendors the first table holds and how the machine names one. Settled on 2026-12-09 by dcn-2612092139262664.
- resolved: The freshness lookup's verb, source and key. Settled on 2026-12-09 by dcn-2612092139278558.

## Decisions

- dcn-2612092117512052: a repository may state a floor for its code reviewers, never their models (the person's ruling).
- dcn-2612092117521242: one alias table per vendor and an optional freshness lookup; revises decision 9 of itd-2611101419006280 (the person's ruling).
- dcn-2612092130585221: three deliveries, in order, all built by this account (the person's approval).
- dcn-2612092139074540: `small` is never a fallback target; the review set stores its floor; state version 34.
- dcn-2612092139092397: bundled Anthropic aliases; an alias launches only in a harness, and on a drive whatever a provider block lists; a resumed drive keeps the retired bundled ids (dcn-2612092233528334).
- dcn-2612092139106219: before launch, a full-id denylist entry refuses the alias of its line.
- dcn-2612092139255462: `review.floor`, `warn` or `refuse`, a restriction from any layer; one predicate for the warning and the refusal.
- dcn-2612092139262664: the first table holds Anthropic alone; `models.vendor` is the machine's.
- dcn-2612092139278558: `abcd ahoy models`, and `--check` as the explicit network ask.
- dcn-2612092143446360: impact breaking.
- dcn-2612092233426169: the family reader and the alias list live in the leaf package `internal/core/modelname`, so `runner` can read them.
- dcn-2612092233526825: the floor line reaches a drain's stderr and a drive's consent screen, and a role's own list is counted.
- dcn-2612092233528334: a resumed drive is admitted the four retired bundled ids from a compiled-in list, never its stored routes; revises dcn-2612092139092397.
- dcn-2612092234187482: the line-less aliases fail closed under any Anthropic denylist entry; the host hand-out's denylist gap is deferred to iss-2612092234042672; revises dcn-2612092139106219.
- dcn-2612092234187215: `--check` lists through the guarded client, the key in the block kind's one header; the remap advice names where it reaches.
- dcn-2612092314085883: every hand-out walks with the floor; the floor decides only the stored-state check (either walk without a floor, the floored walk alone with one); revises dcn-2612092139074540.
- dcn-2612092314175405: the retired bundled ids are seeded through `loop.ClassRoutes` at every drive start, a re-executed one included; revises dcn-2612092233528334.
- dcn-2612092314186032: the shipped small-class skip lands first, and this branch carries no copy of its issue record; step 1 needs it on the default branch.
- dcn-2612092314314830: an alias is read after the denylist matcher's normalising; its refusal off the harness sits in `admitModelFor`; `deniedFor` follows it; any `anthropic` entry holds a line-less alias; revises dcn-2612092139092397 and dcn-2612092234187482.
- dcn-2612092314319551: a reviewer asked at a versionless alias keeps the versioned model of its line its return names.
- dcn-2612092314326697: the live check runs outside a drive lane with a credential and a skip is not a pass; the list API's header and fields are checked by hand before step 3.
- dcn-2612100007141332: the intent and the two issues it does not deliver name each other in no typed link, so the intent can ship and a drain can take the issues; the tier-word issue's vendor rows wait on step 3's table by its remedy.
- dcn-2612100007241913: haikufix-1209's test of a reviewer stored at small drops the stored floor in its edit, so it keeps guarding a migrated floor-less run after step 1.
- dcn-2612100007243389: the default branch is merged into this branch once haikufix-1209 lands, not rebased onto; revises dcn-2612092314186032.
- dcn-2612100007250779: a retired bundled id is seeded only for a class the machine's file does not override; revises dcn-2612092314175405 and dcn-2612092233528334.
- dcn-2612100007336166: invariant 31's dearer-class bound covers `review.floor` and this intent's keys; `oracle.denylist` may exclude a class so the walk takes a dearer one of the machine's map.
- dcn-2612100007346683: the security review's five build conditions are clauses of the step text: one normaliser, the no-provider entry, a quoted and bounded floor value, the list block's match and pinned address, and the by-hand header off the command line.
- dcn-2612100047053716: a retired bundled id is seeded only for a class whose route is still the bundled Anthropic alias for it, never on its map layer alone, and the review set's hand-off to `ClassMapRead` is the same list; revises dcn-2612100007250779.
- dcn-2612100047172465: the link to the small-class issue haikufix-1209 resolves is restored by a commit of its own after the merge, never inside the merge commit; revises dcn-2612100007243389.
- dcn-2612100047187243: the host hand-out issue's alias-line half waits on step 1, and a tier-word fix landing before step 3 files the rows as their own issue and repoints this intent's lines to it.
- dcn-2612100047201809: the round-4 security review's build conditions: an unwalled alias launch the block does not list stays refused, the floor value prints as the judge refusal prints its value, and `loop.ReadRecord`'s clause has a test.
- dcn-2612092117521242 is delivered in part: the table ships with Anthropic's row alone (dcn-2612092139262664), and iss-2612092138550090 completes it with OpenAI's and Gemini's, or the issue its tier-word fix files for the rows if that fix lands before step 3.
- dcn-2612181519325688: takes up the public ideate verdict model-class-mapping (18 Dec): the table is suggestions bundled per release and refreshed only by an update, the person's map always wins, and `--check` stays the person's request. The Anthropic row keeps its harness aliases; every other vendor's row pins a fixed model id with its review date and source, and uses the class words of dcn-2612162156442887 once they are renamed.
- The repository floor restricts and never selects: which model each class runs, and how hard it works, stay the machine's to say. The trust rule is the restriction class of adr-2611011332427073 (proposed), stated as brief invariant 31, which binds and which nothing enforces for `review.floor` until step 2 ships.

## What's Out of Scope

- OpenAI and Gemini rows in the vendor table, waiting on iss-2612092138550090 or the issue its tier-word fix files for them.
- A lookup that runs by itself, on a schedule or at a session's start (adr-38).
- Resolving an alias to a full id inside abcd for an API or opencode route.
- A floor on the judge, which no calibrated agent runs yet, or on any role but the two code-review roles.
- Holding a reviewer the loop hands to the host session's agent tool to `oracle.denylist`, for a full id or an alias (iss-2612092234042672, dcn-2612092234187482).
- A native `anthropic` provider kind with its own key header (adr-2612081302311943).

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| Reviews never fall to small; a vendor's aliases; the repository floor; the freshness lookup | capability | this intent |
| A repository never picks which model, effort or route a class runs, and may only restrict | trust rule | adr-2611011332427073 (restriction class), and brief invariant 31 |
| The vendor table's shape, the state's floor field, where the floor is checked | plumbing | the brief's configuration page at the spec's steps |
| OpenAI and Gemini rows; tier words in the model comparison | later capability | iss-2612092138550090 (the rows move to the issue its fix files, if that fix lands before step 3) |

Verdict: SPLIT: the trust rule and the later vendors go to their homes, and the four capability parts stay one intent because the person ruled them three ordered deliveries of one plan (dcn-2612092130585221). Graded in the decomposition-calibration note.

## Typed Links

- builds_on: itd-2611101419006280 (the class map and its four classes).
- revises (by the person's ruling dcn-2612092117521242; a partial reversal flagged for the person to confirm): decision 9 of itd-2611101419006280, whose reason (bundled names go stale unseen) the aliases and the lookup now answer; it still holds for vendors with no tested row.
- refined by itd-2612230820598786: it renames the four classes, which the criteria here then read with, and records an effort beside each model of the table.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
