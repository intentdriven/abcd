---
id: dcn-2612230934389990
slug: a-copy-an-agent-tests-on-goes-in-a
date: 2026-12-23
door: two-way
risk: low
reverse: "State in itd-193 that the protocol assumes one agent for each scratch directory."
files: ["AGENTS.md", "internal/core/rules/defaults/rules.json", ".abcd/development/intents/disciplines/itd-193-a-verifier-works-on-a-copy-no-agent.md"]
on_auto: true
---
2026-12-23 — A copy an agent tests on goes in a directory that agent makes for itself: mktemp -d under ~/.abcd.noindex/<root-sha>/, or a named directory made with a plain mkdir, which fails when the name exists. It never takes a shared conventional name, and it is removed afterwards by its exact path. Every agent a session starts shares the host's one scratchpad, so two that choose one name overwrite each other. Grounds. Two collisions happened: two agents used one conventional subdirectory for a mutation-testing copy (iss-2609091829549814), and a release-gate checker reused another checker's names in its test repository (iss-2611040712338963). The operating system already guarantees the property: mkdtemp creates a uniquely named directory readable by its owner, and mkdir fails on a name that exists; the sources are cited in iss-2609091829549814. A registry or lock over scratch names would be a new mechanism where the primitive suffices.
