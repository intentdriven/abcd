---
id: dcn-2612251128164438
slug: the-review-figures-are-withheld-where
date: 2026-12-25
door: two-way
risk: low
reverse: "Show the figures on every landing, leaving out only embargo cases."
files: [".abcd/development/intents/planned/itd-2612161516007424-every-commit-and-pull-request-abcd.md"]
on_auto: true
---
2026-12-25 — Where a figure could lead someone to a weakness that has not been made public, abcd does not show the figures. Four cases call for this: the author or the run declares the landing private; the change carries a fix commit that an embargo record names; a security finding is not recorded as fixed; or there is no security verdict, or the last one is not a pass. Figures are also left out where the change's own record cannot give them without a guess, as where a hand round's reviewer has no declared role or a result has no finding count, since what is missing there may be a security verdict or finding. What appears instead is a single neutral line, the very one used where no round was recorded, so a reader of a hand landing cannot tell the cases apart. Two limits are accepted, and the person is to rule on them. Every run has rounds, so a neutral line on a run's change gives away that something is held back. And GitHub keeps in its edit history a block that went up before a later round made withholding necessary. No embargo record names a fix commit until someone records it, and in that time only the declaration protects a private fix. dcn-2612251120004607 is narrowed by this. Grounds: the draft's security review on 25 December found that a security round that failed, followed by a round for the fix, would show an onlooker where to search while no release yet held the fix, and adr-2610120558328615 allows nothing public to hint that an advisory exists. Taken on auto in the person's absence, and theirs to review when they plan itd-2612161516007424.
