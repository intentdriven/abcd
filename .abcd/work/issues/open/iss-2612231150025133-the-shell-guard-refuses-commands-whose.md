---
schema_version: 1
id: "iss-2612231150025133"
slug: "the-shell-guard-refuses-commands-whose"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/hostheld.go"
remedy: "Measure which quoted here-documents that only write a file the host really stops on, allow the others, and name in the refusal a command that applies exact text replacements from a file."
---

The shell guard refuses commands whose text is harmless, such as a quoted here-document that only writes a file and holds a backtick or a dollar sign with a bracket. So agents write each edit script or message to a file first and then run or pass it. Seen by all four sessions that reported on 23 December 2026: more than 80 small edit scripts together (reported), about 20 edit scripts and 23 commit-message files over four branches in one session (counted), half a minute to two minutes each (estimate). The refusal is deliberate: in a session nobody attends, the host itself stops to ask about such text (iss-2612011407194598, including a quoted here-document that appended prose), so allowing every such form would bring held runs back. iss-2610120601203457 is one parsing fault of the same family. Any project with the guard on has the same.

## Figures 2026-12-23, fourth round

Reported again on 23 December: a here-document whose text holds a backtick is refused also when it only appends to a note, and each case costs one more round.
