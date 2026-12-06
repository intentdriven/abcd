---
id: dcn-2612041849526060
slug: the-ignore-rule-for-abcd-s-branches-is
date: 2026-12-04
---
2026-12-04 — The ignore rule for abcd's branches is documented as one negative fetch refspec, git config --add remote.origin.fetch '^refs/heads/abcd/*', in commands/reserve.md and docs/reference/terminology.md, and abcd writes no fetch configuration itself. Checked with git 2.52: the negative refspec keeps every abcd/ branch out of a plain fetch, while abcd's own reads still see them, because each names its refspecs on the command line, which git uses in place of the configured ones. Grounds: the ruling names the one ignore rule as documentation, and writing a clone's fetch configuration is the person's choice. Reverse by removing the two passages.
