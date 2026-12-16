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
remedy: "In step 10, point GIT_CONFIG_GLOBAL at a file abcd writes for the launch, holding the person's name and address and a core.excludesFile that names a copy of their global ignore list, and have TestScrubbedEnvStripsHijackKeepsGlobalConfig clear that variable first, since it fails where it is set."
---

A fenced launch that may not read the person's git settings either cannot run git or commits what they ignore. A ~/.gitconfig, or a ~/.config/git/config, that is there and refused ends every git command with exit 128, the git that go starts for a private module included. A refused global ignore list is only a warning, and git add -A then commits the files it names. With no identity given, git commits under the account's own name. Nothing is built yet.
