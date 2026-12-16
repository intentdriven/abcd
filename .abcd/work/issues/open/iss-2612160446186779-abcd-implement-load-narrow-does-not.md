---
schema_version: 1
id: "iss-2612160446186779"
slug: "abcd-implement-load-narrow-does-not"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement"
remedy: "The narrow classifier reads go test's -C <dir> (and -C=<dir>) flag, resolving the named packages against that directory, so a run of a few named packages there is admitted as narrow like the same run from inside the directory; a fail-first test covers both spellings"
---

abcd implement load --narrow does not recognise go test -C <dir> as a narrow run. On 16 December a reviewer sub-agent, whose shell working directory resets between calls, ran a single test as: abcd.sh implement load --wait --narrow -- go test -C <worktree> -count=1 -run <one test> ./internal/surface/cli/. The gate queued it as a whole run behind three preflights, so the review finished without a result and the run was left waiting until it was stopped. The -C form is the natural one for an agent whose cwd does not persist.
