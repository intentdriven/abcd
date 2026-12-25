---
schema_version: 1
id: "iss-2612241843521239"
slug: "abcd-says-of-a-role-kept-on-the-host"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of 24 December 2026 on what abcd says about money"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/config.go"
remedy: "Have those texts say that a role kept on the host uses none of the person's keys, and that the session itself runs on their plan, which can bill usage credits where those are switched on; the invariant's definition of spending by keys stays. A test, failing first, reads the diagnostic and the help of build and refuses the words `spends nothing`."
---

abcd says of a role kept on the host that it spends nothing of the person's, but the host session runs on the person's plan, which can bill usage credits where those are switched on. The words stand in a diagnostic (internal/core/runner/config.go), the help of build (internal/surface/cli/build.go), the CLI reference (docs/reference/cli/commands.md) and the build chapter (04-surfaces/34-build.md). They rest on the invariants page, where spending is billing per use by a key and the host session does not count (02-constraints/03-invariants.md). A person who reads them may take such a run to cost nothing. The like sentence in 05-internals/02-adapters.md is about a local server with no key; it is true and stays.
