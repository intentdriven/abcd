---
schema_version: 1
id: "iss-2612081045144420"
slug: "a-verb-s-own-help-runs-past-80-columns"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/sentences.go"
remedy: "draw abcd <verb> --help in the root help's style: the title block, one short phrase, the usage, the sub-commands and flags with a short phrase each, within 80 columns, and one Run line naming abcd explain <verb>, which carries the sentence, the long help and each flag's whole help"
refines: [iss-2612071542595793]
resolution: "a verb's own --help is drawn in the CLI output style within 80 columns, with a short phrase per flag and a Run line naming abcd explain, which carries the sentence, each flag's whole help and the long help"
impact: fix
resolved_by:
  commit: "f55142dcf"
---

A verb's own --help runs past 80 columns and opens with prose: it prints the whole sentence with its Writes and refuses clauses, the long help, and cobra's flag list whose descriptions run to several clauses, folded over many lines, unlike the root help, which follows the CLI output style
