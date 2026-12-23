---
schema_version: 1
id: "iss-2612232127165792"
slug: "tar-exclude-value-read-as-absolute-names"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "copies for the fail-first runs of ridesinside-1223, 23 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/scriptopts.go"
remedy: "In readTar, a word the line does not fix sets absolute only where it can be an option: not the glued value of a long option whose name is fixed (--exclude=...), and not the word after a fixed long option that takes a value under both GNU tar and bsdtar (--exclude, --exclude-from, --strip-components, --file and the like, by the prefixes that name them); a member or a word of its own that starts with the variable stays as now. Tests: both forms of --exclude with a variable are allowed before a program named by its full path, a bare variable word is still refused."
---

The shell guard reads the value of a tar option such as --exclude as a word that may be -P when it holds a variable, so it takes the extraction to write anywhere and refuses the next program named by its full path (script-written-then-run): 'tar -x -C /tmp/new --exclude "$A"; /bin/ls' is refused, with the glued form --exclude="$A" too, while the same line with a fixed value is allowed. An everyday script that unpacks a copy without two files and then runs /bin/cp was refused, with a message saying the line writes /bin/cp.
