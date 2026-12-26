# Ideate verdict — autonomous-issue-and-advisory-triage-agent

**Verdict: reframed.** Recorded on 2026-12-24 by abcd's idea-admission protocol —
primary-source research, a grill against the existing record, and an
independent adversarial review. This record exists so the idea is not
re-litigated: it stands whether the idea lived or died.

Composed under the ideate page's prompt_version 1.1.0: the version of the rules
the run states its legs followed.

## The idea

abcd offers to install an agent that starts when someone files an issue or a security advisory, assesses it on its own, comments to ask for what is missing, and passes its assessment to a person where one is needed. The question put with it: how should this work, by the state of the art, when the technical facilitator is on auto and no person oversees it?

## Where the idea came from

No source: the idea entered the gauntlet with nothing behind it but its own words.

## Leg 1 — Primary-source research

Every load-bearing claim checked against its primary source, never a
secondary citation. A claim marked quoted was checked only against the
source the idea came from, which proves the quotation and not the claim.

| Claim | Primary source | Finding |
|---|---|---|
| An outside event can trigger the agent: a private report fires the repository_advisory webhook with action reported. Finding: true, but for repository, organisation and App webhooks only. | https://docs.github.com/en/webhooks/webhook-events-and-payloads | verified |
| The same trigger is available as an Actions workflow. Finding: no. The page of events that trigger workflows lists no advisory event, so the advisory half needs a hosted App or polling. | https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows | falsified |
| An agent can comment on a private advisory. Finding: yes since 2026-10-02, by a REST API in public preview, on public repositories. | https://docs.github.com/en/rest/security-advisories/repository-advisories | verified |
| The agent could keep a comment for the maintainers only. Finding: no. Confidential comments are not available by API, so everything it posts is seen by the reporter. | https://blog.github.com/changelog/2026-10-02-confidential-comments-on-repository-security-advisories/ | falsified |
| The App permission that allows an advisory comment allows nothing more. Finding: no. The same write permission covers editing the advisory. | https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps | falsified |
| Prompt injection can be stopped by detection or hardened prompts. Finding: 12 published defences were bypassed, most above 90%. | https://arxiv.org/abs/2510.09023 | falsified |
| Recognised design guidance lets an agent act alone after reading untrusted text only where that text cannot trigger a consequential action. | https://arxiv.org/html/2506.08837 | verified |
| An agent that reads strangers' text, holds private data and can write outward should not run autonomously without supervision or another reliable means of validation. Private advisories combine all three. | https://ai.meta.com/blog/practical-ai-agent-security/ | verified |
| Agents that read issues have been turned against their owners in practice. Finding: yes; for example an issue author could run code through a triage workflow (CVE-2026-85259). | https://www.stepsecurity.io/blog/cve-2026-85259-gemini-cli-triage-flaw-lets-issue-authors-run-code-in-github-actions | verified |
| One vendor's npm release was compromised by prompt injection through its issue-triage agent. Finding: the agent was exposed and a rogue release followed, but the vendor's post-mortem does not confirm injection as the vector. | https://cline.bot/blog/post-mortem-unauthorized-cline-cli-npm | unverifiable |
| A platform feature already does the public-issue half. Finding: GitHub Agentic Workflows is generally available since 2026-10-28, with a read-only agent job and capped outputs applied by a separate job. | https://blog.github.com/changelog/2026-10-28-github-agentic-workflows-generally-available/ | verified |
| That feature is offered for strangers' issues with no review. Finding: no. Public repositories filter unknown authors by default, and with the filter off the docs say not to apply outputs without review. | https://github.github.com/gh-aw/reference/integrity/ | falsified |
| A model can safely dismiss a security report. Finding: no. The study took its test reports from 9,942 disclosed ones: GPT-5 kept 91.2% of the valid ones and rejected 27.5% of the invalid ones, so it would dismiss about 9% of real reports; the best system tested, a fine-tuned RoBERTa, kept 95.6%, so about 4%. | https://arxiv.org/html/2511.18608v1 | falsified |
| A model can set severity. Finding: the best prompted model matched the level 49.58% of the time and every configuration overestimated at least 45% of reports. | https://arxiv.org/pdf/2610.24623 | falsified |
| Running a proof settles validity. Finding: only one way. 102 of 124 exploitable bugs were confirmed by running a proof, so a failed reproduction does not show a report is wrong. Adjacent task: smart contracts. | https://arxiv.org/html/2604.13611v1 | verified |
| Asking for missing information quickly helps. Finding: asking within an hour got replies in a median 0.52 h against 9.76 h after four hours, and models covered 35 to 52% of the questions people had asked. Correlational. | https://arxiv.org/abs/2610.15903 | verified |
| Disclosure practice lets a report be declined automatically. Finding: nothing opened endorses it. CERT/CC asks for a presumption of credibility, and a summary of the analysis and an appeal where a report is declined. | https://certcc.github.io/CERT-Guide-to-CVD/topics/phases/validation | falsified |
| Quick acknowledgement is expected. Finding: the OpenSSF maintainer guide says within one to two days. It says nothing about automation. | https://github.com/ossf/oss-vulnerability-guide/blob/main/maintainer-guide.md | verified |
| People must be told a reply comes from an AI. Finding: Article 50 of the EU AI Act applies since 2026-08-02; the duty is the provider's. | https://digital-strategy.ec.europa.eu/en/faqs/transparency-obligations-under-article-50-ai-act | verified |
| Small projects are swamped with reports. Finding: no evidence found. The platform's 3,000 private reports a week spread over 1.7 million enabled repositories. | https://blog.github.com/security/supply-chain-security/inside-the-advisory-database-and-what-happens-when-vulnerability-volume-breaks-records/ | unverifiable |
| abcd's own repository receives issues from outsiders. Finding (counted from the forge on 2026-12-24): none so far. All 77 issues ever filed came from members or collaborators, most of them in August 2026 and the last five in December 2026. | https://github.com/intentdriven/abcd/issues | falsified |
| Reporters leave out what a maintainer needs, so an agent must ask for it. Finding: largely answered at the source for private reports. Since 2026-10-01 the default form requires a summary, details, a proof of concept of at least 150 characters and an impact, a repository can add its own form, and reporters can disclose AI use. The default form is not enforced on reports sent through the API. | https://blog.github.com/changelog/2026-10-01-structured-forms-for-private-vulnerability-reports/ | falsified |
| Private reports pile up untriaged across the platform. Finding: yes. Reports waiting for triage rose from 28.5% at the end of 2025 to 37.6% at the end of August 2026. | https://securitylab.github.com/resources/open-source/private-vulnerability-reporting-open-source-security/ | verified |

## Leg 2 — Record grill

Does the brief, an intent, an ADR, or a principle already cover,
contradict, or supersede this idea? Every hit is cited by record id, and
every id resolved in this repository when the verdict was recorded.

| Record | Relation | Note |
|---|---|---|
| itd-149 | covered | Draft. The same loop for every managed repository: inbound advisories and issues taken in, triaged, fixed and released, from the hand-run pilot of 2026-08-27 (research note 2026-08-27-security-advisory-handling-pilot). It has no acceptance criteria yet and names two gates as human by design. It says nothing of an event trigger or of running with no person. |
| itd-116 | covered | Draft. Forge issues become ledger entries: an agent proposes, a maintainer adopts, through the one capture path. |
| itd-2611041656042921 | covered | Draft. abcd notes what it would have taken on and does nothing until the person approves. A note carries only the event's kind, ids and a link, so an outsider cannot steer abcd through it. |
| itd-2612041215520761 | covered | Planned. With the facilitator on auto, a technical hand-back is decided by abcd and only the product thinker's decisions wait. |
| iss-2610121533474806 | covered | Open. Reports from other accounts have no delivery route and no intake. |
| itd-2610112239022766 | covered | Shipped as abcd embargo: intake, triage, fix record, close and publish, run by a session on the person's machine. No trigger and no reply to a reporter. |
| dcn-2612111730178396 | covered | On auto, an agent records every advisory triage verdict. Steps that need the person's own login, admin account, browser, money or publishing stay the person's, except publishing an advisory whose fix is released. |
| dcn-2612111025096591 | covered | On auto, an agent publishes an advisory once its fix is in a published release. |
| adr-2610120558328615 | contradicted | A private advisory stays out of the public ledger, and publishing or closing needs one approval per act. An agent that closes alone would need this changed; one that only asks and records privately would not. |
| adr-44 | contradicted | abcd writes to a remote only through a verb the person invokes and confirms. A comment posted because an outsider filed something is a remote write no person asked for at that moment, so a standing, bounded grant would have to be recorded. |
| adr-2610222222326104 | contradicted | abcd starts agents with no host session only on the person's own typed command, under a cap, and rejects a background service. An event trigger is a different starting act. |
| adr-2610222026262980 | covered | A lane abcd launches acts under a short-lived token of abcd's GitHub App, every wait has a deadline, and no process has to stay alive. |
| dcn-2610180720366282 | contradicted | No process has to stay alive; passes run on demand. A webhook listener would be one; a scheduled or on-demand poll would not. |
| itd-2610031259176838 | covered | Draft. Text an outside contributor writes is untrusted input, read by its shape and never followed. |
| itd-151 | covered | Shipped. An agent prompt that reads text an attacker can influence must declare it and ship an injection canary. |
| iss-2612111025302103 | covered | Open. What auto covers and never covers is not agreed in one place. |
| iss-2612230855470543 | covered | Open. Eight advisories were published with no patched version and no command named them: the shown need is abcd's own backlog rather than strangers' reports. |

### Searches

| Terms | Places | Count |
|---|---|---|
| prompt injection | .abcd/development/; .abcd/work/ | 19 |
| untrusted text; untrusted input; untrusted content | .abcd/development/; .abcd/work/ | 55 |
| webhook | .abcd/development/; .abcd/work/ | 15 |
| repository_advisory; private vulnerability report | .abcd/development/; .abcd/work/ | 8 |
| needs-info; request more information; ask the reporter | .abcd/development/; .abcd/work/ | 0 |
| triage bot; triage agent; triagebot | .abcd/development/; .abcd/work/ | 4 |
| safe outputs; agentic workflow | .abcd/development/; .abcd/work/ | 1 |
| lethal trifecta; rule of two | .abcd/development/; .abcd/work/ | 1 |
| auto reply; auto respond; auto comment; posts a comment | .abcd/development/; .abcd/work/ | 1 |
| forge issue; GitHub issue | .abcd/development/; .abcd/work/ | 33 |

## Leg 3 — Adversarial review

Conducted fresh-context and off-policy by an evaluator that did not carry
out the research and received the idea as an artefact of unknown
authorship — the evaluator-outside-the-loop principle applied to ideas.
Each reviewer's attempts, verdict and sources are kept under its own label.

Current state: ignored. The reviewers judged the idea as an ambition for
the product this repository builds: a gap between the idea and what the
product ships today was out of scope as a kill, and reads as what the idea
implies building. The reviewers' points are given in shortened form,
and some are reworded.

### Reviewer reviewer-a (claude-fable-5-2) — reframed

- **fatal** — One agent reads a stranger's text, holds private advisory access and replies outward with no human: the configuration the Rule of Two says should not run autonomously. Detection cannot stand in for the human, the permission that posts an advisory comment can also edit the advisory, and no comment can be kept from the reporter. Fatal to the literal shape: a model that read the report must never hold the token.
- **partial** — Checking for duplicates against unpublished advisories puts every private record in the reader's context, and even a templated duplicate reply lets a stranger probe for unfixed holes with speculative reports. The reason behind rule 3 of adr-2610120558328615 holds in full.
- **partial** — The need is thin: no issue from an outsider ever in abcd's own repository, and roughly one private report per enabled repository per decade. What remains is speed for an absent solo owner, which a template meets. Low volume also removes the case for the riskiest acts, since never auto-closing costs almost nothing.
- **partial** — The forge owner already ships the read-only agent and separate applier with a triage sample. By default it drops strangers' items, and with that off it says not to apply outputs without review. abcd cannot win on the runtime; it can only own the record, the private store, reproduction and the path from fix to release.
- **partial** — On auto, agents already record every triage verdict (dcn-2612111730178396) because they are better placed. That was learned on reports by the project's own people and fails for strangers', where input is adversarial. Whether the author is a member, a forge fact, must be the switch.
- **survived** — The consent and no-standing-process rules (adr-2610222222326104, adr-44): an install the person performs once, a daily cap, an App identity and short event-started jobs answer their reasons.
- **partial** — A stranger spends the owner's money, since each report starts compute. It needs a daily and per-author cap, and an acknowledgement that calls no model.
- **partial** — Text derived from a report can carry instructions into the build lane, so the lane must start from abcd's own failing test, never the report.
- **partial** — abcd would add attack surface to every managed repository, and the forge's own equivalent has had bypass advisories. It also rules out an abcd-hosted service holding everyone's private reports.
- **partial** — Wording: what survives is a pipeline with a quarantined classifier, not one agent; leaving the kinds of comment open means unbounded outward text; the idea keeps a person's review for some cases and also assumes nobody is watching, which do not fit together; issues and advisories are two threat models.

What the idea implies building:

- Event intake by App webhook or scheduled poll; Actions has no advisory trigger.
- A private runner, since workflow logs can hold advisory text.
- Posting a comment, which nothing does today.
- Forge issue import (itd-116).
- A reader with no token and a separate fixed applier.
- A reproduction sandbox with no secrets.
- Routing by whether the author is a member.
- Reply templates that say they are automated.
- Spending caps.
- A route for reports from other accounts (iss-2610121533474806).

Sources consulted: https://arxiv.org/html/2506.08837, https://ai.meta.com/blog/practical-ai-agent-security/, https://arxiv.org/abs/2510.09023, https://arxiv.org/abs/2511.18608, https://arxiv.org/abs/2610.24623, https://arxiv.org/abs/2610.15903, https://docs.github.com/en/webhooks/webhook-events-and-payloads, https://docs.github.com/en/rest/security-advisories/repository-advisories, https://github.github.com/gh-aw/reference/safe-outputs/, https://github.github.com/gh-aw/reference/integrity/, itd-149, itd-2611041656042921, itd-2612041215520761, dcn-2612111025096591, dcn-2612111730178396, adr-2610120558328615.

### Reviewer reviewer-b (claude-sonnet-5-6) — reframed

The coordinating session put this reviewer's points into other words on 25 December 2026, and the first two were corrected on 26 December 2026. Their number, outcomes and sources are as the reviewer gave them.

- **fatal** — The idea joins three things in an agent nobody watches: a stranger's text, private advisories beside the code, and a way to post publicly. No known filter against injected instructions makes that safe.
- **fatal** — The danger would be of abcd's own making, and abcd has to fix what it brings: every repository that takes the offer would gain the route. This rules out each design whose installed model holds a credential of any kind or writes sentences of its own.
- **partial** — Bringing outsiders' reports into the ledger touches the work abcd does and releases on its own, so it needs a ruling of its own first.
- **fatal** — Turning reports down is beyond the model. GPT-5 lost about one valid report in 11 (this reviewer called it the best tested; the study's best system lost about one in 23). dcn-2612111730178396 rests on an agent being better placed, which does not hold for outsiders' reports, since nobody notices a mistake there. This rules out automated rejection.
- **partial** — Few would need it. An enabled repository gets a private report about once in nine years, though the platform as a whole has a real backlog. A simple list would answer the pain on record (iss-2612230855470543), with no agent at all.
- **partial** — The platform covers much of it: a sample workflow that classifies, flags duplicates and asks for details; private report forms that require fields; advisory comments in Agentic Workflows. What it lacks is a search of the project's earlier records and a test of the claim on today's code.
- **partial** — Outsiders could run up the owner's bill. What adr-2610222222326104 gives as its reason for the cap and for a start typed by hand also speaks against event triggers. It would take a lasting yes with a limit, from the person at their own computer.
- **partial** — Wording: the idea leaves open whether the reports are about abcd itself or about the projects it manages; the model that has read hostile text would choose what reaches a person; and on auto nobody technical is there to receive the assessment.
- **survived** — adr-44 bars uninvited remote writes. Its reason is consent. A person who turns on a fixed list of messages has given it, and nobody has given it for free prose.
- **survived** — Reacting to events would take a process that always runs. Looking on a schedule does the job.

What the idea implies building:

- Taking in issues from the forge (itd-116), and advisories on a schedule.
- A mark of outside origin on a record.
- A reading model without tool, network or secret access, whose answers fit a closed format.
- Fixed templates for comments, and a login to post them.
- A sandbox where a report can be reproduced (closest today: itd-2610161621364075).
- Limits for each author and each day.
- An offer to set up the forms for reports.
- A list of the advisories that are public but not fixed.

Sources consulted: https://ai.meta.com/blog/practical-ai-agent-security/, https://arxiv.org/html/2506.08837, https://arxiv.org/abs/2510.09023, https://arxiv.org/html/2511.18608, https://arxiv.org/abs/2610.24623, https://arxiv.org/abs/2602.14345, https://raw.githubusercontent.com/githubnext/agentics/main/workflows/issue-triage.md, https://github.github.com/gh-aw/reference/integrity/, https://github.com/github/gh-aw/pull/76711, https://blog.github.com/changelog/2026-10-01-structured-forms-for-private-vulnerability-reports/, https://github.com/apache/magpie/pull/1964, https://securitylab.github.com/resources/open-source/private-vulnerability-reporting-open-source-security/, itd-149, adr-2610281718537125.

The reviewers agree on the verdict, so no ruling was needed; where they differ on one part of it is said under the reframing.

## Rejected alternatives

- **Install the agent as described and let it act alone on auto.** — It joins untrusted text, private data and an outward reply in one agent, which guidance says not to run unsupervised, and no known filter makes that safe.
- **Kill the idea because no outsider has ever filed an issue here.** — abcd is meant for other people's repositories too, the platform's backlog is real and growing, and handling reports from outside is part of the ambition through itd-149. The thin need sets the order of the steps, not the verdict.
- **Let a second model review the first in place of the person.** — A second opinion from a model can inform the person; it decides nothing. Only a failing test or a person settles whether a report is valid.
- **Close reports automatically when the model is confident.** — Between about 4% and 9% of real reports would be dismissed, and at this volume leaving them open costs almost nothing.
- **Use GitHub Agentic Workflows as it stands.** — It filters out strangers by default on public repositories and advises review when that is off. It can be an optional runner for public issues; it does not check against abcd's record, reproduce a claim or carry a fix to release.
- **Run one abcd-hosted service for every repository.** — It would hold everyone's unpublished security reports in one place.

## The reframing

abcd offers an opt-in intake, not an autonomous agent, and no model that has read a stranger's text ever holds a token, sees private records or writes free text outward. In order of value: (1) required fields on the forge's own issue and private report forms; (2) a scheduled, capped pull of issues and advisories into abcd's private and public records, marked as coming from outside; (3) a reading model that has no tools, no network and no secrets and returns only choices from fixed lists, and plain code that sends one templated, AI-labelled reply; (4) a sealed sandbox that marks a report reproduced or unconfirmed. With the technical facilitator on auto, for reports from outside the project: abcd acknowledges, labels an issue, asks once from fixed questions, links public duplicates to each other, tries to reproduce, and records its assessment privately with a provisional severity. Only a test that fails on the current code counts as valid. Nothing is judged invalid, declined, closed on judgement, or called a duplicate of a private report: it stays open as unconfirmed, and waits for the person without holding other work. A reproduced report goes on as abcd's own failing test to a fix lane that never sees the report. The reviewers differ on whether that fix may land alone. The coordinating session's proposal, to be settled when an intent is planned: it lands on auto only through the ordinary gates and only when it touches nothing on the publish surface list (.abcd/work/publish-surface.txt); otherwise it waits for the person. The advisory is published once the fix is released, in abcd's own words. Reports by members keep today's auto rules. abcd's own repository needs only step 1 and a list of the advisories published without a fix until an outsider files something.

## What follows

The idea as posed does not survive, but the reframing recorded above
does. Any graduation to a draft intent carries the reframing, not the
original wording.
