---
schema_version: 1
id: "iss-2612311745589218"
slug: "the-readme-says-an-open-audit-issue"
severity: "minor"
category: "documentation"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "README.md"
remedy: "Say in that sentence of README.md that a deferral with a written reason lets the cut pass. Test: docs-lint passes and the sentence names the deferral."
resolution: "The sentence in README.md names the deferral with a written reason."
impact: fix
refines: [iss-2612251647043819, iss-2608290820473197, iss-2609091256264547]
---

README.md says that a release cut does not pass while the major issue an audit filed stays open. A deferral written on the issue, with its reason, lets the cut pass with the issue still open.
