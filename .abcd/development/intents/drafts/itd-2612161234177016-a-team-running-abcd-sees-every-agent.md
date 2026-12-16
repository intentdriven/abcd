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

> A team running abcd can read every agent abcd starts as a role, and shape it for its own product. The builder, each reviewer, the judge, the researcher and the question writer each come as a role abcd carries itself: its instructions, the tools it needs and the shape of the verdict it returns, the same text whether the role runs in a runner abcd launches or in the session's own host. A role says how strong a model it needs, as a model class, and never names a vendor or a model; which vendor, model and route meet that need is the person's own settings' to decide, as the routing intent itd-2612100728152309 sets out. A repository shapes the roster: it switches a role on or off and adds its own project context to it. A change cannot shape the reviewers that judge it. abcd reads every file that instructs a reviewer from the point where the change left the default branch, so a change that switches a reviewer off or rewrites what a reviewer is told takes effect only for the changes after it, and abcd names it as a roster change to its reviewers, in the run record and in the pull request. An assurance role, such as the security reviewer, keeps a floor that no repository, flag or environment variable can take it below. The read view shows each role's instructions and whether it runs beside its route and class, with the file that set each, so a person always knows who decided what.

## Why This Matters

> Today a role's identity is not carried by abcd, so the same role can run with two different sets of instructions. A runner launch sends only a one-line role name, a brief path and a receipt path (`internal/core/runner/runner.go:532-543`). The reviewer's brief names a file, "agents/<role>.md" (`internal/core/implement/loop/validate.go:667`), which does not exist in a managed repository's lane tree, and the claude runner launches bare, with plugins off (`internal/core/runner/claude.go:3-6`, `:158`), so the plugin's agent file is not loaded either. A security reviewer handed to a runner therefore reviews from the brief alone, while the same role dispatched in a session reads `agents/security-reviewer.md`. The tools a role is granted are a Go table of four roles (`internal/core/implement/loop/drive.go:80-85`), not part of a role record, and the runner's configuration knows only the implementer, the drain judge and the oracle roster (`internal/core/runner/config.go:626-629`), skipping any other role name with a diagnostic (`:645-648`).
>
> A repository's say over its reviewers is also read from the change under review. The review set is resolved once when a run starts (`internal/core/implement/loop/reviewset.go:3-9`) from the working tree's layers (`internal/core/implement/loop/loop.go:237-245`), so a change that lowers, switches off or rewords a reviewer is judged by the reviewers it configures. The resolver can already read the repository layer at a commit, from the object store, as the merge gate reads the facilitator mode at the default branch's tip (`internal/core/layered/layered.go:144-152`), which is the seam this intent uses.
>
> The person wants the roster to be readable and shapeable per product, without any repository being able to spend their money, pick their vendor, or weaken the review of its own change. The routing draft itd-2612100728152309 gives each role a route and a class; this intent gives each role an identity abcd owns and a repository layer that cannot judge itself.

## Mechanism

We expect a role whose instructions abcd carries, and whose repository configuration abcd reads at the change's merge base with the default branch, to run with the same instructions, the same on or off state and the same added context wherever abcd launches it, because every runner launch already passes through one runner request (`internal/core/runner/runner.go:532-543`) and the layered resolver already reads the repository layer at a commit (`internal/core/layered/layered.go:144-152`); this would be shown wrong if, over thirty recorded launches of one role across a runner and the host, the instruction digest recorded differed from the read view's row in more than one, or if any recorded review in a build or drain lane ran under a role configuration first introduced by the change it judged.

## Scope Conditions

- The roles are the ones abcd ships: each agent definition in its roster, the implementer and the drain judge. A repository switches them on or off and adds context to them, and defines none of its own while that question is open.
- The base rule holds for the build and drain lanes abcd launches itself, with and without the drive. A reviewer a host session dispatches on its own is detected and recorded, not held (adr-2612100728177286, point 6).
- The base is a commit the local object store holds after the lane's fetch. A clone that lacks it is refused, never read at the head.
- A role's instructions reach a launch where abcd starts it, or where the host loads abcd's own agent file. A host that prefers a project's agent file of the same name is detected, not overridden. The Claude Code host's documentation confirms that order: a project's agent file outranks a plugin's, and a definition passed for one session outranks the project's, which a runner launch can use (dcn-2612161303169336).
- The routing draft's read view, class per role and per-context overlay (its steps 1, 2 and 6) are built first. This intent adds to them and builds none of them again.
- adr-2612161234535631, adr-2612100728170293 and adr-2612100728177286 are proposed. The criteria below bind only once the person accepts them.
- An assurance floor on the host route is asked for, not confirmed: the host may serve another model, and the record says so, as it does for every class on that route.

## Acceptance Criteria

Proposed by the technical facilitator on 2026-12-16 and not yet confirmed by the person; each is to be put to them in the planning interview.

- **Given** no role configuration in any layer, **when** a person runs `abcd build` or `abcd drain --drive`, **then** every role runs with the same instructions, tools and verdict shape as before this intent, the same reviewers run, and the run record gains only each role's instruction digest and the base commit it read.
- **Given** a role routed to a runner, **when** abcd launches it, **then** the launch carries the role's instructions from abcd itself, not a path in the lane's tree, and the run record holds a digest of them equal to the one the read view shows for that role.
- **Given** the same role in the drive, build and session contexts, **when** the person opens the routing draft's read view, **then** each row also shows the role's instruction digest and whether it runs, with the layer and file that set each, and every repository value skipped is named beside the person's file.
- **Given** a role definition that names a vendor, a model or a vendor's effort word, **when** abcd's checks read it, **then** it is refused naming the file, the field and the class names accepted.
- **Given** a change whose head switches a role off, lowers its class (`review.reviewers` or `review.judge`, and `roles.<role>.class` once itd-2612100728152309's step 2 adds it), edits its added context, or edits a role definition, `.abcd/rules.json` or `AGENTS.md`, **when** a build or drain lane reviews that change, **then** each reviewer runs with the instructions and configuration its base holds, the head's versions reach it only as the change under review, the run record names the base commit, and where the change is a roster change, each reviewer's brief and the run record name it as one; and **given** a head whose diff holds a roster change together with any other path, **then** the lane refuses it before any review, naming the roster paths, the other paths and the repair of landing the roster change alone.
- **Given** a branch stacked on another branch that has not landed, **when** a lane reviews it, **then** the base read is its merge base with the default branch's tip as fetched at the lane's start, never the branch it stacks on; and **given** merge bases that disagree on the role configuration, **then** the run is refused naming them.
- **Given** a head whose role configuration the reader would refuse, **when** the change is reviewed, **then** it is refused naming the key and the file; **given** a base whose role configuration cannot be read, or a base commit the object store lacks, **when** a run starts, **then** it is refused naming the commit and the repair by hand, and the head is never read in its place; and **given** a base with no role configuration, **then** the bundled roster runs.
- **Given** a head that brings a repository value taking an assurance role below its floor or switching it off, **when** a lane reviews the change, **then** it is refused naming the key and the file; **given** such a value already at the base, **when** the run starts, **then** the value is skipped with a diagnostic naming it and the role resolves from the person's layer as if it were absent; **given** classes in the person's own layer that cannot meet an assurance role's floor, **then** the run is refused before any launch naming the role, the floor, the classes and `models.classes` in the person's file, and the role is never moved up a class; **given** a flag or environment variable that would switch any reviewer off, reword its context, lower its class or effort, or loosen its floor, **then** the run is refused before any launch naming it and the person's file; and **given** the person's own layer lowers the bundled floor, **then** the role runs lowered and the run record and the read view name that lowering.
- **Given** a roster change, **when** abcd opens its pull request and writes the review's result, **then** the body and the result name it as a roster change, and the result lists each role that did not run and the layer that switched it off.
- **Given** a session in a repository that holds its own agent file with a shipped role's name, **when** the session dispatches that name, **then** the sub-agent hook names the shadowing file and the shipped role to the session and records the dispatch as not abcd's role; and **given** a dispatch of abcd's own role, **then** the hook adds the role's project context as the merge base of the session's HEAD with the default branch's last fetched tip holds it, or names why it added none, and records the dispatch as detected, not held.

## What's In Scope

1. **The role record, carried by abcd.** Each shipped role's instructions, the tools it needs and its verdict shape travel in the binary, with a digest per role. The role states the class it needs and never a vendor or a model, under prn-roles-name-a-need-not-a-vendor. The role record is the one list of the roles abcd ships and the home of each one's bundled class need, which the routing draft's resolver reads (dcn-2612161302523831); the implementer's record carries no bundled class until that draft's step 2 gives it one (dcn-2612161303057480). Which tools a runner may actually grant a role stays adr-2612100728177286's to decide.
2. **Delivery to every launch.** A runner launch carries the role's instructions from abcd, and the host's copy of abcd's agent file is checked against the same text, so one role has one identity everywhere it runs.
3. **The repository role layer.** A repository switches a role on or off and adds project context to it, in its `.abcd/config.json`, read from the base.
4. **The base rule in build and drain lanes**, for every input that instructs a reviewer, validated at the head and applied from the base (dcn-2612161246550053, dcn-2612161247003859).
5. **The floor data.** The list of assurance roles and each one's floor, bundled, resting on `review.floor` as itd-2612092118041024 and brief invariant 31 define it, and extended by adr-2612161234535631. It is the one home of every assurance floor, the product reviewers' included (dcn-2612161302568766); it reads that key's own values and predicate, bundles `refuse` for the roles it lists, and waits on that intent's step 2 (dcn-2612161303006803, dcn-2612161302419083).
6. **Roster changes named** to each reviewer, in the run record and in the pull request (dcn-2612161247183660), and landed alone: a lane refuses a head that holds a roster change together with any other path (dcn-2612161302465276).
7. **Session detection.** The sub-agent start hook names a shadowing agent file, adds a role's context as the merge base of the session's HEAD with the default branch's last fetched tip holds it, and records the dispatch as detected, not held (dcn-2612161247066704, dcn-2612161303251003).
8. **Two columns for the read view.** The instruction digest and whether the role runs, supplied to the routing draft's view.

## What's Out of Scope

- A role's route, the class a person's layer sets for it and how that class resolves, the per-context overlay, the read view itself and the sub-agent model hook: itd-2612100728152309 (dcn-2612161246455344, dcn-2612161302523831).
- The bundled proposal's fan-out bound, its provider resolution and its receipts: itd-2609170822093401, which this draft refines for its roles (dcn-2612161303108774).
- Which route may spend money: adr-2612100728170293 and brief invariant 33.
- Which runner may give a role write or shell tools: adr-2612100728177286.
- The UX, accessibility and design-system reviewers: itd-2612161229129789, which builds on this intent.
- A role a repository writes itself, while that question is open.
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

## Open Questions

- The standing rule against a general depth switch says how hard a review looks is the project's choice. This draft lets the person's settings decide a role's class and effort, and lets a project only switch roles on or off and add context. Should a project be able to state the least a review needs, and if the person's settings give less, should the review be refused, or run and say so on its result?
- May a repository write a role of its own, with its own instructions and tools, or only switch on and shape the roles abcd ships?
- Which roles keep a floor that no repository can go below: the security reviewer only, or the UX, accessibility and design-system reviewers as well?
- A change that only switches a reviewer off, or lowers one below the bundled default, is named as a roster change, judged by the old reviewers, and takes effect for the next change. While the technical facilitator is on auto, may such a change land without the person, or should it always wait for them?

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
