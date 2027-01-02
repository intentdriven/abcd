---
schema_version: 1
id: "iss-2701020403362273"
slug: "drive-copy-failure-skips-retries"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Move the copy into the part that is retried when a drive resumes after an update, so that its failure is treated like any other failed start and leads to further attempts and then to the rollback."
---

Failing to copy itself costs a freshly updated drive both its retries and its rollback. After swapping a release in, a drive re-executes, and the first thing the new process does is make its private copy. Should that fail, for instance on a full disk or because the lock on the copy folder is not obtained in time, runDrive (internal/surface/cli/drain_drive.go) gives up on the spot: the scheduled further attempts and the restore of the old version both come later in the function and are never reached. What may be a passing fault thus stops the drive, with a message that points neither to the saved binary nor to a way of continuing. No drain state is lost; starting again picks it up. Read in the code, not run.
