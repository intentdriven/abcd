---
id: prn-each-role-its-own-surface
claim_type: criterion
reference: "each person's menu and each verb's output"
comparison: "The facilitator-first stance it replaces, and reversing that default for every surface, both weighed by the product thinker on 2026-12-18."
evidence: [dcn-2612181357376227]
---
# Each role its own surface, the product thinker first

**The rule.** Every abcd surface (a verb's menu and output, an intent, a
verdict, a report, a dashboard view) addresses the role it serves, and the
product thinker is the default role on every surface, the command line
included (bare `abcd`, `--help` and each verb's output). The product thinker's surfaces (the
dashboard's product-thinker view and the handful of verbs that follow their
loop: the board, the intent, the build, the verdict, the decision and the
handover) speak in outcomes and choices. The technical facilitator's surfaces
speak in mechanics: what changed, where it lives, what it touches, what to do
next. Agents' verbs address agents and are never shown to a person's menu. A
person reaches the facilitator's surfaces through one switch; when the
facilitator is on auto, that switch offers taking the role back and the acts a
command page reserves to the person, nothing more.

**Why.** abcd is a kit for the product thinker: a prototype tried with people,
then a record an engineering team builds from. Its earlier stance put the
facilitator first and made the product thinker's framing an optional layer,
which suited an operator-run tool and leaves the person abcd is for to wade
through mechanics to reach a choice. Splitting by role, rather than layering
one role over the other, keeps each surface complete for the person using it:
the established practice for dual-audience design is to separate audiences
into distinct modes rather than blend them on one page (Diátaxis, this repo's
docs convention; progressive disclosure, NN/g).

**Bounds.**

- A surface is complete for its own role. The product thinker never needs the
  facilitator's mechanics to make their choice, and the facilitator never needs
  the product thinker's framing to take the next action.
- A surface that serves both roles (the board, an intent) leads with the
  product thinker's reading and keeps the mechanics one switch away, clearly
  delimited, never interleaved.
- Generated surfaces follow the role they are generated for: the
  decomposition table and a validator's routing list serve the facilitator; a
  verdict explained for the product thinker serves the product thinker.
- A coding host's session (the reference host's slash menu, and any host
  abcd's plugin reaches) is the facilitator's ground: a person working there
  is technical, so its menu lists the product thinker's and the
  facilitator's verbs together, and only agents' verbs stay out of it. The
  role views apply to the command line and the dashboard, where the product
  thinker works.
- A person may make the facilitator their own default in their personal
  configuration (`~/.abcd.noindex/config.json`), since they know what they
  are choosing; a repository's configuration never sets it, so no repository
  decides what another person is shown.
- The switch changes what a person is shown, never what abcd enforces: a
  check, a refusal or a reserved act holds the same in every view.

**Promotion.** Unenforced today (principle rung). Promotes to a discipline when
a test checks each person's menu by role and mode, and that no agent verb
reaches a person's menu.

**Where it was ruled.** The product thinker replaced the facilitator-first
stance with this one on 2026-12-18 (dcn-2612181357376227), choosing
a surface per role over reversing the old default for every surface.
