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
remedy: "In readTar, a word the line does not fix cannot be -P where all three hold: no unquoted expansion stands in it (segment.fieldSplit: an unquoted --exclude=$A or $A can split into a word that is -P, so those stay as now); it is no substitution whose output is unquoted; and it is either the glued value of a long option whose name is fixed, or the word after a long option spelled in full that needs a value under both GNU tar and bsdtar (--exclude, --exclude-from, --strip-components, --file, --files-from), with that option word fixed too. --directory keeps its own reading. treelines-1223 rewrites the same branch and splits absolute from valueAbsolute, which still counts such a value as landing anywhere: build this after it is on main, as a case that sets neither. Tests: both quoted forms of --exclude are allowed before a program named by its full path; the unquoted forms, a bare quoted variable, a quoted one after an option that takes no value, and an abbreviated option are still refused."
---

The shell guard reads the value of a tar option such as --exclude as a word that may be -P when it holds a variable, so it takes the extraction to write anywhere and refuses the next program named by its full path (script-written-then-run): 'tar -x -C /tmp/new --exclude "$A"; /bin/ls' is refused, with the glued form --exclude="$A" too, while the same line with a fixed value is allowed. An everyday script that unpacks a copy without two files and then runs /bin/cp was refused, with a message saying the line writes /bin/cp.
