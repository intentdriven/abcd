---
id: prn-each-role-its-own-surface
claim_type: criterion
reference: "each person's menu and each verb's output"
comparison: "The facilitator-first stance it replaces, and reversing that default for every surface, both weighed by the product thinker on 2026-12-18."
evidence: [dcn-2612181357376227, dcn-2612251401449816]
---
# Each role its own surface, the product thinker first

**The rule.** Every abcd surface (a verb's menu and output, an intent, a
verdict, a report, a dashboard view) addresses the role it serves. The two
roles also have homes. The product thinker's is the web: the dashboard,
together with abcdesign.app (a local copy counts). The technical facilitator's
is the terminal. In the terminal and in a coding host's session the product
thinker is not the default role; everywhere else they are, so a dashboard opens
on their view. Bare `abcd` is held back: it still opens their view, and changes
to the facilitator's, with theirs on request, only once the dashboard's steps
for the current build and for waiting items have been released. A role view of
`abcd`'s help, when one is built, takes the same default; today the help is a
single list for people. The product thinker's surfaces (the dashboard's
product-thinker view and the handful of verbs that follow their loop: the
board, the intent, the build, the verdict, the decision and the handover) speak
in outcomes and choices. The technical facilitator's surfaces speak in
mechanics: what changed, where it lives, what it touches, what to do next.
Agents' verbs address agents and are never shown to a person's menu. One switch
moves a person between the two views. With auto on for the facilitator, their
view keeps back everything that is not a person's to do, leaving the return of
the role and the acts a command page reserves to the person. Someone who wants
to see abcd at work can turn on a detail mode in their own settings, which no
repository's settings can turn on for them; the mode and its setting are still to
be built. It brings back all that the view
holds, later additions included. It lets a person see more, as far as their
device is allowed, and gives no one a new right to act.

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
  reading for whichever role it opens on, with the other reading one switch
  away, clearly delimited, never interleaved. For the web and for an intent
  that is the product thinker. For the terminal board it is whatever default
  the rule above gives.
- Generated surfaces follow the role they are generated for: the
  decomposition table and a validator's routing list serve the facilitator; a
  verdict explained for the product thinker serves the product thinker.
- A coding host's session (the reference host's slash menu, and any host
  abcd's plugin reaches) is the facilitator's ground: a person working there
  is technical, so its menu lists the product thinker's and the
  facilitator's verbs together, and only agents' verbs stay out of it. The
  role views apply to the command line and the dashboard. The web is where the
  product thinker works. They may also sit at a terminal beside a person acting
  as the facilitator, who can then put the product thinker's questions to them,
  help them through and type in their answers. Only a human being in that role may
  answer for them like that, never an agent. Such an answer goes on record as
  the product thinker's, with the facilitator named as the one who entered it.
  A reply the product thinker has themselves given in a session is another
  matter: an agent may put it on record, as the command pages direct, keeping
  the meaning of what they truly replied and inventing nothing. abcd on auto
  never answers in their name; its own decisions are recorded as abcd's.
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
a surface per role over reversing the old default for every surface. A second
ruling, of 2026-12-25, gave the product thinker the web and the facilitator the
terminal, and brought in the detail mode. It undoes the first one only where
that made the product thinker the default on the command line. Two further
points are the technical facilitator's: that no agent ever answers for the
product thinker, and, open to the product thinker's reversal, that bare `abcd`
changes once steps 12 and 13 of spc-2610040741034208 are released
(dcn-2612251401449816).
