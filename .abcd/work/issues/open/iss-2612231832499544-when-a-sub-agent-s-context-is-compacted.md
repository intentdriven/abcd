---
schema_version: 1
id: "iss-2612231832499544"
slug: "when-a-sub-agent-s-context-is-compacted"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "Both hooks read the payload's agent field, as three neighbouring steps already do. When set, the sub-agent gets its own start text at once, the rules ledger, compaction record and fill file are left alone, and no one-time notice is taken. The redaction goes on, one at a time, in a process detached as `hook scheduled-refresh` is. A mere early return would leave raw transcripts on disk longer, against dcn-2611111148027896. Without the field, behaviour is unchanged. Tests, failing first: with a staged transcript and a blocking drain, a payload with `agent_id` returns at once with the sub-agent's text and the transcript is stored afterwards; the session's ledger and fill files still stand."
---

When a sub-agent's context is compacted, abcd's start and reset hooks treat it as the session. The session's rules are sent again, the sub-agent gets the session's checklist and away text, and notices shown once are used up. The reset also records a compaction the session never had. The largest effect is waiting: on 22 and 23 December, 176 start-hook runs after a compaction, in 152 sub-agents, waited 63 minutes (median 16.5 s, longest 128 s), because the start hook first redacts other agents' transcripts in the foreground (`drainRecovering`). At least three quarters of the wait goes there, by association, since the hook does not time its steps. Neither the reset nor the drain, notices, away text or checklist checks the payload's agent field. Counted in transcripts and read in the code; no test was run.

Added 24 December 2026, from a comparison of all the open records with each other: The mark that the whole away text was sent (AwaySent, from iss-2612230853209315) sits in the session state that a reset removes. A sub-agent's reset must keep it with the rules ledger. Add to the test: after a reset that carries agent_id, the session's next prompt has the short away form, not the whole text.
