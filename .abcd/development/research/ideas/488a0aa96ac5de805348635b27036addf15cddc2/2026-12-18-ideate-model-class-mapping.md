# Ideate verdict — model-class-mapping

**Verdict: reframed.** Recorded on 2026-12-18 by abcd's idea-admission protocol —
primary-source research, a grill against the existing record, and an
independent adversarial review. This record exists so the idea is not
re-litigated: it stands whether the idea lived or died.

Composed under the ideate page's prompt_version 1.1.0: the version of the rules
the run states its legs followed.

## The idea

The person asked how abcd should map its model classes (research, top, default, small) onto each vendor's models, such as Gemini on Vertex, and what the state of the art is. They named three options: ahoy pulls the latest mapping from the repository, a mapping comes from elsewhere such as a public model registry, or an agent finds and tests models live.

## Where the idea came from

No source: the idea entered the gauntlet with nothing behind it but its own words.

## Leg 1 — Primary-source research

Every load-bearing claim checked against its primary source, never a
secondary citation. A claim marked quoted was checked only against the
source the idea came from, which proves the quotation and not the claim.

| Claim | Primary source | Finding |
|---|---|---|
| Coding tools ship a tier-to-model map inside each release and let the user override it locally; Claude Code keeps a per-provider alias table with a version history and falls back within a model line on Bedrock and Vertex. | https://code.claude.com/docs/en/model-config | verified |
| Aider ships its model settings in the package, overridable by a local yaml, and its bundled aliases lag behind current models. | https://aider.chat/docs/config/adv-model-settings.html | verified |
| Codex ships a bundled model catalogue snapshot, and a local catalogue file turns fetching off. | https://learn.chatgpt.com/codex/model-catalogs | verified |
| A public registry carries tier assignments. models.dev holds per-model price and capability data with no tier field. | https://github.com/anomalyco/models.dev | falsified |
| A runtime-fetched model map can fail silently: LiteLLM's fetch at import fell back to a stale copy after a malformed merge on 27 Jan 2026. | https://docs.litellm.ai/blog/model-cost-map-incident | verified |
| Floating aliases are safe defaults. Google advises most production apps to pin a stable model, and gemini-pro-latest was switched to a preview model in January 2026. | https://aistudio.google.com/docs/models | falsified |
| A vendor's own list endpoint gives a tier signal: Anthropic's models list returns each model's line, lifecycle and retirement date. | https://platform.claude.com/docs/en/api/models/list | verified |
| Automatic model routing beats hand-chosen tiers on coding work. A December 2026 study of 28 routers on coding benchmarks found routers solve fewer tasks than the best single model at no lower cost. | https://arxiv.org/abs/2612.09311 | falsified |

## Leg 2 — Record grill

Does the brief, an intent, an ADR, or a principle already cover,
contradict, or supersede this idea? Every hit is cited by record id, and
every id resolved in this repository when the verdict was recorded.

| Record | Relation | Note |
|---|---|---|
| dcn-2612161515497836 | covered | The product thinker ruled that the classes are abcd's suggestions only and each person sets the real model per class in their own settings, with setup finding their options and helping. |
| itd-2612161516090811 | covered | Draft: ahoy finds the models a person can reach, shows the suggestion beside each class and offers to help set the map; a vendor call stays the person's explicit act. |
| dcn-2612092139262664 | covered | The shipped class map is one table per vendor, Anthropic's row alone; Gemini and OpenAI rows wait on iss-2612092138550090. |
| itd-2612092118041024 | covered | Planned: a person names their vendor once, with an on-request freshness check listing the vendor's models through the connected key. |
| iss-2612092138550090 | covered | Open: two tiers of one Gemini or OpenAI generation read as one model, so a within-generation map gives a lane no different reviewer. |

### Searches

| Terms | Places | Count |
|---|---|---|
| model class; models.classes; BundledClasses; class map | .abcd/development/; .abcd/work/decisions/ | 97 |
| models.dev; model registry | .abcd/development/; .abcd/work/decisions/ | 0 |
| litellm; openrouter | .abcd/development/; .abcd/work/decisions/ | 57 |
| model catalog; latest alias | .abcd/development/; .abcd/work/decisions/ | 5 |
| model class; mapping | private verdicts in the home store | 0 |

## Leg 3 — Adversarial review

Conducted fresh-context and off-policy by an evaluator that did not carry
out the research and received the idea as an artefact of unknown
authorship — the evaluator-outside-the-loop principle applied to ideas.
Each reviewer's attempts, verdict and sources are kept under its own label.

Current state: ignored. The reviewers judged the idea as an ambition for
the product this repository builds: a gap between the idea and what the
product ships today was out of scope as a kill, and reads as what the idea
implies building.

### Reviewer reviewer-a — reframed

- **fatal** — (a) A pull between releases adds an unreviewed channel that can silently move a person's reviewer to a weaker model; no comparable tool fetches its tier map from its own repository.
- **survived** — (a) as a table shipped inside each release.
- **fatal** — (b) A registry as the source of classes: classes are a judgement and no registry carries tiers.
- **survived** — (b) A registry as an on-request source of ids, lifecycle and price.
- **partial** — (c) Live tests prove access, not ability; ranking by them costs the person's tokens, is noisy, and routers underperform the best single model.
- **partial** — Floating aliases change the reviewer silently and break the rule that a lane gets a different reviewer.

What the idea implies building:

- dated per-vendor suggestion rows keyed on model line and tier
- a local override that always wins
- an on-request list of reachable models plus a one-token access probe
- ahoy showing the map beside the suggestion with retirement and age warnings
- a check that builder and reviewer sit on different lines
- optional on-request import of registry facts, never classes

Sources consulted: https://aistudio.google.com/docs/models, https://github.com/sst/models.dev.

### Reviewer reviewer-b — reframed

- **partial** — (a) A runtime pull breaks the no-unasked-network stance, adds a supply channel, and cannot know local models or a project's entitlements.
- **fatal** — (b) A registry cannot answer which model meets a class; only facts survive.
- **partial** — (c) An agent that tests and picks tiers is a router; a short test cannot rank capability.
- **partial** — A floating alias leaves abcd unable to prove the reviewer differs from the builder, so pinned ids are required.
- **partial** — The class names mix a use (research) with ranks (top, default, small).

What the idea implies building:

- bundled per-vendor rows with pinned ids, an as-of date and a source, Gemini and OpenAI after the tier-word fix
- local settings always win
- an on-request consented check that each pinned id answers, cost shown first
- fallback within a model line
- retirement warnings from the vendor list or retirement pages
- rows for local models the person declares
- refusing a floating alias where builder and reviewer must differ

Sources consulted: https://code.claude.com/docs/en/model-config, https://aider.chat/docs/config/model-aliases.html, https://models.dev, https://docs.cloud.google.com/vertex-ai/generative-ai/docs/learn/model-versions.

The reviewers agree, so no ruling was needed.

## Rejected alternatives

- **abcd ahoy pulls the latest mapping from abcd's repository between releases.** — An unreviewed channel that can silently change which paid model reviews a person's code, and a network fetch nobody asked for.
- **Take the classes from a public model registry or leaderboard.** — No registry carries tiers, leaderboards go stale and carry restrictive terms, and no comparable tool does it.
- **An agent that tests models live and assigns the classes.** — A short test proves access, not ability; automatic routing solved fewer coding tasks at no lower cost; it spends the person's money.
- **Map classes to vendor floating aliases such as gemini-pro-latest.** — Hot-swapped without the person's say, once pointed at a preview, and unverifiable on Vertex, so a different reviewer cannot be proved.

## The reframing

Each abcd release bundles its class map as suggestions: one row per vendor, each class pinned to a fixed model id with an as-of date and its source, refreshed only by updating abcd. The person's own settings decide which model meets each class and always win, and setup shows their map beside the suggestion. On the person's request, a consented check lists the models their key can reach, proves each suggested or mapped id answers with a one-token call whose cost is shown first, and flags retirements; it never ranks, routes or picks a class. A public registry may supply facts (ids, prices, lifecycle) on request, never the classes, and no mapping is fetched between releases.

## What follows

The idea as posed does not survive, but the reframing recorded above
does. Any graduation to a draft intent carries the reframing, not the
original wording.
