---
schema_version: 1
id: "iss-2612071605438809"
slug: "the-record-page-for-a-planned-ready"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/record/record.go"
remedy: "read the open spec's steps in internal/core/record (spec.ReadSteps, spec.Unlanded): while any step lacks landed:, name the first such step and give abcd build <itd-N> as the next command; give spec close only when every step carries landed: or the spec lists none"
resolution: "For a ready intent and its one open spec, the record page names the first step not marked landed and gives abcd build <itd-N> while one is left, gives spec close only once every step carries landed: or the spec lists none, and, when the steps cannot be read or parsed, gives abcd intent ready <itd-N> instead of the close (dcn-2612071720463816). A bundle's shared spec is not covered: its page still gives spec close whatever its steps say (iss-2612071721156877)."
impact: fix
resolved_by:
  commit: "54e1048ce"
---

The record page for a planned, ready intent, and for its open spec, gives abcd spec close <spc> as the next command even while the spec has steps not marked landed. On 2026-12-07 itd-2610222215485265 showed Run abcd spec close spc-2611051628562376 while all three of that spec's steps were still owed, and the board repeated it. The close would have shipped an intent with work outstanding, and nothing in the close refuses unlanded steps. The move is derived in internal/core/record/record.go, in the planned-ready branch of the intent case and the ready branch of describeSpec, which never read the spec's steps.
