---
schema_version: 1
id: "iss-2612240537541421"
slug: "a-person-whose-subscription-allows-paid"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/claude.go"
remedy: "First, words only, which makes the rest minor: the drive's plan, `commands/drain.md` and `commands/agents.md` say that usage credits, where on, are spent past the limit, and to switch them off or cap them at the provider; `no money spent` becomes `may still be billed`, since a cost abcd books to no named key may be billed all the same. Then read `isUsingOverage`, whatever the status. If true, the stage finishes, its cost is booked as possibly billed, and the drive waits for the reset; a probe answered on credits ends no wait. Only show `overageStatus`. Test, failing first: a stand-in stream with `isUsingOverage` true."
---

A person whose subscription allows paid use past its limit (the provider calls it usage credits) can pay during `abcd drain --drive` while abcd says that no money was spent. The provider's help page says that with credits on, requests past the limit go on at pay-as-you-go prices, in the harness too. The drive then meets no limit to wait for and works on until the monthly limit or the balance in that account is used up. The launch ledger books such launches as the subscription's, and `abcd agents` shows their cost as `no money spent`. `commands/drain.md` says that a drive runs on a subscription alone, and the start refuses an API key until a limit on its spending exists. Neither names credits. `claudeLimitState` reads only the status, reset and window of a limit event. One recorded headless run that met a limit also shows `isUsingOverage` (false) and `overageStatus` (rejected). An account without credits is not affected. Read in the code; a stream with credits in use has not been seen.

Added 24 December 2026: The first step is done. The short start of `abcd drain --drive` says that usage credits may be billed; its full plan, the help of `abcd drain`, `commands/drain.md` and `commands/agents.md` say that usage credits, where on, are billed past the plan's limit, and to switch them off or cap them; `no money spent` now reads `may still be billed`. So the record is minor, as its remedy says (dcn-2612241110225004). Reading `isUsingOverage` stays open: abcd does not notice the credits and does not stop for them. The drive's line `the subscription's rate limit has lifted: a probe was answered` is left for that step too, since the probe does not read whether it was answered on credits.
