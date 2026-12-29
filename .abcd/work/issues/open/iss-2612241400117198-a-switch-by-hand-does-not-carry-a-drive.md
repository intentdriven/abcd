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
remedy: "iss-2612241614173264, on letting waiting work learn of a switch while nothing restarts, comes first and has to be decided, its design having passed a security review. Only after that, plan this one with that switch, from answer 12 of dcn-2612241549285141, once the person has marked that decision accepted: after a switch by hand new work uses the chosen subscription and begun work stays, and a setting only the person sets, off unless they turn it on, moves all work along. The plan says how abcd knows that the switch was the person's, without reading or storing a login or an account identifier; if it cannot know, nothing changes and this issue stays open."
related_intents: [itd-2612241549284040]
---

When a person switches to another profile by hand, a drive's work does not go on there by itself. Each run stays on the profile it began with, and a drive on a different profile will not take up its lane (internal/core/implement/loop/drive_profile.go). The ruling of 24 December 2026 (dcn-2612241412591208) is that only the person switches, by hand in a terminal screen, and that they do not have to restart anything. itd-2612241549284040 plans that screen.
