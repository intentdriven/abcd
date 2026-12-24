---
schema_version: 1
id: "iss-2612232218277597"
slug: "you-use-abcd-in-a-project-of-your-own"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/land.go"
remedy: "At the start of `abcd build`, `build next` and a hosted `abcd drain`, and in `drain --dry-run`, warn when the default branch's make file cannot hold the target, with the check the drive uses; a refusal would stop the very build that adds it. At the landing, say when the target is missing and that `--discard` ends the lane. Refuse a `--preflight-failed` log that ends on make's no-rule line for preflight. State the need in `commands/build.md` and at the end of the set-up. Test first: such a log opens no fix round."
deferred_after: v0.19.1
deferral_reason: "Can wait one release: the landing has asked for this receipt since v0.12.0 and the paid fix rounds have been there since v0.18.3, so this cut makes nothing worse, and it was confirmed only while the cut was being tested. No work is lost: it stays on the lane's branch, and abcd implement step --discard with the lane's name saves the commits in a bundle and ends the lane. It stands at the front of the next release, because following the printed advice costs a person agent runs that cannot help. The branch savehandback-1223, which changes other parts of the same file, lands before the repair."
---

You use abcd in a project of your own that has no `make preflight`. Set-up says it is complete and does not mention one. Your agent runs `abcd build` or `abcd drain`; an implementer and two reviewers finish the work. Then `abcd implement step` refuses to push and says to run `make preflight`, which `mints the receipt` (`internal/core/implement/loop/land.go:2763`). There is no such target, and one you add writes no receipt by itself. Following the next advice, `--preflight-failed <log>`, opens a fix round with three more agent runs, twice at most: nine runs, nothing landed. Only the last refusal names `--discard`, which ends the lane and saves its commits. The next issue starts the same way. `abcd drain --drive` now refuses such a repository at its start; the build and the drain an agent runs do not. The refusal is there since v0.12.0, the fix rounds since v0.18.3. Seen in two small JavaScript repositories with scripted agent answers.

## Deferral 2026-12-23

Deferred past v0.19.1: Can wait one release: the landing has asked for this receipt since v0.12.0 and the paid fix rounds have been there since v0.18.3, so this cut makes nothing worse, and it was confirmed only while the cut was being tested. No work is lost: it stays on the lane's branch, and abcd implement step --discard with the lane's name saves the commits in a bundle and ends the lane. It stands at the front of the next release, because following the printed advice costs a person agent runs that cannot help. The branch savehandback-1223, which changes other parts of the same file, lands before the repair.
