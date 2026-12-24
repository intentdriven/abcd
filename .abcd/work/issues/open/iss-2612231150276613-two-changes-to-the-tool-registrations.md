---
schema_version: 1
id: "iss-2612231150276613"
slug: "two-changes-to-the-tool-registrations"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/needs/register.go"
remedy: "In updateHome, hold fsutil.WithFileLockIn(dir, \".needs.json.lock\", 5*time.Second, ...) from the read to the write, as internal/core/oracle/connect.go does for config.json, and on contention or an unsafe lock path say that nothing was recorded. Do not hold it over a question to the person. Lock tools.json the same way from readRecord to writeRecord, and in Uninstall across the removals too. Test, failing first: hold the lock file and call Waive; it must refuse and write nothing, where today it succeeds. Do the same for the record that an install and Uninstall write."
---

Two changes to the tool registrations file at the same moment can lose one, while both commands report success. In internal/core/needs/register.go, updateHome reads ~/.abcd.noindex/needs.json, changes it in memory and renames a whole new file over it with no lock, so the later write wins. Register and Waive both go through it, and the one file serves every repository on the computer. It needs a person to run both commands in two terminals within milliseconds, so it is very rare. The lost entry shows as missing at the next abcd needs, and running the command again mends it; losing it only makes a later check refuse. Where the lost change replaced an older registration, though, the older one stays in force and is shown. tools.json has the same shape (internal/core/tools): install.go, and Uninstall in local.go, each read and rewrite it with no lock. An install loses an entry only when the two different tools are installed at once. Uninstall's window is wider, since it removes files between read and write: an install finished meanwhile drops out of the record, and nothing then removes its program. Read, not run. The needs.json fault is new in the reviewed commits; the tools.json one is older.
