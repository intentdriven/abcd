---
id: dcn-2612081326373617
slug: every-agent-harness-abcd-runs-as-a
date: 2026-12-08
on_auto: true
---
2026-12-08 — Every agent harness abcd runs as a runner takes two routes, as the claude runner already does: a subscription route on the person's own sign-in to the vendor, and an API route on a key the person names. A harness that offers only one of them ships with that one and records the other as owed, never as refused by design. For itd-2612081252093459 this means the antigravity runner takes the person's Google sign-in (runner.antigravity.route signin, the default) and a Gemini API key (route key); the key route inside drain --drive waits on the budget intent itd-2611011230226453, as every key route in a drive does. Grounds: the person asked that each harness take both a subscription route and an API route, the way the claude runner runs on a subscription profile or bare on an API key (internal/core/runner/config.go, RN2); a person may hold either kind of access, and one runner per harness that serves both keeps the role routing, the guard and the receipts the same whichever they hold. Reverse: a decision that a named harness serves one route only, recorded on its intent, and the runner's route key dropped from its configuration.
