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
remedy: "Build nothing until the person has answered the questions of iss-2612241434097922, in a record they have marked accepted. Then plan the change from that answer, under every rule in force. The plan says how abcd knows that the act it relies on was the person's, without reading or storing a login or an account identifier; if it cannot know, nothing changes and this issue stays open."
---

When a person switches to another profile by hand, a drive's work does not go on there by itself. A run keeps the profile it started on, and a drive on another profile refuses to take its lane up (internal/core/implement/loop/drive_profile.go). The ruling of 24 December 2026 (dcn-2612241412591208) is that only the person switches, by hand in a terminal screen, and that they do not have to restart anything. No record plans that screen yet.
