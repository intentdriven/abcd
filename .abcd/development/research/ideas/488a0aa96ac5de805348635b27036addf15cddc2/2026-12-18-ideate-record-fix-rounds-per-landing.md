# Ideate verdict — record-fix-rounds-per-landing

**Verdict: reframed.** Recorded on 2026-12-18 by abcd's idea-admission protocol —
primary-source research, a grill against the existing record, and an
independent adversarial review. This record exists so the idea is not
re-litigated: it stands whether the idea lived or died.

Composed under the ideate page's prompt_version 1.1.0: the version of the rules
the run states its legs followed.

## The idea

Keep a record, for every autonomous run, of how many fix rounds each change needed and how serious the fixes were, so that pairings of builder and reviewer models can be compared on the quality of what they produce.

## Where the idea came from

No source: the idea entered the gauntlet with nothing behind it but its own words.

## Leg 1 — Primary-source research

Every load-bearing claim checked against its primary source, never a
secondary citation. A claim marked quoted was checked only against the
source the idea came from, which proves the quotation and not the claim.

| Claim | Primary source | Finding |
|---|---|---|
| Published work measures agent-written changes by revision effort on real pull requests (revision commits after submission, review discussion, CI failures), not only by benchmark pass rates | https://arxiv.org/abs/2509.14745 | verified |
| Published work already uses rounds-to-acceptance or finding severity to compare builder and reviewer model combinations | https://arxiv.org/abs/2608.18167 | falsified |
| Comparing combinations from ordinary work is confounded; the accepted remedies are random assignment with the success metric chosen in advance, or paired comparison on the same items with clustered errors | https://cdn.elezea.com/pdf/GuideControlledExperiments.pdf | verified |
| Paired comparison on the same items cuts variance, and clustered standard errors can be several times the naive ones | https://arxiv.org/abs/2411.00640 | verified |
| Change size strongly predicts how well an AI reviewer finds defects | https://arxiv.org/abs/2606.15689 | verified |
| AI reviewers prefer text from their own model, so a finding count reflects the reviewer as much as the builder | https://arxiv.org/abs/2404.13076 | verified |
| Judge and human agreement on code tasks is only moderate | https://arxiv.org/abs/2511.10865 | verified |
| Established change-quality anchors exist: change fail rate and deployment rework rate | https://dora.dev/guides/dora-metrics/ | verified |
| Agent telemetry standards already define fields for review rounds or finding severity | https://github.com/open-telemetry/semantic-conventions-genai/blob/main/docs/gen-ai/evaluation.md | falsified |
| Severity-weighted scoring of AI code review is established practice | https://arxiv.org/abs/2606.15689 | unverifiable |

## Leg 2 — Record grill

Does the brief, an intent, an ADR, or a principle already cover,
contradict, or supersede this idea? Every hit is cited by record id, and
every id resolved in this repository when the verdict was recorded.

| Record | Relation | Note |
|---|---|---|
| itd-2610161733316518 | covered | The model-matrix lab compares builder and reviewer models blind on one task with scoring, in deliberate runs only, never on ordinary autonomous work. |
| itd-2612141509467149 | covered | The one-command experiment reports per builder tries passed, the reviewer's view, minutes and machine load; no fix rounds, severity or reviewer misses. |
| itd-2612131718202044 | covered | Draft extending the matrix to ledger issues; still a deliberate run. |
| iss-2610140652230444 | covered | Open issue whose remedy asks to record every review's findings per reviewer, which found what and where they overlap, so default reviewer pairs come from measured catch rates. |
| itd-2610301850454860 | covered | Shipped landings record how each change was admitted; no rounds, findings, times or reviewer misses. |
| itd-2611031342011261 | covered | Agent totals per session or run: launches, money, tokens, API time. |
| itd-166 | covered | Records requested and actual model per call, the identity input a comparison needs. |
| itd-2612100702043707 | covered | Draft adding up autonomous spend per lane against what landed. |
| itd-2611011325403127 | covered | Draft reporting each landing's cost: CI minutes, gate time, agent spend. |

### Searches

| Terms | Places | Count |
|---|---|---|
| fix round; fix rounds; review round; rounds per | .abcd/development/; .abcd/work/ | 289 |
| model matrix; compare models; reviewer model; model class | .abcd/development/; .abcd/work/ | 81 |
| findings severity; time to merge; CI fail | .abcd/development/intents/; .abcd/development/specs/; .abcd/work/decisions/; .abcd/development/principles/; .abcd/development/brief/ | 4 |
| abcd landings; abcd agents; abcd lab; telemetry; autonomy gap | .abcd/development/; .abcd/work/ | 152 |
| model matrix; fix round; landings; telemetry; comparison | .abcd/development/research/ideas/; private verdict store | 7 |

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

- **survived** — Is the need real?
- **fatal** — Rounds and finding depth are set by the reviewer, so a lax reviewer makes the worst pairing look best; comparing quality of combinations from them fails
- **partial** — Ordinary work is assigned by model class, not at random, and change size predicts review quality, so differences reflect the work mix
- **partial** — Dozens of changes a week cannot reach a verdict before models rotate; CI-escape comparison needs about 1,800 changes
- **partial** — An unblinded observational table would compete with and mislead beside the blind matrix and experiment
- **partial** — Build-to-merge time per pairing is the velocity telemetry the reflect brief rules out
- **survived** — Someone already compares builder and reviewer pairings inside one person's own loop
- **partial** — The wording promises a quality judgement the data cannot support

What the idea implies building:

- The implement loop, drain and build record fix rounds and every finding with reviewer, severity and overlap
- A join of each landing with its CI result and later issues' found_at
- Build-to-merge time split into working and waiting
- Optional random assignment among eligible builders and reviewers on drain work
- Reviewer blinding outside matrix runs
- A per-pairing view with n and an interval that points to a matrix run
- A fixed, calibrated severity scale

Sources consulted: itd-2610161733316518, itd-2612141509467149, itd-2612131718202044, adr-2610161733400551, iss-2610140652230444, itd-2610301850454860, itd-2611031342011261, itd-2612100702043707, itd-2611011325403127, itd-81, itd-166.

### Reviewer reviewer-b — reframed

- **partial** — The record already rejected a learned model-effectiveness system, so this revives a ruled-out idea
- **partial** — Below hundreds of oracle-backed tasks a score cannot separate models, and this project will not reach that for a long time
- **partial** — Assignment is by tier per role, so observational tallies compare periods, not models
- **partial** — Rounds mostly measure the reviewer, and one model's findings vary run to run on a frozen copy
- **partial** — Shown as a score, rounds invite tuning reviewers or lowering the fix-round cap to pass sooner
- **partial** — Existing and planned records already hold almost every field
- **survived** — Findings and model names could leak if written to the committed tier
- **partial** — The wording overclaims quality; what is measured is the loop's cost to land and how often it misses CI

What the idea implies building:

- A per-landing record of rounds, each finding with severity, reviewer and round, and build-start and merge times, from run state, local by default
- Matching CI failures to a landing to count what local review missed
- Per-reviewer catch and overlap records
- A report that states its sample size and smallest detectable difference and refuses to rank by rounds alone
- A handoff from a flagged trend to a deliberate paired matrix or experiment run
- Severity calibration of the labelling reviewers

Sources consulted: itd-17, itd-2609221009495079, itd-2610161733316518, itd-2612141509467149, itd-2612131718202044, adr-2610161733400551, itd-2610301850454860, itd-2611031342011261, itd-2612100702043707, itd-2611011325403127, iss-2610140652230444, itd-81, itd-166.

The reviewers agree, so no ruling was needed.

## Rejected alternatives

- **A leaderboard ranking builder and reviewer combinations by rounds or finding counts on ordinary work** — Rounds and findings are set by the reviewer, assignment is not random, and the sample at this volume cannot separate models; it would mislead.
- **A Bradley-Terry or Elo rating of combinations** — Needs thousands of comparisons; dozens a week cannot support it.
- **Building every task twice to compare combinations** — Doubles cost; a time-boxed paired bake-off of about 30 tasks in the existing matrix or experiment gives the comparison instead.
- **Emitting the data only as OpenTelemetry GenAI spans** — Those conventions are at Development status and define no round or severity fields; plain local records first, spans later if wanted.

## The reframing

A local, per-landing fact sheet, never a scoreboard: for each autonomous change, record the fix rounds, every review finding with its severity, the reviewer that found it and the round, the CI or full-check failures the reviewers missed, later issues whose found_at points back at the change, and build-to-merge time split into working and waiting. Fold it into the landings and agents records and into iss-2610140652230444's per-reviewer catch record. Its jobs are to score reviewers against judges outside the review (CI, later defects, a second reviewer), to spot a regression, and to suggest which pairing to test in a deliberate, paired, blind matrix or experiment run. It reports each pairing with its count and uncertainty, refuses to rank by rounds alone, and never feeds model routing; only the controlled runs make claims about model quality.

## What follows

The idea as posed does not survive, but the reframing recorded above
does. Any graduation to a draft intent carries the reframing, not the
original wording.
