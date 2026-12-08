---
schema_version: 1
id: "iss-2612051227033394"
slug: "a-bare-abcd-prints-its-banner-and-the"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "the bare abcd board render"
remedy: "While the board is gathered and the output is a terminal, draw a one-line spinner on stderr naming what is being read (for example: reading the ledger), and clear it before the board draws; print nothing extra when the output is piped or --json. Grounds: the Command Line Interface Guidelines (clig.dev) say to show progress when work takes more than a moment, and to keep it to a terminal so scripts see clean output."
---

A bare abcd prints its banner and the abcd --help line, then shows nothing at all while it gathers the board (status, ledger and peer reads), so on a slow read the person reads it as stuck before the product-thinker view appears.
