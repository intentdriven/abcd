---
schema_version: 1
id: "iss-2612230849130812"
slug: "abcd-agents-held-can-report-that-no-call"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/heldcall/heldcall.go"
remedy: "Also read agent-*.jsonl in subagents/workflows/*/, to that fixed depth and with the same link and regular-file checks, naming each hold by its relative path. Report any other directory met as skipped, and have subagentTranscriptPath in guard_subagent.go look there too when the flat path holds nothing. Test: an old unanswered call under subagents/workflows/wf_1/ must be reported."
---

abcd agents held can report that no call is held while an agent started by a Workflow tool is waiting on a confirmation, so the work stands still until a person happens to look. Scan (heldcall.go) reads only the top level of a session's subagents folder and only names ending .jsonl. The host writes a Workflow run's agent transcripts further down, under subagents/workflows/wf_<id>/, and that folder is passed over with no warning. --watch keeps waiting and a single run exits cleanly. Workflow runs are opt-in, so this is not the common case. The nested layout was found on one computer on 23 December 2026. The code side was read and not run. The guard's check that a sub-agent has read the conventions file before it writes (guard_subagent.go) looks in the same flat folder, so for such an agent it finds no transcript and lets the write pass. That is public because the check guards against an agent's oversight, not against an attacker (adr-42), and commands/guard.md already says that a write which cannot be judged is not held. Related record: dcn-2612141233545122.
