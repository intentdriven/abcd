---
schema_version: 1
id: "iss-2612160118267408"
slug: "a-model-matrix-run-records-nothing-about"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "planning itd-2612141509467149, 16 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/launch.go"
remedy: "Once the run stores its own load readings, have each reading also carry how many test stages the load gate counts as running, and have the report add a limitation naming the copies that overlapped one"
---

A model-matrix run records nothing about the test stages that ran beside it: when a whole test run or a narrow one overlapped a local model's copy, the copy's time and the load readings are both distorted, and no reader of the report can tell. The hand-written recorder of the 14 December run kept a column for it; the approved metrics of abcd experiment (itd-2612141509467149) do not include it.
