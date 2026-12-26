---
schema_version: 1
id: "iss-2612251942334128"
slug: "the-checklist-keeps-no-earlier-versions"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "building the first part of the fix for iss-2612241040232726"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/store.go"
remedy: "On each write, keep the version it replaces outside the checkout (the latest twenty, plus one per day for a week), and add a checklist sub-command that lists those versions and restores a chosen one. A test writes a much shorter list over a long one and restores the long one with that command."
---

abcd keeps a single checklist file plus a last good copy of it and stores no older states. A person therefore cannot return to how the list once was, and abcd offers no verb for doing so. iss-2612241040232726 was answered by renaming the list's file; retaining past versions, and getting one back, were put off.

That record was graded major and asked for both. The part left here ranks as minor for this reason: what has destroyed entries to date is an old binary saving over the shared file name, and after the move that save has nowhere to land. Nothing found in the present code puts a shorter list in place of a longer one. Should such a path turn up, grade this again.
