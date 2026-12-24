---
id: dcn-2612162243070521
slug: the-product-thinker-ruled-on-16-dec-2026
date: 2026-12-16
door: two-way
risk: low
reverse: "Restore the re-author workflow and remove the bot from the attribution check"
on_auto: true
---
2026-12-16 — The product thinker ruled on 16 Dec 2026 that dependabot authors its own dependency updates: the attribution check admits that one bot as author and committer on a commit inside the bound the re-author workflow already declares (one commit, on a dependabot branch of this repository, only modifying the files its row names), and no other machine. This reverses their ruling of 22 Sep 2026 and adr-2609292116133348 (re-author each bump as the owner, the App only pushing), which an amending ADR records. The re-author workflow, its script and its declaration retire; the App and its two Dependabot secrets are the person's to delete. Grounds: the history then says truthfully who wrote the change, and the App, its key and a force-push exception on the bot's branches all go; the cost is the bot in the contributor list and the first exception to the every-commit-by-a-person rule.
