---
schema_version: 1
id: "iss-2612241445115478"
slug: "the-invariants-page-of-the-brief-keeps"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, twelfth round"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/02-constraints/03-invariants.md"
remedy: "Put each sentence of the page on a line of its own, which renders the same, after searching the tests that read the page for text that spans a sentence, and in a change made while no other branch edits it. A record-lint rule refuses a line of the brief over a stated limit and fails on the page as it stands."
---

The invariants page of the brief keeps whole paragraphs on one line, so a diff or a search shows a paragraph for one changed word. Measured on the default branch on 24 December 2026: 340 lines, 24 of them over 1,000 characters, the longest 8,820, and 75 commits changed the page in the month before. Two reviewers said it slowed their reading. Two branches that change different sentences of one paragraph also change the same line, and the merge stops on it. Any project whose brief is written this way has the same.
