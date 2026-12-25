---
schema_version: 1
id: "iss-2612242143575688"
slug: "the-page-on-reviewing-an-outside-pull"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the pages for reviewing an outside pull request, 24 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/work/intake.md"
remedy: "Add to that sentence that the first run also stops the container while the tests run, and reports the answer. A test reads the sentence on the page."
---

The page on reviewing an outside pull request says that its two stages that build the change have not yet run against a real container, and does not ask the first run to try what happens when the container is stopped part way. Read in the script, such a run ends as one that could not tell; it has not been tried. Any project that runs outside changes in a container has the same.
