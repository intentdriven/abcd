---
schema_version: 1
id: "iss-2612241651064003"
slug: "the-reality-stage-of-scripts-intake-sh"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "code review of the pages for reviewing an outside pull request, 24 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/intake.sh"
remedy: "Name the version of git the stages need on the page, and have the stage that cannot compose its copy say that git may be too old. A test runs the stage with a stand-in git that refuses the option and reads the version in the answer."
---

The reality stage of scripts/intake.sh needs a git that knows `git reset --no-refresh`, about 2.36, and neither the script nor the page says so: with an older one the stage answers that the second copy could not be composed. Read in the code, not run with an old git.
