---
schema_version: 1
id: "iss-2612311754387872"
slug: "guard-refuses-a-line-that-only-reads-the"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "the v0.19.4 release"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/facilitatorstore.go"
remedy: "Read a git -C command whose subcommand only reads as no write, as the lab store's rule does, and test the line below as allowed; every other place a line writes to must still be fixed and not the settings file, an unfixed target stays refused, and a program whose text the guard cannot read is not taken for a reader."
---

The shell guard refuses, as facilitator-store-write, a line that reads the person's settings file and also runs a reading git command in a folder named with -C, of the shape `jq . ~/.abcd.noindex/config.json; git -C <folder> log -1`. Neither command writes anything, and each passes on its own. A false refusal, seen on 31 December 2026 on a line that read the file with jq; the shape given here was reproduced with abcd guard check. iss-2612241043292445 is about what such a refusal says, not about whether it should be made.
