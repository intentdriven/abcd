---
id: dcn-2612050027468267
slug: the-copies-read-keeps-dogfood-resolve
date: 2026-12-05
---
2026-12-05 — The copies read keeps dogfood.Resolve without a deadline of its own on sync-1204, deferred rather than fixed here. Grounds: it is the same call the hooks already make unbounded at internal/surface/cli/hook_dogfood.go:80 and :118, which the hook git baseline lists, and it does nothing past one Lstat unless the person keeps a dogfood list in ~/.abcd.noindex/dogfood-roots. Follow-up: bind dogfood.Resolve to a context together with those two hook call sites, in one change to the dogfood package, and lower the hook git baseline to match. To reverse: thread a context through dogfood.Resolve now and pass ahoy.CopiesContext's context to it.
