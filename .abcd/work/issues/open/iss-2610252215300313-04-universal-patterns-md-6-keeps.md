---
schema_version: 1
id: "iss-2610252215300313"
slug: "04-universal-patterns-md-6-keeps"
severity: "minor"
category: "drift"
source: "agent-finding"
found_during: "brief single-source study, 2026-10-25, reader S13"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/05-internals/04-universal-patterns.md"
remedy: "Remove the superseded rows and the coordination paragraph, and replace 'Both are tracked under the visibility rule' with: the log tier sits in the gitignored local tier, and voyage is operator-level under abcd's home, outside every checkout and never committed (invariant 6, adr-35)."
---

04-universal-patterns.md §6 keeps superseded designs as design targets: grill/ (itd-27, superseded) at line 116, and .abcd/coordination/ (itd-33, superseded; the directory does not exist) at lines 139 and 157. Line 161 says voyage is 'tracked under the visibility rule', against 03-configuration.md:509-513 ('never committed', with nothing in-tree to ignore)

Carried over from iss-2610262031138510 when it was closed as a duplicate: invariant 6 (02-constraints/03-invariants.md:19) keeps operations history at the operator level under abcd's home, keyed on the root-commit SHA like the history store and never committed. Under the visibility rule the .abcd/ namespace is committed in a private repository, so 'tracked under the visibility rule' (04-universal-patterns.md:161 when filed, now 171) cannot describe the voyage store. The sentence becomes: the log tier sits in the gitignored local tier, and voyage is operator-level under abcd's home, outside every checkout and never committed (invariant 6, adr-35). The consistency pass of 2026-10-26 filed it as finding 101 (cfk-06a792042d745545). iss-2610262032400242, closed earlier as a duplicate of iss-2610262031138510, rests on this record now.
