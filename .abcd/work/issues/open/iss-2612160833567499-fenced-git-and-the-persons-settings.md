---
schema_version: 1
id: "iss-2612160833567499"
slug: "fenced-git-and-the-persons-settings"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "lab-261216075545-ba88380, step 1 of spc-2610161751056096"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "In step 10, point GIT_CONFIG_GLOBAL at a file abcd writes for the launch and the launch may not write, built as readStageGit builds a stage's (name, address and every filter), with core.excludesFile and core.attributesFile naming copies of the person's global ignore list and attributes; test a commit through a filter, and have TestScrubbedEnvStripsHijackKeepsGlobalConfig clear that variable first, since it fails where it is set."
---

A fenced launch that may not read the person's git settings either cannot run git or commits what they ignore. A ~/.gitconfig, or a ~/.config/git/config, that is there and refused ends every git command with exit 128, the git that go starts for a private module included. A refused global ignore list is only a warning, and git add -A then commits the files it names. With no identity given, git commits under the account's own name.

A file of the launch's own in its place, with the ignore list copied, let commits through and kept the ignored files out. Git still warned that it could not read ~/.config/git/attributes, and no probe used an attribute or a filter. A walled stage's git file already carries the person's filters (readStageGit in internal/core/runner/wall.go), and a file without them would commit a large file whole where a filter should have stored a pointer. It carries every filter whole, and a filter is a command: the launch's git runs it inside the fence, and the launch can read its text. Nothing is built yet.
