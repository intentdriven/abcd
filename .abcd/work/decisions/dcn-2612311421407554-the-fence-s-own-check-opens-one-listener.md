---
id: dcn-2612311421407554
slug: the-fence-s-own-check-opens-one-listener
date: 2026-12-31
door: two-way
risk: low
reverse: "remove the listener from internal/core/fence/srt/trial.go and its probeListeners entry, amend adr-2610032150581128 again, and record a new decision"
files: [".abcd/development/decisions/adrs/2610032150581128-abcd-is-reachable-on-a-network-only.md", "internal/core/fence/srt/trial.go", "internal/surface/dashboard/listener_boundary_test.go", ".abcd/development/brief/02-constraints/03-invariants.md"]
rule_texts: none
on_auto: true
---
2026-12-31 — The fence's own check opens one listener, so that it sees the fence refuse a connection as well as a read and a write. It listens on 127.0.0.1 alone, at a port the system picks, for the length of one trial; it carries a random word and nothing else, sends nothing, and is closed by a defer in the function that opens it. adr-2610032150581128 is amended to admit it and the listener test holds the file to that form. Grounds: abcd puts a fence up on the strength of one trial launch, so what the fence has to refuse is tried in that launch.
