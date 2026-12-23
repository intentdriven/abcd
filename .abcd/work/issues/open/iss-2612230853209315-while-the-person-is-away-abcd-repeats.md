---
schema_version: 1
id: "iss-2612230853209315"
slug: "while-the-person-is-away-abcd-repeats"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/question.go"
remedy: "Send the full list once per reset (session start, compaction, refresh backstop, or the first away prompt) through the rules' ledger. On other prompts send a short form: until when, the one rule, the person-only acts by class to queue with --act, and under auto the landing grant in one line (iss-2612080902589719). Record a decision amending spc-2610180914469489. Test: bound both sizes, and find the full list again after a compaction."
---

While the person is away, abcd repeats about 5.6 KB of the same text to the agent with every prompt, and the repository's own rules often lose room to it. dcn-2610180913406972 asked for one short block. QuestionRoute has since gained the list of acts only the person may approve, the grants that come with a facilitator on auto, and the act classes. The prompt hook sends all of it each time, never shortened, and takes it off the 9,500 bytes that status, rules and memory share. Measured in this repository's session transcripts, its median size was 2,326 bytes on 31 October, 3,267 on 7 December and 5,613 on 23 December. In one away session the block was 76 per cent of what the hook sent; of 295 outputs, 197 cut at least one rule domain and 98 cut none. CONCURRENCY and LOAD would be cut without the block too. A cut domain names the command that prints it. Task notices and wakes count as prompts, so an unattended session gets the block hundreds of times a day. That the list is in the block was designed (spc-2610180914469489); no record decided its growth or size.
