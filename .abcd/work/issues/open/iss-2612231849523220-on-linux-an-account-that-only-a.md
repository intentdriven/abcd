---
schema_version: 1
id: "iss-2612231849523220"
slug: "on-linux-an-account-that-only-a"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runstop/runstop.go"
remedy: "Say so in the run's start line, or read the account from the directory service through the system's own tool where one is named, as internal/fsutil/home.go refuses where one is named."
---

On Linux, an account that only a directory service knows (not in /etc/passwd) and that starts a run with another HOME has that HOME taken as its own home, so a stop set in its real home is not seen by that run. The published Linux programs are built without the C library and read the account files alone, and the standard library answers such an account's own number from the environment.
