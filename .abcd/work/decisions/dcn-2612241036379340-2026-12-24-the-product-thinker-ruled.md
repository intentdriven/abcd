---
id: dcn-2612241036379340
slug: 2026-12-24-the-product-thinker-ruled
date: 2026-12-24
door: two-way
risk: low
reverse: "Restore the scaffold's re-author flag, templates and the reland command from history, and supersede the ADR that records this"
on_auto: true
---
2026-12-24 — The product thinker ruled that in every repository abcd manages, dependabot is the author of its own dependency updates, as it already is in abcd's own. abcd offers no way to put a person's name on them instead, and nothing abcd sets up or runs force-pushes (read by the technical facilitator as: moves an existing ref to a commit that does not descend from its tip; a leased deletion of a spent branch is none). This reverses the last sentence of item 6 of adr-2612162248157957, which kept the re-author workflow on offer to managed repositories, and it takes the hand route with it: the command that lands a bump again as a person's commit goes too, since it is the same alternative done by hand (that reading is the technical facilitator's). Grounds: the history then says truthfully who wrote each update everywhere, a managed repository needs no App or stored key for it, and no branch another party writes to is overwritten. A managed repository gets no attribution gate from abcd, so nothing abcd sets up can stop the bot's update for being the bot's, except the old workflow where it is still installed, and nothing has to be laid in the workflow's place. The change is itself built as a planned intent; until it ships, the old workflow is still on offer.
