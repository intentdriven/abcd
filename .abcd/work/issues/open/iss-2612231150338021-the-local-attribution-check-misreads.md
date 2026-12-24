---
schema_version: 1
id: "iss-2612231150338021"
slug: "the-local-attribution-check-misreads"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/check-attribution.sh"
remedy: "Turn the setting off once at the top of scripts/check-attribution.sh, scripts/check-issue-resolution.sh and scripts/cloud/hand-back.sh by adding log.showSignature=false to GIT_CONFIG_PARAMETERS, as scripts/records-only.sh does for core.commitgraph. That covers every present and later call. Test, seen to fail first, with the setting on: check-attribution.sh accepts a signed merge commit and refuses a signed commit by a machine, and hand-back.sh without --assisted-by finds the trailer of a signed commit."
---

The local attribution check misreads signed commits when log.showSignature is on. It can refuse a good commit or pass one that a machine made. check-attribution.sh reads author name, author mail, committer name, committer mail and parents as five lines from git show, without turning that setting off. The lines of the signature check then come first, and every value lands in the wrong place. A merge commit or a dependency bot's bump can lose its exemption, and for some signatures the check for the Assisted-by trailer and for a tool's Co-authored-by line is skipped. CI runs without the setting, so a wrong commit cannot land this way. scripts/cloud/hand-back.sh has the same fault when it is run without --assisted-by: it takes the first line of a git log answer as the value, so it refuses a good hand-back whose newest commit is signed. The brief for a cloud session passes the option, so this is rare. A second read in that script, for an unchanged report handed back again, goes wrong even with the option. scripts/check-issue-resolution.sh reads commits the same way, but what it accepts and refuses does not change. This was read in the code; these scripts were not run. iss-2612230851104775 has the same cause in another script.
