---
schema_version: 1
id: "iss-2612232016313545"
slug: "a-platform-setting-placed-in-front-of"
severity: "nitpick"
category: "bug"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/abcd.sh"
remedy: "Have `scripts/abcd.sh` build its own program with `GOOS` and `GOARCH` unset, leaving them as they were for the command it then runs; a test runs it with a foreign `GOARCH` and finds the built program still for this computer."
---

A platform setting placed in front of `scripts/abcd.sh` makes the script build the checkout's own program for that platform too. On 23 December 2026 `GOARCH=amd64`, meant for a size measurement, stood in front of the whole command, so the script rebuilt its own program for Intel and ran that one for this call. The script builds on every call, so the next call without the setting builds the program for this computer again (read in the script): the cost is one call run by the wrong program and two builds. It was seen by chance, about 20 seconds later (measured). The build line in the script passes the caller's environment to `go build` (read at ff89c8445a). The workaround is to put the setting after the `--`, on the command that the gate runs. Only abcd's own repository has this script.
