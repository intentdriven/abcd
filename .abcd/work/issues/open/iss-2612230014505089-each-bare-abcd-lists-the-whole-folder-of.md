---
schema_version: 1
id: "iss-2612230014505089"
slug: "each-bare-abcd-lists-the-whole-folder-of"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/decisions/fields.go"
remedy: "List the folder once for each reading of the board (statusblock.Read, and the loop's own check) and hand the names to StartChecksIn and keptRow. Do not keep the list for the life of the process: a drive or the build loop runs for hours and would miss a decision made meanwhile. Go on reading each cited record's ruling from disk at every check."
---

Each bare abcd lists the whole folder of decision records again and again. For every planned intent that is ready to build, and again for its spec, it reads all the folder's names (2,459 on 22 December 2026) to find the decisions the text cites. In one profile that was about 16 per cent of the board's processor time, and it grows with every decision recorded. The check came in with e4fc18a517.

Added 23 December 2026: `abcd intent` and `abcd spec` pay it too, since their text form reads the same block: about 0.14 and 0.16 seconds more processor time here than on 6 December. Their --json form does not.
