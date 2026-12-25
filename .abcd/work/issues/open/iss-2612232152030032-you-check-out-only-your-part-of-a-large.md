---
schema_version: 1
id: "iss-2612232152030032"
slug: "you-check-out-only-your-part-of-a-large"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/board_summary.go"
remedy: "When `.abcd/config.json` is missing, ask git whether it is marked as left out. If so, say `this checkout leaves .abcd out` with `git sparse-checkout add .abcd .githooks`, in place of the install advice, and have `abcd ahoy install` stop there. The stop in install comes first; the board's line can follow. Test, failing today: in a sparse clone the board names the sparse checkout and install writes nothing; a full clone, and one whose `.abcd/` was deleted by hand, behave as before."
---

You check out only your part of a large repository, with git's sparse checkout, and `.abcd/` is not in it. abcd then says the repository has no record and shows 0 open issues, although it has both. The repository's own checks, such as the one on pull-request text, are off without a word. If you follow the advice and run `abcd ahoy install`, it writes default settings over the committed ones; committing them would switch those checks off for everyone. The cause: abcd takes a file missing from the disk as never set, and does not ask git whether it was left out on purpose. This kind of checkout is rare, and git status shows the change. Seen in a throwaway repository.
