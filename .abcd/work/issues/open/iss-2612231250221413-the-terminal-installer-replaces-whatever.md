---
schema_version: 1
id: "iss-2612231250221413"
slug: "the-terminal-installer-replaces-whatever"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "site-src/install.sh.tmpl"
remedy: "Before installing, where a file is at the target and path-entry does not record that path with that file's SHA-256, move it to abcd.before-install beside it, or the next free name, never over another file, and print one line that names both. Do not stop the install: that would break upgrades of older installs and the run-again step after the folder rename. Do not run the old file. Never install over a file that could not be moved. Test, failing first: a new TestInstallerMovesAForeignBinaryAside in internal/core/site/installsh_run_test.go checks that a foreign file at the target survives byte for byte under the new name and that the output names it."
---

The terminal installer replaces whatever program is already at ~/.local/bin/abcd, or at abcd in the --bin-dir folder, keeps no copy and says nothing about it. install_binary in site-src/install.sh.tmpl runs `install` without looking at the target, and the path is then recorded as abcd's own. A build of abcd that the person made, or another tool of the same name, is lost. The open record iss-2610241228359748 notes that another project ships a command called abcd. `abcd ahoy install` refuses the same case, because it never overwrites a program that abcd does not own. It needs a file of that name at that path, so it is rare. Read in the code, not run. Older than the reviewed commits (August 2026).

Added 24 December 2026, from a comparison of all the open records with each other: The terminal installer change (iss-2612231250221413) renames an unrecorded program to abcd.before-install, or a numbered name. A dashboard running from it would look stopped on Linux. The dashboard check (iss-2612231807094013) must also accept those names, only in the recorded file's folder, with or without ' (deleted)'. Whichever is built second adds this. Test one renamed file and the same name in another folder.
