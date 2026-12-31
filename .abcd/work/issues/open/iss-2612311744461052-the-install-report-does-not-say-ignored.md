---
schema_version: 1
id: "iss-2612311744461052"
slug: "the-install-report-does-not-say-ignored"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/setup_report.go"
remedy: "Add one sentence to the install report when the ignore lines cover the records: they are not committed, so a clone of the repository does not carry them. Test: a public install's report carries the sentence and a private one's does not."
---

An install that makes git ignore abcd's records does not tell the person what that costs. With `--visibility public`, `ahoy install` adds ignore lines for .abcd/ and reports only that it wrote abcd's ignore lines. Nothing in the report says that no clone of the repository will hold the records. docs/how-to/install.md says they stay out of commits; iss-2612232247277538 holds that page's description, not the report.
