---
schema_version: 1
id: "iss-2612230118535023"
slug: "the-first-commit-in-every-new-worktree"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".githooks/commit-msg"
remedy: "Put the flag back on the three builds in .githooks/commit-msg and .githooks/pre-commit, spelt --trimpath with two dashes, because the shell guard misreads the form with one (iss-2611070737204944), and restore the test that looked for it, which 8a9cf12de7 removed. Record that the condition of dcn-2611071820445224 is met. A merge of this change does not stop a running drive, but updating the checkout a drive runs in does, so leave that checkout alone until the drive has ended. Before landing, time the hook's build line in a fresh worktree with and without the flag."
---

The first commit in every new worktree compiles the whole of abcd again and keeps a second copy of the result. The commit hooks build abcd without the trimpath flag, so what another worktree has already compiled cannot be used, while scripts/abcd.sh and the Makefile build with it. The flag was taken out on 7 November 2026 until a running drive ended or its fault was fixed (dcn-2611071820445224). The fault has been fixed since (iss-2611071820538335), but nothing put the flag back, and iss-2611062218023630 is resolved on the ground that the hooks have it. By that record's measurement in November, a build without the flag writes 170.5 MiB in 6.3 seconds, and one with it 1.9 MiB in 1.0. It was not measured again.
