---
schema_version: 1
id: "iss-2612160104546713"
slug: "an-opencode-run-cannot-reach-its-own"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "reading the results of matrix run mx-261214150607-063f"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/opencode.go"
remedy: "Give every opencode launch, pinned or not, a sealed configuration that allows external_directory for the run's own brief and receipt folder alone, and keeps the session going when any other outside path is refused, so the refusal reaches the model as a tool error; prove it with one live run on a local model"
resolution: "Every opencode run, pinned or not, now runs under a configuration sealed for it that allows external_directory for the folders of its own brief and receipt alone and sets experimental.continue_loop_on_deny, so any other refused path reaches the model as a tool error and the session goes on (dcn-2612160133564383). Shown with the installed opencode 1.18.31 started by the runner's own launch on a stub model: the old code ended at the rejected read of the brief; the new code read the brief, was refused a third folder, handed the model that refusal and wrote the receipt. A run with a real local model is still owed and filed as iss-2612160308178690: the local server was not running. TestLiveOpenCodeSessionReachesItsReceiptPastARefusal runs on one when ABCD_LIVE_LOCAL_MODEL and ABCD_LIVE_LOCAL_BASE name it."
impact: fix
resolved_by:
  commit: "3446c65902207b5a7ea3c046a5969c3d496a05d4"
---

A role abcd runs through opencode is never given access to the folder its brief and receipt sit in, and opencode ends the session at the first path outside its working directory. Run headless, opencode 1.18.31 answers its own external_directory question with a rejection, and a rejection stops the agent loop. The matrix keeps each copy's brief and receipt in matrix-handoff/, outside the copy, so of the 24 local copies of matrix run mx-261214150607-063f (14 and 15 December) 20 ended on such a rejection, ten of them at the copy's own brief, receipt or hand-off folder and one after 5 seconds, and all 24 were scored as failures of the model. Any role routed through opencode whose receipt lies outside its working directory meets the same end. Read from opencode's own session store after the run.
