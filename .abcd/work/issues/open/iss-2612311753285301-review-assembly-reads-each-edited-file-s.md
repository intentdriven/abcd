---
schema_version: 1
id: "iss-2612311753285301"
slug: "review-assembly-reads-each-edited-file-s"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "release review against v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/change.go"
remedy: "Keep the small objects read while classifying, within the existing limits, or read them in size-checked batches with gitutil.CatFileBatchContext; a test counts one read for each object."
---

Assembling a review reads both sides of each edited text file twice, each read a git process of its own. binarySide (internal/core/landreview/change.go:255, called at :68) streams the whole old and new object to judge the first 8,000 bytes, then assembly reads the head text again (internal/core/landreview/material.go:510) and the old text of each file with hunks (:550). 100 one-line edits make 400 serial starts, estimated at about 3 seconds before anything is sent. Read from the code, not run.
