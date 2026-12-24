---
schema_version: 1
id: "iss-2612240313235594"
slug: "after-abcd-ahoy-uninstall-a-new-install"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/statusline_detect.go"
remedy: "When abcd itself gives the line back (uninstall, or the repair with no trusted entry), record that in `statusline.json`, and let detection offer again while the mark stands. On a yes, keep the saved switches without asking for them again, refresh `previous_command` from the harness, and remove the mark. Name the condition in `commands/ahoy.md`. Tests, seen failing first: install with yes, uninstall, detect, and expect the offer; accept after changing the line, and expect the newer command to be recorded. A line removed by hand stays silent."
---

After `abcd ahoy uninstall`, a new install never offers the status line again and does not say so. A person who said yes to abcd's status line, ran `abcd ahoy uninstall` and later installs abcd again is not asked about the status line, and nothing says why. The uninstall gives the line back and keeps `~/.abcd.noindex/statusline.json`, as the person's own settings. `detectStatusLine` makes the offer only while that file does not exist. The reason given in the code is a person who took the line out by hand; an uninstall is not that. The same silence follows when an install hands the line back because abcd had no trusted entry on `PATH`. `commands/ahoy.md` names three conditions for the question, and not this one; the brief says a later install works cleanly after an uninstall. The way back is to move the file away, which no page says. First release: v0.9.0. Found by reading; nothing was run. Neighbour: iss-2612231919565384.
