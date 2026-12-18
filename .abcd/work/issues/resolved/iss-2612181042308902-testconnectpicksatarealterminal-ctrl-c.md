---
schema_version: 1
id: "iss-2612181042308902"
slug: "testconnectpicksatarealterminal-ctrl-c"
severity: "minor"
category: "observation"
source: "agent-finding"
found_during: "merge queue of #2174"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_pty_test.go"
remedy: "wait for the enter-ready marker before typing the filter, as the sibling subtest that picks with a fragment already does"
resolution: "the subtest waits for the enter-ready marker before it types the filter"
impact: internal
---

TestConnectPicksAtARealTerminal/ctrl-c_at_the_list_exits_130 flakes: it types its filter as soon as the list's text appears, before the list takes an answer, and the picker discards what was typed before a question opens (term.DiscardInput), so on a slow runner the filter is dropped and the test waits 20s for it. Seen in the merge-queue run of #2174 on 18 Dec (race lane, shard 2 of 3), a change that touches nothing near the picker.
