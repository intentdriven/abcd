---
id: dcn-2612051023062801
slug: abcd-makes-no-change-for-two-remote
date: 2026-12-05
---
2026-12-05 — abcd makes no change for two remote branches whose names differ only in letter case. A plain git fetch on a case-insensitive disk can then point one tracking ref at the other's tip. That is git's behaviour for any repository with such a pair, so under abcd-fixes-what-it-adds it is not abcd's to fix. abcd's own readers fetch by their own refspec, which writes the right tip back, and the pre-push hook already refuses a folder-name clash in any case. Grounds: the abcd/ folder security review at 9ae2be826 ran it in a scratch repository and saw an abcd refspec fetch restore the ref. Reverse by having the readers compare refs case-folded and refuse a twin, if a case is found where abcd's own fetch does not restore it.
