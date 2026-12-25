---
schema_version: 1
id: "iss-2612242143568126"
slug: "the-page-on-reviewing-an-outside-pull"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the pages for reviewing an outside pull request, 24 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/work/intake.md"
remedy: "Have the page give one answer for S4: the container, as the script runs it, unless a named CI run is meant, and say that the merge queue's run comes only after S6. A test reads the S4 row and its section and finds that one answer."
---

The page on reviewing an outside pull request gives two answers on where its review stage runs. Its section says that every command that builds or runs the change's code is in the container, and the script runs the container alone; its stage table and a later sentence also allow CI, and name no run. The merge queue's run, which tests the tree that would land, comes only after the person's approval at S6. Any project that reviews outside changes by stages has the same.

## Note, 25 December 2026

The page now gives one answer: the S4 row says a container, and the section says to use the container and that the merge queue runs the tests only after S6. Still owed from the remedy: the test that reads the S4 row and its section.
