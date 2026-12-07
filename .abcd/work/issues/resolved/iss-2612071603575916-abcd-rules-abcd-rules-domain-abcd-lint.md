---
schema_version: 1
id: "iss-2612071603575916"
slug: "abcd-rules-abcd-rules-domain-abcd-lint"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/rules_summary.go"
remedy: "Draw each as a summary at a terminal (headline counts first, a tree of groups, one Run line, 52 columns); keep the rules listing and the docs-lint rows byte for byte off a terminal and behind --full and --list, and cap decide --list at the newest 20 with --all for the rest"
resolution: "abcd rules, abcd rules <DOMAIN> and abcd lint docs draw summaries at a terminal, keeping their listings byte for byte off one and behind --full and --list; abcd decide --list counts first and caps at 20, with --all for the rest"
impact: fix
resolved_by:
  commit: "531a77405"
---

abcd rules, abcd rules <DOMAIN>, abcd lint docs and abcd decide --list still print the old prose style at a terminal: rules prints a 274-line markdown listing up to 8,504 columns wide, lint docs prints one long row per finding with the count last, and decide --list prints every one of 1,803 decisions with no count and no cap
