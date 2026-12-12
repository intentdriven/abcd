---
schema_version: 1
id: "iss-2612092204457788"
slug: "statusline-section-machine-file-location"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "Fable review of status-line lane ce61d0c (run-2612090641027245), 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/05-internals/03-configuration.md"
remedy: "Say the repository's file is read from the working tree and the machine's from ~/.abcd.noindex, as line 61 of the same page already does."
---

The brief's status-line section says both files are read from the working tree, which is wrong for the machine's file under ~/.abcd.noindex; the next sentence even says a home inside a working tree is refused.
