---
schema_version: 1
id: "iss-2612251411105973"
slug: "peers-list-cannot-be-asked-about-paths"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 25 Dec 2026, twenty-second round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/peers.go"
remedy: "abcd peers accepts paths in the repository and lists the live reservations that overlap any of them, judged as abcd reserve judges overlap, with no branch needed yet. iss-2612240539261953 wants a comparison that begins with a branch's files; one comparison should serve both. Test, failing first: given an overlapping reservation, an unrelated one and a released one, only the overlapping one is listed."
---

Before starting on some files, one wants to know who else holds them, and `abcd peers --list` does not answer that: it accepts no path and lists each peer's rows, followed by all reservations, live and released together. One computer's listing on 25 December 2026 ran past 13,500 lines, and the answer took three calls with two hand-built filters (reported). Every repository with reservations faces the question at the start of each piece of work.

iss-2612231247578178 asks for the live reservations alone, and also covers how long the command takes. iss-2612240539261953 compares the files of a branch with what other peers hold. This is the question before there is a branch: who holds these paths.

## Note, 25 December 2026, twenty-third round

The question also comes by record: to learn who holds one record, one has to search through all of the same listing (reported). Naming a record id should answer that alone.
