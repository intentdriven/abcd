---
schema_version: 1
id: "iss-2612160833539606"
slug: "fenced-launch-misses-a-local-model"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "lab-261216075545-ba88380, step 1 of spc-2610161751056096"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "In step 10, start the harness through a command that clears NO_PROXY and no_proxy inside the fence where the route's endpoint is local, list that endpoint as host and port, never as a host alone, and have the spec, the guide and the readiness check say that a listed local server acts for the launch from outside the fence."
---

A fenced opencode launch cannot reach a model server on this computer although its host is on the list: srt sets NO_PROXY for local addresses, so the program goes round srt's proxy and the fence refuses it. With NO_PROXY and no_proxy cleared inside the fence it arrives. Clearing them should widen nothing, since the fence and the list still decide; that is argued and not tried, as no trial asked for a local address off the list with them cleared. A local host listed without a port opens every port of that host. Seen with srt 0.0.79 and 0.0.83 on macOS; nothing is built yet.

What the listing gives is more than answers from a model. The server runs outside the fence, and every command of the launch, not the harness alone, reaches everything it offers on that port. One that fetches from or sends to an address its caller names carries the launch off the list. On a launch with allowLocalBinding on (iss-2612160833346777) the port narrows nothing, since every local port is open.
