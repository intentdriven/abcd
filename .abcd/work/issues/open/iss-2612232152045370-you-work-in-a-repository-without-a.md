---
schema_version: 1
id: "iss-2612232152045370"
slug: "you-work-in-a-repository-without-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Where no remote is configured, compare the branch with the local default branch only, and word the item as `has commits not merged into <default branch>; there is no remote to push to`, without offering a queued push. Keep the item: unmerged work is still owed. Test, failing today: in a repository with no remote and one unmerged branch, the stop check names the merge and not a push; after a local merge nothing is owed; with an `origin`, the text is as before."
---

You work in a repository without a remote, switch on away mode and leave an agent to it. When a turn ends, abcd tells the agent that its branch has `commits not pushed` and that it should push. There is nowhere to push to. Queueing the push for you does not help: the same message returns, and a step nobody can take waits for you. Merging the branch locally does clear it, but the message never says so. The cause: a branch counts as not pushed when no remote branch holds its commits, which is always true where there is no remote. No work is lost; turns are. Seen in a throwaway repository.
