---
schema_version: 1
id: "iss-2612081049223119"
slug: "abcd-build-handed-out-step-1-of"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
remedy: "Give spec a command that marks a step landed by a pull request or commit (the store already has MarkLanded), and have build refuse a step whose new files all exist at the base, naming the likely landing, before it reserves and starts a lane"
refines: [iss-2611211025235233]
---

abcd build handed out step 1 of spc-2611252115253843, which shipped as #1823 on 25 Nov (step 2 as #1900), because a step landed through a plain pull request rather than a build's own landing never gets its landed line, and no command adds one; an implementer then spent a whole lane finding the work already done

The lane then could not be closed: its receipt was refused for naming no commits, and a discard was refused while the lane was live, until the reservation lease ran out. A lane whose step is found already done needs a way to hand back empty.
