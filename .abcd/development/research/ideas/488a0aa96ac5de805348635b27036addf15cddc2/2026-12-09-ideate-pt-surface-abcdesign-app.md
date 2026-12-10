# Ideate verdict — pt-surface-abcdesign-app

**Verdict: reframed.** Recorded on 2026-12-09 by abcd's idea-admission protocol —
primary-source research, a grill against the existing record, and an
independent adversarial review. This record exists so the idea is not
re-litigated: it stands whether the idea lived or died.

## The idea

The product thinker has two main surfaces, the brief (with its intents and acceptance criteria) and design mocks, both on abcdesign.app: after a GitHub sign-in they see two boxes, Brief and Mocks, leading to abcdesign.app/brief/ and abcdesign.app/mock/, where they edit, revise and comment on the content. abcdesign.app becomes the product thinker's main surface.

## Where the idea came from

No source: the idea entered the gauntlet with nothing behind it but its own words.

## Leg 1 — Primary-source research

Every load-bearing claim checked against its primary source, never a
secondary citation. A claim marked quoted was checked only against the
source the idea came from, which proves the quotation and not the claim.

| Claim | Primary source | Finding |
|---|---|---|
| A GitHub App user access token signs a user in and gives per-repository push or pull permission with no OAuth scope, only on repositories where the app is installed. | https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-user-access-token-for-a-github-app | verified |
| An app acting for a user can commit on a branch and open a pull request attributed to that user. | https://docs.github.com/en/rest/git/commits | verified |
| GitHub's API keeps line-level comments on a file in a pull request. | https://docs.github.com/en/rest/pulls/comments | verified |
| Yjs co-edits text live as a CRDT with no central authority; it has no Markdown-specific binding. | https://docs.yjs.dev/ | verified |
| A browser can call GitHub's REST API directly (CORS open to any origin), but GitHub warns browser-held tokens are hard to secure and the code-for-token exchange needs a server or PKCE. | https://docs.github.com/en/rest/using-the-rest-api/using-cors-and-jsonp-to-make-cross-origin-requests | verified |
| User access tokens expire after 8 hours by default; the refresh token lasts 6 months. | https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/refreshing-user-access-tokens | verified |

## Leg 2 — Record grill

Does the brief, an intent, an ADR, or a principle already cover,
contradict, or supersede this idea? Every hit is cited by record id, and
every id resolved in this repository when the verdict was recorded.

| Record | Relation | Note |
|---|---|---|
| itd-2610091016262335 | covered | Planned brief editor at `abcdesign.app/<owner>/<repo>/brief/` with GitHub sign-in, comments, suggestions and history; but scoped to the brief only during a live session, intents later, and a sensitive local project sends nothing to abcdesign.app (partly contradicts). |
| itd-2610032150577708 | contradicted | Planned: the PT's main surface is the local dashboard over Tailscale, showing what waits on them; the brief is read only there and links to the abcdesign.app editor (decision 93). Principle facilitator-default-thinker-optional also bears here: every surface addresses the facilitator by default. |
| adr-2610091016270711 | covered | Sign-in through the team's own GitHub App; a change lands only as a PR or issue; abcdesign.app is static and abcd runs no server. |
| adr-2610161400542916 | covered | The page asks nobody for technical input; local sessions never touch abcdesign.app. |
| adr-2610032150581128 | contradicted | abcd is network-reachable only through the dashboard and the session relay. |
| adr-2610142147242544 | covered | abcdesign.app is where a team edits its brief. |
| itd-2610171228577260 | covered | Draft: design rounds where the PT judges mocks move onto abcdesign.app. |
| itd-2610161733316518 | covered | Decision 23: abcdesign.app grows through session kinds; comparing mocks two at a time is captured as an issue. |
| itd-2610070550516046 | contradicted | Draft: the PT's overview of brief and intents sits on the dashboard. |
| itd-2610040740122709 | contradicted | Draft: rewriting the brief and approving intents placed on the dashboard. |
| dcn-2612041633549952 | covered | Notes on brief sentences and Still right move to the abcdesign.app editor. |

### Searches

| Terms | Places | Count |
|---|---|---|
| abcdesign | .abcd/development/; .abcd/work/decisions/ | 28 |
| mock-up; mockup; design mock | .abcd/development/; .abcd/work/decisions/ | 17 |
| dashboard | .abcd/development/; .abcd/work/decisions/ | 123 |
| Tailscale | .abcd/development/; .abcd/work/decisions/ | 28 |
| brief edit | .abcd/development/; .abcd/work/decisions/ | 37 |
| GitHub App | .abcd/development/; .abcd/work/decisions/ | 45 |
| sign in; OAuth | .abcd/development/; .abcd/work/decisions/ | 47 |
| session page | .abcd/development/; .abcd/work/decisions/ | 13 |
| product thinker surface; PT surface; acceptance criteria editor | .abcd/development/; .abcd/work/decisions/ | 0 |
| design lab; design round | .abcd/development/; .abcd/work/decisions/ | 10 |
| abcdesign.app/mock; abcdesign.app/brief | .abcd/development/; .abcd/work/decisions/ | 0 |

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

- **survived** — The need is unreal: the PT already has surfaces.
- **partial** — Main surface conflicts with the planned dashboard as the PT's home for what waits on them (itd-2610032150577708).
- **partial** — A standing home breaks abcd runs no server and holds no key (adr-2610091016270711); it survives only as a static page reading GitHub from the browser with the team's relay doing the token exchange.
- **partial** — A sensitive or local project sends nothing to abcdesign.app, so the surface cannot be universal.
- **partial** — Sign-in needs the team's own App and relay per repository; a bare landing page has no app to sign in to.
- **partial** — The /brief/ and /mock/ paths drop owner and repo.
- **survived** — Edit and comment as a standing mode must land as PRs or issues while hiding every PR mechanic.
- **partial** — Hosted competitors with real backends would offer the same two boxes; abcd's edge is the record and trust rules, not the editor.
- **partial** — Mocks do not live in the record; editing a mock is undefined and storage is unstated.
- **partial** — Two surfaces understates what the PT owns: intents and answering what waits.
- **survived** — A PT-only site breaks facilitator-default-thinker-optional.
- **partial** — The idea silently picks a winner over the dashboard drafts itd-2610040740122709 and itd-2610070550516046.

What the idea implies building:

- A standing, no-session read and edit mode on abcdesign.app reading GitHub from the browser
- An intents and acceptance-criteria editor
- A mock session kind: storage, gallery, judging, comment anchors
- A project picker after sign-in with per-team app and relay discovery
- Token handling with no abcd server (PKCE or the team's relay, refresh)
- A plain-words comment layer over PRs and issues
- A local twin of the same pages for sensitive projects

Sources consulted: itd-2610091016262335, itd-2610032150577708, itd-2610171228577260, itd-2610161733316518, itd-2610070550516046, itd-2610040740122709, adr-2610091016270711, adr-2610161400542916, adr-2610032150581128, adr-2610142147242544.

### Reviewer reviewer-b — reframed

- **partial** — Two main surfaces: the dashboard plan is not retired.
- **partial** — Sensitive projects have no main surface unless pages are also served locally.
- **partial** — A main surface must work with nobody hosting, against no server and no key; solvable with PKCE or a team relay and saving as a PR.
- **survived** — Approvals over the public internet against adr-2610032150581128; holds only if kept to edit, revise and comment landing as PRs or issues.
- **survived** — AI app builders win on immediacy; abcd's claim is the record in the team's repo with a facilitator in the loop.
- **partial** — Hosted spec and design-review tools already offer sign-in and comments; the idea does not state its edge, structured intents and criteria that feed the build.
- **partial** — Need beyond live calls and away-from-tailnet use is unevidenced.
- **survived** — A PT-only surface is fine as the optional layer if each change lands as a facilitator-complete PR.
- **partial** — Editing mocks implies a design tool where others win; judging rounds is defensible.
- **partial** — Wording: main surface is unbounded, paths drop owner and repo, GitHub-only sign-in excludes guests.
- **partial** — A browser-held token on an always-on surface widens exposure from a call's length to daily.

What the idea implies building:

- Asynchronous editing with no live session, saved as a PR
- A repo picker with per-repo routes
- A locally served twin for sensitive projects
- Sign-in with no abcd-held secret and hardened token storage
- Structured editing of intents and acceptance criteria
- A mock store with round, comment and verdict records
- A ruling on the split with the dashboard
- A guest path, or a decision to drop guests

Sources consulted: itd-2610091016262335, itd-2610032150577708, itd-2610171228577260, itd-2610070550516046, itd-2610040740122709, adr-2610091016270711, adr-2610032150581128, adr-2610161400542916.

The reviewers agree, so no ruling was needed.

## Rejected alternatives

- **abcdesign.app as the single main surface, retiring the dashboard** — Approvals and the waiting queue would cross the public internet against adr-2610032150581128, and sensitive projects would have no surface.
- **Bare /brief/ and /mock/ routes with one abcd-run GitHub App** — abcd would hold a secret, against adr-2610091016270711, and multi-project teams need owner and repo in the path.
- **Editing mocks in the browser** — Design tools and app builders win outright; judging and commenting on rounds is what the record (itd-2610171228577260) needs.

## The reframing

abcdesign.app is the product thinker's authoring surface for the two things they shape: after GitHub sign-in through the team's own App, they pick a project and, at `abcdesign.app/<owner>/<repo>/brief/` and /mock/, propose changes to the brief, then its intents and acceptance criteria, and judge and comment on mock rounds rather than edit mocks, with or without a live session. The page stays static, abcd holds no key, and every change lands as a PR or issue. The dashboard stays the PT's surface for what waits on them, ordering and approvals; a sensitive project gets the same pages served locally; and the intent says which of the two the PT opens first.

## What follows

The idea as posed does not survive, but the reframing recorded above
does. Any graduation to a draft intent carries the reframing, not the
original wording.
