---
id: dcn-2612051033022179
slug: the-user-docs-at-docs-keep-the
date: 2026-12-05
---
2026-12-05 — The user docs at /docs/ keep the documentation theme's fixed, opaque header for now. The fog ruling (dcn-2612050810393987) reaches them in a later change, built and checked where the docs toolchain is installed. The first fog change covers abcd's own site, its record pages and the site a managed repository is seeded with, which share one stylesheet. The docs pages are themed apart, and a theme override cannot be checked by eye on this machine, so changing them blind could break the reading surface people use most. Reverse by including the docs theme override in the site fog change once it can be rendered and checked.
