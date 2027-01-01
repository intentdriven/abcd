---
schema_version: 1
id: "iss-2612311744549118"
slug: "a-report-does-not-record-which-copy-of"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/report.go"
remedy: "Have the report record the answering copy's kind, manifest version, binary version and build commit, filled in by abcd. Test: a filled report from a plugin copy whose two versions differ carries all four, and a development build's carries its commit."
---

A report about abcd does not say which copy of abcd was in play. The template carries one free field, abcd_version, filled from the version of the binary that prints the template, and any text is accepted there. It holds neither the kind of copy that answered (plugin, PATH or hook), nor the plugin's manifest version, nor the build commit. A build the hooks make from the default branch fills in `dev` with no commit.
