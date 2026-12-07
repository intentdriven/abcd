---
schema_version: 1
id: "iss-2612071545176474"
slug: "when-copies-of-abcd-differ-the-board"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "/abcd:abcd board after a /plugin update, 2026-12-07"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/board/board_inuse.go"
remedy: "Build one notice in internal/core/copies that the board, ahoy and the session-start line all render: the copy behind in plain words, abcd update as the one step, the /plugin note when plugin copies sit at more than one scope, and start a new session when the running copy is behind (dcn-2612071545079102)."
refines: [iss-2610241228359748]
resolution: "the board, the ahoy copies list and the session-start line now say differing copies once: the copy behind, abcd update as the one step, the /plugin note and the new session"
impact: fix
---

When copies of abcd differ, the board says only Plugin copies differ: it never names which copy is behind, never says that the host's /plugin update levels one scope while abcd update levels every copy, and never says the session must start again to load the newer copy. The ahoy copies list prints a host command under each copy instead of the one step. On 7 Dec 2026 the person's /plugin update reached the project scope only, the session kept the older user-scope copy, and the person took a shipped fix for a missing one.
