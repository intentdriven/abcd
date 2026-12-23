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

> A person who installs abcd gets a suggested model and a suggested effort for every kind of work, in words that say what the work needs. The four model classes are called hardest, strong, everyday and light. For each class abcd's suggestion names a model and how hard it should think, and where a model has no effort setting the suggestion says so, passes nothing, and the run's record says the model takes none. The reviews come with their own suggestion: code review runs on the strong class at high effort, and security reviews and plan reviews run on the strong class at extra-high effort. That holds in every repository abcd manages, with nothing to configure. The person's own settings always win, for a class or for one kind of review, and abcd shows which model and effort each will run at and which file said so. A settings file that still uses an old class word is refused with the new word named.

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
already ruled (dcn-2612162156442887).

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
record showed a bundled review asked at a level other than its role's with no clamp
named (a clamp is a level lowered to one the model takes), if a record showed an
effort passed to a model the table holds as having none, or if any review were handed
out naming no class, model or effort.

## Scope Conditions

- The classes are the four that `models.classes` holds today, under new words and in the same order, strongest first: `hardest`, `strong`, `everyday`, `light`. Which class a builder or a judge takes does not change.
- The suggested table holds Anthropic's row alone. A person on another vendor sets each class in `models.classes`, and abcd's table does not know the effort levels of a model it does not list.
- This intent's rename lands before itd-2612092118041024, whose criteria then read with the new words. Until that intent lands, Anthropic's row pins model ids. When it lands, the row takes the vendor's aliases, as that intent says.
- A vendor's alias resolves only inside a harness, so abcd cannot know which model an alias names before it runs. The `haiku` alias means Haiku 4.5, which takes no effort, on Bedrock, Google Cloud and the other cloud providers.
- An effort reaches a model only where abcd launches a role through a runner that can pass it. A host session is asked for it. A reviewer a session starts by hand takes its agent file's effort, which abcd neither sees nor holds, and the harness's effort environment variable overrides that file.
- A higher effort spends more of the person's budget, and the classes of a subscription share one usage window.
- The walk that moves a reviewer off the model that wrote the lane does not change. It takes the next class in order and never `light`. A reviewer set at `strong` therefore moves to `everyday` before it wraps round to `hardest`.
- `review.reviewers` keeps governing the code and security reviews alone. This intent adds no key that moves a plan review to another class.

## SOTA

Read on 2026-12-23 from the vendor's own documentation.

- **Levels per model.** Fable 5.2, Opus 5.6, Sonnet 5.6 and Haiku 5.5 take all five levels. Opus 4.6 and Sonnet 4.6 take no `xhigh`. Haiku 4.5 is not on the list of models that take an effort ([effort](https://platform.claude.com/docs/en/build-with-claude/effort), [model config](https://code.claude.com/docs/en/model-config)).
- **The vendor's defaults.** On the API, Opus 5.6, Sonnet 5.6 and Haiku 5.5 default to `medium`, and the vendor suggests starting there. Fable 5.2 defaults to `high` on the API and `medium` in Claude Code ([effort](https://platform.claude.com/docs/en/build-with-claude/effort), [model config](https://code.claude.com/docs/en/model-config)). abcd's `high` and `xhigh` are the person's ruling. They are not the vendor's advice.
- **A level a model does not take.** Claude Code uses the highest level the model does take at or below the one set, so `xhigh` runs as `high` on Opus 4.6 ([model config](https://code.claude.com/docs/en/model-config)).
- **The `haiku` alias.** It means Haiku 5.5 on the Anthropic API, and Haiku 4.5 on Bedrock, Google Cloud, Microsoft Foundry and Claude Platform on AWS ([model config](https://code.claude.com/docs/en/model-config)).
- **Agent files.** Claude Code's agent files take an `effort` key, and an effort passed for one call overrides it. The `CLAUDE_CODE_EFFORT_LEVEL` environment variable overrides both ([subagents](https://code.claude.com/docs/en/sub-agents)).

Path: 2, a native table. abcd keeps its own table of each class's model and effort and
of the levels each model it knows takes, and passes a level in the harness's own
setting. abcd lowers a level itself, by the same rule as Claude Code, so that the run
record can name it. No dependency is added.

## Acceptance Criteria

The words:

- **Given** a release of abcd that holds this intent, **when** any surface shows a model class, or a person's file or a repository's `review.reviewers` or `review.judge` names one, **then** the classes are `hardest`, `strong`, `everyday` and `light`, strongest first, in place of `research`, `top`, `default` and `small` one for one.
- **Given** a person's file that names an old class word in `models.classes`, `models.effort`, `review.reviewers` or `review.judge`, or a repository's `review.reviewers` or `review.judge` that names one, **when** a run starts, **then** it is refused with nothing written, naming the file, the key and the new word, and the old word is never read as the new one.
- **Given** a file that names `middle`, `below` or `smallest`, words retired earlier, **when** it is read, **then** the refusal names `strong`, `everyday` or `light`, in that order. *(Proposed; unconfirmed.)*

The suggested table:

- **Given** no `models` configuration, **when** abcd reads its suggested table, **then** each class names a model and either an effort level or none, and `everyday` names Sonnet 5.6 at `high`.
- **Given** the same release, **when** the table is read, **then** Anthropic's row is `hardest` `anthropic/claude-fable-5-2` at `high`, `strong` `anthropic/claude-opus-5-6` at `high`, `everyday` `anthropic/claude-sonnet-5-6` at `high` and `light` `anthropic/claude-haiku-5-5` at `medium`, each with the date it was reviewed and its source. *(Proposed; unconfirmed.)*
- **Given** a class mapped to a model the table holds as having no effort setting, such as `anthropic/claude-haiku-4-5`, **when** abcd launches a role at it, **then** no effort is passed, each surface shows none beside the model, and the run record says the model takes none. *(Proposed; unconfirmed.)*
- **Given** a model that takes an effort, **when** abcd launches it through opencode or an API provider, **then** the record says the effort was not passed, and **when** through the claude runner, **then** the record says asked, not confirmed. Neither record reads as the record for a model that takes none. *(Proposed; unconfirmed.)*
- **Given** a level above what the model takes, such as `xhigh` for `anthropic/claude-opus-4-6`, **when** a role is launched or handed to the host, **then** it is asked at the highest level the model takes at or below it, here `high`, and the run record names both levels. *(Proposed; unconfirmed.)*
- **Given** a class mapped to a model the table does not know, **when** abcd launches a role at it through a runner that passes an effort, **then** the level is passed as asked and recorded as asked, not confirmed. *(Proposed; unconfirmed.)*

An effort per review role:

- **Given** no `models` and no `review` configuration in any layer, **when** a run resolves its reviews, **then** the code review is one reviewer at `strong` at `high`, the security review one reviewer at `strong` at `xhigh`, and each plan review is at `strong` at `xhigh`.
- **Given** an effort named at more than one place, **when** a review role's effort resolves, **then** the first of these that is set wins: the person's effort for the role, the person's effort for the class, the person's one effort for all classes, abcd's effort for the role, abcd's effort for the class. *(Proposed; unconfirmed.)*
- **Given** a person's file that sets one effort, `medium`, for all classes and none for a role, **when** `abcd build`, `abcd implement` or a drive's start shows the security review, **then** it shows `medium` and names the person's file. *(Proposed; unconfirmed.)*
- **Given** a repository's `.abcd/config.json` that sets an effort for a class or for a review role, **when** a run resolves its reviews, **then** the value is skipped with one line naming the person's file, and no effort changes. *(Proposed; unconfirmed.)*
- **Given** no effort in the person's file, **when** a security reviewer is moved to another class because its class's model wrote the lane, **then** it is still asked at `xhigh`, lowered only as far as the new model needs. *(Proposed; unconfirmed.)*

Plan reviews and the agent files:

- **Given** an auto-plan run, **when** it hands a plan review to a host session, **then** the `awaiting` payload names the class, the model and the effort or none, and **when** it launches one through a runner, **then** the request and the run record carry the same three. *(Proposed; unconfirmed.)*
- **Given** the shipped agent files, **when** abcd's checks read them, **then** `agents/ruthless-reviewer.md` names effort `high` and `agents/security-reviewer.md` names `xhigh`, each equal to abcd's effort for that code or security review. *(Proposed; unconfirmed.)*

abcd's own repository:

- **Given** abcd's own `.abcd/config.json`, **when** a run starts there with no effort and no class map in the person's file, **then** it names no old class word and no reviewer at `hardest`, and the first code reviewer and the first security reviewer are at `strong`. *(Proposed; unconfirmed.)*

## What's In Scope

Five steps, in order:

1. **The words.** The four classes are renamed, and an old word is refused naming the new word and the file.
2. **The table.** Anthropic's row gives each class a model, an effort or none, the date reviewed and the source. abcd knows which levels each model it lists takes, lowers a level a model does not take, and records none apart from not passed and from asked, not confirmed.
3. **An effort per review role, and the new defaults.** The bundled review set moves to `strong`, one reviewer per role. The person's file takes an effort for a review role, and a repository's effort is still skipped. A moved reviewer keeps its role's effort.
4. **Plan reviews and the agent files.** A plan review asks for a class, a model and an effort, and the two reviewer agent files carry the matching effort.
5. **The pages.** `commands/build.md`, `commands/drain.md`, `commands/implement.md` and `commands/embark.md`, the brief's chapters, the generated CLI reference and abcd's own `.abcd/config.json` `review.reviewers`.

## What's Out of Scope

- A class and an effort for the builder, and for every role other than the three reviews, the judge's own effort included: itd-2612100728152309 step 2. The `everyday` row already suggests `high`, so the builder's suggestion is right when that lands.
- The setup questions about the map, and the check of which models a person can reach: itd-2612161516090811.
- Rows for other vendors: iss-2612092138550090 and dcn-2612181519325688.
- Judgement kinds, the `default` pointer and the `host` value, and class words in a role definition: itd-2612161234177016.

## Decisions

- The class words are `hardest`, `strong`, `everyday` and `light` (dcn-2612162156442887).
- abcd keeps no backward compatibility before v1.0, so an old word is refused and never read as an alias (dcn-2612161456320921).
- The table is bundled with each release, holds suggestions, and the person's map always wins (dcn-2612181519325688).
- The bundled review set moves from `research` to `strong`. This replaces the class in decision 4 of itd-2611101419006280 and in iss-2612021707229946. One reviewer per role stands.
- The efforts, the rename and the class of the two reviewers, `strong` and not `hardest`, are one decision, dcn-2612230825310173, which supersedes only the part of dcn-2612162156442887 that put the two reviewers at class `hardest`.

## Open Questions

1. **A run already in flight.** abcd may be updated under a run whose stored state holds the old words. One defensible answer is to migrate the state on read by its schema version, as the last rename did (itd-2611101419006280): each stored word takes its new word, and each reviewer keeps its model and effort. The other is to refuse the state, naming the old words and how to start the run again, since abcd keeps no backward compatibility before v1.0.

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| New class words, a suggested model and effort for each class, an effort for each review role, plan reviews that name what they ask for | capability | this intent |
| A repository never sets an effort or a model for a class | trust rule | brief invariant 31 and adr-2612100728170293, both existing |
| The table's shape, the key for a role's effort, the record's words for none | plumbing | the brief's configuration chapter, at planning |
| A class and effort for the builder and other roles | later capability | itd-2612100728152309 |
| The setup questions and the reach check | later capability | itd-2612161516090811 |
| Rows for other vendors | later capability | iss-2612092138550090 |

Verdict: FILE-AS-IS. The technical facilitator routed the parts on auto; a person has not confirmed the routing. Graded in the decomposition-calibration note.

## Typed Links

- builds on itd-2611101419006280: the four classes, `models.effort` and the run record's effort.
- builds on itd-2610240922461281: the review set.
- refines itd-2612161234177016: takes from it the rename of the class words, and puts its two reviewers at `strong`.
- refines itd-2612092118041024: its table gains an effort, and its criteria read with the new words.
- reverses (ruled by the person on 23 December 2026) the class of the bundled review set in decision 4 of itd-2611101419006280 and in iss-2612021707229946.
- related to itd-2612161516090811 (setup shows the suggested table), itd-2612100728152309 (a class per role) and itd-2612131636505927 (reviews stay a step above the build), whose open question 2 on the bundled review set the ruling bears on.
- adr-2612100728170293 and adr-2611011332427073: only the person's own settings may raise what is spent, so a repository sets no effort.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
