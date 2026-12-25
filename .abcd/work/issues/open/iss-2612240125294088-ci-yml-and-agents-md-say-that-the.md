---
schema_version: 1
id: "iss-2612240125294088"
slug: "ci-yml-and-agents-md-say-that-the"
severity: "nitpick"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/ci.yml"
remedy: "Correct all three places: on Linux the first job to finish on `main` saves the cache, today the attribution check; it holds no race builds; the key follows `go.mod`. Whether the race jobs gain from cache keys of their own is a separate question for iss-2609012313465609, whose grounds call caching largely in place. Each race job would need its own key. Measure the race step before and after, and keep the change only if it saves a minute or more."
---

`ci.yml` and `AGENTS.md` say that the nightly run saves the Go cache; on Linux another job does. `.github/workflows/ci.yml` (line 11 and lines 354 to 361) and `AGENTS.md` (line 210) say that the nightly run saves the Go build cache that later runs start from. For macOS that holds. For Linux it does not. `attribution.yml` runs on every push to `main`, so it comes first after a change of `go.mod` and saves the cache under the shared key. It builds only `./cmd/abcd`, without the race detector. A saved cache is not replaced, so the race jobs find it, save nothing and compile their builds anew in every run. The key also follows `go.mod`, not `go.sum` as the comment says. The time lost is small: in the queue run of 23 December at most two and a half minutes of 65. The sentence matters more, because whoever works on the speed of CI will rely on it.
