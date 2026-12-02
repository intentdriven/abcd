---
schema_version: 1
id: "iss-2611291649315321"
slug: "the-destructive-record-verbs-ran-without"
severity: "major"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/previewgate.go"
remedy: "step 1 of iss-2611281623098395: give each a --dry-run that leaves a receipt, and refuse the real run without a fresh matching one"
resolution: "capture resolve, capture wontfix, spec close, history discard and embargo triage each take --dry-run, which names what the run would move, write and delete and keeps a receipt; the real run refuses with dry-run/required unless a dry run of the same call ran within 30 minutes over the same files"
impact: breaking
---

the destructive record verbs ran without a dry run first: capture resolve, capture wontfix, spec close, history discard and embargo triage moved, rewrote or deleted records or transcripts at once, with no preview of what they would do and nothing requiring one
