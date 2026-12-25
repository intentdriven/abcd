---
schema_version: 1
id: "iss-2612250401172308"
slug: "a-test-that-counts-worktree-listings"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "code reading of branches before they landed, 24 and 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim/sibling_cost_test.go"
remedy: "Count the listings by pass, not by call: count a refused -z call and its fallback as one. A test runs the count over a git stand-in that refuses -z."
---

A test that counts worktree listings assumes git 2.36 or newer. An older git refuses the -z form, so each listing makes two calls and the count of two in internal/core/claim/sibling_cost_test.go is four. Read in the code, not run on an old git.
