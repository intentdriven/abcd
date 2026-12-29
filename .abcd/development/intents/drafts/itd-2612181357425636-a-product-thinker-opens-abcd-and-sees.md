---
id: itd-2612181357425636
slug: a-product-thinker-opens-abcd-and-sees
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
related_intents: [itd-2610032150577708, itd-113]
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# abcd shows each role its own verbs, and each page only what an agent must do

## Press Release

> A product thinker opens abcd and sees only what they need: the board, their intent, the build, the verdict, the decision and the handover, with one switch to the facilitator's view. Agents keep every verb abcd has, hidden from people, and each command page an agent loads holds only what it must do.

## Why This Matters

abcd is a kit for the product thinker, yet a person's slash menu today lists 25 verbs that mix the product thinker's loop with the facilitator's machinery (landing, release cuts, sweeps, labs, embargoes), and agents choose among 45 one-line descriptions, several of which overlap (the board, `status`, `peers`, `checklist`, `agents` and `landings` all report state). Each command page an agent loads is large: the 45 pages hold 1.90 MB, up from 1.84 MB four days earlier, and the six largest hold about 1 MB. A rough sort of those six puts about a quarter of their text in procedure, a quarter in what the binary does (which `--help` and `abcd explain` already carry) and about half in reasons and history (which the records carry). The product thinker ruled on 2026-12-18 that the product thinker is the default role and that each role gets its own surface (dcn-2612181357376227). They ruled again on 2026-12-25 (dcn-2612251401449816), giving the product thinker the web and the facilitator the terminal, so the command line's default is no longer the product thinker's.

## Mechanism

We expect an agent to pick the right verb more often, and to spend fewer tokens doing it, because it chooses among fewer and more distinct verbs in the person's mode and loads a sub-verb page that holds only procedure. This would be shown wrong if the routing eval's accuracy does not rise above its baseline on today's surface, or its tokens per task do not fall.

## Scope Conditions

- The web is where the product thinker works: the dashboard (itd-2610032150577708), and also abcdesign.app, a local copy included. The terminal belongs to the facilitator. A person acting as the facilitator may sit there with the product thinker, put their questions to them and type in the answers, and the record says who entered each one; abcd on auto never answers for them. A coding host's session is also the facilitator's ground, which is why its menu needs no role view.
- The product thinker's main surface is the dashboard (itd-2610032150577708); the verbs mirror its panels and the dashboard's view switch is the same switch.
- Agents still find every verb they need in every mode.

## Acceptance Criteria

> _Proposed by the technical facilitator on 2026-12-18; the planning interview confirms them. The tests behind them (a test plan and 50 routing tasks) were prepared on the facilitator's machine and are not part of the repository; the planning interview writes them into the spec._

- **Given** each of the three modes (product thinker, facilitator on auto, facilitator as a person), **when** bare `abcd` and `--help` are rendered and the dashboard opens, **then** each shows exactly that mode's set; **given** a coding host's slash menu, **then** it lists the product thinker's and the facilitator's verbs together in every mode; no agent verb appears in any person's menu or help; and the agents' listing is the same in all three.
- **Given** a person with no setting of their own, **when** they open the dashboard, **then** it shows the product thinker's view; **and when** they type `abcd` alone, or ask `abcd` or any one of its verbs for `--help` (neither help has a role view today, and this intent builds it), **then** the same view appears in each until a release carries steps 12 and 13 of spc-2610040741034208 (what is being built, and what waits on you), and from then on shows the facilitator's, with the product thinker's on request. **Given** their own configuration names the facilitator as the default, **then** that machine shows them the facilitator's view, though the dashboard does so only on its owner's checked devices. **And given** a repository's configuration holds that setting, **then** abcd refuses it, naming the layer it came from and the person's own file (dcn-2612181357376227, dcn-2612251401449816).
- **Given** a facilitator on auto, **when** the facilitator's view is shown to a person, **then** it offers only taking the role back and the acts a command page reserves to the person. **Given** that person has switched the detail mode on in their own configuration (for the dashboard, this counts on its owner's checked devices alone), **then** the view shows all it holds as well, within what decision 34 of itd-2610032150577708 lets the device see. Which sections that takes in is the technical facilitator's reading, the product thinker having named none: what decision 42 of that intent lists, the status row of its decision 37, the builds by lane of its decision 40, the decisions timeline of its decision 53 and any later addition. The mode widens what is seen and never what may be done, and it is out of reach of a repository's configuration. Taking the role back is recorded as a decision that can be reversed, and an agent cannot flip the role (dcn-2612251401449816).
- **Given** any act a command page reserves to the person, **when** the person is in any mode, **then** it is reachable without changing `facilitator.mode`.
- **Given** the one verb list (name, audience, one-line purpose, sub-verbs), **when** the help, each page's header, the rules loader's trigger lists and the docs' command index are built, **then** each is generated from it, and a drift test fails on any copy that differs.
- **Given** a command page or sub-verb page, **when** the docs check reads it, **then** it is under its byte budget, or the check names the page, its size and the budget; and invoking a sub-verb loads its own page and the shared header only.
- **Given** a command page or sub-verb page, **when** the docs check reads it, **then** it holds procedure and ends with its pointers (the `abcd explain` paths for what the binary does, the record ids for why), and every pointer resolves (prn-a-page-carries-procedure).
- **Given** the routing eval's 50 tasks, **when** it runs on today's surface and again after the change, **then** accuracy is at least 90 percent in every mode and tokens per task are below the baseline.
- **Given** a page pruned to procedure, **when** its scenario prompts run before and after the prune, **then** every behaviour the page requires is kept.

## Open Questions

- Settled by dcn-2612181357376227: a coding host's slash menu is the facilitator's ground and lists both roles' verbs, so no host mechanism for a per-mode menu is needed (the reference host's documentation, read 2026-12-18, offered none: a page's `user-invocable` is fixed in its file and the per-skill settings override does not reach a marketplace plugin). The host's documentation also describes a skills-listing budget of about 1 percent of the context window, past which the least-used skills' descriptions are dropped; measured on 2026-12-18 with Claude Code 2.1.349 on a 400k-token window (Opus, Sonnet and Haiku alike), the listing held 80 skills in 9.9k tokens (2.5 percent) with no description dropped, abcd's 44 skills taking about 2.5k tokens of it at a mean of 152 characters each. The budget is therefore not binding today; the routing eval, not the budget, is the measure of whether the verb list is lean enough.
- The facilitator's recorder's new name. The product thinker ruled on 2026-12-18 that the product thinker takes `decide` for the go or no-go, and that the facilitator's recorder (today's `decide`, about 465 mentions in 194 files) is renamed in the same change that builds the single verb list, so the rename is one edit; the product thinker chose `settle` for it (`abcd settle "<text>"`, `abcd settle --adr "<title>"`), over `record`, `log` and `adr` (dcn-2612181357376227).
- Whether recording a test with people belongs to `check` (is it what I meant, and is it worth building) or to the decision verb.
- The byte budget per page and per sub-verb page, and the verb list's format: written into the brief's configuration and surfaces chapters when built.
- The day bare `abcd` changes over. Today's answer is the technical facilitator's, given while the product thinker was away (dcn-2612251401449816): the product thinker's view stays until a release carries steps 12 and 13 of spc-2610040741034208, the facilitator's opens after that, and the help's role view does as bare `abcd` does. The product thinker is to confirm or change this at the planning interview.
- What happens when a repository sets one of these personal settings. The acceptance criteria above say abcd refuses it. adr-2611011332427073 has abcd pass over such a value for any key that is the person's own, and name it in a diagnostic. Planning has to choose between the two.

## Decisions

- dcn-2612181357376227: the product thinker made the product thinker abcd's default role, with one switch to the facilitator's view and agents' verbs never in a person's menu; replaced facilitator-default-thinker-optional with each-role-its-own-surface; and confirmed the routing of this work into this intent, that principle and a bound on every-claim-has-one-home.
- dcn-2612251401449816: changes part of what dcn-2612181357376227, above, gave this intent. The product thinker placed themselves on the web and the facilitator in the terminal, so on the command line their view is no longer assumed; they also ruled that a person may, in their own settings, widen the facilitator's view on auto to a detail mode. The remainder of the earlier entry stands. Four things here are the technical facilitator's decisions: that whoever answers at the terminal for the product thinker has to be a person acting as facilitator, never an agent (the product thinker still answers for themselves, and agents still record replies given in a session); which sections the detail mode takes in; that on the dashboard the default view and the detail mode, both personal settings, take effect for no device except a checked one belonging to the dashboard's owner; and the point at which bare `abcd` changes (that one the product thinker may reverse).

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
