---
id: dcn-2612061036373144
slug: the-security-review-of-the-drivetui-ma
date: 2026-12-06
---
2026-12-06 — The security review of the drivetui-ma and cliout bundle's fix at 6b7d9eac3 approved it with one nit: TestAYoursTitleNeverWrapsIntoARowThatReadsAsTheRunLine asserts only that no row opens with the literal word, not the quoted form or the case, zero-width and row-ending variants. Deferred: summary.Field's own tests own those variants and the writer audit refuses an unprepared row again now that the allow entry is gone, so the drive's test need only pin that its rows go through the field; changing the head now would void its pair and preflight. Reverse: add the variants to the drive's test before it lands, with a fresh pair.
