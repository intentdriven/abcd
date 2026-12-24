---
schema_version: 1
id: "iss-2612231247599429"
slug: "lab-sweep-fails-on-large-and-binary"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lab/sweep.go"
remedy: "Read a large file as a stream instead of failing on its size, and let a lab declare a downloads folder whose files the sweep lists as not read without failing."
---

lab sweep fails on a large data file and on a binary file once a correction is recorded, so such a file has to be split or moved out of the lab. On 23 December 2026 one session split a 10 MB file into seven parts (about 5 minutes, estimate), and another halted on 16 downloaded release files, moved them out of the lab home and swept again (measured); reading the large file as a stream would not help with the binary ones. Failing on a document it cannot read is deliberate (iss-2609261004260522, resolved). Any project that runs a lab with data files has the same.
