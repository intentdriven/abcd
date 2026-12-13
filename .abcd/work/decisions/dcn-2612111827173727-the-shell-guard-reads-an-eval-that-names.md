---
id: dcn-2612111827173727
slug: the-shell-guard-reads-an-eval-that-names
date: 2026-12-11
on_auto: true
---
2026-12-11 — The shell guard reads an eval that names alias, unalias, disable, enable, trap, autoload, zmodload, functions, hash or setopt as able to cd, rather than dropping = from the eval's plain bytes: trap cd DEBUG and disable cd carry no =, and dropping it would refuse plain text such as eval make CFLAGS=-O2. And a line that can set CDPATH or cdpath anywhere, in any spelling or through a name it does not fix, or a session whose environment holds one, makes a cd with a relative operand that both shells search (not absolute, not opening with ., .. or ~) lead anywhere, so a relative write after it is refused. To reverse: take the ten names out of evalRunners in internal/core/guard/dirwalk.go, and drop the cdpathSearched test from effect.
