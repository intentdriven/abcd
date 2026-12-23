---
schema_version: 1
id: "iss-2612232016363503"
slug: "release-and-landing-commands-say-what"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/launch_receipts_write.go"
remedy: "Start with the receipts: a listing, needing no returns, of the commits each gate's reviewer must still read after `--read`; then let the practice run report an armed merge and still judge the payload, and have `land` warn before the review when a branch is past the commit limit."
---

Release and landing commands say what they need only at the moment they act, so it is met after the work that could have met it. Three cases on 23 December 2026. `abcd launch receipts write` said which commits a reviewer must still have read only when it wrote: the reviewers had read all pages, and the writer then asked for nine code commits more, at a cost of about 6 minutes and 400,000 tokens (measured); its `--dry-run` takes the reviewers' returns, so it cannot be asked before the review is. The practice run of the release roll stopped at an armed pull request before it judged the payload, so the changelog payload could be tried only in a copy that cannot see the forge (reported; not traced in the code). `abcd land` composes no text for a branch more than 200 commits ahead (`maxComposedCommits` in `internal/core/landing/prbody.go`) and says so only then. Any project that releases or lands with abcd can meet these.

## Figures 2026-12-23, fifth round

A fourth case: a release roll waited from about 20:40 for an armed pull request whose commits the release branch already held. The refusal names `--admit` as the way to rule such a merge into the cut (read in `internal/core/launch/mergehold.go`); whether that was tried is not reported. Asked for: an armed pull request whose head the release branch contains needs no separate step.
