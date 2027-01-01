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
remedy: "In session.js, drop the co-author lines from composeTrailers and the participant line and per-passage names from prBody, say in the commit and the pull request that they were written together on abcdesign.app, offer the record of who changed which passage for download at publishing and at session end with a reminder that the site stores nothing, and ask whether AI helped so both carry the Assisted-by line in an accepted form; keep the guests' approval lines and the check's co-author rule. Test: the generated commit and body pass scripts/check-attribution.sh for one author and for two, with AI help and without."
---

The commit and the pull request a live session writes fail this repository's own attribution check, for one author and for two. Neither the commit message nor the body carries an Assisted-by trailer, and with a second credited member the commit carries a Co-authored-by line, which scripts/check-attribution.sh refuses for anyone, a person included. The closed spec spc-2610141709430146 and its intent require those co-author lines, and itd-2610091016262335 asks only about Approved-by.

Note, 2027-01-01: the product thinker has ruled on what a change published from abcdesign.app names (dcn-2701012350014265). Settled: the person who publishes is the author; there are no co-author lines, so the check's rule against them stays as it is; there is no list of who took part; the change says it was written together on abcdesign.app; the guests' approval lines stay; the page asks whether AI helped; and everyone in the session can download who changed which passage, at publishing and at session end, from a site that stores nothing. To be built, all of it in the page: the page today writes the co-author lines, a participant line and the names against each changed passage (which together amount to that list), does not say where the change was written, offers no such download and asks nothing about AI. The accepted forms of the Assisted-by line name a vendor and model version when AI helped, so a yes needs those too; how the page gets them is for the build. The ruling does not speak of a session served from the host's own computer, or of the route that sends one issue per change.
