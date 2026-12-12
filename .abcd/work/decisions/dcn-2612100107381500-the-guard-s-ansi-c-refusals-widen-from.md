---
id: dcn-2612100107381500
slug: the-guard-s-ansi-c-refusals-widen-from
date: 2026-12-10
on_auto: true
---
2026-12-10 — The guard's ANSI-C refusals widen from \cX to every escape whose reading differs between bash and zsh: a \c with nothing after it, and zsh's \C-x and \M-x key escapes, which zsh decodes and bash keeps as text. Grounds: dcn-2612100008022246's reason holds for each: the guard judges one word and the host shell runs another. Probing on 10 Dec found these three after the \cX refusal went in, and the guard's own decoder also reads a trailing \c unlike bash 5.3. Reverse by narrowing the list back to \cX if a real command is refused.
