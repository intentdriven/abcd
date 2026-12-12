---
schema_version: 1
id: "iss-2612090713298632"
slug: "asked-for-a-command-an-agent-points-back"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/rules/defaults/rules.json"
remedy: "Add a second ANSWERING rule, for every abcd-managed project: a request for a command, or for any text the person must paste or type, opens the reply with the whole command in a code block every time, never a pointer back, with any one-line note after it; and recall the domain on phrases of asking for a command."
resolution: "ANSWERING carries the command rule second, after the record-first rule, and recalls on asks such as what command, which command, give me the command, what do I type, what should I run and what do I paste, while a commit message or instruction that only mentions a command recalls nothing. The record-first rule drops a redundant tail so every bundled domain still fits the rules budget with its first rule."
impact: additive
---

Asked for a command, an agent points back to an earlier message or a file (same as before, see above, it is in plan.md) instead of giving the command again, and a person reading a long transcript cannot find it. No bundled rule says to repeat it, and ANSWERING recalls only on questions about where the project stands.
