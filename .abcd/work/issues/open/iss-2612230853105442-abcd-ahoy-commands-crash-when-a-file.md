---
schema_version: 1
id: "iss-2612230853105442"
slug: "abcd-ahoy-commands-crash-when-a-file"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/marker.go"
remedy: "Bound the backward walk by cursor, so it runs only while adjStart is greater than cursor. Test: remove two adjacent blocks separated by one line break and by a blank line, without a panic."
---

abcd ahoy commands crash when a file holds two abcd blocks separated only by line breaks. In composeMarkerRemoval, marker.go, the backward walk over line endings for the second block has no lower bound at the end of the first removal, so the slice existing[cursor:adjStart] is out of range. The crash happens before any write, so no text is lost. With the two blocks in AGENTS.md, the removal paths are hit: uninstall stops at the first marker file and the later steps do not run, and packing a lifeboat reaches the same code. With them in CLAUDE.md or another tool's own conventions file, detection strips the blocks too (detectToolConventionsFiles), so bare abcd ahoy and abcd ahoy install crash, and install cannot repair the file. Hooks that call detection to file a transcript reach it as well. A test showed the panic. It is rare: abcd never writes two blocks, so it takes a hand edit or a merge that kept both sides.
