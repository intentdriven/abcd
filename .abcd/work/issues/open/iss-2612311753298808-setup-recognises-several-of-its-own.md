---
schema_version: 1
id: "iss-2612311753298808"
slug: "setup-recognises-several-of-its-own"
severity: "nitpick"
category: "tech-debt"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/setup_question.go"
remedy: "Give each question and its matcher one shared text constant, as several already have, and test the matcher on the text as setup composes it. Test: every question the install composes yields its id."
---

Setup recognises several of its own questions by a copy of their text, so a reworded question can stop being recognised with no test failing. In the after-update run, waitingPrompter.Confirm then never shows it and counts it as no. An existing test catches some rewordings but not one of the commit-identity question's, because the tests that name it use a hand-copied text. No question is lost today.
