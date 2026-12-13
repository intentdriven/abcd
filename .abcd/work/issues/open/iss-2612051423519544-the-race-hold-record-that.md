---
schema_version: 1
id: "iss-2612051423519544"
slug: "the-race-hold-record-that"
severity: "minor"
category: "tech-debt"
source: "user-observation"
found_during: "landing review of racegate-hold-1205"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_wait.go"
remedy: "Add the four missing tests; treat an unreadable argument list for a live pid of this account as racing until the next look rather than gone; and when the record's name is not a regular file, name it and say to remove it, as the lock's error does."
related_intents: [itd-2612090654196059]
---

The race-hold record that racegate-hold-1205 adds (load-wait-race-opened.json, read by every race gate and race-command waiter) has three edges its landing review found. First, no test pins four of its claimed behaviours: the one-hour expiry just before and at the cap, an untrusted record falling back to the two-minute hold, a failed write refusing to open, and a race-command waiter counting an entry. Second, a transient miss reading a live waiter's arguments drops its entry for good on the next locked look, so the next waiter counts one race run fewer, the behaviour before the change. Third, a directory left at the record's name makes every race gate of the account fail, and the error does not say to remove it.
