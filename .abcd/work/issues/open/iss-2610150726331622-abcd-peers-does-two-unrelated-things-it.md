---
schema_version: 1
id: "iss-2610150726331622"
slug: "abcd-peers-does-two-unrelated-things-it"
severity: "minor"
category: "future-work-seed"
source: "user-observation"
found_during: "planning interview of itd-2609151838312703, 2026-10-15"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/peers.md"
remedy: "When the session register (itd-2609150819440345) is built, make abcd peers list the sessions running now, move its local duplicate check to abcd status --local and drop its reservation listing in favour of abcd status, updating AGENTS.md, the rules domains and every page that names abcd peers (about 46 files) in the same change; until then leave peers as it is. In the meantime, point readers of AGENTS.md, of the CONCURRENCY rules and of the brief to abcd status --list for reservations, keeping abcd peers for records, and make the status list put live reservations at the top or show nothing but them."
related_intents: [itd-2609151838312703]
---

abcd peers does two unrelated things: it lists records that sibling worktrees and local branches hold that this checkout does not (an agent's duplicate check before filing), and it fetches and lists the reservations on the shared remote. The second duplicates abcd status from itd-2609151838312703, the people's view of what everyone else is doing. The product thinker ruled on 2026-10-15 that peers keeps its name for its future meaning, which sessions are running now, local first and later over a private network such as Tailscale or WireGuard (the session register itd-2609150819440345), and that the local duplicate check belongs under abcd status --local.

Noted on 24 December 2026. An older build, run from a linked worktree on a branch (535abc1479) that trailed origin/main by 872 commits, got some 12,000 lines out of `abcd peers --list` at 19:29Z, and the 17 live reservations, about 235 of those lines, came last. The same command run at 709476a3e1 gave 895 lines at 22:41Z. Its length follows how far behind the checkout is, since it prints, for every sibling worktree and unmerged branch, each record that is not as the running checkout has it (`internal/core/peers`). For reservations, `abcd status` gives a count; `abcd status --list` at 22:31Z took 237 lines to name them, with the 17 live ones sorted by id among 211 that were finished. Sessions are nevertheless pointed to `peers` to find reservations: `peers --list` is named by AGENTS.md under Concurrent sessions and by two CONCURRENCY rules in `.abcd/rules.json`, and the brief gives `abcd peers` as their listing in `04-surfaces/37-reserve.md` and `04-surfaces/README.md`, while `04-surfaces/08-abcd.md` states that `peers` and `status` each show every one in their full listing.
