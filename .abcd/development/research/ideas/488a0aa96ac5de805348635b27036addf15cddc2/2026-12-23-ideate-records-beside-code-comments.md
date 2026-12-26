# Ideate verdict — records-beside-code-comments

**Verdict: reframed.** Recorded on 2026-12-23 by abcd's idea-admission protocol —
primary-source research, a grill against the existing record, and an
independent adversarial review. This record exists so the idea is not
re-litigated: it stands whether the idea lived or died.

Composed under the ideate page's prompt_version 1.1.0: the version of the rules
the run states its legs followed.

## The idea

Replace explanatory comments in code with references to the decisions, intents and issues under .abcd/, so that an agent reviewing the code meets the decisions, goals and constraints it rests on. A narrower option is to do this in tests only.

## Where the idea came from

No source: the idea entered the gauntlet with nothing behind it but its own words.

## Leg 1 — Primary-source research

Every load-bearing claim checked against its primary source, never a
secondary citation. A claim marked quoted was checked only against the
source the idea came from, which proves the quotation and not the claim.

| Claim | Primary source | Finding |
|---|---|---|
| Links from code to requirements help people maintain code: 71 subjects were on average 24% faster with 50% more correct solutions. Only the abstract was opened; the tasks were on paper, against no links rather than against comments. | https://dl.gi.de/items/690677a5-bbad-45af-8843-2380ea5ee92f/full | verified |
| Keeping such links correct is the main cost of traceability, and strong evidence from industry is still missing, says a mapping of 63 studies. | https://arxiv.org/pdf/2108.02133 | verified |
| Links written in code comments are rarely updated, and almost 10% of 9.6 million were dead. The study covers web links; no decay rate for ids inside one repository was found. | https://arxiv.org/pdf/1901.07440 | verified |
| Comments are dead weight for language models. Finding: mixed. Missing documentation did not significantly affect understanding, while incorrect documentation greatly hindered it. | https://arxiv.org/html/2404.03114 | falsified |
| Giving a reviewing model the issue and pull-request text improves review: average precision of closed models rose from 31.51 to 50.26. | https://arxiv.org/html/2511.07017 | verified |
| A stated reassurance can blind a reviewing model: told that code was bug-free, one model's detection fell from 97.2% to 3.6%, and most others tested fell by 16 to 60 points. | https://arxiv.org/html/2603.18740v4 | verified |
| An agent follows a bare id as well as it uses text placed inline. Finding: no direct test was found. In one vendor's evaluation an on-demand skill was not invoked in 56% of cases, while an always-loaded index of pointers, with an instruction to retrieve them, scored 100%. | https://vercel.com/blog/agents-md-outperforms-skills-in-our-agent-evals | unverifiable |
| Comments exist for what code cannot say, such as the reasoning behind a decision, in Google's review guide. | https://google.github.io/eng-practices/review/reviewer/looking-for.html | verified |
| Go expects a doc comment on every exported name, and its tools display them, so removing comments removes the documentation. | https://go.dev/doc/comment | verified |
| Tagging tests with the requirement they prove is an existing practice with a mechanical check: reqstool fails when an annotation names a missing requirement. | https://reqstool.github.io/reqstool/concepts.html | verified |
| Commit history already links code to issues and helps agents: without history search, crash resolution fell from 48% to 38%. | https://arxiv.org/html/2506.11060 | verified |

## Leg 2 — Record grill

Does the brief, an intent, an ADR, or a principle already cover,
contradict, or supersede this idea? Every hit is cited by record id, and
every id resolved in this repository when the verdict was recorded.

| Record | Relation | Note |
|---|---|---|
| iss-2609120441199164 | covered | Open. A comment can claim a rule holds everywhere while a sibling file breaks it, and nothing detects it. A citation can be checked by machine where a prose claim cannot. |
| itd-78 | covered | Draft. An edge between records may carry a fingerprint of its target, so a changed target marks the link suspect; the same would keep a citation in code honest. |
| itd-84 | contradicted | Keeps formal requirement-traceability tooling out of scope as a poor fit. Its reasons concern off-the-shelf tools, and do not reach ids resolved inside one repository. |
| iss-2608290856036953 | covered | Open. No gate yet makes a failed acceptance criterion binding; tests that name the criterion they prove would feed it. |
| iss-2608210934566220 | contradicted | Open. Record pointers that ship to managed repositories point at files those repositories lack, so a citation is only as good as the record beside it. |
| adr-58 | covered | Superseded, yet production comments still cite it as their ground: the live example of a citation that went stale unseen. The loud-staging principle already requires unwired code to name, in a doc comment, the intent that will wire it. Measured on 2026-12-23: 81% of production Go files and 27% of tests cite a record; over 3,329 past reviews on one machine the median reviewer met 9 to 15 ids its brief had not named and looked up none. |

### Searches

| Terms | Places | Count |
|---|---|---|
| traceab | .abcd/development/; .abcd/work/decisions/; .abcd/work/issues/open/; AGENTS.md; .github/; agents/; .abcd/rules.json | 47 |
| code comment; comments in code; source comment | .abcd/development/; .abcd/work/decisions/; .abcd/work/issues/open/; AGENTS.md; .github/; agents/; .abcd/rules.json | 23 |
| comment cites; cited in a comment; comment names | .abcd/development/; .abcd/work/decisions/; .abcd/work/issues/open/; AGENTS.md; .github/; agents/; .abcd/rules.json | 49 |
| link code; code to intent; code back to | .abcd/development/; .abcd/work/decisions/; .abcd/work/issues/open/; AGENTS.md; .github/; agents/; .abcd/rules.json | 3 |
| why-comment; why comment | .abcd/development/; .abcd/work/decisions/; .abcd/work/issues/open/; AGENTS.md; .github/; agents/; .abcd/rules.json | 0 |
| stale comment | .abcd/development/; .abcd/work/decisions/; .abcd/work/issues/open/; AGENTS.md; .github/; agents/; .abcd/rules.json | 0 |
| explains itself; why, not what | .abcd/development/; .abcd/work/decisions/; .abcd/work/issues/open/; AGENTS.md; .github/; agents/; .abcd/rules.json | 4 |
| reviewer reads/given/handed an intent, decision or spec | .abcd/development/; .abcd/work/decisions/; .abcd/work/issues/open/; AGENTS.md; .github/; agents/; .abcd/rules.json | 20 |
| blame | .abcd/development/; .abcd/work/decisions/; .abcd/work/issues/open/; AGENTS.md; .github/; agents/; .abcd/rules.json | 16 |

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

- **fatal** — Nothing to point at: 39,019 of 43,669 production comment blocks cite no record, so instead means deleting text or writing a record for every local mechanic. Fatal to the general form, partial for tests only.
- **fatal** — It works against its own goal: an inline constraint is already before the reviewer, while a bare id needs a lookup that at the median never happens. Fatal to the general form, partial for tests only.
- **fatal** — The record often lacks what the comment says; two sampled comments held reasons their cited issues, iss-278 and iss-357, do not. Fatal to the general form, mostly survived for tests.
- **partial** — A record is history, not the current rule: about two thirds of cited records are resolved issues describing the old defect.
- **partial** — Reading cost: following every id in a median production file means about 3,500 words, and 283,000 in the largest.
- **fatal** — Something simpler wins: keep the comments and have whatever briefs the reviewer collect the ids. Fatal to instead; the linking aim survives.
- **partial** — Wording: a reference in source is itself a comment, and a link permits a reviewer to consider intent without ensuring it.

What the idea implies building:

- A reviewer brief that gathers ids from changed code and shows each record's current ruling first.
- A check that ids in source resolve, flagging superseded, declined and reversed records.
- A line in both reviewer definitions to test the code against cited records, never to take them as assurance.

Sources consulted: https://vercel.com/blog/agents-md-outperforms-skills-in-our-agent-evals, dcn-2612111628423022, dcn-2612100107381500, iss-205, iss-278, iss-357, iss-2609020348038749, iss-2609090723023943, iss-2609251451432601, iss-2609260948440803, iss-2609281310017733, iss-2609291157309818, iss-2610020704152920, iss-2610121542268630, iss-2610261339023831.

### Reviewer reviewer-b — reframed

- **fatal** — Replacement removes the local why: none of the 4,650 citing blocks is a bare id, and an id-only comment turns reasoning always read into a fetch that mostly does not happen. Fatal to the general form as worded.
- **partial** — The goal is met by what the reviewer is handed, not by the code: citations already sit in 81% of files and go unfollowed. They survive as the index a brief could be built from.
- **partial** — Deference: a citation is an authority claim chosen by the author under review. Not fatal, since a record actually read is a second thing to test the code against.
- **partial** — Supersession: adr-58 is superseded and still cited in production code. Fatal for an id alone, partial beside prose; a stale id can be detected by machine.
- **survived** — Commit trailers already link changes to records. They cover the diff, not the standing code around it.
- **partial** — Tests only misses the stated goal, since a reviewer of a production diff may not open the tests. As an addition it is the strongest shape here.
- **survived** — The exclusion of traceability tooling in itd-84 does not reach ids resolved inside one tree.

What the idea implies building:

- A check that a cited id resolves and its record is not superseded or changed since.
- A brief assembler that hands the records cited in and around the touched files to the reviewer.
- Reviewer wording that makes a cited record a claim to test, never grounds to pass.
- A check that a test names the criterion or issue it proves.
- Citations that resolve in managed repositories.

Sources consulted: iss-2609120441199164, itd-84, itd-78, adr-58, adr-9, adr-12.

The reviewers agree, so no ruling was needed.

## Rejected alternatives

- **Bare ids in place of comments everywhere** — Most comments have no record to point at, records often lack the local reason, and past reviewers mostly did not look ids up.
- **References in tests only, and nowhere else** — A good first slice, but a reviewer of a production diff would not see the link.
- **Commit trailers alone** — They already link most changes, but say nothing to someone reading or editing the standing code around a change.
- **Telling reviewers to look up every id they meet** — It costs thousands of words in a median file and relies on initiative; collecting only the ids near the change is bounded and certain.

## The reframing

Beside the comment, not instead of it. Where a decision, intent or issue constrains code, the comment keeps one sentence saying what must hold and cites the record's id. abcd checks that each cited id resolves and flags one whose record is superseded or reversed. abcd, not the reviewer's initiative, collects the ids cited in and around the changed code and puts those records' current rulings in the reviewer's brief, as criteria the code may fail and never as grounds to pass it. Tests come first: a test names the criterion or issue it proves, and its comment can shrink to that id and why these inputs where the name and assertions already state the rule. Tests are never the only link, because a reviewer of production code may not open them.

## What follows

The idea as posed does not survive, but the reframing recorded above
does. Any graduation to a draft intent carries the reframing, not the
original wording.
