---
schema_version: 1
id: "iss-2612311205336283"
slug: "the-launch-chapter-of-the-brief-and-the"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/04-launch.md"
remedy: "Say in the chapter and the command page that a release page is written when a user-facing intent shipped in the cut, and not otherwise, whatever the release's impact."
---

The launch chapter of the brief and the launch command page tie the release page to the kind of cut: a feature release is said to arrive with one, and a cut of fixes alone to write none. The code decides on something else, whether a user-facing intent shipped since the last tag (validatePage in internal/core/release/page.go, noPageReason in write.go), so an additive release made of issues alone has no page. v0.19.4 is one. The sentences are in .abcd/development/brief/04-surfaces/04-launch.md, at the paragraph on the release page and the line that closes it, and in commands/launch.md where it says what a cut of fixes alone leaves unwritten.
