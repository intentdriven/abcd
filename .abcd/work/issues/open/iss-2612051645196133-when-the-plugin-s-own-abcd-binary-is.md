---
schema_version: 1
id: "iss-2612051645196133"
slug: "when-the-plugin-s-own-abcd-binary-is"
severity: "minor"
category: "security"
source: "user-observation"
found_during: "embargo triage: moved to the public track"
origin: researcher-authored
production_mode: hand-written
found_at: "the plugin hook's fallback to the abcd copy on PATH"
remedy: "Print a notice whenever the abcd copy on PATH judges in place of the plugin's own binary, and say in that notice when the copy is older than the newest release the machine has recorded, so a session never looks fully guarded while an older release's rules judge it."
---

When the plugin's own abcd binary is missing and a provisioning attempt was recent, the hook that judges each command runs the abcd copy recorded on PATH in its place and prints nothing. A session can then be judged by an older release's rules while appearing fully guarded. The guard filters mistakes and is not a security boundary, so this weakens advice rather than opening a route, but the silence is abcd's own and abcd ends it.
