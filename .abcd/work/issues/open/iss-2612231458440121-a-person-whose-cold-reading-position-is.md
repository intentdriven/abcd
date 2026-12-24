---
schema_version: 1
id: "iss-2612231458440121"
slug: "a-person-whose-cold-reading-position-is"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/reading.go"
remedy: "Before the send, ask `runOutcome` and refuse with `refuseARerun`'s sentence. Keep only an answer returned without an error, never a contract-refused one: write it and its receipt, mode 0600, into the parked run's folder before the ingest. If the ingest refuses with no outcome, name the file and say that deleting it asks the provider again; a later `--dispatch` on the same connection and model then uses it instead of sending. After a recorded refusal a kept answer does not help. Remove it once ingested. Print the receipt line on refusal. No lock. Do not advise `--route ...=host-decides`, whose receipt would be false. Test with the fake provider: a run with `run.json` or `refusal.json` gives no call; a wrong record id gives one call and a kept file, ingested once corrected without a second call."
---

A person whose cold-reading position is routed to a keyed provider can pay twice for one reading with `abcd reading ingest --dispatch`. `runReadingDispatch` sends the bundle and only then calls `reading.Ingest`. So a run that already has an outcome is sent and paid before `refuseARerun` turns it away. The answer is held only in memory, so a refusal that records no outcome loses it: a cited record id that names nothing, an unknown field, a wrong `manifest_sha256`, a 30 second lock wait or a failed write. The run stays parked to be re-worded, but nobody has the answer to re-word. The refusal also prints no receipt or cost. Each repeat sends the whole bundle, measured at 454,498 tokens for entailment. It needs the person's own routing and is likely rare today, since this repository has committed no reading. Read in the code; no test was run and no paid call made. A reading made on the host and ingested with `--reading-json` is not affected.
