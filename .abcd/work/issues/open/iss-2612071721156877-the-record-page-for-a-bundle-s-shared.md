---
schema_version: 1
id: "iss-2612071721156877"
slug: "the-record-page-for-a-bundle-s-shared"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/record/record.go"
remedy: "in describeBundleSpec, read the shared spec's steps with stepOwed: while a step lacks landed:, name it and give no spec close command; when the steps cannot be read, give abcd intent ready for the first live member; keep spec close only when every step carries landed: or the spec lists none"
---

The record page for a bundle's shared open spec gives abcd spec close <spc> as its next command whatever its steps say, even while steps lack landed: or cannot be read. The single-intent page stopped doing this under iss-2612071605438809; describeBundleSpec in internal/core/record/record.go was left out because abcd build takes one intent and a bundle's step has no single intent to name.
