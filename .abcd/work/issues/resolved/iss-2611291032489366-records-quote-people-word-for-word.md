---
schema_version: 1
id: "iss-2611291032489366"
slug: "records-quote-people-word-for-word"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "away run 2026-11-29"
origin: researcher-authored
production_mode: hand-written
remedy: "Add the rule to the rules loader (a domain that recalls on recording, decide, intent, capture and commit work, and a line in every interview and record-writing command page), replace every instruction that asks for a person's words to be kept as written with one that asks for a faithful rewrite naming whose it was, refuse at the record gate and the outbound lint a record or commit message that attributes a quotation to the product thinker, the technical facilitator or the person (a quoted span introduced by their role with said, wrote, asked, ruled or verbatim), and rewrite the existing records that quote a person in one sweep"
resolution: "fixed in two steps: the person-quote rule (record-lint's person_quote and abcd lint outbound refuse a line that quotes a person, the rules domain and the command pages ask for a faithful restatement) on the rule branch, then the sweep that restates every quote already in the committed record, waiving the two lines that quote something other than a person (brief invariant 1 in itd-2610030810350727, and a declined option's label in iss-2610262044129717) and leaving the frozen review copy as dcn-2611292022040566 records"
impact: fix
resolved_by:
  commit: "8b257b4d4a0c97906aaf3219cc9dba83dce2b77d"
---

Records quote people word for word. Agents copy what the product thinker or the technical facilitator said into decision entries, intents, specs, issues, the waiting queue and commit text, and the command pages and rules ask for it: an intent's dated entries quote the person, a planning interview records the answer in their own words, and the round-6 design entry and the dashboard intent's entry 24 quoted the person's messages in full. The product thinker ruled on 2026-11-29 that no record may carry what any human role said as a quotation, with no exceptions: whatever a person states is rewritten in the writer's own plain words before it is committed, keeping its meaning and naming whose it was. Quoting fictional personas in a press release is not a person's words and is outside the rule; a person's words relayed by an agent are inside it.
