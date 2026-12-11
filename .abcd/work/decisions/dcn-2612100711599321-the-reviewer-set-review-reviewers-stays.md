---
id: dcn-2612100711599321
slug: the-reviewer-set-review-reviewers-stays
date: 2026-12-10
on_auto: true
---
2026-12-10 — The reviewer set (review.reviewers) stays readable from a repository's own .abcd/config.json as well as the machine's, as it is read today; the class map and effort stay the machine's alone. A repository's reviewer policy is the repository's choice, in line with the 10 December ruling dcn-2612100550191154 that moved the self-review rule into the repository, and a change to that file lands only through a reviewed change like any other. The machine keeps its floor: a repository value must not bring a reviewer below the machine's reviewer floor; nothing yet confirms the floor binds a repository-set reviewer, and the follow-up checks it and adds the test. The drive's drift line already names a reviewer set that changed between runs; commands/drain.md is to say the repository layer counts, in the same follow-up that rewords the admission bound (iss-2612100655362954). Grounds: the second review of drivecfg-1209 raised it as unconfirmed and outside that diff (iss-2612100655354415). Reversal: read review.reviewers from the machine layer alone, as its own decision.
