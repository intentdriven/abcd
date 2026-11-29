---
id: dcn-2611290801157705
slug: a-drive-s-state-on-an-empty-ledger-names
date: 2026-11-29
---
2026-11-29 — A drive's state on an empty ledger names its wait on as 'an empty queue' (driveOnEmpty), and the last wait before the end time says the drive ends at that time before it would look again, its Until the end time rather than a look that never comes. Grounds: the spec asks for one fixed word for an empty queue and the intent's own words name an empty queue; a look-again time past the end would name an event that does not happen. Reverse by changing driveOnEmpty and the second sentence in terminal.awaitEmpty.
