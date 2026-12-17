---
id: dcn-2612171033552683
slug: the-keyless-opencode-fix
date: 2026-12-17
on_auto: true
---
2026-12-17 — The keyless-opencode fix (iss-2612170927133953) refuses an opencode cell whose model names no provider block (opencode's own default model) like the other keyless paths, since nothing says which key or address is meant; a model naming an unconfigured provider was already refused at admission. The matrix, CLI and experiment test fixtures that relied on a keyless launch now route to a local server block or hold a synthetic shell key, the two ways a cell still starts. Grounds: the issue's remedy that a keyed runner with no key abcd holds is never started. Reverse by a ruling of the product thinker.
