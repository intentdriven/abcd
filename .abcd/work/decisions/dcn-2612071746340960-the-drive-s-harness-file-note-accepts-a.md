---
id: dcn-2612071746340960
slug: the-drive-s-harness-file-note-accepts-a
date: 2026-12-07
on_auto: true
---
2026-12-07 — The drive's harness-file note accepts a version-shaped file name (digits parted by dots) in onHarnessFile alone, and where the failure detail already opens with that name it reads harness <version> and names the version again only where the launch showed another; safeWord and its other callers stay as they are. Grounds: iss-2612071554233459 and dcn-2612071615588920, which deferred a change to safeWord for its 19 callers; the narrow form fixes the garbled line without loosening what any other line accepts.
