---
schema_version: 1
id: "iss-2612230107133537"
slug: "discarding-a-lane-can-get-stuck-halfway"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/hold.go"
remedy: "In implement/loop/hold.go, when deleting the branch fails, read the branch again: only if it still stands at the tip that was saved, remove the bundle as the worktree step does, and say so when it cannot be removed. In every other case keep the bundle and name it in the refusal, because git can report a failure after the branch is gone, and the bundle is then the only copy of the commits. In discard_unheld.go, when a plain file already has the bundle's name, save a new bundle under the next free name. Do not accept the old one because its header matches: a header does not show that the file is complete, and the branch is deleted on the strength of it. Keep refusing a link. Once the branch is gone, name the bundle and the branch in any refusal, and give the discard as the command to run again. Test with a lock file on the branch: the first discard is refused, the lock is removed, and the second succeeds and names its bundle."
---

Discarding a lane can get stuck halfway. abcd first saves the lane's commits in a bundle file and removes the worktree, then deletes the branch. If deleting the branch fails, for example because another git process holds a lock, or if the command is stopped at that point, every later try is refused because the bundle is already there. The refusal says the commits could not be saved, although they are in the very file it names. If a later step fails instead, such as closing the pull request, the next try finishes but never says where the commits were saved. No commits are lost. The code is older than the review's range.

Added 24 December 2026: in the same function: `saveLaneBundle` closes and links the bundle without flushing it to disk, and the worktree and branch go right after. After a power cut within seconds, the bundle can be missing or empty. The run's record still names the branch's tip, so git can restore the commits until it prunes them. While repairing this, flush the file before the link and refuse the discard if that fails; flush the folder after the link, tolerating a refusal. Test: a failing flush leaves worktree and branch in place.

Added 24 December 2026: Flush the bundle to disk as described above and, once the branch is gone, name the bundle and the branch in every refusal and in the answer of the next try. Where `clearLeftBundle` stands in `handback.go`, the stuck retry is already repaired, and no next free name is needed.
