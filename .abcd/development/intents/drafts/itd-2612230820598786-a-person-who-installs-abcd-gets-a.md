---
id: itd-2612230820598786
slug: a-person-who-installs-abcd-gets-a
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2611101419006280, itd-2610240922461281]
related_intents: [itd-2612092118041024, itd-2612161234177016, itd-2612161516090811, itd-2612100728152309, itd-2612131636505927]
related_adrs: [adr-2612100728170293, adr-2611011332427073]
related_issues: [iss-2612021707229946]
severity: minor
impact: breaking
origin: researcher-authored
production_mode: hand-written
---

# abcd suggests a model and an effort for each class and each review

## Press Release

> A person who installs abcd gets a suggested model and a suggested effort for every model class and every review, in words that say what the work needs. The four classes are called hardest, strong, everyday and light. For each class abcd's suggestion names a model and how hard it should think, and where a model has no effort setting abcd passes none and the run's record says the model takes none. With nothing configured, code review runs on the strong class at high effort, and security reviews and plan reviews run on the strong class at extra-high effort. Builders use Sonnet 5.6 at high effort; this table does not set the builder. The person's own settings always win, for a class or for one kind of review, and abcd shows which model and effort each will run at and which file said so. A settings file that still uses an old class word is refused with the new word named.

## Why This Matters

A **model class** is a name for how strong a model a piece of work needs, and each
class holds one model. **Effort** is a setting that some models take, which says how
hard the model works on a task: `low`, `medium`, `high`, `xhigh` or `max`. A
**review role** is one of the three reviews abcd hands out: code review, security
review and plan review. The **suggested table** is the table abcd ships that says
which model each class holds.

On 23 December 2026 the person ruled, for abcd's bundled defaults and every
repository abcd manages, that the code reviewer runs on Opus 5.6 at high effort,
that security reviews and plan reviews run on Opus 5.6 at `xhigh`, and that
builders run on Sonnet 5.6 at high. They then asked that the suggested table also
record an effort, noting that some models may not offer one, that this be written
down before any code, and that it be combined with the rename of the model classes
already ruled (dcn-2612162156442887). The technical facilitator, on auto, reads
the ruled reviewer model as the class `strong`, which holds it
(dcn-2612230825310173).

What abcd does today differs on each point:

- The suggested table names a model for each class and no effort. Every class runs
  at `high`, set by one constant.
- The bundled ids are out of date: `claude-fable-5`, `claude-opus-5-5`,
  `claude-sonnet-5-5` and `claude-haiku-4-5`.
- `models.effort` is keyed by class, and every role on a class copies its class's
  entry. A security review cannot run at a different effort from a code review on
  the same class.
- The bundled review set is one reviewer at `research`, the strongest class.
- The auto-plan lane hands out two plan reviews that name no class, model or effort.
- Nothing says that a model has no effort setting.

One intent covers the efforts and the rename, because both change one table and one
reading of it, and a person's file then breaks once rather than twice.

## Mechanism

We expect a run with nothing configured to review at the class and effort ruled, and
each run record to say what happened to the effort, because the code and security
reviews already take their class, model and effort from one resolution at the run's
start, which the run's state stores, and the plan reviews can take theirs from the
same place. This would be shown wrong if, with no effort in the person's file, a run
record showed a bundled review asked at a level other than its role's with no
lowering named (a level is lowered when the model does not take it), if a record
showed an effort passed to a model the table holds as having none, or if any review
were handed out naming no class, model or effort.

## Scope Conditions

- The classes are the four that `models.classes` holds today, under new words and in the same order, strongest first: `hardest`, `strong`, `everyday`, `light`. Which class a builder takes does not change.
- The bundled judge stays at `strong` under its new word and waits for calibration as today. It then shares the bundled reviewers' class.
- The suggested table holds Anthropic's row alone. A person on another vendor sets each class in `models.classes`.
- This intent's rename lands before itd-2612092118041024, whose criteria then read with the new words. Until that intent lands, Anthropic's row pins model ids. When it lands, the row takes the vendor's aliases, as that intent says.
- A vendor's alias resolves only inside a harness, so abcd cannot know which model an alias names before it runs.
- An effort reaches a model only where abcd launches a role through a runner that can pass it, or asks a host session for it. A reviewer a session starts by hand gets no payload from abcd, so abcd neither sees nor holds its effort. A harness setting can also override a level abcd passed or asked for.
- A higher effort spends more of the person's budget, and the classes of a subscription may share one usage window.
- A repository that uses the new words cannot be read by an earlier abcd, which refuses them.
- A repository that names a class for code or security review can still buy that class's effort, as brief invariant 31 allows. It never names an effort.
- A plan review may run on the model that wrote the draft, and the run record says so.
- Which class a reviewer moves to when the `strong` model wrote the lane is open (Open Questions). This intent sets no direction until it is answered.
- `review.reviewers` keeps governing the code and security reviews alone.

## SOTA

Vendor facts, read on 2026-12-23 from the vendor's own documentation:

- **Levels per model.** Fable 5.2, Opus 5.6, Sonnet 5.6 and Haiku 5.5 take all five levels. Opus 4.6 and Sonnet 4.6 take no `xhigh`. Haiku 4.5 is not on the list of models that take an effort ([effort](https://platform.claude.com/docs/en/build-with-claude/effort), [model config](https://code.claude.com/docs/en/model-config)).
- **The vendor's defaults.** On the API, Opus 5.6, Sonnet 5.6 and Haiku 5.5 default to `medium`, and the vendor suggests starting there. Fable 5.2 defaults to `high` on the API and `medium` in Claude Code ([effort](https://platform.claude.com/docs/en/build-with-claude/effort), [model config](https://code.claude.com/docs/en/model-config)). abcd's `high` and `xhigh` are the person's ruling. They are not the vendor's advice.
- **A level a model does not take.** Claude Code uses the highest level the model does take at or below the one set, so `xhigh` runs as `high` on Opus 4.6 ([model config](https://code.claude.com/docs/en/model-config)).
- **The `haiku` alias.** It means Haiku 5.5 on the Anthropic API, and Haiku 4.5 on Bedrock, Google Cloud, Microsoft Foundry and Claude Platform on AWS ([model config](https://code.claude.com/docs/en/model-config)).
- **Effort at a call.** A sub-agent's effort can be passed for one call, and the `CLAUDE_CODE_EFFORT_LEVEL` environment variable overrides it ([subagents](https://code.claude.com/docs/en/sub-agents)). abcd's agent files name no effort word (prn-roles-name-a-need-not-a-vendor), so the level travels in the payload.

Alternatives, with the date each was read:

| Alternative | What it does about class and effort | Maturity |
| --- | --- | --- |
| [Aider](https://aider.chat/docs/config/adv-model-settings.html) | names a weak and an editor model beside the main one; effort is a setting per model | mature (2026-11-10) |
| [opencode](https://opencode.ai/docs/models/) | a model per agent, with a variant suffix that selects the reasoning effort | mature, changing fast (2026-11-10) |
| [Claude Code](https://code.claude.com/docs/en/model-config) | vendor tier aliases the person can remap, and an effort saved per model | mature (2026-12-23) |
| [Codex CLI](https://learn.chatgpt.com/docs/config-file/config-reference) | a reasoning-effort key and a separate review model in the person's file | mature (2026-11-10) |
| [LiteLLM](https://docs.litellm.ai/docs/routing) | an alias table from a model name to a real route | mature (2026-11-10) |

Path: 2, a native table. abcd already holds one table of the levels each route and
model family takes, `internal/core/runner/thinking.go` (dcn-2612161829346000). This
intent extends it and adds no second one: rows for `claude-opus-5-6` and
`claude-sonnet-5-6`, which its Claude patterns do not match today, a row that says
`claude-haiku-4-5` takes none, and rows for the vendor's aliases. The suggested
table adds a model and an effort to each class. No dependency is added.

## Acceptance Criteria

The words:

- **Given** a release of abcd that holds this intent, **when** any surface shows a model class, **then** it uses `hardest`, `strong`, `everyday` or `light`, strongest first, in place of `research`, `top`, `default` and `small` one for one.
- **Given** a person's file that names an old class word in `models.classes`, `models.effort`, `review.reviewers` or `review.judge`, **when** a run starts, **then** it is refused with nothing written, naming the file, the key and the new word.
- **Given** a repository's `review.reviewers` or `review.judge` that names an old class word, **when** a run starts, **then** it is refused with nothing written, naming the file, the key and the new word.
- **Given** a file that names `middle`, `below` or `smallest`, or a class map that sets `top` and not `research`, **when** it is refused, **then** the refusal maps by the older names: `top` to `hardest`, `middle` to `strong`, `below` to `everyday` and `smallest` to `light`. *(Proposed; unconfirmed.)*
- **Given** the record after the rename, **when** record-lint reads a live record that names an old class word as a class, **then** it is refused naming the new word. *(Proposed; unconfirmed.)*
- **Given** an update to a release that holds the rename, **when** abcd reports what changed, **then** it says that the class words, the default reviewers and the efforts changed, and names each configuration file that still holds an old word. *(Proposed; unconfirmed.)*

The suggested table:

- **Given** no `models` configuration, **when** abcd reads its suggested table, **then** each class names a model and either an effort level or none.
- **Given** no `models` configuration, **when** the table is read, **then** `everyday` names Sonnet 5.6 at `high`.
- **Given** the same release, **when** the table is read, **then** Anthropic's row is `hardest` `anthropic/claude-fable-5-2` at `high`, `strong` `anthropic/claude-opus-5-6` at `high`, `everyday` `anthropic/claude-sonnet-5-6` at `high` and `light` `anthropic/claude-haiku-5-5` at `medium`. *(Proposed; unconfirmed.)*
- **Given** any row of the table, **when** it is shown, **then** it carries the date it was reviewed and its source. *(Proposed; unconfirmed.)*
- **Given** a class that holds a model other than its row's, **when** abcd resolves the class's own effort, **then** it is `high`. *(Proposed; unconfirmed.)*
- **Given** a class mapped to a model the levels table holds as having no effort setting, such as `anthropic/claude-haiku-4-5`, **when** abcd launches a role at it, **then** no effort is passed. *(Proposed; unconfirmed.)*
- **Given** the same class, **when** a surface shows it, **then** it shows none beside the model. *(Proposed; unconfirmed.)*
- **Given** the same launch, **when** the run records it, **then** the stored value says the model takes none, and it is a value of its own, apart from not passed and from asked, not confirmed. *(Proposed; unconfirmed.)*
- **Given** a model that takes an effort, **when** abcd launches it through opencode, **then** the record says the effort was not passed. *(Proposed; unconfirmed.)*
- **Given** a model that takes an effort, **when** abcd launches it through the claude runner or asks a host for it, **then** the record says asked, not confirmed. *(Proposed; unconfirmed.)*
- **Given** a level above what the model takes, such as `xhigh` for `anthropic/claude-opus-4-6`, **when** a role is launched or handed to a host, **then** it is asked at the highest level the model takes at or below it, here `high`. *(Proposed; unconfirmed.)*
- **Given** a lowered level, **when** the run records it, **then** the record names both the level set and the level asked. *(Proposed; unconfirmed.)*
- **Given** a class mapped to a model the levels table has no row for, **when** abcd's own level applies, **then** no level is passed and the record says abcd knows no level for the model. *(Proposed; unconfirmed.)*
- **Given** the same class and a level the person's file names for it or for the role, **when** a run starts on a route that passes an effort, **then** it is refused before any launch, naming the file, the key and the model (dcn-2612161829346000). *(Proposed; unconfirmed.)*
- **Given** a class whose route is a vendor alias, **when** a role is launched at it, **then** abcd passes the level, except to an alias that can mean a model with no effort setting, such as `haiku`, which is passed none. *(Proposed; unconfirmed.)*

An effort per review role:

- **Given** no `models` and no `review` configuration in any layer, **when** a run resolves its reviews, **then** the code review is one reviewer at `strong` at `high`.
- **Given** the same, **when** a run resolves its reviews, **then** the security review is one reviewer at `strong` at `xhigh`.
- **Given** the same, **when** an auto-plan run resolves its plan reviews, **then** each is at `strong` at `xhigh`.
- **Given** any setting in any layer, **when** an auto-plan run resolves its plan reviews, **then** each is at class `strong`. *(Proposed; unconfirmed.)*
- **Given** an effort named at more than one place, **when** a review role's effort resolves, **then** the first of these that is set wins: the person's `review.effort` for the role, the person's `models.effort`, abcd's effort for the role, abcd's effort for the class. *(Proposed; unconfirmed.)*
- **Given** a person's file that sets `models.effort` to `medium` and no `review.effort`, **when** `abcd build`, `abcd implement` or a drive's start shows the security review, **then** it shows `medium` and names the person's file. *(Proposed; unconfirmed.)*
- **Given** a `models.effort` that holds a review below abcd's effort for its role, **when** a run starts, **then** one line names the role, both levels and the `review.effort` key that would raise it. *(Proposed; unconfirmed.)*
- **Given** a `review.effort` with a key other than `ruthless-reviewer`, `security-reviewer` or `plan-review`, or a value that is not a level, **when** the person's file is read, **then** the run is refused before anything is written, naming the key and what is accepted. *(Proposed; unconfirmed.)*
- **Given** a repository's `.abcd/config.json` that sets `models.effort` or `review.effort`, **when** a run resolves its reviews, **then** the value is skipped with one line naming the person's file. *(Proposed; unconfirmed.)*
- **Given** a reviewer moved to another class, **when** its effort resolves again, **then** the first of these that is set wins: the person's effort for the role, the person's effort for the new class, abcd's effort for the role; and it is lowered to what the new model takes. *(Proposed; unconfirmed.)*
- **Given** a run start, **when** its state is written under a raised state version, **then** it stores for each review role, at each of the four classes, the effort asked and the level after lowering, or none. *(Proposed; unconfirmed.)*
- **Given** a resumed run or a moved reviewer, **when** its effort is needed, **then** it is read from the state and never worked out again from the table. *(Proposed; unconfirmed.)*

Plan reviews and hand-offs:

- **Given** any review handed to a host session, a plan review included, **when** abcd writes the `awaiting` payload, **then** it names the class, the model and the effort or none. *(Proposed; unconfirmed.)*
- **Given** the same hand-off, **when** abcd writes the sentence that says what to do next, **then** it asks for the effort by name. *(Proposed; unconfirmed.)*
- **Given** an await for a plan review, **when** the state is read, **then** a class named without a reviewer index is accepted. *(Proposed; unconfirmed.)*
- **Given** a plan review whose class holds the model that wrote the draft, **when** it runs, **then** the run record says the two are the same model. *(Proposed; unconfirmed.)*

A run in flight and a drive:

- **Given** a run state written before the rename, **when** a newer abcd reads it, **then** each stored class word takes its new word by the state's version, and each reviewer keeps its model and effort. *(Proposed; unconfirmed.)*
- **Given** such a state whose reviewers were moved by the walk as it was, **when** it is read, **then** that walk checks it, and no reviewer is handed out by it. *(Proposed; unconfirmed.)*
- **Given** a drive that carries its review set into a release that holds the rename, **when** the new process reads the set, **then** it is migrated and not refused. *(Proposed; unconfirmed.)*
- **Given** the same drive, **when** only the class words differ, **then** it reports no change to the review set. *(Proposed; unconfirmed.)*
- **Given** a running drive and a person's file that names an old word, **when** the drive rehearses a release that holds the rename, **then** the rehearsal resolves the file and the drive does not take that release, saying why. *(Proposed; unconfirmed.)*

abcd's own repository:

- **Given** abcd's own `.abcd/config.json` after the rename, **when** it is read, **then** it holds no `review.reviewers` key. *(Proposed; unconfirmed.)*
- **Given** that repository and nothing in the person's file, **when** a run starts, **then** it runs one code reviewer and one security reviewer, each at `strong`. *(Proposed; unconfirmed.)*

## What's In Scope

Four steps, in order. Each carries the pages that describe what it changes.

1. **The words and the class of review.** The four classes are renamed, and an old word is refused naming the new word and the file. A run state and a drive's carried review set are migrated, and a drive's rehearsal resolves the person's file. The bundled review set moves to `strong`, one reviewer per role, and abcd's own `.abcd/config.json` loses its `review.reviewers` key. The step adds the after-update action, which says that the class words, the default reviewers and the efforts changed, and rewrites the v0.17 action in `internal/core/afterupdate/act.go`, whose names are then wrong. record-lint bans the old words. The step carries the pages that name the words (`commands/build.md`, `commands/drain.md`, `commands/implement.md` and the brief's chapters), the generated CLI reference, and the rewording of these open records: itd-2612092118041024 and its spec, itd-2612100728152309, itd-2610100704270254, itd-2611150636483483, itd-2612131636505927, itd-2612161516090811 and the spec spc-2610301925429250.
2. **The table.** Anthropic's row gives each class a model, an effort or none, the date reviewed and the source. The levels table gains its rows, a level a model does not take is lowered, and none is stored apart from not passed and from asked, not confirmed.
3. **An effort per review role.** The person's `review.effort`, the order of precedence, the efforts stored in the run's state, a moved reviewer's effort and the line about a lower general effort. A repository's effort is still skipped. This step extends brief invariant 31 and adr-2612100728170293 to the role key.
4. **Plan reviews.** A plan review asks for a class, a model and an effort, the hand-off asks for the effort by name, and the state accepts an await with no reviewer index.

## What's Out of Scope

- A class and an effort for the builder, and for every role other than the three reviews, the judge's own effort included: itd-2612100728152309 step 2. The `everyday` row already suggests `high`, so the builder's suggestion is right when that lands.
- An effort word in an agent file. prn-roles-name-a-need-not-a-vendor and criterion 4 of itd-2612161234177016 keep vendor and effort words out of a role definition.
- A plan review through a runner or an API provider. Neither route exists.
- The setup questions about the map, and the check of which models a person can reach: itd-2612161516090811.
- Rows for other vendors: iss-2612092138550090 and dcn-2612181519325688.
- Judgement kinds, the `default` pointer and the `host` value, and class words in a role definition: itd-2612161234177016.

## Decisions

- The class words are `hardest`, `strong`, `everyday` and `light` (dcn-2612162156442887).
- abcd keeps no backward compatibility before v1.0, so an old word in a person's file is refused and never read as an alias (dcn-2612161456320921).
- The table is bundled with each release, holds suggestions, and the person's map always wins (dcn-2612181519325688).
- One table holds the levels each route and model family takes (dcn-2612161829346000).
- The person's ruling, the class mapping, the five rulings on auto and everything they displace are in dcn-2612230825310173. A ruling of 19 December that no work uses Fable stands (dcn-2612191627585429).

## Open Questions

1. **Where a reviewer goes when the `strong` model wrote the lane.** This is the person's, since a reviewer's class is theirs. A model other than the writer's reviews every change, so the reviewer moves. The default builder is `everyday`, so this touches only lanes the `strong` model wrote. The ruling of 13 December (dcn-2612131637299397) says reviews run on the two strongest classes, now `hardest` and `strong`, so that a review is a step above the build, and leaves open what the `strong` seat does when the `strong` model built (itd-2612131636505927, open question 6). Today the walk takes the next class in order and never `light`, so the reviewer goes to `everyday`.
   - **To `hardest`.** Gain: the review stays a step above the build. Cost: it spends the strongest model, which runs out first, and the suggested model there is a Fable one, which the ruling of 19 December set aside, so the person would map another.
   - **To `everyday`.** Gain: nothing changes from today, it costs less and the strongest class is left for other work. Cost: the reviewer is a step below the model that wrote the lane, and a reviewer no stronger than the builder tends to miss what the builder missed.

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| New class words, a suggested model and effort for each class, an effort for each review role, plan reviews that name what they ask for | capability | this intent |
| A repository never sets an effort or a model for a class | trust rule | brief invariant 31 and adr-2612100728170293, both extended to the role key |
| The table's shape, the key for a role's effort, the record's words for none | plumbing | the brief's configuration chapter, at planning |
| The after-update action and the ban on old words | plumbing | step 1 |
| A class and effort for the builder and other roles | later capability | itd-2612100728152309 |
| The setup questions and the reach check | later capability | itd-2612161516090811 |
| Rows for other vendors | later capability | iss-2612092138550090 |

Verdict: FILE-AS-IS. The technical facilitator routed the parts on auto; a person has not confirmed the routing. The decomposition-calibration note holds the entry, which is not graded yet.

## Typed Links

- builds on itd-2611101419006280: the four classes, `models.effort` and the run record's effort.
- builds on itd-2610240922461281: the review set.
- refines itd-2612161234177016: takes from it the rename of the class words, and puts its two reviewers at `strong`.
- refines itd-2612092118041024: its table gains an effort, and its criteria read with the new words.
- reverses (ruled by the person on 23 December 2026), for the bundled reviewers alone, the class of decision 4 of itd-2611101419006280 and of iss-2612021707229946, and the class and effort of dcn-2612131637299397 and of dcn-2612181440277656.
- related to dcn-2612191627585429 (no work uses Fable), whose model versions the ruling replaces for the bundled defaults.
- related to itd-2612161516090811 (setup shows the suggested table), whose rows may use aliases for Anthropic; itd-2612100728152309 (a class per role); and itd-2612131636505927 (reviews stay a step above the build), whose open question 2 on the bundled review set the ruling answers and whose open question 6 is the question above.
- adr-2612100728170293 and adr-2611011332427073: only the person's own settings may raise what is spent, so a repository sets no effort.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
