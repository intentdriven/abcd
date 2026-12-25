---
schema_version: 1
id: "iss-2612241651085446"
slug: "in-the-reality-stage-of-scripts-intake"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "code review of the pages for reviewing an outside pull request, 24 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/intake.sh"
remedy: "Have the stage answer that it could not tell, or name the package, where a package stops in the first run. A test feeds two logs with a stop in the first alone and reads the package's name."
---

In the reality stage of scripts/intake.sh, a package that stops before its end on the copy without the change leaves its older failures out of that run's list, so a failure that was there before can be listed as one of the change's own. The page says the listed tests must be the change's own, and the script does not say that the first run stopped.
