---
schema_version: 1
id: "iss-2612050806308979"
slug: "a-make-preflight-waiter-keeps-its-queue"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement"
remedy: "record the head and the clean tree preflight starts at, pass them to the waiter, and have the first-gate and race-gate waiters and the gaps between preflight stages re-read HEAD and the tree read-only and give up at once with a LOAD GATE: GAVE UP line when either changed"
resolution: "a preflight's waiters, given the state the run began at, give up their place with a LOAD GATE: GAVE UP line once the checkout's HEAD moves or its tree goes dirty, and preflight-stages stops before its next stage on the same check"
impact: fix
---

A make preflight waiter keeps its queue place at the first gate and at the race gate after its checkout's HEAD moves or its tree goes dirty, although that run can no longer mint a receipt (the receipt needs the tree equal to HEAD at the start and at the end), so it holds every later waiter behind it for hours, and a running preflight whose head moved goes on through an hour of stages for nothing.
