---
schema_version: 1
id: "iss-2612111000540232"
slug: "the-rs004-refusal-explains-a-refs-or"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "records commit on records-1211, 11 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/check-issue-resolution.sh"
remedy: "Count dcn- among the other families the refusal's diagnosis recognises, with a case that a Refs: line naming an issue beside a decision is refused naming why."
resolution: "check-issue-resolution.sh's mixed_family_keyword now recognises dcn- ids beside itd-, adr- and spc-, with a cases test for a decision on a Refs: line"
impact: fix
---

The RS004 refusal explains a Refs: or Resolves: line passed over because it lists an issue beside an id of another family only when that id is an intent, ADR or spec; beside a decision id (dcn-) the refusal asks for a declaration line the commit appears to carry already and never says why it did not count (met on 11 Dec, on a records commit naming eight issues and a decision on one Refs: line).
