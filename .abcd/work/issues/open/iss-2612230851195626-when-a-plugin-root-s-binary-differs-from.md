---
schema_version: 1
id: "iss-2612230851195626"
slug: "when-a-plugin-root-s-binary-differs-from"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/copies/notice.go"
remedy: "In NoticeOf's case 0 leave Step empty and make Lead name the root with both versions; the board and the summary already draw a notice that has no step. Say in the change that the board criterion of itd-2611251834407931 gives way to its criterion for this state. Test: a self-differing root yields a notice that names it and both versions and carries no step."
---

When a plugin root's binary differs from its manifest and no copy is behind, the board and the copies list tell the person to run abcd update, which cannot mend it at the newest release. NoticeOf in notice.go sets that step, while Level plans nothing for such a root and abcd update never touches a plugin root's binary. The same warning stays on the next board. The wording is partly deliberate: the board criterion of itd-2611251834407931 asks for it. But the same intent says no step is claimed to mend this state, and dcn-2612071545079102 gives abcd update as the step when it levels a copy behind. This was found by reading; no test was run. It holds while the root's manifest is already at the newest release; when a newer release exists, the update does bring a new root.

Added 24 December 2026, from a comparison of all the open records with each other: Keep the early return for a folder that differs only from itself, so the refused-update step of iss-2612231730088490 does not give it a step again. `abcd --version` prints its own `next: abcd update` line whenever copies differ (internal/surface/cli/version.go). Make that line follow the notice, so this case shows no step there either. Test the board and `abcd --version`, also on a plugin-only install.
