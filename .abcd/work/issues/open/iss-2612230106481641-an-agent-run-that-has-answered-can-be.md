---
schema_version: 1
id: "iss-2612230106481641"
slug: "an-agent-run-that-has-answered-can-be"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/history.go"
remedy: "In history/history.go, remove the secrets before taking the lock, as the save of a waiting transcript already does, and repeat only the check for an existing record under it. In runner/dispatch.go, when only the lock was busy, keep the answer and put the transcript aside for the next save (history.Stage takes no lock), and say so. Go on failing when secrets could not be removed. Test by holding the lock with a short limit and launching through the dispatcher."
---

An agent run that has answered can be reported as failed because another session was saving its transcript at the same time. Saving a transcript holds the store's lock while it lists every record and removes secrets from the whole text. A second save gives up after two minutes, and the runner then treats that as the failure of the launch. It has not been seen, and a drive's own lanes would not wait that long. It can happen while a person runs abcd history ingest or migrate beside a drive, because those take the lock again and again or for a whole pass, and waiters have no order.

Added 24 December 2026, from a comparison of all the open records with each other: `history.Stage` takes only the host's own transcripts and refuses a runner's, which `HistoryStore.Store` labels with the runner's name. So first let the waiting store keep that name and pass it on at the save, or choose another place. Put aside only the text with the secrets already removed, never the raw text. The slow listing of iss-2612230106465882 is repaired and is no reason to wait. Test with a runner's transcript, not only the host's.
