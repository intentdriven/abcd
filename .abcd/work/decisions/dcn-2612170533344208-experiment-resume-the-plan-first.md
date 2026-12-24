---
id: dcn-2612170533344208
slug: experiment-resume-the-plan-first
date: 2026-12-17
on_auto: true
---
2026-12-17 — experiment resume: the plan first approved is kept as plan.json in the run's state (written before the first hand-off, for experiment-driven runs only), so a resume can rebuild the plan, compare digests and name what changed. Older runs have none and are refused by name. Grounds: the digest was stored nowhere. Reverse: drop keepApproved in matrix/consent.go and refuse every resume.
