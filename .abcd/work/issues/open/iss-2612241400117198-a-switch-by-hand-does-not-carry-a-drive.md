---
schema_version: 1
id: "iss-2612241400117198"
slug: "a-switch-by-hand-does-not-carry-a-drive"
severity: "minor"
category: "future-work-seed"
source: "review-followup"
found_during: "review of dcn-2612241412591208"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drive_profile.go"
remedy: "Plan it with the switch of itd-2612241549284040, from answer 12 of dcn-2612241549285141, once the person has marked that decision reviewed: after a switch by hand new work uses the chosen subscription and begun work stays, and a setting of the technical facilitator's, off unless they turn it on, moves all work along. The plan says how abcd knows that the switch was the person's."
---

When a person switches to another profile by hand, a drive's work does not go on there by itself. A run keeps the profile it started on, and a drive on another profile refuses to take its lane up (internal/core/implement/loop/drive_profile.go). The ruling of 24 December 2026 (dcn-2612241412591208) is that only the person switches, by hand in a terminal screen, and that they do not have to restart anything. No record plans that screen yet.
