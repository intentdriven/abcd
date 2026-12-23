---
id: dcn-2612231716334713
slug: the-two-last-bundles-before-the-next
date: 2026-12-23
door: two-way
risk: low
reverse: "Take one of the two bundles out of the joined head again; each still exists as a branch."
on_auto: true
---
2026-12-23 — The two last bundles before the next release land as one pull request. The second release bundle, which holds the branches with the repairs that hold the release, and the bundle with the review command, the lane fixes and the records of the day are merged into one head. Both hold the release, both were reviewed as joined trees, they merge without a conflict, and the race stage, which only one run at a time may use, takes nearly two hours for each. One review pair takes a joined look that reads what changed in both since their last look and how the two meet. This goes beyond the limit of four code branches of dcn-2612230902306984 for this one release, as dcn-2612231534545880 and dcn-2612231636491413 did before it.
