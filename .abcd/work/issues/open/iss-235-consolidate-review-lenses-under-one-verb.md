---
schema_version: 1
id: "iss-235"
slug: "consolidate-review-lenses-under-one-verb"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "2026-08-16 routine-prompt session (reviewer-agent fallback discussion)"
deferred_after: "v0.11.1"
deferral_reason: "ruling owed to the product thinker, carried unanswered from the v0.10.0 deferral: under what name should the one review verb go? (dcn-2612170910000611 settles that there is one)"
decision_needed: "For the product thinker: what is the one review verb to be called? dcn-2612170910000611 settles that there is one and leaves its name to you. No session settles this."
remedy: "Waits on two things: the product thinker's name for the verb, and the fence of spc-2610161751056096, which dcn-2612170910000611 puts ahead of this work. With both in hand, add the verb, CLI and commands page, to run a branch's review pair (the ruthless and security lenses, from one registry of the reviewer agents, with a test that every reviewer agent appears in its bare listing) headless through abcd's runner inside that fence, abcd writing the landing receipt from those launches. Start the pair and write the receipt with the build loop's own code, made to serve a branch that has no run: step 10 of spc-2612261243535264 needs that too, so whichever of the two is built first adapts it and the other reuses it, and lane reviews inside a build are left as they are. The person's direction of 17 Dec, that reviews and builds go through abcd's runner, settles whether there is a verb; abcd review is its working name."
---

The review lenses are scattered as separate agent TYPES (abcd:ruthless-reviewer, abcd:security-reviewer, and the persona-lens as an ad-hoc prompt) rather than a single surface. Consider consolidating them under one verb: bare /abcd:review lists the available lenses; /abcd:review --ruthless / --security / --persona (and future lenses) runs a named one. A single verb is easier to discover, keeps the lens set in one registry, gives cloud routines a stable fallback (the verb hand-loads the lens prompt when the plugin's agent types are unavailable — the 2026-08-16 canary found the abcd:* agent types do not resolve in a routine session), and matches how the other surfaces are shaped as verbs. Half-formed (maintainer thought): naming and whether lenses stay agent-backed under the hood are open.

## Remedy grounds (2026-09-29)

- The remedy keeps the lens definitions where they already live (agents/ruthless-reviewer.md, agents/security-reviewer.md) so a verb, if ruled, is a front door onto them rather than a second copy.
- Rejected: minting a verb name here, which is the open half of the ruling.

## A question that waits for this verb (2026-12-23)

itd-2612231258056955 counts a review the host reports on auto. Once this verb runs reviewers through abcd's own runner, the product thinker is asked whether reports from the host should still count, or only reviewers abcd started (its decision D9).

## One launcher for the review pair (2026-12-26)

A session abcd starts and fences will also need the pair run and its receipt written (spc-2612261243535264 step 10, itd-2612261012278427 decision 25). The technical facilitator, on auto, had that plan follow dcn-2612170910000611: the step and this record's verb share the code with which the build loop already starts a reviewer pair and writes the landing receipt, whichever comes first makes it serve a branch with no run, and neither builds a second. The loop's own reviews do not change. As dcn-2612170910000611 arranged, this work still queues behind the fence. Naming this verb remains a question for the product thinker, and the held session is not stalled by it, because what it sends is a request rather than a command.
