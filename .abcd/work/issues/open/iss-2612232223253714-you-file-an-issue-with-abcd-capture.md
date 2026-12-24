---
schema_version: 1
id: "iss-2612232223253714"
slug: "you-file-an-issue-with-abcd-capture"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drain_origin.go"
remedy: "Where the drain compares the checkout with origin, also list the issues open here that origin's default branch holds in no status folder. Print one line in the dry run, in `--list` and where a drain ends empty, such as `1 open issue here is not on origin/main: push it first`. Where git ignores the ledger, say that a drain cannot work here. Give `abcd build <iss-N>` the same advice. Test first: one committed, unpushed issue."
---

You file an issue with `abcd capture`, commit it and run `abcd drain`. It answers `Drain ended, nothing eligible is left`, and the dry run says `Can fix 0, Cannot fix 0`, although `abcd capture` shows one open issue. The drain reads its list from origin's default branch, which is intended, but it does not say that an issue open here is missing there (`internal/core/implement/loop/drain.go:2332`). `drain --dry-run --list` even says that the checkout is 0 commits behind. After a push the issue is found. In a repository set up with `--visibility public`, git ignores the issues, so the drain can never take one and says the same each time. `abcd build <iss-N>` does name the difference, then sends you to the dry run, which lists nothing (iss-2611221728043111). Nothing is lost. In releases since v0.15.1. Seen in two small repositories.
