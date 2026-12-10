---
schema_version: 1
id: "iss-2612092109501194"
slug: "reviewer-falls-back-to-small-class"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "away surge 2026-12-09, Vertex lane-2 review dispatch"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/reviewers.go"
remedy: "The code-review fallback never takes the small class: when no class at or above default differs from every writer's model, the lane is handed back as stuck with a reason that names models.classes in ~/.abcd.noindex/config.json and the classes that collided. A run start that finds the review classes it would hand out all resolving to one model also says so before the first lane, naming the same key."
resolution: "A moved code reviewer never steps down to the small class: the walk stops at default, a lane no class at or above default can review is handed back naming the classes that collided, and a run handed a small reviewer before the fix still reads."
impact: fix
---

A build run's code reviewer silently fell back to the small class (Haiku 4.5) when the machine's models.classes mapped research and default to the same model as the writer (Opus 5.5): otherClass in internal/core/implement/loop/reviewers.go walks to the next class whose model differs from every writer's, with no floor, so a lane written by the strongest models is reviewed by the weakest. On 2026-12-09 two runs did this: the status-line lane (run-2612090641027245) took 14 of 16 reviews from Haiku, and the Vertex lane-2 review was handed to Haiku before it was stopped. A repository cannot prevent it, since models.classes is read from the machine file alone.
