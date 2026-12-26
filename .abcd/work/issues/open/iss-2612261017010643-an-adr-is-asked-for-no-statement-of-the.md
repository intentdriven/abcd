---
schema_version: 1
id: "iss-2612261017010643"
slug: "an-adr-is-asked-for-no-statement-of-the"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "resolving iss-2612251255369938"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/decide.go"
remedy: "From the day ruling_texts applies, an ADR cannot be accepted until it states which texts on who may approve or do an act it changes, or that it changes none, on the terms a decision record meets (a text left as it was needs an open issue that lists it), and record-lint reports an ADR accepted from that day with no such statement, and a listed issue still open a week after acceptance; tests, seen failing first, accept an ADR that states nothing and expect a refusal, and lint one marked accepted by hand and expect a finding. This carries the check of iss-2612251255369938 to ADRs and changes nothing it does for decision records."
---

An architecture decision record is asked for no statement of the texts on who may do an act that it changes. abcd decide asks for that statement when it writes a decision record, neither --adr nor accept asks for it, and the ruling_texts rule of record-lint reads the decision records under .abcd/work/decisions/ alone. A ruling that moves an act between the person and a session can be written as an ADR, and then the texts stating the old rule have nothing on file that names them. Seen by reading the code while resolving iss-2612251255369938, which brings the statement to decision records; no ADR is known to have left a text behind this way.
