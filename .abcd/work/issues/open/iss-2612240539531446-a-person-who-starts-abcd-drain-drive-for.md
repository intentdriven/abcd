---
schema_version: 1
id: "iss-2612240539531446"
slug: "a-person-who-starts-abcd-drain-drive-for"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/land.go"
remedy: "In `armLane`, when GitHub answers that auto-merge is not allowed, leave the pull request open with that reason and the setting's name, as `abcd land` does, and count no refusal. Before the drive's question, read `autoMergeAllowed`; if it is off and a check is required, say so in the plan. If it cannot be read, say nothing. Name the setting in `commands/drain.md`. Build it with iss-2612231856235947, which changes the same lines. iss-2612231314447367 changes `armLane` as well: where every required check has passed, `gh` merges at once, also with auto-merge off. Tests, failing first: this refusal hands nothing back; the plan shows the line; any other refusal still counts."
---

A person who starts `abcd drain --drive` for the night can find each finished lane handed back as stuck. On GitHub, auto-merge is off until somebody switches it on. Where it is off, the default branch has a required check and `facilitator.mode` is `auto`, each lane is built, reviewed, tested and pushed; then abcd asks GitHub to merge it once the check passes, and GitHub refuses. The drive tries three times, about 30 seconds apart. If the check still runs, the lane is handed back and the next issue is built with the same end. Nothing reads the setting before the first lane, and neither the plan nor `commands/drain.md` names it. No work is lost: the pull requests stay open and can be merged. The hand-back does not say so; the `--discard` it names closes them. `abcd land` leaves such a pull request open and says why; the loop counts a refusal (`armLane`, `noteRefusal`). Out since v0.16.2, the first release with a drive. Read in the code and in the public source of `gh`; not run.
