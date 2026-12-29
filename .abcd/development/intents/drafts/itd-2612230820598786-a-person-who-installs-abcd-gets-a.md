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

> A person who installs abcd gets a suggested model and a suggested effort for every model class and every review, in words that say what the work needs. The four classes are called hardest, strong, everyday and light. With nothing configured, code review runs on the strong class at high effort, and security reviews and plan reviews run on the strong class at extra-high effort, which abcd asks at that class alone. A code or security review never runs on the model that wrote the change, so there it runs on another class. The person rules that builders run on Sonnet 5.6 at high effort; a session has to name it, and this table does not set the builder. The person's own settings win, for a class or for one kind of review. A repository never sets an effort. abcd shows which model and effort each will run at and which file said so. A settings file that still uses an old class word is refused with the new word named.

## Why This Matters

A **model class** is a name for how strong a model a piece of work needs, and each
class holds one model. **Effort** is a setting some models take, which says how hard
the model works: `low`, `medium`, `high`, `xhigh` or `max`. A **review role** is one
of code review, security review and plan review. The **suggested table** is the table
abcd ships of each class's model. The **levels table** is abcd's list of the efforts
each model takes. A **repository** here means its `.abcd/config.json`.

On 23 December 2026 the person ruled which model and effort build and review, for
abcd and every repository it manages (dcn-2612230812482298), asked that the suggested
table record an effort, noting that some models may offer none, and that this be
written down before any code and combined with the ruled class rename
(dcn-2612162156442887).

What abcd does today:

- The suggested table names a model for each class and no effort. Every class runs at
  `high`, set by one constant.
- The bundled ids are out of date: `claude-fable-5`, `claude-opus-5-5`,
  `claude-sonnet-5-5` and `claude-haiku-4-5`.
- `models.effort` is keyed by class, so a security review cannot run at a different
  effort from a code review on the same class.
- The bundled reviewer is at `research`, the strongest class.
- The auto-plan lane hands out two plan reviews that name no class, model or effort.
- Nothing says that a model takes no effort.

One intent covers the efforts and the rename, because both change one table and one
reading of it, and a person's file then breaks once.

## Mechanism

We expect a run with nothing configured to review at the class and effort ruled, and
each run record to say what happened to the effort, because the code and security
reviews already take their class, model and effort from one resolution at the run's
start, which the run's state stores, and the plan reviews can take theirs from the
same place. This would be shown wrong if a run record showed a review asked at a level
these criteria do not give it with no reason named, a level passed to a model the
levels table holds as taking none, or a review handed out naming no class, model or
effort.

## Scope Conditions

- The classes are the four `models.classes` holds, strongest first. Today's words are `research`, `top`, `default` and `small`; step 4 renames them `hardest`, `strong`, `everyday` and `light`.
- Steps 1 to 3 use today's words, only add, and refuse nothing a person has in a file today. Each can be released without the later ones.
- Until step 4 the bundled reviewers stay at the strongest class.
- Which class a builder takes does not change. The bundled judge keeps its class and waits for calibration; from step 4 it shares the bundled reviewers' class.
- The suggested table holds Anthropic's row alone. Until itd-2612092118041024 lands, the row pins model ids.
- A vendor alias resolves only inside a harness, so abcd cannot know which model it names.
- An effort reaches a model only where abcd launches a role through a runner that passes it, or asks a host session for it. A reviewer started by hand gets nothing from abcd. A harness setting can override a level abcd passed or asked for.
- A higher effort spends more of the person's budget, and a subscription's classes may share one usage window.
- A repository that uses the new words cannot be read by an earlier abcd.
- abcd's `xhigh`, for the security review and plan reviews, holds at class `top` (`strong` after step 4) alone. So until step 4 an unconfigured security review stays at `research` at `high`, and abcd's own repository, once it names `top` as ruled (dcn-2612230812482298), is asked at `xhigh` from step 2 where the person sets no effort. *(Note, 2026-12-25: this repository is to name `research` alone, not `top` (dcn-2612251011320627). While it does, a security reviewer that stays at `research` is not asked at `xhigh`. Plan reviews do not follow. Step 3 holds them at class `top` whatever `review.reviewers` names, and abcd would ask `xhigh` there unless the person sets an effort, while that record rules `high`. Step 3 is not built. Whoever builds it has to settle this clash with the ruling first.)*
- A repository never sets an effort.
- Step 2 is released with or after the part of step 2 of itd-2612100728152309 that reads `review.reviewers` through brief invariant 33: which class a repository may name is that rule's, and an effort follows the class.
- A plan review's hand-off asks for a model that did not write the draft, where the person has one. abcd records no writer.
- `review.reviewers` governs the code and security reviews alone.

## SOTA

From the vendor's documentation, read on 2026-12-23:

- **Levels per model.** Claude Code's page gives all five levels to Fable models, "Opus 4.7 and later, Sonnet 5 and later, and Haiku 5.5", and all but `xhigh` to Opus 4.6 and Sonnet 4.6. It says models it does not list take no effort ([model config](https://code.claude.com/docs/en/model-config)).
- **A level a model does not take.** Claude Code falls back to the highest level the model takes at or below the one set, and lists `--effort` among the ways to set one ([model config](https://code.claude.com/docs/en/model-config)). Nobody has watched this on a live model for abcd.
- **The vendor's defaults.** On the API, Opus 5.6, Sonnet 5.6 and Haiku 5.5 default to `medium`, and Fable 5.2 to `high` ([effort](https://platform.claude.com/docs/en/build-with-claude/effort)). abcd's `high` and `xhigh` are the person's ruling, not the vendor's advice.
- **Effort at a call.** A sub-agent's effort can be passed for one call, and `CLAUDE_CODE_EFFORT_LEVEL` overrides it ([subagents](https://code.claude.com/docs/en/sub-agents)). abcd's agent files name no effort word (prn-roles-name-a-need-not-a-vendor), so the level travels in the hand-off.

| Alternative | What it does about class and effort | Maturity (date read) |
| --- | --- | --- |
| [Aider](https://aider.chat/docs/config/adv-model-settings.html) | a weak and an editor model beside the main one; effort set per model | mature (2026-11-10) |
| [opencode](https://opencode.ai/docs/models/) | a model per agent, with a variant suffix for the reasoning effort | mature, changing fast (2026-11-10) |
| [Claude Code](https://code.claude.com/docs/en/model-config) | vendor tier aliases the person can remap, and an effort saved per model | mature (2026-12-23) |
| [Codex CLI](https://learn.chatgpt.com/docs/config-file/config-reference) | a reasoning-effort key and a separate review model | mature (2026-11-10) |
| [LiteLLM](https://docs.litellm.ai/docs/routing) | an alias table from a model name to a route | mature (2026-11-10) |

Path: 2, a native table with a seam. The levels table already exists,
`internal/core/runner/thinking.go` (dcn-2612161829346000), and this intent extends
it. The seam is its row, one per runner and model family, which a harness that
reports its own levels could later supply. No dependency is added.

## Acceptance Criteria

All are proposed by the technical facilitator and unconfirmed, apart from the
efforts and classes the person ruled.

### Every step

- **Given** a state written by any step here, **when** an abcd from before that step reads it, **then** it is refused as a newer abcd's state.

### Step 1: levels and an effort for each model

- **Given** no `models` configuration, **when** the table is read, **then** Anthropic's row is `research` `anthropic/claude-fable-5-2` at `high`, `top` `anthropic/claude-opus-5-6` at `high`, `default` `anthropic/claude-sonnet-5-6` at `high` and `small` `anthropic/claude-haiku-5-5` at `medium`.
- **Given** any row of the table, **when** it is shown, **then** it carries the date it was reviewed and its source.
- **Given** a class holding a model other than its row's and no `models.effort`, **when** the class's effort resolves, **then** it is `high`.
- **Given** a class holding a model the levels table says takes no effort, such as `anthropic/claude-haiku-4-5`, **when** a role is launched at it, **then** no level is passed.
- **Given** the same class, **when** a surface shows it, **then** it shows none beside the model.
- **Given** the same launch, **when** the run records it, **then** the record says the model takes none, a value apart from not passed and from asked, not confirmed.
- **Given** the same launch with a level set, the person's or abcd's, **when** the run records it, **then** the record names the level that was dropped.
- **Given** a level a known model does not take, such as `xhigh` for `anthropic/claude-opus-4-6`, **when** a role is launched or handed to a host, **then** it is asked at the highest level the model takes at or below it, here `high`.
- **Given** a lowered level, **when** the run records it, **then** it names the level set and the level asked.
- **Given** a class holding a model the levels table does not know, an alias included, **when** a role is launched at it through the claude runner, **then** the level set is passed, whether the person's or abcd's.
- **Given** the same launch, **when** the run records it, **then** the record says the model is not in the table.
- **Given** a role handed to a host session, **when** abcd chooses the level to ask, **then** it applies the claude runner's rows of the levels table.
- **Given** a role launched at a class through opencode, **when** the run records it, **then** it says the effort was not passed.
- **Given** a known model that takes an effort, **when** abcd asks the claude runner or a host for one, **then** the record says asked, not confirmed.
- **Given** a matrix cell set to a level on a model the levels table has no row for, an alias included, **when** the matrix is checked, **then** it is refused as today.

### Step 2: an effort for each role, stored with the run

- **Given** nothing configured, **when** a run resolves its reviews, **then** the code review is asked at `high`.
- **Given** nothing configured, **when** a run resolves its reviews before step 4, **then** the security review runs at `research` and is asked at `high`.
- **Given** a repository whose `review.reviewers` names `top`, and no effort set by the person, **when** a run resolves its reviews, **then** the security review is asked at `xhigh`.
- **Given** an effort named at more than one place, **when** a review role's effort resolves, **then** the first of these set wins: the person's `review.effort` for the role, the person's `models.effort` (its one level, or its entry for the class), abcd's `xhigh` for the security review and plan reviews (at class `top` alone), abcd's effort for the class.
- **Given** `models.effort` set to `medium` and no `review.effort`, **when** a run's start shows the security review, **then** it shows `medium` and names the person's file.
- **Given** a `models.effort` that holds a review below what abcd would ask there without it, **when** a run starts, **then** one line names the role, both levels and `review.effort`.
- **Given** a `review.effort` key other than `ruthless-reviewer`, `security-reviewer` or `plan-review`, or a value that is not a level, **when** a run starts, **then** it is refused with nothing written, naming the key and what is accepted.
- **Given** a repository that sets `models.effort` or `review.effort`, **when** a run resolves its reviews, **then** the value is skipped with one line naming the person's file.
- **Given** a person's `review.effort` of `low` for the security review and a repository that names its class, **when** its effort resolves, **then** it is `low`.
- **Given** a person's `review.effort` of `max` for the security review and a repository that names its class, **when** its effort resolves, **then** it is `max`.
- **Given** a reviewer moved to another class, **when** its effort resolves there, **then** the same order applies at the new class, so abcd's `xhigh` holds only where that class is `top`.
- **Given** a run start, **when** the state is written, **then** it stores for each review role, at each class, the level set and the level asked, or none.
- **Given** a resumed run whose files have since changed, **when** a reviewer is handed out, **then** its effort is the stored one.
- **Given** a stored state whose reviewer holds an effort other than the one stored for its role and class, **when** it is read, **then** it is refused.
- **Given** a state that step 2's version or a later one wrote without the stored role efforts, **when** it is read, **then** it is refused.
- **Given** a state from before step 2, or a carried set without role efforts, **when** it is read, **then** each role's effort at each class is filled from that class's stored effort, or none, before anything is saved or checked, and the state, saved and read again, is accepted.
- **Given** a drive and a `review.effort` raised or lowered between two of its runs, **when** the second run starts, **then** the drift line names the role and both levels.

### Step 3: plan reviews and the run record

- **Given** nothing configured, **when** an auto-plan run resolves its plan reviews, **then** each is at class `top` at `xhigh`.
- **Given** a `review.reviewers` in any file naming other classes, **when** an auto-plan run resolves its plan reviews, **then** each is still at class `top`.
- **Given** a review handed to a host session, a plan review included, **when** abcd writes the `awaiting` payload, **then** it names the class, the model and the effort or none.
- **Given** the same hand-off, **when** abcd says what to do next, **then** it asks for the effort by name.
- **Given** a plan review handed to a host session, **when** abcd says what to do next, **then** it asks for a model that did not write the draft, where the person has one.
- **Given** an await for a plan review, **when** the state is read, **then** a class named with no reviewer index is accepted.

### Step 4: the new words and the reviewers' move

- **Given** a release holding this step, **when** a surface shows a model class, **then** it says `hardest`, `strong`, `everyday` or `light`, in place of `research`, `top`, `default` and `small` one for one.
- **Given** a person's file naming an old class word in `models.classes`, `models.effort`, `review.reviewers` or `review.judge`, **when** a run starts, **then** it is refused with nothing written, naming the file, the key and the new word, except as the fourth criterion here says.
- **Given** a repository's `review.reviewers` or `review.judge` naming an old class word, **when** a run starts, **then** it is refused in the same way.
- **Given** a file that names `middle`, `below` or `smallest`, or a class map that sets `top` and not `research`, **when** it is refused, **then** the refusal maps by the older names: `top` to `hardest`, `middle` to `strong`, `below` to `everyday`, `smallest` to `light`.
- **Given** nothing configured, **when** a run resolves its reviews, **then** each code and security reviewer is at `strong`, the security review at `xhigh`.
- **Given** abcd's own `.abcd/config.json`, **when** it is read, **then** it holds no `review.reviewers` key. *(Note, 2026-12-25: dcn-2612251011320627 rules that the key here is to hold one class, `research`. It leaves this deletion undecided, so step 4 compares the deletion with that record before the key goes.)*
- **Given** an update to a release holding this step, **when** abcd reports what changed, **then** it says the class words and the default reviewers changed.
- **Given** the same update, **when** a configuration file still holds an old word, **then** the report names the file.
- **Given** the same update, **when** abcd reports what changed, **then** it says which class reviews a change the `strong` class's model wrote.
- **Given** a person's file the release cannot read, **when** `abcd drain --dry-run --json` runs, **then** it refuses, naming the file and the key.
- **Given** a running drive and such a file, **when** the drive rehearses that release, **then** it does not swap to it.
- **Given** a run state written before this step, **when** it is read, **then** it is checked in the old words with every refusal of today before any word is renamed.
- **Given** a state that passes that check, **when** it is renamed, **then** each reviewer keeps its model and effort.
- **Given** a stored or carried review set that mixes old and new words, **when** it is read, **then** it is refused.
- **Given** a state of step 4's version or later that is wholly in old words, **when** it is read, **then** it is refused.
- **Given** a drive carrying a review set in old words into this release, **when** the new process reads it, **then** the set is renamed and accepted.
- **Given** that drive, **when** only the class words differ, **then** no change to the review set is reported.

## What's In Scope

Four steps, in order. Each carries the pages that describe what it changes. Steps 1 to 3 are planned as one spec. Step 4 is a spec of its own, planned only once the person has answered the open question.

1. **The levels table and an effort for each model.** Rows written as the vendor writes them, the known "takes none" rows (`claude-haiku-4-5` among them) and the stored value for them. The suggested table's new ids and efforts. The model the model-matrix Reviewer step starts on (`internal/core/experiment/offers.go`) moves with the `top` row. A raised state version. It resolves an issue of its own, filed when the step is planned, with an impact other than `internal` so the release names it.
2. **An effort for each role, stored with the run.** `review.effort`, the order of precedence, the drift line and a raised state version, released with or after the part of step 2 of itd-2612100728152309 that reads `review.reviewers` through brief invariant 33. Brief invariant 31 and adr-2612100728170293 are extended to the role key. It resolves an issue of its own, filed when the step is planned, with an impact other than `internal` so the release names it.
3. **Plan reviews and the run record.** The class, model and effort of a plan review, the hand-off, which asks for a model that did not write the draft, and a raised state version. It resolves an issue of its own, filed when the step is planned, with an impact other than `internal` so the release names it.
4. **The new words and the reviewers' move.** The rename, the refusals, the migration of stored and carried sets, the drive's rehearsal, the bundled reviewers' move to `strong`, the removal of abcd's own `review.reviewers` key, the rewording of the `MODELS` domain of `.abcd/rules.json`, the pages that name the words and the generated CLI reference, the after-update action and the rewrite of the v0.17 one in `internal/core/afterupdate/act.go`, and a raised state version. This step is the breaking one and ships the intent, so its changelog line and news go out in the release that carries it. It waits for the person's answer to the open question. It lands as one of the last changes before a release, and the person edits their own config file when that release is installed, because until then the installed release reads the old words only.

## What's Out of Scope

- Which class a repository may name, which does not change here (brief invariants 31 and 33).
- A class and an effort for the builder, and for every role other than the three reviews, the judge's included: itd-2612100728152309 step 2.
- An effort word in an agent file: prn-roles-name-a-need-not-a-vendor and criterion 4 of itd-2612161234177016.
- A plan review through a runner or an API provider: neither route exists.
- The setup questions about the map, and the check of which models a person can reach: itd-2612161516090811.
- Rows for other vendors: iss-2612092138550090 and dcn-2612181519325688.
- Judgement kinds, the `default` pointer, the `host` value and class words in a role definition: itd-2612161234177016.

## Decisions

- The person's ruling on models and efforts: dcn-2612230812482298.
- The class mapping and the design, with every ruling made on auto: dcn-2612230825310173.
- The class words are `hardest`, `strong`, `everyday` and `light` (dcn-2612162156442887).
- abcd keeps no backward compatibility before v1.0, so an old word in a person's file is refused and never read as an alias (dcn-2612161456320921).
- The suggested table is bundled with each release, and the person's map always wins (dcn-2612181519325688).

## Open Questions

- **Deferred** to the person, as question 6 of itd-2612131636505927: where a reviewer goes when the `strong` class's model wrote the lane. That question holds both answers, `everyday` and `hardest`, each with its gain and cost, so one answer there settles this. Step 4 waits for it. A build that names no builder model runs on the session's own model. Today the bundled reviewer is the strongest class, so a change Opus wrote keeps it. After step 4 that reviewer would share the writer's model and move to Sonnet under today's rule, which takes the next class in order and never `light`.

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| A model and an effort per class, an effort per review role, plan reviews that name what they ask for, new class words | capability | this intent |
| A repository never sets an effort or a model for a class | trust rule | brief invariant 31 and adr-2612100728170293, both extended to the role key |
| The levels table, the key for a role's effort, the record's words | plumbing | the brief's configuration chapter, at planning |
| The after-update action | plumbing | step 4 |
| The word check and the rewording of older records | follow-up | iss-2612230923119184 |
| A class and effort for the builder and other roles | later capability | itd-2612100728152309 |
| The setup questions and the reach check | later capability | itd-2612161516090811 |
| Rows for other vendors | later capability | iss-2612092138550090 |

Verdict: FILE-AS-IS. The technical facilitator routed the parts on auto; a person has not confirmed the routing. The decomposition-calibration note holds the entry, which is not graded yet.

## Typed Links

- builds on itd-2611101419006280: the four classes, `models.effort` and the run record's effort.
- builds on itd-2610240922461281: the review set.
- refines itd-2612161234177016: takes from it the rename of the class words, and puts its two reviewers at `strong`.
- refines itd-2612092118041024: its table gains an effort, and its criteria read with the new words after step 4.
- reverses, as dcn-2612230812482298 rules, the class of the bundled reviewers in decision 4 of itd-2611101419006280 and in iss-2612021707229946.
- related to itd-2612161516090811 (setup shows the suggested table), itd-2612100728152309 (a class per role) and itd-2612131636505927 (reviews stay a step above the build), whose question 2 the ruling answers and whose question 6 is the open question above.
- adr-2612100728170293 and adr-2611011332427073: only the person's own settings may raise what is spent.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
