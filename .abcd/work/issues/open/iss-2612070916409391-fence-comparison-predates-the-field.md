---
schema_version: 1
id: "iss-2612070916409391"
slug: "fence-comparison-predates-the-field"
severity: "minor"
category: "documentation"
source: "agent-finding"
found_during: "sandbox lab lab-261205163207-db84663, 7 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "Refresh the spec's comparison from the lab's candidate table (state/table.md in lab-261205163207-db84663) and settle the restricted user namespace case as a scope condition."
decision_needed: "On a Linux host that restricts unprivileged user namespaces, is the Landlock fence in scope (and with what guarantees), or out of scope, and what does abcd do there: refuse, fall back, or run unfenced?"
---

The fence spec's comparison of fences predates the field: it weighs nono without its host list or its advisories, names neither cplt nor the microVM tools one by one, and leaves open how a Landlock fence behaves on a Linux host that restricts unprivileged user namespaces.

2026-12-16: the comparison is refreshed for nono, its advisories, its network default and the score of the re-run, and the choice is recorded in dcn-2612160420522891. It stays open for its question about a Linux host that restricts user namespaces, since nothing was run on Linux, and for the tools the first lab's table names one by one: that table is kept on another account and was not read.
