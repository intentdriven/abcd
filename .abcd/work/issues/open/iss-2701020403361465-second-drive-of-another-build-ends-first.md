---
schema_version: 1
id: "iss-2701020403361465"
slug: "second-drive-of-another-build-ends-first"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "Have B consult the running-drive records ahead of its question and, for any drive of a different build on this profile, state that confirming will end that drive. For that the record needs the resolved profile, since today it holds only one given on the command line."
---

A second drive can stop a first one, and nobody is told so before agreeing. This needs two builds and one profile. Drive A is at work in one checkout when abcd is updated; A stays on its old build. In a second checkout the person then starts drive B on that profile and confirms. At that point B rewrites the profile settings so that they point at its own private copy (internal/core/runner/wall.go). Before each stage A compares those settings with what it wrote itself, sees a difference and ends. What B prints ahead of its question mentions other drives in one connection only, a future move to a newer release; that merely starting is enough to end A goes unsaid. A then does nothing until somebody starts it anew. Nothing is lost: the lane is released with the work in it. With two drives of the same build the settings come out identical and neither disturbs the other. Read in the code, not run.
