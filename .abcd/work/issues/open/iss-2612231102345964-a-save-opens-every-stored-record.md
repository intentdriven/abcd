---
schema_version: 1
id: "iss-2612231102345964"
slug: "a-save-opens-every-stored-record"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "review of a combined landing"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/history.go"
remedy: "Let a save open the files whose names end in its session and agent, and every file whose name is not in today's form, since a migrated record keeps its old name. Correct the comments at recordFilename and at the top of internal/core/history/migrate.go. Two tests: one save opens only its own session's records among many, and a migrated record whose transcript is saved again is recognised."
refines: [iss-2612230106465882]
---

A save needs only its own session's records, but opens every record. With both parts of the remedy of iss-2612230106465882 done, a listing still opens every record, and nothing removes old ones, so its time goes on growing. A save does not need the whole list. Both of its lookups, alreadyStored and resolveSupersession in internal/core/history/history.go, look only at records of the same session and the same agent, and the file name holds both. Let a save open the files whose names end in that session and agent, and check their headers as now. Let it also open every file whose name is not in today's form: abcd history migrate corrects the session and the agent in an old record's header and keeps the file's old name on purpose, so its name does not hold them. Such a name has --agent- where today's has -agent-, and a loose test for today's form would accept it. Without that, the transcript of a migrated record would be saved a second time. The name then only narrows the search and is not read as a field; correct the comments at recordFilename and at the top of internal/core/history/migrate.go, which say that nothing reads it. A record renamed by hand to another session's name would still be missed. abcd history list still needs every header. Tests: with many records of other sessions in the store, one save opens only those of its own; and a migrated record whose transcript is saved again is recognised.
