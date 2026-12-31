---
schema_version: 1
id: "iss-2612312000489577"
slug: "launch-ship-rejects-every-file-without"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "small checks after the v0.19.4 release"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/bundle.go"
remedy: "Keep the first error on each of the two paths and state it once in the refusal, naming every path in it relative to the repository, as DisplayResolvedPath does, because the errors from both hold absolute paths; say to run again when nothing else is writing in the tree. Test with a stubbed ignore check that fails and with a file that goes away during the walk, and see in each the cause named and no absolute path."
---

launch ship can reject every payload file at once without saying why.

On 31 December 2026 launch ship refused 246 files, once, while a commit was being made in the same worktree. 246 is the number of files in the plugin payload at v0.19.4. Two fail-closed paths in internal/core/launch/bundle.go reject every file together: the hardlink map is marked uncertain by any folder or file that cannot be read during its walk (buildInodeMap), and the ignore pass rejects all survivors when git check-ignore fails (finalize). Neither keeps the error, so the refusal gives a count, or one line a file with the reason fs_error. That the commit moved the tree while it was read is the likely cause and is not proven, and which path ran is not known.
