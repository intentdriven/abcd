---
schema_version: 1
id: "iss-2612230853209315"
slug: "while-the-person-is-away-abcd-repeats"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/question.go"
remedy: "Send the block whole on a session's first prompt, when its words or window change, after a reset and on the refresh backstop, and on the other prompts one line of at most 300 characters naming it and the command that shows it again; record a decision refining dcn-2610180913406972."
resolution: "The prompt hook sends the away block whole once and then one line naming it, until the block or its window changes, a reset takes the session's state or the refresh backstop comes round; the rules take the room the line leaves, and abcd mode --list prints the block."
impact: fix
---

While the person is away, abcd repeats about 5.6 KB of the same text to the agent with every prompt, and the repository's own rules often lose room to it. dcn-2610180913406972 asked for one short block. QuestionRoute has since gained the list of acts only the person may approve, the grants that come with a facilitator on auto, and the act classes. The prompt hook sends all of it each time, never shortened, and takes it off the 9,500 bytes that status, rules and memory share. Measured in this repository's session transcripts, its median size was 2,326 bytes on 31 October, 3,267 on 7 December and 5,613 on 23 December. In one away session the block was 76 per cent of what the hook sent; of 295 outputs, 197 cut at least one rule domain and 98 cut none. CONCURRENCY and LOAD would be cut without the block too. A cut domain names the command that prints it. Task notices and wakes count as prompts, so an unattended session gets the block hundreds of times a day. That the list is in the block was designed (spc-2610180914469489); no record decided its growth or size.

Raised to major on 2026-12-23, since it is paid on every turn of every away session. From midnight to 17:08 GMT that day, the transcripts of this repository's four sessions held 901, 593, 216 and 208 copies of the block: 11.2 million characters, about 2.8 million tokens, before a host reads them again from its cache at each later step. The block also takes more than half of the hook's 9,500 characters, so a matching domain's rules are cut to their first rule beside it: 546 rule blocks were cut so in the busiest session.

## Grounds

- pursued: the second prompt carried the whole block before the change and one line after it, in internal/surface/cli/hook_away_once_test.go
