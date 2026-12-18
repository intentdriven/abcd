---
id: dcn-2612181527597743
slug: abcd-land-review-keeps-the-review
date: 2026-12-18
on_auto: true
---
2026-12-18 — abcd land review keeps the review subcommand although it shadows a branch named review; commands/land.md says such a branch is landed by checking it out and running a bare abcd land. Grounds: the Opus review of the one-shot reviewer (iss-2612181439175637) found the shadowing; a branch named review is rare, a workaround exists, and renaming the verb would break the name the person asked for. Reverse by renaming the subcommand or adding a --branch flag to land.
