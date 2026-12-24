---
schema_version: 1
id: "iss-2612240236294241"
slug: "the-runbook-for-outside-pull-requests"
severity: "minor"
category: "documentation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/work/intake.md"
remedy: "S4 and S5 run on copies made with `git archive` in new folders outside every checkout, the only folders the container can write to, and the page prints the whole command. The change is never checked out. S5's copy is the base with the change's test files added; a build or test that does not compile answers 2. S2 answers 2 when `gh` fails or lists nothing. Its list covers what `scripts/cloud/collect.sh` refuses, `AGENTS.md` and `.gitattributes`. Tests hold the page to each point."
resolution: "scripts/intake.sh runs the three automatic stages of .abcd/work/intake.md: review and reality on copies made with git archive, mounted read-only into the container; the fence answers 2 when it cannot tell and reads a longer list. Tests in internal/core/launch/scaffold run the script with a stand-in for docker; no container was run."
impact: internal
---

The runbook for outside pull requests did not keep a contributor's code inside the container. `.abcd/work/intake.md` says that a contributor's code never runs with the maintainer's sign-ins. Its steps did not hold that. S5 ran `go build` and `go test` without saying where. S4 let the container write to the whole checkout, `.git` included. The fence S2 answered clean when the list of changed files could not be read, and its list left out settings that an agent host and abcd's own checks read. S5 also called good tests decoration when the change adds a file, because `git checkout` then restores nothing, or when a new test does not compile on the base. The git and shell parts were tried in throwaway repositories; no container was run. The page is in the repository since v0.6.0 and in no released program.
