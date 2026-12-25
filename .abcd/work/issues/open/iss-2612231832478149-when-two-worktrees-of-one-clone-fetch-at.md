---
schema_version: 1
id: "iss-2612231832478149"
slug: "when-two-worktrees-of-one-clone-fetch-at"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/primitives.go"
remedy: "When git says the ref's old value did not hold (`incorrect old value provided`, or `cannot lock ref` with `but expected`), run the same fetch once more and report only that result: in `FetchDefault`, `fetchWithContext` (before it drops the default branch) and `ReadFetchedDefault`. These fetches keep the person's locale, so set `LC_ALL=C` on them. Never repeat a fetch the drive's check stopped (`NotRunError`). Never take the moved ref as it stands: the winning fetch may have begun earlier and written an older commit. Tests, failing first: a git function failing once that way gives no error; a network failure runs once; a reservation-only move leaves no gap."
---

When two worktrees of one clone fetch at the same moment, a drain waits, `abcd land` refuses, `make preflight` skips its merge check as offline, or the guard refuses one merge command (where the facilitator mode is auto). git will not move a tracking ref that the other fetch has just moved, and `FetchDefault`, `fetchWithContext` and `ReadFetchedDefault` take that failure for an origin that cannot be read. For the drain's fetch a moved reservation branch alone is enough. Transcripts of 68 days hold two real git refusals of this kind, one from a plain git fetch or pull, neither on `origin/main`. Nothing is lost, and a later try works. git's refusal was reproduced in throwaway clones; abcd's handling was read in the code, not run.

Added 24 December 2026: three more fetches take a ref that another fetch has just moved for a failed fetch: the sweep's own fetch of all branches (`fetchFirst`, `internal/core/sweep/sweep.go`), where any moved branch is enough and nothing is judged; `fetchTip` in `internal/core/claim/maxlive.go`, which refuses the act; and `FetchBranch` in `internal/core/claim/remote.go`, for the spot-check's branch. Give them the same single repeat. In `fetchTip` no repeat is needed when the commit origin named is here after the failure. Read in the code.
