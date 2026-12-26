---
id: itd-2612100728152309
slug: a-person-assigns-each-role-the-builder
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609081951381895, itd-166, itd-2611101419006280]
related_intents: [itd-2612081252093459, itd-2612081243126597, itd-2609170822093401, itd-2611011230226453, itd-2612100707088457, itd-2612100702043707, itd-2612230820598786]
related_adrs: [adr-2612100728170293, adr-2612100728177286, adr-2610222222326104, adr-2612081326465073]
related_issues: [iss-2612021707229946]
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# A person assigns each role to any route and model class, per context, and sees the effective table

## Press Release

> A person can now decide, for each role abcd runs, where it runs and how strong a model it gets. The builder, each reviewer, the judge, the planner and the researcher can each go to a subscription the person holds (Anthropic, Gemini through Antigravity, Codex and others) or to an API provider (Vertex, OpenAI, OpenRouter or any OpenAI-compatible endpoint). Each role also gets a model class: research, top, default or small. The person can set this differently for the unattended drain, for `abcd build`, and for the helpers a session starts on its own. One command shows the whole table: each role, in each context, with its route, class, model and effort, and which file set each one. Nothing a repository commits can make a route spend the person's money; only the person's own file can. And every agent abcd starts meets abcd's guard, which stops a call whenever it cannot answer, or that agent gets no write access to the work.

## Why This Matters

> Today which model runs a role, and where, depends on the context and is set in several places. The drive puts every role on the claude runner whatever the person routed (`Walled` in `internal/core/runner/config.go`). In `abcd build` only the reviewers and the judge take a class; the implementer takes one model per runner, and no role has a class key of its own. Helpers a session starts on its own are not managed at all: two agent files carry an `opus` hint, which contradicts the bundled research class, and nothing checks the model of such a dispatch. There are also two model vocabularies, classes and the older oracle tiers, and on the harness leg a tier selects nothing (`internal/core/oracle/resolve.go`). The runner set is closed to claude and opencode.
>
> The person wants to place each role flexibly across subscriptions, API providers, model classes and contexts, with abcd at the centre coordinating. The pieces exist one by one: the class map (itd-2611101419006280), the OpenAI-compatible adapter (itd-2609081951381895), the record of the model asked for and the model served (itd-166), the drive (adr-2610222222326104), and the Antigravity and Vertex intents now being built. This intent joins them into one model a person can read and set. The routing survey of 2026-12-10 found fifteen gaps against that goal; this intent owns the ones no other record covers.

## Mechanism

> We expect one table of role, context, route and class to serve every context because every key involved already passes through one layered resolver (`internal/core/layered`), the class map already resolves a class to a model and an effort for the reviewers (`internal/core/implement/loop/reviewset.go`), and a runner request already carries a model, a class and an effort (`internal/core/runner/runner.go`). Giving every role a class, and every context an overlay on the same keys, extends those seams rather than adding new ones. This would be shown wrong if a role's effective route in some context could not be read from the layers alone (as the drive's code-level override is today), if a host session ignored the class's model often enough that "asked" carried no information, or if retiring tiers left a configuration whose meaning changed silently.

## Scope Conditions

- The roles abcd already names: the agent roster, `implementer`, `drain-judge` and `review-judge`. A planner or researcher role key is a name for roster agents abcd already has, not a new agent.
- The contexts abcd already has: `drain --drive`, `abcd build`, and sub-agents a host session dispatches. A drive admits only runners with a proven wall, which is claude alone until the Antigravity runner lands.
- A route that spends money runs only under the person's own layer (adr-2612100728170293) and, in a drive, only once the budget of itd-2611011230226453 is built.
- A runner given a role that writes meets a fail-closed guard (adr-2612100728177286).
- A subscription route only where the vendor allows its own unmodified CLI on that subscription.

## Acceptance Criteria

- **Given** no `roles.<role>.class`, no `contexts.*`, no tier table in any layer and no `--route` on the command line, **when** a person runs `abcd build` or `abcd drain --drive`, **then** every role runs on the same route, model and effort as before this intent, and the run record is unchanged. The grants a role gets in a lane are adr-2612100728177286's to decide, not this criterion's.
- **Given** the person's layer routes the implementer to the claude runner at class `top` and the repository routes the reviewers to `host` at class `default`, **when** the person runs the read view for the `build` context, **then** each role's row shows its route, class, resolved model and effort, and names the layer and file that set each one.
- **Given** the person's layer routes the implementer to a route that spends money at class `default`, and the repository sets `roles.implementer.class` to `research`, **when** `abcd build` launches the implementer, **then** it runs at `default`, and the read view and stderr name the skipped repository value and the person's file.
- **Given** the repository's `contexts.drive` routes a reviewer to a runner the person's layer did not enable, or to a route that spends money, **when** the drive starts, **then** that value is skipped with a diagnostic naming the key and the person's file, and the role keeps the route the person's layer gives it.
- **Given** the person sets `roles.intent-auditor.class` to `small` and routes it to a runner, **when** `abcd build` launches it, **then** the runner request carries the class's model and effort, and the run record names the model asked for and the model reported.
- **Given** a role kept on the host at class `top`, **when** `abcd build` hands it to the host, **then** its `awaiting` payload names the class, the model and the effort, and the run record marks the model as asked, not confirmed.
- **Given** a tier table that names `economy` for an agent, **when** abcd reads it after tiers are retired, **then** it maps the tier to a class once, prints one line naming the file and the mapping, and a lane's escalation walks classes, not tiers.
- **Given** a session dispatches one of abcd's reviewer agents with a model equal to the session's own writer model, **when** the sub-agent hook judges the dispatch, **then** it refuses it, naming the class's model; and **given** the host accepts a model on a dispatch of one of abcd's agents, **when** the sub-agent hook judges that dispatch, **then** the hook names the class's model and the record marks it asked.
- **Given** the person's `contexts.drive` routes a reviewer to a runner with no proven wall, **when** the drive starts, **then** it refuses before any launch, naming the role, the runner and the rule that a drive runs only walled runners.
- **Given** a role that writes is routed to a runner whose seam is shown to fail closed on that harness version, on shell and file calls alike, **when** abcd launches it, **then** it gains the shell and write grants its role takes in the lane; and **given** a runner version with no passing probe log, **when** abcd would launch a writing role on it, **then** the role gets no shell and no write grant in the lane, or runs where nothing it writes reaches the lane, or the launch is refused, and abcd says which.

## What's In Scope

The person confirmed the build order on 2026-12-10 (dcn-2612100728080195). Each step lands on its own. Steps 1 to 6 are this intent's; steps 7 to 9 belong to the records named.

1. **A read view of the effective table.** Role by context, with route, class, model, effort and the layer behind each. No behaviour change. No record covers it today.
2. **A class per role.** `roles.<role>.class`, read from the person's layer; a repository, a flag or an environment variable may lower it on a route that spends money, never raise it (adr-2612100728170293). The existing class keys, `review.reviewers` and `review.judge`, are read through the same rule. It feeds every runner launch, the implementer included. No record covers it; itd-2611101419006280 decision 7 left the implementer without a class on purpose, and this step goes past that.
3. **The class passed to host dispatch.** Every `awaiting` payload, not only the reviewers', carries class, model and effort, and the `opus` hint in two agent files becomes a class hint. This takes up the remainder of itd-2609170822093401, which left in-session model choice as something abcd facilitates where it can.
4. **The old tiers retired.** The tier table rows become classes, escalation walks classes, and an old file maps once with a loud line (local to a local route; economy to small or default; frontier to top or research). itd-2609170822093401 holds the tier table, and iss-2610080618506115 asks for per-task tier routing; both are folded here, for the person to confirm.
5. **A sub-agent model hook.** A rule on the host's sub-agent dispatch, for abcd's own agents, names the class's model where the host accepts one, records it as asked, and refuses a reviewer whose model equals the session's writer model. No record covers it; the other-model rule of itd-2610301750162657 is the one it applies.
6. **A per-context overlay.** `contexts.{drive,build,session}` in the same resolver. The drive reads its overlay but admits only runners with a proven wall, so nothing changes in a drive until step 8. No record covers it; adr-2610222222326104 already allows a role its own route in a drive, and the draft itd-2611040344170206 covers profiles per way of paying.

Beside the path, every runner a role can be handed to meets the fail-closed guard of adr-2612100728177286: it names its seam and passes the probe for its harness version before it gains shell or write grants in a lane, or abcd puts its own enforcement around it, or it takes no writing role. Sub-agents a host session dispatches stay outside that guarantee until the host offers a seam that fails closed; this intent tracks that and adopts such a seam when one exists.

## What's Out of Scope

- **Step 7, the budget.** itd-2611011230226453 under adr-2611011231015519, with the cap raise of itd-2611012123486967. The spend metrics draft itd-2612100702043707 follows it and reads spend first. Together they unlock key routes in a drive. <!-- record-lint: forward-looking -->
- **Step 8, Codex, then Gemini on Vertex through Antigravity**, the person's order of 24 December 2026 (dcn-2612241135066951). Antigravity is itd-2612081252093459 (spc-2612081330318399). Vertex as a connected provider is itd-2612081243126597, shipped. Codex is the draft itd-2612090324132384, revised on 2026-12-16 to a reviewer on a ChatGPT sign-in first, modelled on the Antigravity one, probes first. The route through opencode, itd-2612161413391767, is held under the same ruling. DeepSeek's own harness is the draft itd-2612090324148809, later in that order; today DeepSeek is reachable only as an OpenAI-compatible provider block, for single-answer steps.
- **Step 9, an API builder, last.** The draft itd-2612100707088457. It needs adr-2612100728177286 and the budget first. File-reading reviewers on an API route are the draft itd-2609301918174237. (Amended on 2026-12-13 by dcn-2612131637296665: the person moved the harness-less loop of itd-2612100707088457 up to second in the order of work agreed that day, ahead of this account's own fixes, for the builder and the reviewers; dcn-2612241135066951 leaves that place as it is and does not say how the loop stands to step 8's harnesses; a reviewer on an API route follows that loop's opt-in, and itd-2609301918174237 stays the design for a file bundle sent in a single call; inside a drive a route that spends money still waits on the budget.) <!-- record-lint: forward-looking -->
- A vendor or family diversity option for reviewers (`review.independence`). The survey proposed it; the person's build order does not include it.
- A stance principle that roles name a need, never a vendor: prn-roles-name-a-need-not-a-vendor (`.abcd/development/principles/roles-name-a-need-not-a-vendor.md`), confirmed on 2026-12-16 (dcn-2612161240062877).

## Open Questions

- Does a single role list replace the four that exist today (the roster, the loop roles, the judge and the matrix's builder), or does the read view only show them side by side?
- For each new subscription route (Antigravity on a Google sign-in, Codex on a ChatGPT sign-in), do the vendor's terms allow its unmodified CLI to run headless on that subscription?
- Should the guard rule of adr-2612100728177286, accepted on 23 December 2026, get a brief invariant? (iss-2612231900360283 holds the invariant and strikes this question.)

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| A person assigns each role a route and a class, per context, and sees the effective table | capability | this intent |
| Only the person's own layer may make a route spend money; a repository names routes and classes but never enables a spending route | trust rule | adr-2612100728170293 and brief invariant 33 |
| Every runner abcd starts meets a fail-closed guard, or gets no write access to a lane | trust rule | adr-2612100728177286, extending adr-2612081326465073 |
| The budget, the cap raise and spend metrics | capability | itd-2611011230226453, itd-2611012123486967, and the draft itd-2612100702043707 <!-- record-lint: forward-looking --> |
| Gemini through Antigravity; Gemini on Vertex; Codex | capability | itd-2612081252093459; itd-2612081243126597; the draft itd-2612090324132384 <!-- record-lint: forward-looking --> |
| A builder on an API-only model | capability | the draft itd-2612100707088457 <!-- record-lint: forward-looking --> |
| One resolver section for roles, routes, classes and contexts | plumbing | the brief's configuration chapter, at planning |

Verdict: SPLIT. The person confirmed the routing on 2026-12-10 (dcn-2612100728080195). Graded in the decomposition-calibration note.

## Typed Links

- builds on itd-2609081951381895 (the OpenAI-compatible adapter): the API routes a role can take.
- builds on itd-166 (each run records the model asked for and the model served): the provenance the read view and the hook show.
- builds on itd-2611101419006280 (the model set in classes): every role takes a class, not only the reviewers and the judge. Reversal flag, advisory, for the product thinker to confirm: decision 7, which left the implementer without a class.
- related to itd-2609170822093401 (one repo-wide oracle choice): this intent folds its remainder and retires its tiers. Flag for the product thinker: this may supersede its tier half.
- related to itd-2612081252093459, itd-2612081243126597 and itd-2611011230226453: steps 8 and 7 of the build path.
- related to iss-2612021707229946 (the bundled review set runs one reviewer per role at the research class): the reviewer default this intent extends to every role.
- related to adr-2610222222326104 (the drive) and adr-2612081326465073 (a harness whose customizations cannot be switched off).
- related: itd-2612100707088457 (a model with no harness builds and reviews through abcd's own guarded loop) and itd-2612100702043707 (spend metrics). <!-- record-lint: forward-looking -->

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Builds on this

- itd-2612181424589163 builds on this intent: a host's built-in agent is one supplier the person's settings may assign a role, and a verdict-bearing role takes it only as a source of findings (adr-2612181424594452).
