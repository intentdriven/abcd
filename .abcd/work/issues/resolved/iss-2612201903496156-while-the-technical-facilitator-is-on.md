---
schema_version: 1
id: "iss-2612201903496156"
slug: "while-the-technical-facilitator-is-on"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "away run, 20 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/mode_away.go"
remedy: "While facilitator.mode is auto (read as origin's default branch holds it, as abcd land reads it), abcd mode queue requires --act naming one class from the away block's list of the person's acts (embargo-approve, publish, outward, delete, own-settings, secret, money, ruleset, browser, dependency, release-signoff, decision-review) and refuses a step without one, exit 2, naming abcd decide as the way to settle a technical or product question; the class is stored with the step and shown in the listing. Outside auto the flag stays optional. Then audit the open queue and decide every entry that names no such act."
resolution: "abcd mode queue requires --act naming one of the person's fourteen act classes (the twelve the away block lists, held-push for a push the person said waits, and other-reserved for any other act a command page or brief invariant names, which needs the step to name it) while facilitator.mode is auto and refuses a step without one (exit 2, naming abcd decide); the class is stored and listed; steps can be settled and kept with --settle <handle> --by (a stable handle the listing shows, never a position; a step under an act class is refused to an agent session, exit 3), only open steps count as owed, and every settled step stays listed in abcd mode and abcd mode back, with its session and whether an agent marker was set; a settled step under a class is never let go, and one with none is let go only at the queue budget, counted and printed"
impact: fix
resolved_by:
  commit: "a69de61fe4"
---

While the technical facilitator is on auto, abcd mode queue accepts any step for the person, so a session can hand the person a technical or product question that auto says the session decides, and nothing catches it: autonomy.QueueStep (internal/core/autonomy, called from internal/surface/cli/mode_away.go) writes whatever text it is given, and the away block itself says nothing detects the act. On 20 Dec the person found that past-cap review rulings, plan design figures and review-round choices had sat in their queue for a day, holding the Gemini reviewer's landing and its trial, while the facilitator was on auto. Three causes met: the queue verb has no check; standing instructions written for a session named the person where the role they meant was the technical facilitator (the five-round cap's hand-over); and the away block's list of the person's choices (a reviewer's model class) was stretched to cover review-round choices. Of the 52 steps queued since 4 Dec, several are technical.
