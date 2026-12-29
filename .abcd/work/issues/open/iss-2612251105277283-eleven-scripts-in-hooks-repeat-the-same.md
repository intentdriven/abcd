---
schema_version: 1
id: "iss-2612251105277283"
slug: "eleven-scripts-in-hooks-repeat-the-same"
severity: "minor"
category: "tech-debt"
source: "user-observation"
found_during: "record review of 2026-12-25"
origin: researcher-authored
production_mode: hand-written
found_at: "hooks"
remedy: "Put the common code in a single script and have every hook call it, passing its name and the sentence it prints on failure. No hook may behave differently when something fails, and none of today's checks may be dropped. Add a test that keeps the scripts to this shape, have the change reviewed for security, and agree with itd-22 which goes first."
reported_in: ["https://github.com/intentdriven/abcd/issues/2139"]
---

Eleven scripts in `hooks/` carry copies of the same long program. In five of them (notification, session-end, stop, stop-failure, subagent-stop) only the hook's name and the sentence printed on failure differ. The other six depart further. subagent-start passes on an exit status of 1. user-prompt-submit composes its failure sentence. permission-request, post-tool-use and pre-compact try the plugin bootstrap first, as does pre-tool-use, which also runs the guard and keeps its exit codes. Three call a hook whose name is not the file's: user-prompt-submit calls `prompt-router`, post-tool-use calls `question-answered` and pre-compact calls `prompt-router-reset`. user-prompt-submit and the four that try the bootstrap first test the binary with `-x` and no `-f`. Other work touches these files: itd-22 plans to generate each further host's hook scripts with these as the reference, and changes these too; iss-2610241722201794, on which shell scripts move into Go, is related and not a duplicate. Reported in https://github.com/intentdriven/abcd/issues/2139. Please credit whoever reported this in the same change that fixes it.
