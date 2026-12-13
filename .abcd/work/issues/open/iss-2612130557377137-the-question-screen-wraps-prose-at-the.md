---
schema_version: 1
id: "iss-2612130557377137"
slug: "the-question-screen-wraps-prose-at-the"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "connect-1211 review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ask/layout.go"
remedy: "Wrap prose at the width less one, as the options now are, and correct the painter's comment."
---

The question screen wraps prose at the full width while the painter cuts each line one column short, so a prose line that fills the width loses its last character, and the painter's comment still says a wide label is cut. Predates the connect-1211 branch, whose review noted it.
