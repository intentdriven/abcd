---
id: dcn-2612241233112720
slug: while-the-away-record-holds-the-prompt
date: 2026-12-24
door: two-way
risk: low
reverse: "Send landing.AutoSessionLine beside the away block again and restore its wording."
files: ["internal/surface/cli/cli.go", "internal/core/landing/config.go", "internal/core/autonomy/lines.go"]
on_auto: true
---
2026-12-24 — While the away record holds, the prompt hook leaves the facilitator line out, because the away block and its one-line stand-in carry what it says; the stand-in gains a clause on landing finished work while the facilitator is on auto. This narrows dcn-2611231325027949, which put the line on every prompt whether or not the person is away: it stays on every prompt while the person is present, on a prompt that this session reads as the person's own, and wherever the away record could not be read, in a shorter wording that keeps its three statements. Grounds: the whole block already holds both paragraphs on what auto grants, a change of the facilitator's mode already sends the block whole again, the line grants nothing, and it cost 371 bytes on each of 574 prompts in one day's sessions. Its first ground stands where it still applies: with nobody away no check holds a session to it, so there it is only shortened. Decided by the technical facilitator on auto.
