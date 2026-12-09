---
id: dcn-2612091939492990
slug: itd-22-on-the-security-review-of-the
date: 2026-12-09
door: two-way
risk: low
on_auto: true
---
2026-12-09 — itd-22, on the security review of the plan at 7a10517, a call the guard passes is no decision on the hook path, the host's own permission flow deciding, and is a different answer from an approval. The host-neutral answer kinds of the hook path are a pass, a deny with its reason, context to add and a system message; DecodeAnswer reads a pass and an approval as different answers, so hook-corpus fails a host profile that encodes a pass as its host's approval; and the rewritten-command kind is dropped from the hook path, since no hook entrypoint rewrites a command and the one producer of an allow with a rewritten input, the permission-prompt server the claude runner starts (internal/surface/cli/guard_approve.go), stays outside the seam. Each host draft carries the rule. Grounds: the reference guard never sets a permission decision on a pass (internal/surface/cli/guard_hook_output.go: a decision would bypass the host's own permission flow), and the review found that a profile mapping a pass to its host's allow, the likely mapping on agy, would let every call the guard does not refuse skip the person's own permission policy while every required check still passed. Reverse: a hook entrypoint that rewrites a command, which brings the kind back with its producer, a corpus case and a rule on what a host may do with it.
