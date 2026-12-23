---
schema_version: 1
id: "iss-2612181504252516"
slug: "abcd-ahoy-connect-asks-nothing-about"
severity: "major"
category: "ux"
source: "user-observation"
found_during: "vertex-route-1218"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_flow.go"
remedy: "connect asks for the account's weekly spending limit as one of its questions, saving it only in the person's machine config beside the block (never a committed file), with a shipped default of USD 1 a week for a Vertex account when the person gives none (the person's ruling of 18 Dec, recorded in dcn-2612181503259527 as an amendment of adr-2611011231015519 for Vertex accounts alone; another metered account with no limit set stays refused); re-running connect for a block already connected offers to set or change it; every route that spends the block (runner launches and the one-shot land review) sums the week's priced spend per block and refuses to start once the limit is reached, naming the block and the setting; before each launch it reserves that launch's per-run ceiling against what is left of the week and refuses a launch whose ceiling does not fit, stops a run past its ceiling, and charges a run whose cost cannot be read its whole ceiling (adr-2611011231015519, dcn-2612181440273922). Build on what exists: the runner's per-run cost reports (internal/core/runner/spend.go) and the experiment's spend_cap money type (internal/core/matrix/cap.go), adding a per-block weekly ledger rather than a second pricing path"
related_intents: [itd-2612161413391767]
---

abcd ahoy connect asks nothing about spending: a provider account connected for a metered route (a Vertex block among them) carries no weekly spending limit, so nothing stops a Gemini route from spending past what the person allows. The runner prices each opencode run from its step reports (spc-2612160118357936 step 5) but holds no per-account weekly total, and an account connected before the limit existed has no way to set one.
