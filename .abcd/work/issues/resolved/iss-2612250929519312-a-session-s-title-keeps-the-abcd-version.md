---
schema_version: 1
id: "iss-2612250929519312"
slug: "a-session-s-title-keeps-the-abcd-version"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "lab lab-261225091904-eff6961"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_session_name.go"
remedy: "At every prompt, check whether the current title is one abcd made, that is, the session's registered name and then an abcd suffix. Where it is and today's suffix would be different, resend it under the same name. In every other case send nothing: a title the person chose, a sub-agent's prompt, and a version check that timed out or yielded no suffix all leave the title untouched."
resolution: "On a later prompt whose title is the register's name for the session followed by a version, the prompt hook reads the version running again and, where it differs, sends the title with the same name and no notice; it leaves every other title, and keeps this one when the read is not done within one second or names no version. Nothing is titled at session start, as before."
impact: fix
resolved_by:
  commit: "d25038b10d"
---

A session's title keeps the abcd version it was first given. abcd titles a session a single time: restart it on a later abcd, or let a later release start answering its hooks, and the old version stays on show, sometimes with `outdated` beside it when the session is in fact on the newest release. For example, Bob restarted onto v0.19.2, with every copy agreeing, and was still listed as Bob (v0.19.0, outdated).

The fix belongs to the following prompt, not to session start. Decision 9 of itd-2610111707085098 records what lies behind that: the session list never picks up a start-time title, and the host drops any title that matches what the session is already called.
