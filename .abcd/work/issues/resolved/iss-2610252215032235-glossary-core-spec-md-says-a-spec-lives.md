---
schema_version: 1
id: "iss-2610252215032235"
slug: "glossary-core-spec-md-says-a-spec-lives"
severity: "minor"
category: "drift"
source: "agent-finding"
found_during: "brief single-source study, 2026-10-25, reader S11"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/glossary/core/spec.md"
remedy: "Rewrite the definition, lede and examples around the one-file spec and its steps."
resolution: "The spec glossary entry now describes one file per spec, spc-N-<slug>.md in a status folder, listing its ordered steps under ## Steps, a spec with none being one step; its definition, lede, usage line and example say steps, never tasks, and the index row is regenerated from it."
impact: fix
---

glossary/core/spec.md says a spec lives 'as a directory ... decomposed into numbered tasks' and its definition says 'broken into ordered tasks', with example 'Task spc-3.1'; specs are single files open/spc-N-<slug>.md (specs/README.md:17-18) with ## Steps, and step.md:6 forbids 'task' as a synonym.
