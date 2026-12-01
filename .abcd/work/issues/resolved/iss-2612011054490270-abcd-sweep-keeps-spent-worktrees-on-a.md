---
schema_version: 1
id: "iss-2612011054490270"
slug: "abcd-sweep-keeps-spent-worktrees-on-a"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "abcd sweep dry run, 2026-12-01"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/liveness.go"
remedy: "Leave the reservations' own state directory, .abcd/.work.local/reservation/, out of the recent-write hint, and read each worktree's reservations through a view that reads no generated set, so the sweep writes nothing into the worktrees it judges."
resolution: "Fixed in two commits: c0147f43efe407cd9775a79e59c0df1ede435095 leaves abcd's reservation state, .abcd/.work.local/reservation/, out of the sweep's recent-write hint, its directory's own time included; 3175bcda7ad96b35248f840e8a39be7e962b587b has the sweep read each worktree's reservations through claim.ViewHolds, which keeps no generated set, so a dry run writes nothing into the worktrees it judges (dcn-2612011110257560)."
impact: fix
resolved_by:
  commit: "3175bcda7ad96b35248f840e8a39be7e962b587b"
---

abcd sweep keeps spent worktrees on a write the sweep makes itself. For each worktree that keeps a copy key, the liveness probe reads that worktree's own view of the reservations (worktreeView calls claim.View), and the view keeps the generated set it computes in the worktree's local tier, at .abcd/.work.local/reservation/generated (keepGenerated, called from generatedFilesAt), whenever origin's default branch has moved to another tree or the binary has changed since that worktree's last view. Later in the same probe the recent-write hint walks the worktree and finds .abcd/.work.local/reservation, whose time the cache's atomic rename has just moved, within its window, so the worktree is kept as recently written. Each sweep renews the keep, so a clean, merged worktree that ever reserved is never cleared, and only a person's hand-delete removes it. A dry run on 2026-12-01 from 10:32:31 to 10:39:22 UTC rewrote the file in about 170 worktrees of the store at 10:35 to 10:36 and kept 145 of them for '.abcd/.work.local/reservation was written at 2026-12-01T10:3x, within the last 24h', 110 of those clean and merged by forge (hostprompt-1129, on branch hostprompt-1129b, among them). No row named the file itself, so leaving out the file alone would not end the keep. The cache arrived on 2026-11-14 in 482ac1dc1 and ships in v0.17.0 and v0.17.1. The notes archive already treats the file as machine-written (isGeneratedSet in internal/core/ahoy/worktree/notes.go); the recent-write hint does not, and the dry run's header, 'nothing changed but the fetch', is untrue while the sweep writes into every worktree it judges.
