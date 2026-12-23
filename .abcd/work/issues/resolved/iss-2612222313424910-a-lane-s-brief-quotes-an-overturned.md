---
schema_version: 1
id: "iss-2612222313424910"
slug: "a-lane-s-brief-quotes-an-overturned"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "aligning abcd with current best practice on specifications and agents, 22 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/brief.go"
remedy: "Under each decision a brief quotes, name every later decision that names it, by id and path, and say when a review withdrew it; print each cited ADR's status. State the fact and send the implementer to the later record, never judge from the prose which rule won. A test renders a brief whose quoted decision is named by a later one that does not name the intent, and finds the later one listed."
resolution: "A lane's brief now names, under each decision it quotes, every later decision whose text names it, by id and path, says when a review withdrew a decision, and gives a cited ADR's status and the record that replaced it; it does not judge which decision holds."
impact: fix
---

A lane's brief quotes an overturned decision as if it were in force. The loop's brief (decisionsNaming and namedDecisions.render in internal/core/implement/loop/brief.go) prints every decision record naming the lane's intent, spec or issue, in id order, with its text alone: it does not say that a later decision names, narrows or replaces the one quoted, and a later decision that does not itself name the intent is left out altogether, so the implementer sees only the overturned rule. It does not say either that a review withdrew a decision (verdict kept), and a cited ADR is listed by title and path with no status. Example: itd-2612081252093459's brief quotes dcn-2612081327573585 with no mark, although dcn-2612131637023499 replaces part of it. A text count over the store on 22 Dec found 38 pairs, across the planned and draft intents, in which a quoted decision is changed by a later one, and in 9 of them the later one is not in the brief.

## Grounds

- pursued: an implementer reads the later record before building on the one it changed; shown wrong if a lane still builds on an overturned decision that its brief marked
