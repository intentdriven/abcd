---
schema_version: 1
id: "iss-2612021707229946"
slug: "the-bundled-review-set-runs-two"
severity: "major"
category: "process"
source: "user-observation"
found_during: "reading the v0.17.0 update news with the product thinker"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/reviewset.go"
remedy: "Make the bundled review set one reviewer per role at the research class, keep review.reviewers as the way to run two, and in the same change write review.reviewers with both classes into abcd's own .abcd/config.json so this repository keeps its pair; update the drain and build pages and the review-set brief page to say one by default."
resolution: "The bundled review set is one reviewer per role at the research class; review.reviewers runs two, and abcd's own .abcd/config.json names research and default so this repository keeps its pair."
impact: fix
related_intents: ["itd-2612100728152309", "itd-2612230820598786"]
resolved_by:
  commit: "eedc50c9a"
---

The bundled review set runs two reviewers per review role (research and default classes, BundledReviewers in internal/core/implement/loop/reviewset.go, set by decision 4 of itd-2611101419006280), so every repository abcd manages pays for two reviewers on every round unless it configures fewer. The product thinker ruled on 2 December that the default is one reviewer, with more configurable. abcd's own repository wants two, but it sets no review.reviewers and relies on the bundled pair, so changing the default alone would silently halve its reviews.
