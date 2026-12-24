---
id: dcn-2612232035317065
slug: the-away-stop-check-calls-an-own-branch
date: 2026-12-23
door: two-way
risk: low
reverse: "Remove markRiding and its call in livework.go; the check then asks for every branch's own preflight again."
files: ["internal/core/autonomy/livework.go", "internal/core/autonomy/owedread.go"]
on_auto: true
---
2026-12-23 — The away stop check calls an own branch waiting while a proved preflight of this account runs at a commit that contains it, and nothing more. The excuse for a branch whose containing branch already has a receipt is not built: a receipt never expires, so work inside a branch nobody lands any more would be excused for good, and a pushed bundle with no pull request owes nothing itself, so neither would be named. A live run ends, and the branch is then asked for again: an unpushed one until the bundle is pushed, a stacked one until it lands or the checklist drops it. That is the cost. The receipt half stays with iss-2612172040468454, on the condition that the containing branch has an open pull request into the default branch.
