---
id: itd-2612090653342817
slug: a-product-thinker-signs-in-to-abcdesign
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2610091016262335, itd-2610171228577260]
related_intents: [itd-2610032150577708]
related_adrs: [adr-2610091016270711, adr-2610161400542916, adr-2610032150581128]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A product thinker shapes the brief and judges mock rounds on abcdesign.app

## Press Release

> A product thinker signs in to abcdesign.app with GitHub through the team's own App, picks a project, and at abcdesign.app/<owner>/<repo>/brief/ and /mock/ proposes changes to the brief (later its intents and acceptance criteria) and judges and comments on mock rounds, with or without a live session. The page stays static, abcd holds no key, and every change lands as a pull request or an issue (adr-2610091016270711). The dashboard, reached over Tailscale (adr-2610032150581128), stays the product thinker's home and is opened first. It shows what waits on them, keeps the brief read only, and links to Brief and Mocks on abcdesign.app. A sensitive project gets the same pages served locally. Refines itd-2610091016262335; admitted by a reframed ideate verdict of 9 December 2026.

## Why This Matters

A product thinker shapes two things in a project: what it promises (the brief, then its intents and their acceptance criteria) and how it looks (mock rounds). Today the brief can be edited only during a live session someone hosts, and mocks are judged in labs outside the repository, so the person who owns those decisions has no place of their own to make them. A standing authoring surface on abcdesign.app lets them propose and judge from any browser, on their own time, while every change still lands as reviewable work in the team's repository.

## Mechanism

We expect product thinkers to propose brief changes and judge mock rounds more often, and sooner, because the surface is reachable from any browser without anyone hosting a live session and without a technical step, while the trust model keeps its shape: abcdesign.app stays a static page, sign-in goes through the team's own GitHub App and the team's relay (adr-2610091016270711, adr-2610161400542916), and each change lands only as a pull request or an issue the facilitator sees.

## Scope Conditions

- On abcdesign.app, a project whose team has registered its own GitHub App, runs its own relay holding the App's secret, and has granted the product thinker write access to the repository. The page there signs in through GitHub's web flow alone, through that relay (adr-2610161400542916). A team set up with the device flow only cannot sign in here.
- On abcdesign.app, a project not marked sensitive. A sensitive project is in scope only through the same pages served locally, on the host's own computer (the fifth criterion), and nothing of it reaches abcdesign.app.
- People with write access only. A guest who joins a live session with just a name keeps that route (itd-2610091016262335), and this standing surface has no guest path (dcn-2612100718327151). The product thinker confirms this at planning.
- The brief first; intents and acceptance criteria follow once the brief surface ships.
- Mocks are judged and commented on, never edited, on this surface.
- Ordering ideas and approving intents are not part of this intent. Both are proposed for the dashboard in the drafts itd-2610070550516046 and itd-2610040740122709.

## Acceptance Criteria

- Given a product thinker with write access to a project whose team App is installed and whose team relay is running, when they sign in on abcdesign.app and pick the project, then they reach abcdesign.app/<owner>/<repo>/brief/ and /mock/ without installing or configuring anything.
- Given no live session is running, when the product thinker proposes a change to a brief sentence and confirms it, then the change lands as a pull request in the team's repository attributed to them, signed in through the team's App, with no abcd-run server in between.
- Given a mock round is open, when the product thinker picks a mock, optionally says why, and may leave a comment, then the judgement reaches the facilitator, attributed to them, saved into the project's record as a pull request or an issue.
- Given the product thinker opens abcd's dashboard, when it loads, then it shows what waits on them first and keeps the brief read only, with links to Brief and Mocks on abcdesign.app, or to the locally served pages for a sensitive project; nothing on the dashboard changes the brief.
- Given a project marked sensitive, when the product thinker opens Brief or Mocks, then the pages are served locally, on the host's own computer, and no request reaches abcdesign.app.

## Open Questions

- resolved: which surface the product thinker opens first. The product thinker ruled on 9 December 2026 that the dashboard opens first, with Brief and Mocks as links leading to abcdesign.app.
- Where a mock round's artefacts and the product thinker's judgements are stored, so a static page can read and write them: settled with itd-2610171228577260 before planning.
- How the page holds the GitHub token over a working day, when no one hosts a live session, and how a refresh goes through the team's relay. A standing surface holds a user token for a working day rather than a call's length. GitHub's refresh of a user access token needs the App's client secret, so only the team's relay can make that call for the page. Today the brief's session chapter (`.abcd/development/brief/04-surfaces/37-session.md`) keeps the token in the page's memory only, and gives the relay no refresh route and no token at rest. Either answer changes that chapter.
- Which local server serves Brief and Mocks for a sensitive project: the dashboard, or the session relay, which already serves a sensitive project's page locally with `abcd session start` (adr-2610161400542916). Serving them from the dashboard goes beyond what adr-2610032150581128 grants it today, and so would ordering and approving on the dashboard. Each needs an amendment to that ADR before a spec. Serving the pages from the dashboard would also reverse the dashboard's read-only brief (itd-2610032150577708 decision 93). That decision is the product thinker's ruling, so only a new ruling of theirs reverses it, and they confirm at planning whether it should.

## Typed Links

- **builds on `itd-2610091016262335`** (a team edits its brief together live during a call): this intent widens that session page into a standing authoring surface, still static, still landing every change as a pull request or an issue.
- **builds on `itd-2610171228577260`** (abcd runs design rounds end to end): that draft owns how a mock round is produced; this intent owns the surface where the product thinker judges and comments on a round.
- **related `itd-2610032150577708`** (the product thinker's dashboard): its decision 93 keeps the brief read only on the dashboard and links to the editor. This intent keeps that: the dashboard opens first and links out to Brief and Mocks, and every edit happens on those pages.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
