---
id: dcn-2612100550191154
slug: the-person-ruled-on-10-december-that-the
date: 2026-12-10
on_auto: true
---
2026-12-10 — The person ruled on 10 December that the fixed rule that a model never reviews a change it wrote becomes a repository setting, the self-review rule: when it is on, the model that wrote a change may not review it. It is off by default, so each repository decides it alongside its own model floor, and abcd's own repository turns it on in its .abcd/config.json as a visible choice. Where the rule is on and the floor leaves no other model at the reviewer's tier (the only model there wrote the change), the self-review fallback of dcn-2612100557383103 decides what happens; with that fallback off, the run stops with one line naming the floor and both settings, instead of retrying or hanging. Grounds: a repository floor can leave one model at a tier, and the fixed rule then makes every review impossible, which the repository could not resolve; the 14 November decision dcn-2611140407301478 built the rule and nothing in the record bars changing it. Reversal: make the self-review rule on by default, which restores today's behaviour in every repository, or remove the setting, as its own decision.
