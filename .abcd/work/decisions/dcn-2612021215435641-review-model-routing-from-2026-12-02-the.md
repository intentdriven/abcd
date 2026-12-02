---
id: dcn-2612021215435641
slug: review-model-routing-from-2026-12-02-the
date: 2026-12-02
---
2026-12-02 — Review model routing from 2026-12-02: the security review of every change runs on Fable 5.2; the correctness review runs on Sonnet 5.5, and on Fable 5.2 only for a critical change (the release path, landing and merge holds, the guard, a trust boundary). Security work itself (building a security fix, triaging an advisory, guard work) also runs on Fable 5.2. Other builders, research, docs passes and changelog composition stay on Opus 5.5 or Sonnet 5.5. Grounds: the product thinker's instructions of 2026-12-02 allow Fable 5.2 again for critical review, the security review and security work, and for nothing less critical. This sets aside dcn-2611281045327430 (the review pair on Opus 5.5 instead of Fable 5.2) for the work named here, and the fallback of dcn-2611252239006461 holds again for it: a Fable 5.2 review that fails on a usage limit is started again at once on Opus 5.5, never on the agent that wrote the change. Reverse: a later decision routing the work otherwise.
