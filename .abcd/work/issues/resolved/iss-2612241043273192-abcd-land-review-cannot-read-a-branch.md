---
schema_version: 1
id: "iss-2612241043273192"
slug: "abcd-land-review-cannot-read-a-branch"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, tenth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/landreview.go"
remedy: "For a file over the per-file limit, or one a generator writes, send the changed parts with the lines around them instead of the whole text, and name in the material each file sent so. Which files count as generated is read from the default branch, never from the branch under review, and the receipt names each file sent in part. Test, failing first: a branch that changes one line of a 210 KiB file is reviewed, and the request names that file as sent in part."
resolution: "Files that are too big or generated now reach a reviewing provider as excerpts around their changes, as do further files, biggest first, when the request would otherwise exceed 900,000 bytes. Excerpted files are listed for the model, in the return and in the receipt, and are still inspected from first line to last."
impact: fix
---

`abcd land review` cannot read a branch that touches the largest command pages. It sends the whole text of each touched file: one file over 200 KiB refuses the review (`MaxFileBytes`), and so does material over 900,000 bytes in all (`MaxMaterialBytes`). `commands/implement.md` (218,412 bytes) and `commands/guard.md` (207,117) are each over the first limit, so no branch that touches one of them can be reviewed by a provider. On 24 December 2026 a branch whose touched files were 1,053,341 bytes, most of it generated command pages, was passed over for the second limit. Any project with large generated files has the same.
