---
schema_version: 1
id: "iss-2612231919566636"
slug: "after-abcd-ahoy-uninstall-a-repository"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/apply.go"
remedy: "1. A receipt line and a JSON list `kept`: each hook left, `core.hooksPath` and `abcd.binary`, with how to undo each. Name the unset command for `core.hooksPath` only when every file in `.githooks/` carries abcd's marker. Unset `abcd.binary` when it names the file just removed. Correct the next-step sentence. 2. With no plugin root, take the recorded path when `isOwnedCopyFile` holds, as `detectInstallMode` does. Never remove hook files unasked (a private-name check people may want goes too), nor unset `core.hooksPath` (it may serve the project's own hooks). Tests, failing first: the receipt names each hook; a recorded copy elsewhere on `PATH` is removed."
---

After `abcd ahoy uninstall` a repository keeps abcd's git hooks (up to four in `.githooks/`, or the clone's own `commit-msg`), `core.hooksPath` and `abcd.binary`. The receipt names none, yet the next step says abcd is gone from the repository. Later commits still run the hooks, which can warn about a command that was removed. Separately, without a plugin, a command installed with `--bin-dir` is reported `absent` and stays, unless the flag is given again: `adoptedBinTarget` looks only for a dangling link and at `~/.local/bin/abcd`, not at the copy `~/.abcd.noindex/path-entry` records. `install.sh --bin-dir` with no plugin is enough. First releases: v0.4.2 (hooks), v0.6.2 (the copy), v0.18.0 (the sentence). Seen in a throwaway home; no test was run.
