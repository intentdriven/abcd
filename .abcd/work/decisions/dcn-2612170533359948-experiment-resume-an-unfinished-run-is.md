---
id: dcn-2612170533359948
slug: experiment-resume-an-unfinished-run-is
date: 2026-12-17
on_auto: true
---
2026-12-17 — experiment resume: an unfinished run is one of an experiment-driven lab, not halted or discarded, with a planned try that has no trial record or a review still to draw; the return is refused with exit 3 when another resume or a launch holds the run's launch lock, and uses the existing held-lock exit shape of the lab verbs, with no new refusal code. The Start plan says Resumed where the start says Started, and the stopped line names the command with the run's id (the intent words it without the id). Reverse: change the words in experiment_resume.go.
