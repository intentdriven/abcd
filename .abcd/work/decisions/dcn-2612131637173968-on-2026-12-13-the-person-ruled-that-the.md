---
id: dcn-2612131637173968
slug: on-2026-12-13-the-person-ruled-that-the
date: 2026-12-13
door: two-way
risk: low
reverse: "Record a decision granting a loopback exemption, and narrow the opt-in criterion of itd-2612100707088457 to endpoints off the machine."
files: [".abcd/development/intents/drafts/itd-2612100707088457-a-person-tries-an-openai-compatible.md"]
on_auto: true
---
2026-12-13 — On 2026-12-13 the person ruled that the opt-in to send a lane's contents to a model endpoint, which itd-2612100707088457 requires before its loop sends anything, covers every endpoint, a server on the person's own machine included: there is no exemption for localhost or a loopback address. This differs on purpose from itd-2609301918174237, whose file-bundle rules follow the provider's location; for the harness-less loop the opt-in is asked whatever the address. The opt-in is read from the person's own machine layer only, never from a repository. Grounds: abcd cannot see what a local server does with what it receives, since a local proxy may forward it to a hosted model, so an address on this machine proves nothing about where the contents go; one rule with no exemption is also the simpler one to state and to test.
