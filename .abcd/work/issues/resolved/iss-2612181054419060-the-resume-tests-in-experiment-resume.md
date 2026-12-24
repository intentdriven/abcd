---
schema_version: 1
id: "iss-2612181054419060"
slug: "the-resume-tests-in-experiment-resume"
severity: "minor"
category: "observation"
source: "review-followup"
found_during: "review of ptyready-1218"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_resume_test.go"
remedy: "wait for the enter-ready marker through the experiment session's asks helper before pressing a key, as the other resume tests already do"
resolution: "the ESC, Ctrl-C, n and y presses at the resume plan wait through asks for the plan to take an answer"
impact: internal
---

The resume tests in experiment_resume_test.go type into the resume plan after a 200ms quiet spell rather than waiting for it to take an answer. The plan is asked through Terminal.run, which discards input again after drawing, so a child that stalls past 200ms between its draw and that discard drops the key, the same shape as iss-2612181042308902. Found by the review of that fix.
