---
schema_version: 1
id: "iss-2612232323066594"
slug: "abcd-files-a-project-s-transcripts"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/gitutil/repo.go"
remedy: "With several first commits, take the one whose entry in abcd's registry names this checkout's path or its `origin`. If none does, take the one along the first parents (`--first-parent`), which a merge into the project never changes. Never use another project's folder. With one first commit nothing changes. `abcd ahoy` names a second folder that belongs to this checkout. Tests: subtree with and without `--squash`, a managed library, and a default branch merged the other way round."
---

abcd files a project's transcripts, memory notes and worktrees under its first commit, read as `git rev-list -n 1 --max-parents=0 HEAD` (`internal/gitutil/repo.go:525`). With two such commits git names the newest. `git subtree add --squash` always makes a new one; without `--squash`, or with `git merge --allow-unrelated-histories`, it happens when the other project is younger. Tried: afterwards `abcd memory` counts the project's note under `Other repositories`, the agent no longer gets it, `abcd history` shows nothing, and `abcd ahoy worktree list` calls the lane `outside`. If abcd manages the other project on the same computer too, its transcripts and notes appear as this project's, and new transcripts are stored among them. No file is deleted. `abcd ahoy` at most suspects a re-founded repository, and registering it brings nothing back. The lookup is there since v0.1.0. iss-2610140819442690 names the cause for shallow clones; its proposal to refuse such a history would not help here.

Added 24 December 2026, from a comparison of all the open records with each other: Many callers read the first commit through gitutil.RootCommitContext without the installation check, and iss-2612230014555726 and iss-2612230014532475 may add more. Make the choice in one function that every caller uses, not only in deriveIdentity. Test: after a squashed subtree, the hook that stores a transcript, the prompt hook and abcd history name the same folder.

Added 24 December 2026: Compare the registry's path with the main checkout's, never with a linked worktree's own; otherwise, without an `origin`, the worktree gets another folder. Test that worktree. The refusal in `internal/core/occupancy/occupancy.go` that sends a person to `git rev-list --max-parents=0 HEAD` must name the chosen commit instead.
