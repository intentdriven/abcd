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
related_intents: [itd-2612161413391767]
remedy: "connect asks for the account's weekly spending limit as one of its questions, saving it only in the person's machine config beside the block (never a committed file), with a shipped default of USD 1 a week for a Vertex account when the person gives none (the person's ruling of 18 Dec, recorded in dcn-2612181503259527 as an amendment of adr-2611011231015519 for Vertex accounts alone; another metered account with no limit set stays refused); re-running connect for a block already connected offers to set or change it; every route that spends the block (runner launches and the one-shot land review) sums the week's priced spend per block and refuses to start once the limit is reached, naming the block and the setting; before each launch it reserves that launch's per-run ceiling against what is left of the week and refuses a launch whose ceiling does not fit, stops a run past its ceiling, and charges a run whose cost cannot be read its whole ceiling (adr-2611011231015519, dcn-2612181440273922). Build on what exists: the runner's per-run cost reports (internal/core/runner/spend.go) and the experiment's spend_cap money type (internal/core/matrix/cap.go), adding a per-block weekly ledger rather than a second pricing path"
deferred_after: v0.19.1
deferral_reason: "Still true: connect asks and keeps the weekly limit and the ledger that counts a week's spend exists, but no call and no launch is refused on it yet. It can wait one release: connect and its end screen say the limit is kept and not yet enforced. The refusal of a runner launch on a Vertex account waits on itd-2612161413391767 being delivered; the single calls and metered accounts of other kinds stay with this issue."
---

abcd ahoy connect asks a metered account's weekly spending limit and keeps it in the person's own machine config, and a ledger that sums a block's priced spend for a week exists (`internal/core/spendlimit`), but nothing records into it or asks it before spending: no call and no launch on a metered account is refused on a limit, so nothing stops spending past what the person allows. The runner prices each opencode run from its step reports (spc-2612160118357936 step 5) and that price reaches no weekly total.

The refusal of a runner launch on a Vertex account is carried by itd-2612161413391767; the single calls, the one-shot reviewer's among them, and metered accounts of other kinds stay with this issue (dcn-2612230204136164, dcn-2612230238264848).

## Deferral 2026-12-23

Deferred past v0.19.1: Still true: connect asks and keeps the weekly limit and the ledger that counts a week's spend exists, but no call and no launch is refused on it yet. It can wait one release: connect and its end screen say the limit is kept and not yet enforced. The refusal of a runner launch on a Vertex account waits on itd-2612161413391767 being delivered; the single calls and metered accounts of other kinds stay with this issue.

## Note, 24 December 2026, tenth round

A call abandoned at the wait for the first byte leaves no trace of what it may have cost. On 24 December 2026 a review call on a Vertex account was given up after five minutes and nothing was recorded, although the provider may bill what the model had produced until then. Where calls are counted against the limit, a call that ends without its usage has to be counted at what was held for it, not at nothing.
