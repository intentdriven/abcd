---
schema_version: 1
id: "iss-2612240933550073"
slug: "the-person-ruled-on-23-december-2026"
severity: "minor"
category: "process"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/personacts.go"
remedy: "In the guard, refuse every agent session a write to `.abcd/config.json`, through the shell and through the host's file tools, and print the change for the person to type. Reading it stays allowed, and a person at a terminal is not touched. Record a decision that replaces the settings clause of dcn-2612111730178396. It also says what holds for `abcd ahoy install`, which writes this file, when an agent runs it, and whether an agent may commit what the person typed. In the same change, correct each page that cites dcn-2612111730178396 for this file, the brief included, and state the new rule in `AGENTS.md`. `abcd guard settings` then only tells the person which way a change goes; look whether iss-2612112016576942 is still needed. Test, failing first: the cases of `personacts_test.go` that allow the write become refusals, and a read still passes."
---

The person ruled on 23 December 2026 that no agent changes `.abcd/config.json` (dcn-2612231246173990), in the belief that abcd refuses the file to every agent. It refuses it only to the stages of a drive. Told of that, they decided on 24 December that abcd is to refuse it to every agent, with the facilitator on auto too. Until that is built, only the decision states the rule. `commands/guard.md`, `commands/mode.md`, `commands/ahoy.md`, the away block (`autoJudgementLine`) and `abcd guard settings` still follow dcn-2612111730178396: an agent may commit a change that is stricter. An agent that does what abcd tells it would therefore change the file. No agent was seen doing so. Read at the release commit.

## Note, 25 December 2026, twenty-third round

An agent built a change of this file that had been agreed in conversation, and it was reviewed before anyone noticed that only the person changes the file (reported). Asked for, beside the guard's refusal: landing names a commit that carries an agent's `Assisted-by:` model and changes this file, before the review is asked for. Test, failing first: such a commit is named, and a person's own commit is not.
