---
schema_version: 1
id: "iss-2612240948277257"
slug: "a-tighter-weekly-cap-set-in-a-repository"
severity: "minor"
category: "future-work-seed"
source: "plan-review"
found_during: "review of the Vertex ledger plan"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/planned/itd-2612232132490271-a-vertex-account-s-weekly-limit-holds.md"
remedy: "Read a repository's spending block as a restriction alone: for a provider block the person has, the lower of the person's figure and the repository's applies, one that is higher or names no such block is passed over with a warning, and a refusal names the file whose cap it is, with a test of each. Grounds: decision 2 and the consequences of adr-2612100728170293."
---

A tighter weekly cap set in a repository will be refused, not held to, once the spending block of itd-2612232132490271 is built. adr-2612100728170293 lets a cap from a layer other than the person's hold where it is tighter, as every restriction may. The plan refuses a repository's spending block whole instead (dcn-2612232234121708), so no call goes past such a figure, but every command there that reads the provider configuration is refused until the block is taken out: a provider call, a build, a drive and the start of a runner among them. A team that commits a lower figure to hold its members' spend stops all of these for each member, one with no provider set up included. Found when the plan was reviewed on 24 December.
