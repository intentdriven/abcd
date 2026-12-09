---
schema_version: 1
id: "iss-2612081327385416"
slug: "the-antigravity-runner-of"
severity: "minor"
category: "future-work-seed"
source: "plan-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner (the antigravity runner itd-2612081252093459 plans)"
remedy: "Add an ACP transport to the antigravity runner: start agy acp, answer each session/request_permission through guard.ApprovePrompt, read the session's updates into the same receipt fields, and narrow adr-2612081326465073's refusal if ACP sessions can be held clear of the repository's customization folders"
---

The antigravity runner of itd-2612081252093459 drives agy in print mode, where abcd's guard approves tool calls only through a PreToolUse hook that agy documents as failing open to its permission policy, and a tree holding agy's executable customization folders (.agents/ and its aliases) is refused outright (adr-2612081326465073). agy also speaks the agent client protocol (agy acp), whose session/request_permission call sends every approval to the client and has nothing that fails open, so an adapter on it would make abcd the approver by construction.
