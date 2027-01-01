---
schema_version: 1
id: "iss-2612311759573260"
slug: "update-mode-narrowed-by-umask"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "repair of the release chapter check, 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/update/update.go"
remedy: "Set the mode on the open staging descriptor before the flush: keep the replaced program's read and execute bits, never add a group or other write bit or a set-id bit, 0755 where there was none; remove the staged file and refuse when the mode cannot be set."
resolution: "The update sets the staged program's mode on the open descriptor: the replaced program's read and execute bits and the owner's write bit, 0755 where there was none, and it fails with nothing staged when the mode cannot be set. A program an earlier update left narrowed cannot be told from one installed private, so its mode is set once by hand: chmod 755 `command -v abcd`."
impact: fix
---

abcd update stages the new program with mode 0755 through an exclusive open and never sets the mode afterwards, so the umask of the person running it narrows the mode: under 077 the swapped program is 0700 and other accounts on the computer cannot run it, whatever the program it replaced allowed.
