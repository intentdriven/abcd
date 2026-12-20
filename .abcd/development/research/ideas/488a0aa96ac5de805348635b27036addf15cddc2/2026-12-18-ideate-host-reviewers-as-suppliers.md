# Ideate verdict — host-reviewers-as-suppliers

**Verdict: reframed.** Recorded on 2026-12-18 by abcd's idea-admission protocol —
primary-source research, a grill against the existing record, and an
independent adversarial review. This record exists so the idea is not
re-litigated: it stands whether the idea lived or died.

Composed under the ideate page's prompt_version 1.1.0: the version of the rules
the run states its legs followed.

## The idea

abcd's code reviewer uses, by default and where available, the code-review agent the host ships (Claude Code's code-review, and the same on Antigravity and other hosts), so abcd's review improves as the frontier labs improve theirs; abcd's own demanding reviewer becomes an optional second review. The same principle applies to any other agent a host ships with.

## Where the idea came from

No source: the idea entered the gauntlet with nothing behind it but its own words.

## Leg 1 — Primary-source research

Every load-bearing claim checked against its primary source, never a
secondary citation. A claim marked quoted was checked only against the
source the idea came from, which proves the quotation and not the claim.

| Claim | Primary source | Finding |
|---|---|---|
| Claude Code ships a built-in code-review skill that reviews the branch diff or a named PR, and the model can start it itself. | https://code.claude.com/docs/en/code-review-local | verified |
| Claude Code's built-in review runs headless (-p or the Agent SDK) and returns findings another program can read. | https://code.claude.com/docs/en/code-review-local | verified |
| The highest review levels are documented as billed and user-triggered only. | https://code.claude.com/docs/en/ultrareview | falsified |
| Antigravity ships a built-in code-review agent. | https://antigravity.google/docs/review-changes.md | falsified |
| Codex CLI ships a review command that runs non-interactively. | https://learn.chatgpt.com/docs/developer-commands?surface=cli | verified |
| OpenCode ships a built-in review command. | https://github.com/anomalyco/opencode/blob/dev/packages/core/src/plugin/command.ts | verified |
| Gemini CLI has a code-review capability from its vendor (an official extension, not built in). | https://github.com/gemini-cli-extensions/code-review | verified |
| Claude Code ships other built-in agents a plugin can delegate to (Explore, Plan, general-purpose, security-review). | https://code.claude.com/docs/en/sub-agents | verified |

## Leg 2 — Record grill

Does the brief, an intent, an ADR, or a principle already cover,
contradict, or supersede this idea? Every hit is cited by record id, and
every id resolved in this repository when the verdict was recorded.

| Record | Relation | Note |
|---|---|---|
| adr-25 | covered | LLM work is host-delegated by default, so abcd's own reviewer already runs on each new frontier model the host offers; the idea's remaining gain is the host's review prompt and orchestration. |
| itd-22 | contradicted | Harness portability promises identical agents and behaviour on every host; a host reviewer as default makes the review bar differ by host. |
| dcn-2612131637299397 | contradicted | Reviews run on the two strongest model classes; a host review command picks its own model and level. |
| itd-2610240922461281 | covered | The build loop's review roles and the person's setting of how many models review are the seam the idea changes; a reviewer is handed its model and reports it. |
| itd-151 | covered | abcd's agent prompts were read as an attacker would; a host reviewer's prompt is outside that audit. |
| adr-2612100728170293 | contradicted | Under the principle roles-name-a-need-not-a-vendor, a role states the model class it needs and the person's settings resolve who supplies it; making the host's reviewer the default names the supplier in the role. |

### Searches

| Terms | Places | Count |
|---|---|---|
| code-review | .abcd/development/; .abcd/work/decisions/ | 27 |
| ruthless | .abcd/development/; .abcd/work/decisions/ | 146 |
| built-in review; native review; host's own review; host-native | .abcd/development/; .abcd/work/decisions/ | 9 |
| harness ships; host ships; host's own agent | .abcd/development/; .abcd/work/decisions/ | 7 |
| two strongest | .abcd/development/; .abcd/work/decisions/ | 6 |
| never who supplies; declares what it needs | .abcd/ | 1 |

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

- **partial** — The gain is largely banked already: under host delegation abcd's reviewer improves whenever the labs ship a stronger model; the swap adds only the host's prompt and orchestration and gives up abcd's charter.
- **fatal** — The landing gates read a fixed verdict contract; host reviewers return findings in their own, changeable shape (Codex's undocumented), so making one the gate reader breaks the rule that abcd owns the prompt and consumes a structured result.
- **fatal** — A default that resolves to a different reviewer on each host makes review a different product per host, against the portability promise and its conformance corpus.
- **fatal** — Naming the host as the supplier reverses the ruling that a role declares what it needs, never who supplies it.
- **partial** — A host review picks its own model and level (and ultra is billed), so the two-strongest-classes rule and model reporting cannot be guaranteed, and a default could spend money unasked.
- **partial** — Making the demanding reviewer optional lowers the default bar; host reviewers know nothing of the repository's invariants and shift with each host release.
- **partial** — A host security review reads untrusted diffs under a prompt abcd has never audited for injection, trading a known property for an unknown one.
- **survived** — With hosts converging on built-in review, abcd might add nothing; but abcd's value is the gate, records and independence rules, and for non-gating helpers the principle holds.

What the idea implies building:

- Per-host detection of a built-in review or security-review capability.
- Per-host adapters that start the host review headless on the lane's diff and capture its findings.
- A step that feeds host findings to abcd's reviewer role, which verifies them before its verdict.
- Reporting the model and level a host review ran at, and refusing to count it as a reviewer when the class is unknown or too low.
- A cost guard so no default triggers a billed review tier without the person's setting.
- Conformance cases proving the gate's verdict contract is identical with and without a host pass.
- A personal setting to turn the host pass on or off or count it among the reviewers.
- Treating host-review output as untrusted data inside abcd's reviewer prompt.
- Routing non-gating roles (explore, plan) to host built-in agents with abcd's as fallback.

Sources consulted: https://code.claude.com/docs/en/code-review-local, https://code.claude.com/docs/en/ultrareview, https://learn.chatgpt.com/docs/developer-commands?surface=cli, https://github.com/anomalyco/opencode/blob/dev/packages/core/src/plugin/command.ts, https://github.com/gemini-cli-extensions/code-review, https://antigravity.google/docs/review-changes.md, https://code.claude.com/docs/en/sub-agents, adr-25, itd-22, dcn-2612131637299397, itd-2610240922461281, itd-151.

### Reviewer reviewer-b — reframed

- **fatal** — Host reviewers return findings, not a verdict; turning findings into SHIP or NEEDS_WORK is the reviewing judgement, so whoever maps them is the real reviewer and the host agent cannot be the default gate-bearing one.
- **fatal** — The review bar would differ by host by design (multi-level on one, undocumented on another, absent on Antigravity), so the same diff could pass on one host and fail on another, against the portability ambition.
- **partial** — The claimed benefit is mostly captured already, since the host owns the model; what is added is the host's orchestration, a narrower gain bought by giving up the charter.
- **partial** — A host review command chooses its own model and effort, so the two-strongest-classes rule and model reporting become unenforceable on the default path.
- **partial** — A vendor-owned prompt moves with every host update, so the gate's bar changes with no change in the records and past verdicts cannot be reproduced; the prompt is outside abcd's attacker-reading audit.
- **partial** — Generalising to every host agent names a supplier as the principle and is uneven: explorer and planner substitute cheaply, a security review tied to the project's invariants does not.
- **survived** — Is the need real? Yes: a small project maintaining reviewer prompts falls behind labs investing in review, and four of five hosts checked ship or publish a reviewer.
- **survived** — Default host review in an autonomous loop spends plan quota or billed credits unasked; bounded by local levels and consent for billed ones.

What the idea implies building:

- A per-host adapter that starts the host's review headless and parses its findings, with detection of whether the host offers one.
- A findings-intake step in the reviewer role, with the receipt naming their source.
- A reviewer conformance corpus of seeded-defect diffs run per host, so a host reviewer can be admitted as a role's supplier on evidence.
- Recording the model and level a host review ran, or marking it unknown.
- A personal setting for the supplier of each role, and a consent step with a cap for billed levels.
- A defined path for hosts with no built-in reviewer: abcd's reviewer alone.
- A declared split of roles into verdict-bearing and non-gating.

Sources consulted: https://code.claude.com/docs/en/code-review-local, https://code.claude.com/docs/en/ultrareview, https://learn.chatgpt.com/docs/developer-commands?surface=cli, https://github.com/anomalyco/opencode/blob/dev/packages/core/src/plugin/command.ts, https://github.com/gemini-cli-extensions/code-review, https://antigravity.google/docs/review-changes.md, https://code.claude.com/docs/en/sub-agents, adr-25, itd-22, dcn-2612131637299397, itd-2610240922461281, itd-151.

The reviewers agree, so no ruling was needed.

## Rejected alternatives

- **Host reviewer as the default verdict-bearing reviewer, abcd's demanding reviewer optional (the idea as posed).** — Both reviewers found it fatal: host reviewers return findings, not abcd's verdict contract; the bar would differ by host against itd-22; and naming the supplier reverses the rule that a role declares needs, not suppliers.
- **Ignore host reviewers and keep abcd's reviewers alone.** — Both reviewers found the need real: four of five hosts checked ship or publish a reviewer the labs keep improving, and ignoring that supply leaves abcd's review weaker than the host's free default.

## The reframing

A host's built-in reviewer is a supplier of findings, never the role. abcd's review roles keep their fixed identity (charter, verdict contract, model class, independence from the builder), are the same on every host, and are the only thing the landing gates read. Where a host ships a review or security-review command, abcd runs it by default at a level that spends nothing beyond the session's plan, and hands its findings as untrusted evidence to its own reviewer, which verifies them and alone issues the verdict. The person's own layer may let a host reviewer supply a whole role only on a host where it has passed the same seeded-defect conformance corpus against the role's contract, and only where its model and level can be recorded in the required class; a billed tier is never a default. Roles that carry no verdict and gate nothing (explore, plan) take the host's built-in agent by default, with abcd's own as the fallback.

## What follows

The idea as posed does not survive, but the reframing recorded above
does. Any graduation to a draft intent carries the reframing, not the
original wording.
