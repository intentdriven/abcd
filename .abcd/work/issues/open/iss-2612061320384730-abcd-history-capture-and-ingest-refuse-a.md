---
schema_version: 1
id: "iss-2612061320384730"
slug: "abcd-history-capture-and-ingest-refuse-a"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "storing transcripts of the sessions lost in the 5 and 6 Dec crashes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/store.go"
remedy: "stream the redaction line by line under a per-line cap instead of reading the whole file under a whole-file cap, or store an oversize transcript in bounded parts, so a long session's main thread is kept"
---

abcd history capture and ingest refuse a session transcript over 64 MiB (maxTranscriptBytes) with 'fsutil: file exceeds size cap', so the main thread of a long autonomous session is never stored: a 368 MB main transcript of a 5 Dec session that crashed failed, while its sub-agents stored. The host's copy is the only one left, and the host may prune it.
