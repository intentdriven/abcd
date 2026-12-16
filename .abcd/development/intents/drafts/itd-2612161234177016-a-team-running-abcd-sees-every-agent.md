---
id: itd-2612161234177016
slug: a-team-running-abcd-sees-every-agent
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612100728152309, itd-2611101419006280]
related_intents: [itd-2612161229129789, itd-2612092118041024, itd-2610301750162657, itd-2609170822093401]
related_adrs: [adr-2612161234535631, adr-2612100728170293, adr-2612100728177286]
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# Every agent abcd starts is a role a team can read and shape

## Press Release

> A team running abcd can read every agent abcd starts as a role, and shape it for its own product. The builder, each reviewer, the judge, the researcher and the question writer each come as a role abcd carries itself: its instructions, the tools it needs and the shape of the verdict it returns, the same text whether the role runs in a runner abcd launches or in the session's own host. A role says how strong a model it needs, as a model class, and never names a vendor or a model; which vendor, model and route meet that need is the person's own settings' to decide. A project shapes the roster: it switches a role on or off, adds its own project context to it, and states the least a review needs. If the person's settings give a reviewer less than that, the run is refused before it starts, naming the role, the project's minimum and the person's settings, so the project's bar is never quietly missed. A project may also write a reviewer of its own, which only adds a review: it can block a change, it never replaces, weakens or switches off a reviewer abcd ships, and every verdict it gives is marked as the project's own, since abcd neither wrote nor tested it. A change cannot shape the reviewers that judge it. abcd reads every file that instructs a reviewer from the point where the change left the default branch, so a change that switches a reviewer off or rewrites what a reviewer is told takes effect only for the changes after it, and abcd names it as a roster change to its reviewers, in the run record and in the pull request. While abcd lands changes on its own, a roster change that weakens the review waits for the person, and one that only adds or strengthens a reviewer lands like any other change. The security reviewer keeps a floor that no project, flag or environment variable can take it below; only the person's own settings can lower it, and the result names each lowering. The read view shows each role's instructions, whether it runs and the project's minimum beside its route and class, with the file that set each, so a person always knows who decided what.

## Why This Matters

> Today a role's identity is not carried by abcd, so the same role can run with two different sets of instructions. A runner launch sends only a one-line role name, a brief path and a receipt path (`internal/core/runner/runner.go:532-543`). The reviewer's brief names a file, "agents/<role>.md" (`internal/core/implement/loop/validate.go:667`), which does not exist in a managed repository's lane tree, and the claude runner launches bare, with plugins off (`internal/core/runner/claude.go:3-6`, `:158`), so the plugin's agent file is not loaded either. A security reviewer handed to a runner therefore reviews from the brief alone, while the same role dispatched in a session reads `agents/security-reviewer.md`. The tools a role is granted are a Go table of four roles (`internal/core/implement/loop/drive.go:80-85`), not part of a role record, and the runner's configuration knows only the implementer, the drain judge and the oracle roster (`internal/core/runner/config.go:626-629`), skipping any other role name with a diagnostic (`:645-648`).
>
> A repository's say over its reviewers is also read from the change under review. The review set is resolved once when a run starts (`internal/core/implement/loop/reviewset.go:3-9`) from the working tree's layers (`internal/core/implement/loop/loop.go:237-245`), so a change that lowers, switches off or rewords a reviewer is judged by the reviewers it configures. The resolver can already read the repository layer at a commit, from the object store, as the merge gate reads the facilitator mode at the default branch's tip (`internal/core/layered/layered.go:144-152`), which is the seam this intent uses.
>
> The person wants the roster to be readable and shapeable per product, without any repository being able to spend their money, pick their vendor, or weaken the review of its own change. The routing draft itd-2612100728152309 gives each role a route and a class; this intent gives each role an identity abcd owns and a repository layer that cannot judge itself.

## Mechanism

We expect a role whose instructions abcd carries, and whose repository configuration abcd reads at the change's merge base with the default branch, to run with the same instructions, the same on or off state, the same added context and the same project minimum wherever abcd launches it, because every runner launch already passes through one runner request (`internal/core/runner/runner.go:532-543`) and the layered resolver already reads the repository layer at a commit (`internal/core/layered/layered.go:144-152`); this would be shown wrong if, over thirty recorded launches of one role across a runner and the host, the instruction digest recorded differed from the read view's row in more than one, or if any recorded review in a build or drain lane ran under a role configuration first introduced by the change it judged.

## Scope Conditions

- The roles are the ones abcd ships (each agent definition in its roster, the implementer and the drain judge) and the reviewers a project writes itself. A repository switches a shipped role on or off, adds context to it and states its minimum; a role it writes is a reviewer that only adds a review (dcn-2612161329264096).
- A project's minimum and the security reviewer's floor are bars abcd checks, never classes it picks: a run that falls below either is refused, and no role is moved up a class to meet it (dcn-2612161324357526, dcn-2612161345258996).
- The wait for a weakening roster change holds while the facilitator is on auto; off auto, the person already rules on every landing (dcn-2612161357509197).
- The base rule holds for the build and drain lanes abcd launches itself, with and without the drive. A reviewer a host session dispatches on its own is detected and recorded, not held (adr-2612100728177286, point 6).
- The base is a commit the local object store holds after the lane's fetch. A clone that lacks it is refused, never read at the head.
- A role's instructions reach a launch where abcd starts it, or where the host loads abcd's own agent file. A host that prefers a project's agent file of the same name is detected, not overridden. The Claude Code host's documentation confirms that order: a project's agent file outranks a plugin's, and a definition passed for one session outranks the project's, which a runner launch can use (dcn-2612161303169336).
- The routing draft's read view, class per role and per-context overlay (its steps 1, 2 and 6) are built first. This intent adds to them and builds none of them again.
- adr-2612161234535631, adr-2612100728170293 and adr-2612100728177286 are proposed. The criteria below bind only once the person accepts them.
- The security reviewer's floor and a project's minimum on the host route are asked for, not confirmed: the host may serve another model, and the record says so, as it does for every class on that route.

## Roster

Proposed by the technical facilitator on 2026-12-16 from a role inventory of the tree, unconfirmed. Every role abcd ships or starts, with what it does, whether its verdict can block, where its instructions live today and how this intent treats it (dcn-2612161503354695). The roster widens the first scope condition by the review judge and the idea reviewer; that widening is put to the person with proposed criteria 13 to 18. Twenty-two roles are roles of their own, six are briefs over another role, and one agent type stays outside.

### Reviewers

| Role | What it does | Can block | Instructions today | Treatment |
|---|---|---|---|---|
| ruthless-reviewer | Reviews a change's code for correctness, error paths, resource handling and dead code. | Yes: `FIX FIRST` fails the round. | `agents/ruthless-reviewer.md`; verdict words also in `internal/core/implement/loop/validate.go`. | Role of its own. |
| security-reviewer | Reviews a change for breaches of a trust boundary or a declared invariant. | Yes: `BLOCK` fails the round; it keeps the floor. | `agents/security-reviewer.md`; verdict words also in `validate.go`. | Role of its own. |
| intent-auditor | Checks a shipped intent's promises against the delivered code, and the brief and intents against each other. | Yes: a criterion not met or undecided fails the round. | `agents/intent-auditor.md`. | Role of its own. |
| docs-currency-reviewer | Checks every user-facing claim in the docs against the code before a release. | No verdict abcd reads; it names blockers to the person. | `agents/docs-currency-reviewer.md`. | Role of its own, returning text to the person (criterion 16). |
| lifeboat-reviewer | Audits a packed lifeboat against its source repository. | A lifeboat only: `SHIP`, `NEEDS_WORK` or `MAJOR_RETHINK`. | `agents/lifeboat-reviewer.md`. | Role of its own. |
| idea reviewer (the ideate reviewers) | Tries to kill one idea, as a fresh reviewer per idea. | An idea, not a change: `killed`. | Prose in `commands/ideate.md`; dispatched as fresh host agents with no agent file. | Role of its own: it reuses no agent file and returns a verdict shape no other role does. |
| plan-review lenses (design, record) | Review a draft intent before its planning interview, one lens each. | The draft plan. | Go-built briefs naming `agents/ruthless-reviewer.md` (`internal/core/implement/loop/autoplan.go`). | Brief over the ruthless reviewer. |

### Builders and fixers

| Role | What it does | Can block | Instructions today | Treatment |
|---|---|---|---|---|
| implementer | Builds a lane's change. | No. | Go-built briefs in `internal/core/implement/loop`; no agent file. | Role of its own; its standing instructions become a text abcd carries (criterion 17). No bundled class until the routing draft's step 2 (dcn-2612161303057480). |
| fix round | Fixes the findings a failed round hands on. | No. | The implementer, with a fix brief built in Go. | Brief over the implementer. |
| matrix builder (lab) | Builds one cell of a lab matrix. | No. | Mapped to the implementer (`internal/core/matrix/consent.go`). | Brief over the implementer. |
| abcd-lane-stage (the build-stage agent type) | Runs one host-routed lane stage with file and shell tools only. | Only as the role its brief names. | The person's own agent folder; abcd does not ship it. | Outside the intent as a role: it carries the walled tool limit of dcn-2611031722512037, not a role, and the stage it runs is the role its brief names, whose instructions reach it as In Scope item 2 requires. |

### Judges

| Role | What it does | Can block | Instructions today | Treatment |
|---|---|---|---|---|
| drain-judge | Decides whether a drained issue needs a person's decision or can be fixed unattended. | No: it hands an issue back. | Go (`internal/core/implement/loop/drain_judge.go`); no agent file. | Role of its own (criterion 17). |
| review-judge | Where a role's two reviewers disagree, strikes the findings it rules false. | No: it never passes or fails a round. | Go (`internal/core/implement/loop/judge.go`); no agent file. | Role of its own, routable like the drain judge (criteria 17 and 18, dcn-2612161503440869). |
| matrix matcher and proposer (lab) | Match and propose across a lab matrix's cells. | No. | Mapped to the ruthless reviewer (`consent.go`). | Brief over the ruthless reviewer. |

### Writers and composers

| Role | What it does | Can block | Instructions today | Treatment |
|---|---|---|---|---|
| release-changelog-composer | Writes a release's changelog lines and release page from the records that shipped. | No. | `agents/release-changelog-composer.md`. | Role of its own. |
| reflection-composer | Drafts the answers of a release's retrospective interview. | No. | `agents/reflection-composer.md`. | Role of its own. |
| press-release-composer | Writes a lifeboat's press release from its packed brief. | No. | `agents/press-release-composer.md`. | Role of its own. |
| principle-distiller | Distils lasting principles from a lifeboat's decision record. | No. | `agents/principle-distiller.md`. | Role of its own. |
| graveyard-interpreter | Says what a lifeboat's project tried and left behind, and why. | No. | `agents/graveyard-interpreter.md`. | Role of its own. |
| scribe | Transcribes a returned reading and the researcher's dispositions into the ledger's shapes. | No. | `agents/scribe.md`. | Role of its own. |

### Readers and researchers

| Role | What it does | Can block | Instructions today | Treatment |
|---|---|---|---|---|
| cold-reading-widening | Names configurations a design admits but has not committed to. | No. | `agents/cold-reading-widening.md`; a fixture copy under `evals/testdata/cold-reading/baseline/`. | Role of its own. |
| cold-reading-entailment | Names what a design commits to without stating it. | No. | `agents/cold-reading-entailment.md`. | Role of its own. |
| cold-reading-comparative | Says how options of a candidate's shape ordinarily behave on each criterion. | No. | `agents/cold-reading-comparative.md`. | Role of its own. |
| cold-reading-detection | Names where the shipped tree is in tension with the claim record. | No. | `agents/cold-reading-detection.md`. | Role of its own. |
| sota-researcher | Researches the state of the art and ranks recommendations with evidence. | No. | `agents/sota-researcher.md`. | Role of its own, returning text to the person (criterion 16). |

### Interviewers

| Role | What it does | Can block | Instructions today | Treatment |
|---|---|---|---|---|
| planning-interviewer | Runs an intent's planning interview in a terminal, editing the intent after each answer. | No. | `agents/planning-interviewer.md`; started only by `abcd intent interview`. | Role of its own. |
| question-drafter | Writes the question tool's input and checks it with `abcd guard question`. | No. | `agents/question-drafter.md`. | Role of its own, returning text to the person once the check passes it (criterion 16). |

Outside the roster: the spot-check and landing facilitator roles, which are people; and the research stubs under `.abcd/development/research/prompting/agents/`, which name agents abcd does not ship.

## Acceptance Criteria

Proposed by the technical facilitator on 2026-12-16, revised the same day to the product thinker's four rulings, and confirmed by the product thinker on 16 Dec 2026 in the planning interview: criteria 2 to 12 as written, and criterion 1 rewritten to the product thinker's ruling that abcd keeps no backward compatibility before v1.0 (dcn-2612161456320921), its new wording to be read back to the person before the plan.

- **Given** no role configuration in any layer, **when** a person runs `abcd build` or `abcd drain --drive`, **then** abcd's bundled roster runs, and the run record carries each role's instruction digest and the base commit the role configuration was read from; the run is not held to the behaviour of the release before this intent, since abcd keeps no backward compatibility before v1.0 (dcn-2612161456320921).
- **Given** a role routed to a runner, **when** abcd launches it, **then** the launch carries the role's instructions from abcd itself, not a path in the lane's tree, and the run record holds a digest of them equal to the one the read view shows for that role.
- **Given** the same role in the drive, build and session contexts, **when** the person opens the routing draft's read view, **then** each row also shows the role's instruction digest, whether it runs and the project's minimum, with the layer and file that set each, and every repository value skipped is named beside the person's file.
- **Given** a role definition, a project-written one included, that names a vendor, a model or a vendor's effort word, **when** abcd's checks read it, **then** it is refused naming the file, the field and the class names accepted.
- **Given** a change whose head switches a role off, lowers its class (`review.reviewers` or `review.judge`, and `roles.<role>.class` once itd-2612100728152309's step 2 adds it), edits its added context or the project's minimum, adds or edits a project-written role, or edits a role definition, `.abcd/rules.json` or `AGENTS.md`, **when** a build or drain lane reviews that change, **then** each reviewer runs with the instructions and configuration its base holds, the head's versions reach it only as the change under review, the run record names the base commit, and where the change is a roster change, each reviewer's brief and the run record name it as one; and **given** a head whose diff holds a roster change together with any other path, **then** the lane refuses it before any review, naming the roster paths, the other paths and the repair of landing the roster change alone.
- **Given** a branch stacked on another branch that has not landed, **when** a lane reviews it, **then** the base read is its merge base with the default branch's tip as fetched at the lane's start, never the branch it stacks on; and **given** merge bases that disagree on the role configuration, **then** the run is refused naming them.
- **Given** a head whose role configuration the reader would refuse, **when** the change is reviewed, **then** it is refused naming the key and the file; **given** a base whose role configuration cannot be read, or a base commit the object store lacks, **when** a run starts, **then** it is refused naming the commit and the repair by hand, and the head is never read in its place; and **given** a base with no role configuration, **then** the bundled roster runs.
- **Given** a project minimum class and effort for a reviewer at the base, **when** a build or drain run starts and the person's own settings give that reviewer less, **then** the run is refused before any launch naming the role, the project's minimum and the person's file, and the role is never moved up a class; **given** the person's settings meet the minimum, **then** the reviewer runs at the person's class and effort; and **given** a flag or environment variable that would switch any reviewer off, reword its context, lower its class or effort, or loosen its minimum or floor, **then** the run is refused before any launch naming it and the person's file.
- **Given** a reviewer role a project wrote itself, with its own instructions and tools, at the base, **when** a lane reviews a change, **then** it runs beside the shipped roster, its verdict can block the change, and the run record, the review's result and the pull request mark each of its verdicts as project-written; and **given** a project-written role that takes a shipped role's name, or a repository value through which it would replace, weaken or switch off a shipped role, **then** it is refused at the head that brings it naming the file and the shipped role, and skipped with a diagnostic naming it where it is already at the base.
- **Given** a head that brings a repository value taking the security reviewer below its floor or switching it off, **when** a lane reviews the change, **then** it is refused naming the key and the file; **given** such a value already at the base, **when** the run starts, **then** the value is skipped with a diagnostic naming it and the security reviewer resolves from the person's layer as if it were absent; **given** classes in the person's own layer that cannot meet its floor, **then** the run is refused before any launch naming the role, the floor, the classes and `models.classes` in the person's file, and the role is never moved up a class; **given** the person's own layer lowers the bundled floor, **then** the security reviewer runs lowered and the run record, the result and the read view name that lowering; and **given** a repository that switches the UX, accessibility or design-system reviewer off or sets its minimum, **then** the setting applies from the base and no floor refuses it.
- **Given** a roster change, **when** abcd opens its pull request and writes the review's result, **then** the body and the result name it as a roster change, and the result lists each role that did not run and the layer that switched it off; and **given** the facilitator on auto, **when** a roster change is ready to land, **then** one that switches a reviewer off, lowers one below its bundled class or effort, or lowers the project's minimum waits for the person, naming what it weakens; one that only adds a reviewer or strengthens one lands on auto like any other change; and one abcd cannot classify from the role configuration at its base and its head waits, naming why.
- **Given** a session in a repository that holds its own agent file with a shipped role's name, **when** the session dispatches that name, **then** the sub-agent hook names the shadowing file and the shipped role to the session and records the dispatch as not abcd's role; and **given** a dispatch of abcd's own role, **then** the hook adds the role's project context as the merge base of the session's HEAD with the default branch's last fetched tip holds it, or names why it added none, and records the dispatch as detected, not held.

Criteria 13 to 18 below were proposed by the technical facilitator on 2026-12-16 from the role inventory behind the Roster, one per gap it found, and are unconfirmed; criteria 1 to 12 are unchanged. Two overlap confirmed criteria and are written so as not to repeat them: criterion 14 takes criterion 4's refusal of a vendor or model as given and adds the bundled roster and the class vocabulary (dcn-2612161503395015), and criterion 17 takes the digests of criteria 2 and 3 as given and adds a text the read view shows for the roles built in Go. The other four have no confirmed criterion behind them.

- **Given** the role record, **when** abcd starts a role, reads its configuration, grants it tools or reads its return, **then** it takes the role's name, whether it is a role of its own or a brief over another, and each property from that one list, and the lists kept by hand today are derived from the record or removed: the oracle proposal table's names (`internal/core/oracle/proposal.go`), the runner configuration's known roles (`internal/core/runner/config.go`), the loop's review roles (`internal/core/implement/loop/reviewset.go`), the findings reader's review roles (`internal/core/findings/read.go`), the loop's tool grants (`internal/core/implement/loop/drive.go`) and the lab matrix's role map (`internal/core/matrix/consent.go`); and **given** a role name in code or an agent file in the plugin that the record does not list, **then** abcd's checks refuse it naming the file and the record. *(Proposed criterion 13; unconfirmed.)*
- **Given** abcd's bundled roster, **when** criterion 4's check reads it, **then** it passes: each shipped role states one class from research, top, default and small, the implementer excepted until itd-2612100728152309's step 2; the ruthless and security reviewers, which carry `model: opus` today, state class research; and the intent-auditor's sample verdict carries a placeholder version the run fills, not a model name; and **given** a role definition whose class is an oracle tier name (frontier, economy, local or host-decides), **then** it is refused naming the file and the class names accepted. *(Proposed criterion 14; unconfirmed.)*
- **Given** a shipped role or a project-written one, **when** abcd's checks read its definition, **then** it declares the tools it needs, a definition that declares none is refused naming the file, and a runner's grant for the role is read from that declaration, never from a table of its own; which tools a runner may grant stays adr-2612100728177286's. Today 14 of the 18 agent files declare no tools and inherit every tool the host has. *(Proposed criterion 15; unconfirmed.)*
- **Given** a shipped role, **when** abcd's checks read its record, **then** it declares either an output contract abcd reads back, naming the shape (verdict words, a JSON shape or an answers file) and the verb or loop stage that reads it, or that it returns text to the person; the docs-currency reviewer, the SOTA researcher and the question drafter are marked as returning text to the person, the last after `abcd guard question` passes it; and the loop reads the ruthless and security reviewers' verdict words from the record, not from its own copy (`reviewerVerdicts` in `internal/core/implement/loop/validate.go`). *(Proposed criterion 16; unconfirmed.)*
- **Given** the implementer, the drain judge or the review judge, whose instructions are built in Go today, **when** the person opens the read view, **then** it shows each one's standing instructions as a text abcd carries, apart from the brief a run writes for one lane, and the digest criteria 2 and 3 record for the role is the digest of that text. *(Proposed criterion 17; unconfirmed.)*
- **Given** `roles.review-judge.runner` in the person's layer and a run whose judge is active, **when** a round's reviewers disagree, **then** abcd launches the review judge through that runner with the instructions and tools its record carries, as it launches the drain judge, and the runner configuration no longer skips the name; the calibration gate still decides whether the judge launches at all, and its route and class resolve as itd-2612100728152309 says (dcn-2612161503440869). *(Proposed criterion 18; unconfirmed.)*

## What's In Scope

1. **The role record, carried by abcd.** Each shipped role's instructions, the tools it needs and its verdict shape travel in the binary, with a digest per role. The role states the class it needs and never a vendor or a model, under prn-roles-name-a-need-not-a-vendor. The role record is the one list of the roles abcd ships and the home of each one's bundled class need, which the routing draft's resolver reads (dcn-2612161302523831); the implementer's record carries no bundled class until that draft's step 2 gives it one (dcn-2612161303057480). Which tools a runner may actually grant a role stays adr-2612100728177286's to decide.
2. **Delivery to every launch.** A runner launch carries the role's instructions from abcd, and the host's copy of abcd's agent file is checked against the same text, so one role has one identity everywhere it runs.
3. **The repository role layer.** A repository switches a role on or off, adds project context to it and states the least class and effort a reviewer needs, in its `.abcd/config.json`, read from the base. A run whose reviewer the person's own settings give less than that minimum is refused before any launch, naming the role, the minimum and the person's file (dcn-2612161324357526).
4. **The base rule in build and drain lanes**, for every input that instructs a reviewer, validated at the head and applied from the base (dcn-2612161246550053, dcn-2612161247003859).
5. **The floor data.** The bundled floor list names the security reviewer alone (dcn-2612161345258996). Its floor rests on `review.floor` as itd-2612092118041024 and brief invariant 31 define it, and is extended by adr-2612161234535631. The list has its one home here (dcn-2612161302568766); the UX, accessibility and design-system reviewers carry no floor and take the project's on or off and minimum. It reads that key's own values and predicate, bundles `refuse` for the security reviewer, and waits on that intent's step 2 (dcn-2612161303006803, dcn-2612161302419083).
6. **Roster changes named** to each reviewer, in the run record and in the pull request (dcn-2612161247183660), and landed alone: a lane refuses a head that holds a roster change together with any other path (dcn-2612161302465276). While the facilitator is on auto, a roster change that weakens the review waits for the person, one that only adds or strengthens a reviewer lands, and one abcd cannot classify from the base and the head waits (dcn-2612161357509197).
7. **Session detection.** The sub-agent start hook names a shadowing agent file, adds a role's context as the merge base of the session's HEAD with the default branch's last fetched tip holds it, and records the dispatch as detected, not held (dcn-2612161247066704, dcn-2612161303251003).
8. **Three columns for the read view.** The instruction digest, whether the role runs and the project's minimum, supplied to the routing draft's view.
9. **Project-written reviewers.** A project writes a reviewer role of its own, with its own instructions and tools, read from the base as every other role input is. It only adds a review: its verdict can block a change, it never replaces, weakens or switches off a shipped role, and abcd marks each of its verdicts as project-written, since abcd neither wrote nor tested it (dcn-2612161329264096). Which tools a runner may grant it stays adr-2612100728177286's to decide.
10. **The whole roster, proposed and unconfirmed.** Every role in the Roster section is in the role record, the briefs over another role included, so the record replaces the lists kept by hand; each role declares its class, its tools and its output contract; the three roles built in Go get a text abcd carries; and the review judge is routable (criteria 13 to 18, dcn-2612161503354695, dcn-2612161503395015, dcn-2612161503440869).

## What's Out of Scope

- A role's route, the class a person's layer sets for it and how that class resolves, the per-context overlay, the read view itself and the sub-agent model hook: itd-2612100728152309 (dcn-2612161246455344, dcn-2612161302523831).
- The bundled proposal's fan-out bound, its provider resolution and its receipts: itd-2609170822093401, which this draft refines for its roles (dcn-2612161303108774).
- Which route may spend money: adr-2612100728170293 and brief invariant 33.
- Which runner may give a role write or shell tools: adr-2612100728177286.
- The UX, accessibility and design-system reviewers: itd-2612161229129789, which builds on this intent.
- A builder or a judge a project writes: a project writes reviewers only (dcn-2612161329264096).
- A floor for the UX, accessibility and design-system reviewers: the project's on or off and its minimum govern them (dcn-2612161345258996).
- Moving a role up a class to meet a project's minimum or the security reviewer's floor: abcd refuses the run instead (dcn-2612161324357526).
- A guarantee for reviewers a host session dispatches on its own, until the host offers a seam that fails closed.
- The table of each class against each vendor's effort words: the brief's configuration chapter, written when the mapping is built (dcn-2612161240062877).
- A reviewer independence option. Independence is a pairing the person may ask for, outside the routing draft's build order.

## SOTA

Read from public documentation on 2026-12-16 (dcn-2612161303169336). Each harness carries an agent as a file of instructions under a header, and each names a vendor's model or inherits one; none names a need.

- **Claude Code subagents — mature.** A Markdown file with `name`, `description`, `tools`, `model` (an alias, a model id or `inherit`) and `effort`. Definitions rank managed settings first, then the session's `--agents` flag, the project's `.claude/agents/`, the user's, and a plugin's last, so a project file shadows abcd's plugin agent in a session ([subagents](https://code.claude.com/docs/en/sub-agents)).
- **opencode agents — usable.** Markdown under `.opencode/agents/` or a JSON `agents` key; `model` as `provider/model`; a subagent that names none inherits its parent's model ([agents](https://opencode.ai/docs/agents/)).
- **Codex custom agents — usable.** One TOML file per agent under `.codex/agents/` or the user's; `name`, `description` and `developer_instructions` required, `model` and `model_reasoning_effort` optional, the parent's taken otherwise ([subagents](https://developers.openai.com/codex/subagents)).
- **Agent Skills — usable, open format.** A `SKILL.md` with `name`, `description` and an experimental `allowed-tools`; no model field, so it carries instructions and not a need ([specification](https://agentskills.io/specification)).

**Path:** 2. abcd carries the role record natively, with a class in place of a model, and renders it at launch into each harness's own agent form. The renderer per harness is the seam: a harness's format, or a shared one if one emerges, can be adopted without rewriting a role. No dependency is added.

## Decisions

- dcn-2612161240062877: the person confirmed the split of the agent roles idea into this intent, adr-2612161234535631, prn-roles-name-a-need-not-a-vendor and plumbing for the configuration chapter.
- dcn-2612161229048863: the person ruled the three product-review roles, which itd-2612161229129789 carries on top of this intent.
- dcn-2612161246455344: the ownership split with itd-2612100728152309.
- dcn-2612161246490193: class and effort, never strength or depth.
- dcn-2612161246550053: the base is the merge base with the default branch's fetched tip; validate at the head, apply from the base.
- dcn-2612161247003859: every input that instructs a reviewer is read from the base, and no flag or variable loosens a reviewer.
- dcn-2612161247066704: the guarantee covers build and drain lanes; a host session's dispatch is detected, not held.
- dcn-2612161247147281: never raising a class holds on a spending route only; the session's own model phrase is dropped; the floor rests on `review.floor`.
- dcn-2612161247183660: a change that switches a reviewer off or lowers it is a roster change, named as one.
- dcn-2612161302361855: no flag or environment variable lowers the class or effort of a role that judges a change; a narrowing of invariant 33, folded into it on acceptance of adr-2612161234535631.
- dcn-2612161302419083: classes in the person's own layer that cannot meet an assurance floor refuse the run, as invariant 31 does; a repository value below the floor is refused at the head and skipped at the base.
- dcn-2612161302465276: a roster change lands as a change of its own; a lane refuses a head that bundles it with other paths.
- dcn-2612161302523831: keep both with itd-2612100728152309; the role record is the one list of shipped roles and the home of each bundled class need, and the routing draft owns every value set over it.
- dcn-2612161302568766: keep both with itd-2612161229129789; the floor list has one home, here.
- dcn-2612161303006803: keep both with itd-2612092118041024; the assurance floor is a second use of `review.floor`, its spec unchanged.
- dcn-2612161303057480: keep both with itd-2611101419006280; the implementer carries no bundled class, and its decision 7 stands until the routing draft's step 2.
- dcn-2612161303108774: refines itd-2609170822093401 for the roles here: its tier takes the role record's class, its repository-first order holds only where invariant 33 and adr-2612161234535631 leave it, and `--route` may not loosen a reviewer.
- dcn-2612161303169336: the state of the art for carrying an agent's identity and model, and path 2.
- dcn-2612161303205733: a repository's class value stays in this draft's base rule; the routing draft tests its resolution.
- dcn-2612161303251003: the session hook reads a role's context at the merge base of the session's HEAD with the last fetched tip, as a lane does.
- dcn-2612161324357526: the product thinker ruled that a project may state the least a review needs, and a run whose reviewer the person's settings give less is refused before any launch.
- dcn-2612161329264096: the product thinker ruled that a project may write a reviewer role of its own, which only adds a review and is marked as project-written.
- dcn-2612161345258996: the product thinker ruled that only the security reviewer keeps an assurance floor; the product reviewers stay under the project's control.
- dcn-2612161357509197: the product thinker ruled that on auto a roster change that weakens the review waits for the person, one that adds or strengthens lands, and one abcd cannot classify waits.
- dcn-2612161456320921: the product thinker ruled that abcd keeps no backward compatibility before v1.0, since abcd is its only user, so criterion 1 promises the bundled roster and the run record's digests and base commit, not the previous release's behaviour.
- dcn-2612161503354695: the role record lists every role abcd ships or starts, as a role of its own or a brief over another; the ideate reviewers become the idea reviewer; the build-stage agent type stays outside as a carrier.
- dcn-2612161503395015: a shipped role states a model class, not an oracle tier; the two `model: opus` hints become class research.
- dcn-2612161503440869: the review judge becomes routable like the drain judge, the calibration gate unchanged.
- dcn-2612161515497836: the product thinker ruled that the map from each model class to a real model is the person's own setting and abcd's classes are suggestions, so the project-minimum check of criterion 8 and the security reviewer's floor of criterion 10 judge against the person's own map; the second half is the technical facilitator's reading, for the person to confirm (see Open Questions).

## Resolved Questions (2026-12-16 planning interview)

- **A project's minimum for a review: refused below it.** The standing rule against a general depth switch makes how hard a review looks the project's choice, while this draft gave the person's settings a role's class and effort. The product thinker ruled that a project may state the least a review needs, as a minimum class and effort, and that a run whose reviewer the person's settings give less is refused before any launch, naming the role, the minimum and the person's file; the project keeps the bar, and the person keeps vendor, model and spend above it (dcn-2612161324357526).
- **A project may write its own reviewer, which only adds.** The product thinker ruled that a project may write a reviewer role with its own instructions and tools, read from the base like every role input; it may block a change, never replaces, weakens or switches off a shipped role, and is marked as project-written wherever abcd reports its verdict (dcn-2612161329264096).
- **The floor is the security reviewer's alone.** The product thinker ruled that only the security reviewer keeps a floor no project setting can take it below, lowered only by the person's own settings and named on the result; the UX, accessibility and design-system reviewers stay under the project's control (dcn-2612161345258996).
- **On auto, a weakening roster change waits.** The product thinker ruled that while the facilitator is on auto a roster change that switches a reviewer off, lowers one below its bundled class or effort, or lowers a project's minimum waits for the person; one that only adds or strengthens a reviewer lands on auto; and one abcd cannot classify from the base and the head waits (dcn-2612161357509197).

### Interview answers (16 Dec 2026, Q5 to Q11)

The questions put each section to the product thinker in plain words; the answers are restated here.

- **Press release (Q5a to Q5d).** The product thinker confirmed all four paragraphs as written: the roles abcd carries and the class each names in place of a vendor; the project's say over the roster, its minimum and its own reviewers; the rule that a change cannot shape the reviewers that judge it; and the security reviewer's floor with the read view.
- **Mechanism (Q6).** The product thinker confirmed the Mechanism and its falsifier as written.
- **Scope conditions (Q7a to Q7c).** The product thinker confirmed all nine scope conditions as written.
- **Grounds (Q8).** The product thinker ruled the intent pursued: it is planned now and built after the Vertex and Codex work, so the plan is ready when that work frees the build slot. The grounds are recorded on the intent's gate.
- **Criterion 1 (Q9a).** The product thinker changed it: abcd keeps no backward compatibility before v1.0, since abcd is its only user, so the criterion no longer promises a run identical to the previous release. It keeps the bundled roster when no role settings exist, and the run record's instruction digest per role and the base commit the settings were read from (dcn-2612161456320921). The rewritten wording is to be read back to the person before the plan.
- **Criteria 2 to 12 (Q9b to Q11d).** The product thinker accepted each as written.

## Open Questions

The four questions this draft carried were resolved in the 2026-12-16 planning interview (see Resolved Questions). The additions of the same day wait for the product thinker:

- **The roster.** Whether the intent covers every role in the Roster section, which widens the first scope condition by the review judge and the idea reviewer, and leaves the build-stage agent type outside.
- **Criteria 13 to 18.** Whether each proposed criterion is accepted as written.
- **What a minimum and a floor mean under the person's own map (dcn-2612161515497836), for the person to confirm.** Since each person sets which model meets each class, a project's minimum and the security reviewer's floor are met by a class name, whatever model the person put behind it. Two people with the same class can therefore review with models of very different strength, and a person who maps every class to one weak model meets every minimum and the floor. Confirm that the checks judge the class the person's map resolves, and not the model behind it.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the product thinker expects every role to run with the same instructions, the same on or off state, the same added context and the same project minimum wherever abcd starts it, and expects that no review is judged by reviewer settings its own change brought in. This would be shown wrong by the Mechanism's falsifier: over thirty recorded launches of one role, the instruction fingerprint differs from the read view's in more than one, or any review is judged by reviewer settings the change under review brought in. It is planned now so the plan is ready once the Vertex and Codex work frees the build slot.
