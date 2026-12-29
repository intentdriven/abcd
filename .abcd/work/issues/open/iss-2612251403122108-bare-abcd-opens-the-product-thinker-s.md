---
schema_version: 1
id: "iss-2612251403122108"
slug: "bare-abcd-opens-the-product-thinker-s"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "Wait for spc-2610040741034208 to have released its steps 12 and 13, have the change confirmed by the product thinker, then make the view flag default to the facilitator and update with it decision 8, criteria A1 and A2 and the press release of itd-2610031214560142, spec spc-2610031844142274, criterion B1 of itd-2610031215002409 and its spec spc-2610031844158884, the README's picture of bare abcd, the command page, the brief's chapters 04-surfaces/08-abcd.md and 29-report.md and the principle each-role-its-own-surface; leave the help's role view to the draft itd-2612181357425636, as separate work."
---

Bare abcd opens the product thinker's view. It is due to change to the facilitator's, and no planned intent or spec holds that change. Under dcn-2612251401449816 the change waits for the release with steps 12 and 13 of spc-2610040741034208, the parts showing the current build and what is waiting for you. From that release the product thinker's view has to be asked for. The technical facilitator settled this while the product thinker was away, so the product thinker may still confirm or reverse it.

Today's default is written into these places:

- the intent itd-2610031214560142 (decision 8, criteria A1 and A2, the press release) and its spec spc-2610031844142274
- the menu under the board: criterion B1 of itd-2610031215002409, whose third option opens the facilitator's view, and its spec spc-2610031844158884
- the view flag in internal/surface/cli/cli.go
- the picture of bare abcd in the README and the bare command's page
- the brief's chapters 04-surfaces/08-abcd.md and 29-report.md
- the principle each-role-its-own-surface

The later default is stated by dcn-2612251401449816, by that principle and by a proposed criterion of the draft itd-2612181357425636. The help has nothing to change yet, since it shows people one list whatever their role (internal/surface/cli/helpgroups.go).
