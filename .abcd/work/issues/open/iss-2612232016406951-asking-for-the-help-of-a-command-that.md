---
schema_version: 1
id: "iss-2612232016406951"
slug: "asking-for-the-help-of-a-command-that"
severity: "nitpick"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "Have `help` with a path that names no command exit 2, naming the part it did not find and the nearest command; a test asks for an unknown path at the root and under a parent."
---

Asking for the help of a command that does not exist answers with the help of another and exits 0, so a mistyped path reads as an answer. Run on 23 December 2026 at ff89c8445a: `scripts/abcd.sh help zzznosuch` printed the root help and exited 0, and `scripts/abcd.sh help ahoy zzznosuch` printed the help of `ahoy` and exited 0. Any project whose agents look up commands with abcd meets it.
