---
id: dcn-2612112010015666
slug: abcd-ahoy-credential-keeps-reading-a
date: 2026-12-11
door: two-way
risk: low
reverse: "Make readKey call readKeyTrimmed again and say so in its comment."
on_auto: true
---
2026-12-11 — abcd ahoy credential keeps reading a piped key as it did before the connect rework: one trailing line ending dropped, nothing trimmed and no inner-space refusal, so the store's value check judges it. Trimming and the inner-space refusal stay in ahoy connect alone (readKeyTrimmed). Grounds: fix round note D offered keeping the behaviour or fixing the comment; keeping it changes no verb outside the connect work.
