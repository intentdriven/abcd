---
id: dcn-2612030746321009
slug: the-full-news-draws-only-code-spans-and
date: 2026-12-03
---
2026-12-03 — The full news draws only code spans and strong emphasis as terminal styling, the two markdown constructs the 976 lines of the release digest use, pairing code spans through mdrecord.CodeSpanRanges and termsafe.PairCodeSpan and masking every line with termsafe.SanitizeLine first; abcd has no markdown-to-terminal renderer to reuse (mdrender writes HTML for the site), so the small reader lives beside the full news in internal/core/afterupdate (iss-2612021706041724)
