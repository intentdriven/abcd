---
schema_version: 1
id: "iss-2612060937498377"
slug: "the-release-cut-s-refusal-of-an-open"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "release cut of 6 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/changelog/findings.go"
remedy: "Have capture, and any write that raises a record to major or critical, say that the record holds the next cut until it is fixed, wontfixed or deferred with capture defer; have land warn when a branch brings onto the default branch an open major record that entered since the anchor tag; and have the status board and launch --dry-run list the cut's blockers at all times, so the refusal is never first met at launch ship."
resolution: "abcd capture now says, on stderr and as holds_cut in --json, that an open major or critical record holds the next release cut until it is fixed, wontfixed or deferred with capture defer (no capture sub-verb raises a severity), and abcd launch --dry-run lists the cut's blockers by id from GuardFindings against the latest release tag, or says none. The land warning and the status board half of the remedy are left out by ruling"
impact: fix
---

The release cut's refusal of an open major record is met only at the last step, launch ship, and nothing earlier says a record has become a cut blocker. On 6 December two captures were raised to major under the self-optimisation principle's escalation of recurrences (iss-2612052215194304, iss-2612052215167256), and a branch bringing them onto main was added to the cut; the coordinating session noticed only by remembering the findings gate that the pair would refuse the cut hours later. Escalating a recurrence to major and the findings gate together turn every recurrence into a cut blocker, silently.
