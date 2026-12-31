---
schema_version: 1
id: "iss-2612311110211696"
slug: "check-source-audit-never-reads-results"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading of the remote settings audit, 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/remote_baseline.go:672"
remedy: "The audit should read how each run and status ended, and say for every required check whether it ran to a result and which; settle this together with itd-2612302121430634, which is to tell a person what checks a change. <!-- record-lint: forward-looking -->"
---

ghCheckApps, which finds the app that reports each required check from the check runs and commit statuses of recent commits, reads each run by name and app and each status by name alone. It never reads whether a run has finished or how it ended, or what state a status is in. A check therefore counts as reported when a run of its name exists, whether that run is still queued, was skipped or cancelled, or failed, and the audit says nothing about a required check that never ran to a result.
