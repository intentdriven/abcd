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

abcd is a kit for the product thinker, yet a person's slash menu today lists 25 verbs that mix the product thinker's loop with the facilitator's machinery (landing, release cuts, sweeps, labs, embargoes), and agents choose among 45 one-line descriptions, several of which overlap (the board, `status`, `peers`, `checklist`, `agents` and `landings` all report state). Each command page an agent loads is large: the 45 pages hold 1.90 MB, up from 1.84 MB four days earlier, and the six largest hold about 1 MB. A rough sort of those six puts about a quarter of their text in procedure, a quarter in what the binary does (which `--help` and `abcd explain` already carry) and about half in reasons and history (which the records carry). The product thinker ruled on 2026-12-18 that the product thinker is the default role and that each role gets its own surface (dcn-2612181357376227).

## Mechanism

We expect an agent to pick the right verb more often, and to spend fewer tokens doing it, because it chooses among fewer and more distinct verbs in the person's mode and loads a sub-verb page that holds only procedure. This would be shown wrong if the routing eval's accuracy does not rise above its baseline on today's surface, or its tokens per task do not fall.

## Scope Conditions

- A person works in a host whose slash menu abcd can shape by mode; where a host cannot, the command-line help and the dashboard carry the mode and the menu shows the product thinker's verbs and the switch.
- The product thinker's main surface is the dashboard (itd-2610032150577708); the verbs mirror its panels and the dashboard's view switch is the same switch.
- Agents still find every verb they need in every mode.

## Acceptance Criteria

> _Proposed by the technical facilitator on 2026-12-18; the planning interview confirms them. The tests behind them are prepared in the main checkout's local tier, `scratch/verbs-1218/` (a test plan and 50 routing tasks)._

- **Given** each of the three modes (product thinker, facilitator on auto, facilitator as a person), **when** a person's menu is built, **then** it is exactly that mode's set; no agent verb appears in any person's menu; and the agents' listing is the same in all three.
- **Given** no personal setting, **when** a person runs bare `abcd`, any verb's `--help` or opens the host's menu, **then** they see the product thinker's view; **given** the facilitator set as the default in the person's own configuration, **then** they see the facilitator's view by default on that machine; **and given** the same setting in a repository's configuration, **then** it is refused naming the layer and the person's own file (dcn-2612181357376227).
- **Given** the product thinker's view, **when** the person takes the switch while the facilitator is on auto, **then** the facilitator's view offers only taking the role back and the acts a command page reserves to the person; taking the role back is recorded as a decision and can be reversed; and no agent can flip it.
- **Given** any act a command page reserves to the person, **when** the person is in any mode, **then** it is reachable without changing `facilitator.mode`.
- **Given** the one verb list (name, audience, one-line purpose, sub-verbs), **when** the help, each page's header, the rules loader's trigger lists and the docs' command index are built, **then** each is generated from it, and a drift test fails on any copy that differs.
- **Given** a command page or sub-verb page, **when** the docs check reads it, **then** it is under its byte budget, or the check names the page, its size and the budget; and invoking a sub-verb loads its own page and the shared header only.
- **Given** a command page or sub-verb page, **when** the docs check reads it, **then** it holds procedure and ends with its pointers (the `abcd explain` paths for what the binary does, the record ids for why), and every pointer resolves (prn-a-page-carries-procedure).
- **Given** the routing eval's 50 tasks, **when** it runs on today's surface and again after the change, **then** accuracy is at least 90 percent in every mode and tokens per task are below the baseline.
- **Given** a page pruned to procedure, **when** its scenario prompts run before and after the prune, **then** every behaviour the page requires is kept.

## Open Questions

- How the host's slash menu changes by mode. The reference host's documentation (read 2026-12-18, unverified by a test) offers no setting that changes the menu from a project value: a page's `user-invocable` is fixed in its file, the per-skill visibility override in settings does not reach a marketplace plugin, and a denied skill is documented to refuse, not to leave the listing. Two routes remain: one `/abcd:tf` entry in the product thinker's menu that opens the facilitator's view (no host setting, no reload, the same on every host), or two plugins with the switch enabling the facilitator's through the host's plugin settings and a plugin reload. The proposed choice is the single entry, with Antigravity's plugin held to the same once it reaches parity. The host also caps the skills listing at about 1 percent of the context window and drops the descriptions of the least-used skills past it, which counts against listing every verb to agents.
- The product thinker's go or no-go verb: `decide` today records the facilitator's decisions (about 465 mentions in 194 files), so either the product thinker takes `decide` and the recorder is renamed, or the product thinker's verb gets its own name.
- Whether recording a test with people belongs to `check` (is it what I meant, and is it worth building) or to the decision verb.
- The byte budget per page and per sub-verb page, and the verb list's format: written into the brief's configuration and surfaces chapters when built.

## Decisions

- dcn-2612181357376227: the product thinker made the product thinker abcd's default role, with one switch to the facilitator's view and agents' verbs never in a person's menu; replaced facilitator-default-thinker-optional with each-role-its-own-surface; and confirmed the routing of this work into this intent, that principle and a bound on every-claim-has-one-home.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
