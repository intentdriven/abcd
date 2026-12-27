---
schema_version: 1
id: "iss-2612251255387489"
slug: "a-step-reaches-the-person-that-a-session"
severity: "major"
category: "process"
source: "user-observation"
found_during: "GitHub steps handed to the person that a session could do, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/mode_away.go"
remedy: "A step for the person, whether queued with abcd mode queue in their absence or put to them through the question check, carries one of three forms. First: a complete act that a session will run once the person themselves agrees; they are shown all of it, their agreement holds for exactly that act, and any edit to it calls for a fresh one. Second: why no session is able to do it, such as a sign-in, a payment or a terminal that the guard reserves to them. Third: which ruling, command page or invariant makes it theirs alone. A step of the first form is listed as a single yes-or-no with nothing to click. The field is the same one iss-2612240244582006 asks for. Tests, failing first: exit 2 for a step carrying no form; no run of an edited act on the earlier agreement; and each form read back as written."
deferred_after: v0.19.2
deferral_reason: "Put off for v0.19.3 under dcn-2612271228313835. Nothing yet asks, when a step is handed to the person, whether a session could do it, so their time and some days can still be lost that way."
---

The person is given steps that a session could take off them.

The case is 25 December 2026. Two GitHub settings, and corrections to four published notices, had sat on their list as things to click, for one day or two. They got links, and later a question asking them to agree. Once they had, one session finished all six within minutes. Agreement was rightly sought for the notices, as no ruling spoke to altering a published one; the clicking was never needed for any of the six.

Causes, three of them:

- A hand-kept file held the list, since the queue had a fault under repair and was not to be added to (iss-2612240244582006).
- abcd's texts speak of reserved acts as ones a person approves. A few verbs, embargo's approvals for example, do hand the act back to the session after the yes, but no rule says in general that a session may get such an act ready and then perform it.
- At the moment of handing a step over, nothing puts the question whether a session could take it.

The remedy does not touch what belongs to the person's own hand regardless, such as editing .abcd/config.json (dcn-2612231246173990). Neither abcd mode queue nor the question check saw these steps, which travelled by file and message. Asks made in running text are iss-2611251828588773, without which this one stays open.

## Deferral 2026-12-27

Deferred past v0.19.2: Put off for v0.19.3 under dcn-2612271228313835. Nothing yet asks, when a step is handed to the person, whether a session could do it, so their time and some days can still be lost that way.
