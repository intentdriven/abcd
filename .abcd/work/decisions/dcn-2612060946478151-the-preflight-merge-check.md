---
id: dcn-2612060946478151
slug: the-preflight-merge-check
date: 2026-12-06
---
2026-12-06 — The preflight merge check (iss-2612060710383977) never blocks when it cannot reach a verdict: with no origin/HEAD, a fetch that fails (offline) or a merge git cannot compute, cmd/merge-check prints one warning and exits 0, and abcd land adds a notice and goes on. Grounds: the check exists to save an hour of gated runs when it can; a stale tracking ref is not proof of a conflict, and land's own fetch already refuses a landing that cannot reach origin. The default branch is origin/HEAD's target as last fetched (trackedDefault) for the preflight, and the default the forge and origin agree on for land. The receipt logic is unchanged: the fetch moves a remote-tracking ref only, which git status never shows. Reverse by making a fetch failure exit 1 in cmd/merge-check.
