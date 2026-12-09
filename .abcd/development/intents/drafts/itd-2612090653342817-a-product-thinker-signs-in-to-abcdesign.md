---
id: itd-2612090653342817
slug: a-product-thinker-signs-in-to-abcdesign
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2610091016262335, itd-2610171228577260]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A product thinker shapes the brief and judges mock rounds on abcdesign.app

## Press Release

> A product thinker signs in to abcdesign.app with GitHub through the team's own App, picks a project, and at abcdesign.app/<owner>/<repo>/brief/ and /mock/ proposes changes to the brief (later its intents and acceptance criteria) and judges and comments on mock rounds, with or without a live session. The page stays static, abcd holds no key, and every change lands as a pull request or an issue (adr-2610091016270711). The dashboard over Tailscale stays the product thinker's home, opened first, for what waits on them, ordering and approvals (adr-2610032150581128), with Brief and Mocks as tiles leading to abcdesign.app; a sensitive project gets the same pages served locally. Refines itd-2610091016262335; admitted by a reframed ideate verdict of 9 December 2026.

## Why This Matters

A product thinker shapes two things in a project: what it promises (the brief, then its intents and their acceptance criteria) and how it looks (mock rounds). Today the brief can be edited only during a live session someone hosts, and mocks are judged in labs outside the repository, so the person who owns those decisions has no place of their own to make them. A standing authoring surface on abcdesign.app lets them propose and judge from any browser, on their own time, while every change still lands as reviewable work in the team's repository.

## Mechanism

We expect product thinkers to propose brief changes and judge mock rounds more often, and sooner, because the surface is reachable from any browser without a host online or a technical step, while the trust model keeps its shape: abcdesign.app stays a static page, sign-in goes through the team's own GitHub App (adr-2610091016270711), and each change lands only as a pull request or an issue the facilitator sees.

## Scope Conditions

- A project whose team has registered its own GitHub App and granted the product thinker write access to the repository.
- On abcdesign.app, a project not marked sensitive. A sensitive project is in scope only through the same pages served locally by the dashboard (the fifth criterion), and nothing of it reaches abcdesign.app.
- The brief first; intents and acceptance criteria follow once the brief surface ships.
- Mocks are judged and commented on, never edited, on this surface.

## Acceptance Criteria

- Given a product thinker with write access to a project whose team App is installed, when they sign in on abcdesign.app and pick the project, then they reach abcdesign.app/<owner>/<repo>/brief/ and /mock/ without installing or configuring anything.
- Given no live session is running, when the product thinker proposes a change to a brief sentence and confirms it, then the change lands as a pull request in the team's repository attributed to them, and the browser's requests go to GitHub through the team's App with no abcd-run server in between.
- Given a mock round is open, when the product thinker picks a mock and leaves a comment with an optional reason, then the judgement is recorded as an issue or a pull-request comment the facilitator can read.
- Given the product thinker opens abcd's dashboard, when it loads, then it shows what waits on them first, with Brief and Mocks as tiles leading to abcdesign.app, or to the locally served pages for a sensitive project.
- Given a project marked sensitive, when the product thinker opens Brief or Mocks, then the pages are served locally by the dashboard and no request reaches abcdesign.app.

## Open Questions

- resolved: which surface the product thinker opens first. The product thinker ruled on 9 December 2026 that the dashboard opens first, with Brief and Mocks as tiles leading to abcdesign.app.
- Where a mock round's artefacts and the product thinker's judgements are stored, so a static page can read and write them: settled with itd-2610171228577260 before planning.
- How the browser-held GitHub token is stored, refreshed and exchanged when no host is online: a standing surface holds a user token for a working day rather than a call's length, so the planning names the exchange route (PKCE or the team's relay) and the storage.
- Serving Brief and Mocks locally for a sensitive project, and the dashboard holding approvals, each go beyond what adr-2610032150581128 grants the dashboard today: both need an amendment to that ADR before a spec.

## Typed Links

- **builds on `itd-2610171228577260`** (abcd runs design rounds end to end): that draft owns how a mock round is produced; this intent owns the surface where the product thinker judges and comments on a round.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
