---
id: dcn-2612071727462278
slug: the-plain-abcd-help-lists-the-root-list
date: 2026-12-07
door: two-way
risk: low
files: ["internal/surface/cli/roothelp.go", "internal/surface/cli/testdata/root-help.golden"]
on_auto: true
---
2026-12-07 — The plain abcd --help lists the root --list flag that board-1207 added, with the short phrase Board items, one row each: help-1207 drew the root help before --list existed, so its flag phrases and its golden lacked it, and a flag with no phrase would print its long usage cut short.
