---
schema_version: 1
id: "iss-2612230146311881"
slug: "with-opencode-2-the-version-anyone"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/opencode.go"
remedy: "Read opencode's version once, right after the program is found and before anything is written (core/runner/opencode.go), and in the check made before a copy is offered (CellReady in cellkey.go). Refuse version 2 or later as a run that was not started, naming the version found and that the opencode routes shipped today need version 1 until itd-2612161413391767 moves them. Refuse too when no version can be read, in words of its own that do not say version 2, and only after asking once more, since a busy computer can be slow to answer. Read the number from a line that holds it alone or after the program's name: 2.5.1 prints a name before it, which the pattern in pin.go does not accept. Settle iss-2612172205234690 with it, which very likely saw the same fault. Do not make version 2 start by dropping --pure. It may hand the run to a server already running with settings of its own, and the settings abcd passes would then not hold. Test with a stand-in that prints the 2.5.1 line: the run is refused before a file is written, and a copy with a key and one without are both refused."
---

With opencode 2, the version anyone installing it gets today, abcd cannot start opencode for any role, matrix copy or experiment, and no message names the version. The runner passes --pure, --dir and --variant and asks opencode debug agent, all of which exist in version 1 only. Tried with 2.5.1, each call ends at once with an unrecognised flag. What the person reads is that opencode did not say which permission rules the run would have, or which address its settings give the provider, or only an exit status. A model on this computer that needs no key is even offered as a builder in an experiment, and then no copy of it starts. iss-2612172205234690 reported the second of these on 17 December without knowing the cause. Nothing is spent or scored against the model, and a build goes on with the host. A drive never uses opencode. dcn-2612161459475362 already decides that these routes are refused on version 2 with the step to take, as part of itd-2612161413391767; until that is built nothing says so. The last version 1 release was in November 2026.
