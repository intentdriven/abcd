# Ideate verdict — agents-cannot-be-spoofed

**Verdict: reframed.** Recorded on 2026-12-23 by abcd's idea-admission protocol —
primary-source research, a grill against the existing record, and an
independent adversarial review. This record exists so the idea is not
re-litigated: it stands whether the idea lived or died.

Composed under the ideate page's prompt_version 1.1.0: the version of the rules
the run states its legs followed.

## The idea

Make sure an abcd agent cannot be impersonated or quietly altered. One way would be to record a hash of each agent and its instructions, keep the expected hashes in a security folder in the home directory, optionally fetch them live from GitHub as well, and compare before each agent runs. The question is whether that is feasible, matches current practice, or is more than is needed.

## Where the idea came from

No source: the idea entered the gauntlet with nothing behind it but its own words.

## Leg 1 — Primary-source research

Every load-bearing claim checked against its primary source, never a
secondary citation. A claim marked quoted was checked only against the
source the idea came from, which proves the quotation and not the claim.

| Claim | Primary source | Finding |
|---|---|---|
| A baseline of expected hashes must live where the attacker cannot write it. AIDE's manual says the databases should be kept somewhere a possible intruder cannot change them. | https://aide.github.io/doc/ | verified |
| Changing the verifier's recorded expectations is a named supply-chain threat in SLSA 1.2, so a hash in a folder the attacker's account can write does not stop that attacker. | https://slsa.dev/spec/v1.2/threats | verified |
| Signed provenance proves who published an artefact, not that it is safe: GitHub says attestations are not a guarantee that an artifact is secure. | https://docs.github.com/en/actions/concepts/security/artifact-attestations | verified |
| Pinning prompts, tools and configurations by content hash and commit id is recommended practice: OWASP's agentic list says so under ASI04. | https://genai.owasp.org/agentic-applications-2026/asi04-agentic-supply-chain-vulnerabilities/ | verified |
| Signing or pinning agent definitions is an established standard. Finding: it is emerging. The Agent Skills specification has no integrity field; NVIDIA and Chainguard sign skills, each its own way. | https://agentskills.io/specification | falsified |
| A definition from a higher-priority place wins when names collide in Claude Code (managed, then the agents flag, project, user, and a plugin last), and a plugin's agents carry its name as a prefix that other definitions cannot take. | https://code.claude.com/docs/en/sub-agents | verified |
| A plugin loaded from a directory under the same name silently replaces the installed one, its agents and hooks included. | https://code.claude.com/docs/en/plugins/loading.md | verified |
| The host re-checks an installed plugin's files when it loads them. Finding: the archive's sha256 is checked at install; no later re-check is documented, and none was tested. | https://code.claude.com/docs/en/plugins/security.md | unverifiable |
| A hook can refuse an agent launch on its definition's hash. Finding: PreToolUse can block a launch but is given the agent's type and prompt, not its definition, and SubagentStart cannot block. | https://code.claude.com/docs/en/hooks | falsified |
| Fetching the expected hash live adds security. Finding: freshness needs signed, expiring metadata, as TUF has it; fetching from the repository that ships the agents asks the same publisher twice. The second half is an inference. | https://theupdateframework.github.io/specification/latest/ | falsified |
| Hashing a prompt stops prompt injection. Finding: injection arrives in content read at run time, so the definition and its hash never change. No source states this directly; it follows from OWASP's definition. | https://genai.owasp.org/llmrisk/llm01-prompt-injection/ | falsified |
| Real attacks have targeted agent configuration on the person's own account: a worm wrote to a user's agent-host settings. No report opened names a replaced agent definition. | https://socket.dev/blog/sandworm-mode-npm-worm-ai-toolchain-poisoning | verified |

## Leg 2 — Record grill

Does the brief, an intent, an ADR, or a principle already cover,
contradict, or supersede this idea? Every hit is cited by record id, and
every id resolved in this repository when the verdict was recorded.

| Record | Relation | Note |
|---|---|---|
| itd-2612161234177016 | covered | Draft. The binary carries every role's instructions, each run records their digest, and a project file that shadows a shipped role is named. It covers most of what survives of the idea; it detects a host session's dispatch and does not block it. |
| adr-2612161234535631 | covered | Proposed. Everything that instructs a reviewer is read from the merge base, so a change cannot reword the reviewer that judges it. |
| adr-2609231048308186 | covered | The catalog already pins the release archive, agents included, by sha256. |
| adr-2609151706587280 | covered | The home folder already holds a hash the binary is checked against, and the record says what that buys: trust a redirected environment cannot supply, not defence against the account itself. |
| itd-2610161621364075 | covered | Planned. An OS sandbox denies launched agents writes to the agent folders and to abcd's home, which is the control that holds against an agent on the same account. |
| adr-42 | contradicted | Checks at abcd's command layer are a mistake filter, not a security boundary, so the claim that agents cannot be spoofed cannot rest on one. |
| adr-38 | contradicted | Checks abcd makes on its own read only the disk; a live fetch before each start would change that. Its reason, that no start waits on the network, holds here. |
| adr-2612181424594452 | covered | Only abcd's review roles may issue the verdict that admits a change. It names the role, and does not show which run wrote the file. |
| itd-16 | covered | Draft hash chain over transcripts and edits; it detects later rewriting of history and leaves signing out. |
| adr-2611011327164895 | covered | Proposed. A result an agent posts about itself is labelled as self-attested, the same limit a review file has. |

### Searches

| Terms | Places | Count |
|---|---|---|
| spoof | .abcd/development/; .abcd/work/ | 10 |
| impersonat | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/development/brief/; .abcd/work/decisions/; .abcd/work/issues/open/ | 2 |
| agent identity | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/development/brief/; .abcd/work/decisions/; .abcd/work/issues/open/ | 2 |
| same-named; same name | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/development/brief/; .abcd/work/decisions/; .abcd/work/issues/open/ | 33 |
| project agent; .claude/agents | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/development/brief/; .abcd/work/decisions/; .abcd/work/issues/open/ | 8 |
| integrity | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/development/brief/; .abcd/work/decisions/; .abcd/work/issues/open/ | 40 |
| baseline hash; expected hash; pinned hash | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/development/brief/; .abcd/work/decisions/; .abcd/work/issues/open/ | 0 |
| rug pull; tool poisoning | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/development/brief/; .abcd/work/decisions/; .abcd/work/issues/open/ | 0 |
| prompt injection | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/development/brief/; .abcd/work/decisions/; .abcd/work/issues/open/ | 3 |
| managed settings | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/development/brief/; .abcd/work/decisions/; .abcd/work/issues/open/ | 11 |
| tamper | .abcd/development/; .abcd/work/ | 45 |
| sigstore; cosign; SLSA | .abcd/development/; .abcd/work/ | 45 |
| agent definition | .abcd/development/; .abcd/work/ | 32 |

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

- **fatal** — Whatever can edit an agent can usually edit the home-folder hash, the hook, the binary or the host's settings; a digest built into the already authenticated binary does the same job with no store to protect. Fatal to the home-folder store.
- **fatal** — It checks the wrong thing: a host runs plugins as loaded at session start, a dispatch can override the model, and the dispatcher writes the task prompt. Fatal to the claim for launches by the host; where abcd launches, it can send its own text.
- **fatal** — It misses the obvious spoof: another agent writes the reviewer's return file and every definition hash still matches. Fatal to the mechanism; the ambition survives if aimed at verdicts.
- **fatal** — The live fetch asks the same publisher again, and an optional check gives an attacker or an outage the offline path. Fatal to this part.
- **partial** — The need is weak: no reported case replaces an agent definition, and a repository cannot take the plugin's prefix. Honest drift is still worth detecting.
- **partial** — Must not be spoofable is an absolute promise that software under one account cannot keep, and it could treat intended variation as spoofing.

What the idea implies building:

- Tie each verdict that admits a change to a launch of a shipped reviewer role, not only to a file in the right place.
- Carry role text and digests in the binary and record them per run.
- Stop reading the reviewer's definition from the plugin folder unchecked.

Sources consulted: https://code.claude.com/docs/en/plugins/loading.md, https://code.claude.com/docs/en/sub-agents, https://code.claude.com/docs/en/hooks, itd-2612161234177016, adr-2612161234535631, adr-2609151706587280, adr-2609231048308186, adr-38, adr-42.

### Reviewer reviewer-b — reframed

- **fatal** — Spoofed over-promises: a definition hash does not prove the host loaded that file, or that the reviewer wrote the verdict, and does not change under injection at run time. Fatal to the wording.
- **partial** — A baseline in the home folder is writable by the account that can rewrite the definition, the binary and the hooks. It still holds against repository content or a redirected environment.
- **partial** — If the binary carries each role's text, the expected digest is a fact inside an artefact already pinned and attested, so there is no baseline to forge or fetch.
- **fatal** — The live fetch adds no independent party: a compromised publisher serves a matching pair, and a release's hash never changes. Fatal to that component.
- **partial** — Before executing cannot be delivered in a host session, where the start hook cannot block and the check may hash a file the host is not using.
- **partial** — Refusing on a mismatch collides with teams shaping roles and with development checkouts, which never match a release hash.
- **survived** — Is the need real, and what does it cost: two reviewers admit changes to the default branch, hashing small local files costs almost nothing, and only the network fetch is a real cost.

What the idea implies building:

- Role text embedded in the binary, with a digest in every run record.
- A digest comparison where the build loop reads a definition from the plugin folder, or removal of that read.
- Reviewer instructions read from the merge base.
- An OS fence denying launched agents writes to the agent folders and abcd's home.
- A binding between a verdict and the run that produced it, which no record read supplies.

Sources consulted: itd-2612161234177016, itd-2610161621364075, adr-42, adr-2612161234535631, adr-2609151706587280, adr-2612181424594452, https://code.claude.com/docs/en/sub-agents, https://code.claude.com/docs/en/hooks, https://slsa.dev/spec/v1.2/threats.

The reviewers agree, so no ruling was needed.

## Rejected alternatives

- **A store of expected hashes in the home folder** — The account that can edit the agents can edit the store. A digest inside the attested binary does the same job with nothing extra to protect.
- **Fetching the expected hash from GitHub before each start** — It asks the same publisher again, fails or is skipped offline, and slows every start. A check when updating is where the network belongs.
- **A signing format of abcd's own for agents** — Formats for signed skills and agents are unsettled, and the release that carries the agents is already signed and pinned.
- **Root-owned managed settings imposed on the person** — It is the one listed control outside an ordinary account's reach, but it blocks the person's own agents. It can be offered as a documented option, never imposed.

## The reframing

The thing to protect is the verdict, not the prompt file. A review admits a change only if abcd can trace it to a shipped reviewer role that abcd launched, or that the host reported running. Where abcd launches an agent, its attested binary carries the role's instructions, sends that text itself and records the digest with the run. Where the host launches one, abcd compares against the same digest, names a changed or shadowed definition, and calls the result detection, not proof. There is no hash store in the home folder and no live fetch. Protection against an agent on the same account is claimed only from the OS sandbox and from reading reviewer instructions at the merge base; nothing local stops other malware on the account or a compromised publisher.

## What follows

The idea as posed does not survive, but the reframing recorded above
does. Any graduation to a draft intent carries the reframing, not the
original wording.
