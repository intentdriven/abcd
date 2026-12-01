---
id: dcn-2611301926528665
slug: the-site-screenshots-audit-keeps-its
date: 2026-11-30
---
2026-11-30 — The site-screenshots audit keeps its path filter, so a record-only pull request runs no browser audit, and the filter's comment now states the residual instead of claiming a record edit cannot move the layout (iss-2610040744587676). Grounds: the one class of record-driven layout break seen (an unbroken path in a title) is closed by construction by the overflow-wrap rules in site-src/site.css; record-only pull requests are most of this repository's traffic and the CI runners are already the bottleneck, so a browser job on each buys little; a break of another kind still surfaces on the next site-touching pull request or a run by hand. Reverse by adding .abcd/development/** and .abcd/work/issues/** to the workflow's pull_request paths.
