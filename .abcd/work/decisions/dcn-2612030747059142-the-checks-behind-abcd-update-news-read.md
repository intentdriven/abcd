---
id: dcn-2612030747059142
slug: the-checks-behind-abcd-update-news-read
date: 2026-12-03
---
2026-12-03 — The checks behind abcd update news read only places abcd itself defines (abcd's home config.json, a repository's .abcd/config.json and record folders, and the automation a repository runs: Makefile, scripts/, .github/workflows/ and .githooks/) and name what they found by abcd's own label for the place, never a file name or line from the repository, so the rule that no word of a repository's tracked files reaches a news line still holds, and each check works in any repository abcd manages.
