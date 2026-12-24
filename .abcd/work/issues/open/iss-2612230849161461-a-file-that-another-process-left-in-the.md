---
schema_version: 1
id: "iss-2612230849161461"
slug: "a-file-that-another-process-left-in-the"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/labmatrix_cdtext_test.go"
remedy: "In the four rows run over labWalkRegistries, source names that nothing else would leave there, such as ./abcd-test-absent.sh and ./abcd-test-absent/bin/activate. Leave labWalkRegistries and the worktree rows that read fixtures as they are. Test: with TMPDIR naming a folder that holds an env.sh with a cd, TestASourcedFileIsReadForACd passes."
---

A file that another process left in the temporary folder can make abcd's guard tests fail on unchanged code, for a person or agent working on abcd. labWalkRegistries (labmatrix_walk_test.go) builds registries whose working folder is os.TempDir() and, where it stands, /private/tmp. TestASourcedFileIsReadForACd (labmatrix_cdtext_test.go) runs four rows such as `. ./env.sh; cp a.txt b.txt` through them and expects no refusal, but writes env.sh and .venv/bin/activate only in the first worktree folder it makes. The guard therefore reads whatever stands under those names in the two shared folders. A file there that can change directory makes the later relative write a refusal; plain assignments and a stock activate script do not. This was only read, never seen to happen, and it is rare: CI and an ordinary developer machine have no such file.
