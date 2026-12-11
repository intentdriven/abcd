---
schema_version: 1
id: "iss-2612110846341051"
slug: "testthereceiptreadendsatitsdeadlinewhile"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "records-only preflight of relreq-1209, 10 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/receipt_context_test.go"
remedy: "Widen the 500ms deadline, since the end bound already allows 10s, or run the stub git once before the timed read so a cold shell start is not counted against the deadline; the read takes a context that already exists, so the deadline cannot be started from inside the stalled call."
---

TestTheReceiptReadEndsAtItsDeadlineWhileGitHangs/the_worktree_listing failed in a records-only preflight under load 15.8 on 16 cores (relreq-1209 at 215bb62, 10 Dec about 19:10Z): the 500ms context expired before the stalled worktree-listing call was logged, so the test reported that no call was made. The listing is the read's first git call, so nothing comes before it; the likely cause is that the deadline starts before the goroutine and the stub git is a shell script that logs only once the shell has started, which under load can take longer than the deadline.
