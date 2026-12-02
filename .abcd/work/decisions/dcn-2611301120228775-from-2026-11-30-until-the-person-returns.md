---
id: dcn-2611301120228775
slug: from-2026-11-30-until-the-person-returns
date: 2026-11-30
---
2026-11-30 — From 2026-11-30 until the person returns on the evening of 2026-12-01, every change the away run lands is reviewed by two agents, one on Opus 5.5 and one on Sonnet 5.5, as the person asked on leaving: the security review runs on Opus 5.5 and the correctness review on Sonnet 5.5. Grounds: a security finding is fixed in the same cycle or kept private, so the review whose miss costs most gets the larger model, and the correctness review's checks (the record, the docs, the commit text against the diff) suit the faster one; each still works on a verifier's copy, writes its verdict for the exact head, and blocks landing on a fix-first. Reverse: swap the two models between the roles, or put both reviews on one model, by a later decision; nothing else changes.
