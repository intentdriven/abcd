---
id: dcn-2612100802400449
slug: a-vertex-block-s-projectful-path-admits
date: 2026-12-10
door: two-way
risk: low
reverse: "Tighten projectfulRe in internal/adapter/vertexai/client.go to the strict project-id rule; blocks naming a project number would then be refused at read."
files: ["internal/adapter/vertexai/client.go"]
on_auto: true
---
2026-12-10 — A vertex block's projectful path admits a project segment of lower case letters, digits and '-', 1 to 63 characters, first a letter or digit, when the configuration is read, so a hand-edited block holding a project number loads; the strict project-id rule (6 to 30 characters, a letter first) is ahoy connect's, which derives the address (step 5) (the step-4 plan's open question 3).
