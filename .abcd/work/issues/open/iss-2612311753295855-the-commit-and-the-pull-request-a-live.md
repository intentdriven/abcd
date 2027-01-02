---
schema_version: 1
id: "iss-2612311753295855"
slug: "the-commit-and-the-pull-request-a-live"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/web/session.js"
remedy: "Only for a change published from abcdesign.app, in session.js: drop the co-author lines from composeTrailers and the participant line and per-passage names from prBody; say in the commit and the pull request that they were written together on abcdesign.app; keep the guests' approval lines, the line saying that a passage could not be credited, and the check's co-author rule; tell a guest before joining, and a member before applying a guest's change, that these names are published, and reword sendIntroPR and finishHelp, which promise to name everyone; offer everyone in the session, guests too, the JSON export itd-2610091016262335 already rules on, at publishing and at session end, with a reminder that the site stores nothing; ask whether AI helped with anybody's text, with not sure as an answer, never writing that no AI was used unless the publisher says so for everyone, and carry the Assisted-by line in an accepted form (what a not-sure answer writes is for the builder's plan). Test, for a change published from abcdesign.app: the commit and body pass scripts/check-attribution.sh for one author and for two, with AI help and without; there is no list of participants; the sentence about abcdesign.app is present; the download is offered at publishing and at the end, with its reminder."
---

The commit and the pull request a live session writes fail this repository's own attribution check, for one author and for two. Neither the commit message nor the body carries an Assisted-by trailer, and with a second credited member the commit carries a Co-authored-by line, which scripts/check-attribution.sh refuses for anyone, a person included. The closed spec spc-2610141709430146 and its intent require those co-author lines, and itd-2610091016262335 asks only about Approved-by.

Note, 2027-01-01: the product thinker has ruled on what a change published from abcdesign.app names (dcn-2701012350014265). Settled there: the person who publishes is the author; there are no co-author lines, so the check's rule against them stays as it is; there is no list of who took part; the change says it was written together on abcdesign.app; the guests' approval lines stay; the page asks whether AI helped; and everyone in the session can download who changed which passage, at publishing and at session end, from a site that stores nothing.

To be built, all of it in the page: today it writes the co-author lines, a participant line and the names against each changed passage (which together amount to that list), does not say where the change was written, promises on two screens to name everyone, offers no such download and asks nothing about AI. The download is the JSON export already ruled on in itd-2610091016262335 (Decisions, the 2026-11-30 seventh round); the intent's note on its export question says who gets it and what it holds. The question about AI covers everybody's text in the session, and the publisher can answer that they are not sure. The accepted forms of the Assisted-by line name a vendor and model version when AI helped, so how the page gets those, and what it writes on a not-sure answer, stay open for the builder's plan.

Open until the product thinker rules on them: a session served from the host's own computer, and the route that sends one issue per change. Both keep what they write today, so a session on the host's own computer still writes the co-author lines the check refuses.
