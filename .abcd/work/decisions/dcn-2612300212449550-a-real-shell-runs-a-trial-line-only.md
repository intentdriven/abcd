---
id: dcn-2612300212449550
slug: a-real-shell-runs-a-trial-line-only
date: 2026-12-30
door: two-way
risk: low
reverse: "Remove the probe sub-verb and put the earlier probe rule text back in the agent definitions."
files: ["internal/core/writewall/confine.go", "internal/core/probe/probe.go"]
rule_texts: none
on_auto: true
---
2026-12-30 — A real shell runs a trial line only through the guard's probe, which takes the place of the sandbox a brief had to build by hand under dcn-2612170710409385. It is a sub-verb of the guard. Lines come from a file or stdin, one command to a line, and all are judged before any runs: a delete's name anywhere in a line, or a block by the guard, refuses the whole run. Under the sandbox only the system's own programs, libraries and settings, a few named devices and one new folder are read, only the system's shells and named tools for files and text start, that folder alone is written, no home folder is read, the network is closed, no developer tool is there, and the environment holds only the folder's home and temporary folders, the system search path, the plain locale and the shell's name. A line has ten seconds and a run sixty, and no file it writes grows past a fixed size. Where the sandbox cannot be proven first, Linux included, nothing runs and an agent reports its question as unconfirmed.
