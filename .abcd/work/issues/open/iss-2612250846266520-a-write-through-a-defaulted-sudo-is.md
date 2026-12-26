---
schema_version: 1
id: "iss-2612250846266520"
slug: "a-write-through-a-defaulted-sudo-is"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "reading of the guard repairs of 24 and 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard"
remedy: "Trace why assigning a name from its own default leads the guard to treat the written file as run and the folder as unknown, and stop it doing so. Test: both lines above pass where they are refused now, the first in a script as well; a line that really does write a file and pass it to a shell keeps its refusal."
---

Naming `sudo` through its own default gets an everyday write refused on wrong grounds. Take the install step `SUDO="${SUDO:-sudo}"; echo "deb x" | $SUDO tee /etc/apt/x.list`: at the prompt or inside a script, `abcd guard hook` answers `script-written-then-run` and states that the file it writes is then run by a shell, which nothing in the line does. Spelling out `sudo`, assigning `SUDO=sudo` first, or placing `${SUDO:-sudo}` right in front of `tee` each gets the write through. A relative path runs into a second rule instead: typed as `SUDO="${SUDO:-sudo}"; $SUDO mkdir -p build`, it gets `lab-matrix-store-write`, with a message that speaks of a `cd` which the line never makes. Judged as text on 25 December 2026 with a source build holding the default branch as it stood that morning; nothing was run.
