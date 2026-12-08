---
schema_version: 1
id: "iss-2612051626034331"
slug: "the-plain-output-of-abcd-mode-queue"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "the person reading the away queue on 5 December"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/mode_away.go"
remedy: "Render the plain queue in the shared CLI output style: one tree node per step with a short title line, its detail wrapped beneath, any command or file in grey, and the step's age; group by who it is for (technical facilitator, product thinker, person-only act). When stdin and stdout are a terminal, walk the steps one at a time through the existing picker, offering answer (records the reply against the step), done (clears it with a note) and later (keeps it), and say so in one Run line; a step's author can mark it overtaken when its condition no longer holds. Leave --json unchanged."
---

The plain output of abcd mode queue prints every queued step as one long unbroken paragraph with no structure: no titles, no grouping, no command picked out, and steps the session has since overtaken stay listed (both PR 1968 entries remain after that PR merged at 13:16 on 5 December). The person cannot scan it, act on it or clear it. It does not follow the CLI output style the newer verbs use (a blank line, the verb with its mode in grey, a blank line, then a drain-style tree with commands in grey and one Run line), and when run in a terminal it offers no way to answer a step. The person asked that the plain output be restructured in that style and that, run interactively, it let whoever the step is for (the technical facilitator or the product thinker) answer each step; the JSON output stays as it is, since only a machine reads it.
