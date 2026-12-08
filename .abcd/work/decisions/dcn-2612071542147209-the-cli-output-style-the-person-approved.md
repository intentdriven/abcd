---
id: dcn-2612071542147209
slug: the-cli-output-style-the-person-approved
date: 2026-12-07
on_auto: true
---
2026-12-07 — The CLI output style the person approved on 4 Dec 2026 applies to every command's default text output, not only the sixteen forms mocked in that day's lab. The person found on 7 Dec that plain abcd drain and most other verbs still print the old prose style, and ruled that all commands were meant to be fixed. So a command whose default output breaks the style is a defect: it is captured and converted in groups, worst and most-used first, with the same renderer, golden tests at 52 and 40 columns, and --json kept as a contract. Grounds: one style across the CLI is what the person approved, and half a CLI in each style confuses a user more than either. Reverse by a decision naming a command that keeps its own output and why.
