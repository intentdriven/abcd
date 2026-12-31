---
schema_version: 1
id: "iss-2612312000411027"
slug: "peers-comments-name-a-superseded"
severity: "nitpick"
category: "drift"
source: "agent-finding"
found_during: "small checks after the v0.19.4 release"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/peers/peers.go"
remedy: "Name itd-2610170634394993, or no intent, in the two comments and in the sentence of the brief, and delete SourceRegister, so that a search of internal/ and the brief for itd-2609150819440345 finds nothing and the peers package still builds and passes its tests."
---

Two comments in the peers package name a superseded intent as the one that fills the register slot.

internal/core/peers/peers.go, in the package comment and over SourceRegister, names itd-2609150819440345 as the register that holds claims across accounts and machines. That intent was superseded by itd-2610170634394993 on 17 October 2026. Nothing uses the constant SourceRegister. The brief chapter 04-surfaces/08-abcd.md names the same old intent for the third source it says is empty.
