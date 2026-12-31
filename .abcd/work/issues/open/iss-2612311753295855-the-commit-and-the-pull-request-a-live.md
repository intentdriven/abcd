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
remedy: "Needs a ruling first: whether a person may be credited as co-author, and what the page may declare about AI help when it cannot know, since a fixed declaration that no AI helped could be false; then change session.js's commit message and prBody, and the check's co-author rule if people may be credited. Test: the generated commit and body pass scripts/check-attribution.sh for one author and for two."
---

The commit and the pull request a live session writes fail this repository's own attribution check, for one author and for two. Neither the commit message nor the body carries an Assisted-by trailer, and with a second credited member the commit carries a Co-authored-by line, which scripts/check-attribution.sh refuses for anyone, a person included. The closed spec spc-2610141709430146 and its intent require those co-author lines, and itd-2610091016262335 asks only about Approved-by.
