---
id: dcn-2612071727465081
slug: in-the-style-1207-batch-library-summary
date: 2026-12-07
door: two-way
risk: low
files: ["internal/surface/cli/library_summary.go"]
on_auto: true
---
2026-12-07 — In the style-1207 batch, library_summary.go (small-1207) drops its own largestFirst for the one checklist_summary.go (lists-1207) added under the same name: both branches declared it in package cli, and the general stable sort orders the library's two groups exactly as the two-group swap did.
