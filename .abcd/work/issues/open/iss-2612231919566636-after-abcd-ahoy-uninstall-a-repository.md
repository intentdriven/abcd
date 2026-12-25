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

Added 23 December 2026: three more things stay without a word. (1) The workflows that `abcd launch scaffold` wrote, `auto-release.yml` and `abcd-release-gate.yml`. They go on releasing, which a team may want, but the job `verify` runs `.abcd/development/release-gate/check-reviews.sh`. A team that then deletes `.abcd/` gets a failed run and no release, since the tag and release jobs need `verify`. The missing script was seen, the jobs were read, and no workflow was run. (2) An `AGENTS.md` that setup created stays as an empty file, while a `README.md` that abcd created is deleted. (3) `docs.target` stays in `.abcd/config.json`, so `abcd ahoy install` in a colleague's clone plants the block again once they agree to adopt the repository. The empty file and the planted block were seen; the deletion of `README.md` is from the install guide. For the repair: let the list `kept` name these too: the two workflows, with the sentence that they need `.abcd/development/release-gate/` and go together with it; an `AGENTS.md` left empty; and `docs.target` with its value. Delete none of them unasked. Test: after `launch scaffold` and `uninstall` the receipt names both workflows, and without a scaffold it names none.

Added 24 December 2026, from a comparison of all the open records with each other: The second part makes a bare `abcd ahoy uninstall` remove a command that it leaves today, and that command serves every repository of the account. Build it together with the receipt and help text of iss-2612231919565384; both records change the same receipt. Test, with no plugin, a recorded copy outside `~/.local/bin` and a second registered checkout: the receipt says that the command is gone for the whole account and names that checkout.
