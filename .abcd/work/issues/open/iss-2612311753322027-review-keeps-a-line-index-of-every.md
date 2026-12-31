---
schema_version: 1
id: "iss-2612311753322027"
slug: "review-keeps-a-line-index-of-every"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "release review against v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/material.go"
remedy: "Keep the text and its line count and copy out only the ranges an excerpt needs; a test compares the bytes allocated for files of long and of very short lines."
---

Assembling a review keeps a split line array for every touched file, so a tiny diff can hold hundreds of MiB. internal/core/landreview/material.go:528 splits each file's text into lines and keeps the array beside the text (:532). With 16 files of 1 MiB made of very short lines, one changed line in each, the arrays alone take between 128 and 256 MiB (maxReadTotalBytes, :32). This is an estimate of peak memory from the code, not a measurement.
