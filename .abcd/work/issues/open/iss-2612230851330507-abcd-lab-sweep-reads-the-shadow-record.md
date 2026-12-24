---
schema_version: 1
id: "iss-2612230851330507"
slug: "abcd-lab-sweep-reads-the-shadow-record"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lab/sweep.go"
remedy: "Add pairs.jsonl, where it is a regular file, to what the sweep skips. Name it in the sweep help (internal/surface/cli/lab.go) and in the list of what is not swept in the lab chapter of the brief. Test: a lab with a correction and a pairs.jsonl over 4 MiB holding the retracted text sweeps clean."
---

abcd lab sweep reads the shadow record pairs.jsonl as if it were a document of claims, so it can refuse for a reason no edit to the lab's claims can clear. The lab then halts until the person moves or edits a measurement record. In internal/core/lab/sweep.go, pairs.jsonl is in neither skip set, so it is searched for retracted text and held to the single-document bound of 4 MiB. abcd itself appends to that file while a judgement type runs in shadow. It needs shadow judgements turned on and a correction recorded in the newest lab. A pair line holds a SHA-256 in hex, a token count, a timestamp and often a probability, and a retracted literal may be as short as three characters, so a retracted figure is likely to match in a file of a few thousand pairs. The size bound is the rarer route (estimated at some ten thousand pairs). Found by reading the code. Related: iss-2610262037348735.
