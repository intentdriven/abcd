---
schema_version: 1
id: "iss-2612111527169883"
slug: "abcd-build-on-an-intent-that-already-has"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "build runs of itd-2610301750162657 and four other intents"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/build.go"
remedy: "When abcd build resumes a run, re-read the spec and, for a lane that has no commits and no receipt and whose step is now marked landed, drop that lane and open the next unlanded step whose needs are met, as a fresh build would; a lane with work on it is never dropped."
resolution: "abcd build now re-reads the spec when it resumes an intent's run: a lane on a step since marked landed that holds no work is dropped, its clean worktree and branch removed, landed pending steps are skipped, and the next unlanded step whose needs are met opens; a lane with work is kept, and a run left with nothing to build finishes and says so"
impact: fix
resolved_by:
  commit: "7b6082946"
---

abcd build on an intent that already has an idle run resumes that run as it stands, even when the step its lane was given has since been marked landed in the spec. The lane's brief still names the finished step, so the build cannot open the next unlanded step, and the only way past is the person's account-wide implement stop. Seen on 2026-12-11: after the spot-check spec's steps 1, 2 and 4 were marked landed (pull request 2082), abcd build itd-2610301750162657 resumed run-2612111300469736 with its lane still on step 1 instead of opening step 3; four other idle runs from the same day are in the same state.
