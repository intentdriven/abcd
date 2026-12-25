---
schema_version: 1
id: "iss-2612241023002512"
slug: "commands-mode-md-promises-one-away"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/store.go"
remedy: "Take the key from the function iss-2612232323066594 asks for. Keep the common git folder (`--git-common-dir`) in the away record; without a live record under the key, every verb and hook treats a live one with that folder as its own. Test, failing first: set on main, the mode shows after a subtree merge and in a worktree on a pages branch; a second clone on main too, another project never."
---

`commands/mode.md` promises one away record for every working copy of a repository. It is filed under the first commit that `git rev-list -n 1 --max-parents=0 HEAD` names (internal/core/autonomy/store.go, line 62). After `git subtree add`, or on a pages branch with its own history, that can be another commit. There `abcd mode` shows no away time, questions go to a person who is not there, and `abcd mode back` says `not in the away mode; nothing to end`. The mode still holds on the other branches. A second clone on a pages branch shares neither the commit nor the git folder, so the page must name that limit. Since v0.16.0.
