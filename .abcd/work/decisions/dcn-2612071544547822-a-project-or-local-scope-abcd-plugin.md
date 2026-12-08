---
id: dcn-2612071544547822
slug: a-project-or-local-scope-abcd-plugin
date: 2026-12-07
door: two-way
risk: low
reverse: "drop the Declared check from copies.Gaps and the Committed source in ahoy.copySources"
files: ["internal/core/copies/level.go", "internal/core/ahoy/copies.go"]
on_auto: true
---
2026-12-07 — A project or local scope abcd plugin copy whose project's committed settings enable it is declared by the repository, not a gap. Refines dcn-2612041814302005 for this case: ahoy, the board and abcd update stop printing the host's uninstall command for it, and abcd update keeps levelling it with the user-scope copy as it levels every copy. Declared means the settings file for that scope (.claude/settings.json for project scope, .claude/settings.local.json for local scope) as committed at HEAD enables that plugin id with true; a file only in the working tree does not count, since a host install writes the same file, and the copy then stays a gap whose uninstall works. Grounds: on 7 Dec 2026 the board told the person to uninstall the project copy of this repository, which its committed settings enable on purpose for hosted sessions; the host recreates such a copy, and the uninstall would edit a tracked file, so the advice could not work. Reverse by a new decision that drops the committed-settings check in internal/core/copies (Gaps), which brings the uninstall command back for every project copy.
