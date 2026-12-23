---
schema_version: 1
id: "iss-2612230851321465"
slug: "a-ctrl-c-between-answering-yes-to-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_resume.go"
remedy: "In resume, map the interrupt error from drive to exit 130 with the message that nothing was started. Test: cancel after the yes and before the run begins, and assert exit code 130 and that message."
---

A Ctrl-C between answering yes to abcd experiment resume and the start of its work ends with abcd: interrupted and exit 1, not exit 130, and does not say that nothing was started. A person or script cannot tell the stop from a fault. In internal/surface/cli/experiment_resume.go, drive returns the bare interrupt error when no run has begun, and resume returns it unchanged. The start path of the experiment maps the same error to 130. The window is short and nothing is started or lost; only the exit code and message are wrong. Found by reading the code.
