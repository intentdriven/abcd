---
schema_version: 1
id: "iss-2701011408142394"
slug: "early-sweep-panic-is-never-said"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/auto.go"
remedy: "Say the fault in Text and Summary whether or not the sweep ran; test first that a panic in the managed check gives a line naming the fault."
---

A panic early in the automatic sweep, ahead of the point where it is marked as run, is recovered and then never shown. Automatic records it as the fault, but marks the sweep as run only later, and Text and Summary say nothing of a sweep that did not run unless the setting itself is to be named (internal/core/sweep/auto.go:149-178 and 202-255). The person sees no line at all, as if the automatic sweep were off.
