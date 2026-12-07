---
id: dcn-2612071720463816
slug: when-the-record-page-cannot-read-or
date: 2026-12-07
on_auto: true
---
2026-12-07 — When the record page cannot read or parse a ready intent's open spec steps (a read failure, or a Steps section the parser refuses, such as a stray line, a fenced block or an HTML comment), its next command is abcd intent ready <itd-N>, never spec close. Neither alternative fits. abcd <spc-N> would render the same page and the same move, a loop that names no remedy. abcd build <itd-N> starts a run where the reader first needs the fault fixed. intent ready's steps row already names the parse fault and the rewrite that cures it. The close is not an honest fallback, because nothing in spec close refuses unlanded or unreadable steps. This follows the review pair's note on the fix for iss-2612071605438809. Decided by the builder while the product thinker was away. To reverse: change readyMove in internal/core/record/record.go and TestStepsThatCannotBeReadAreNotSentToTheClose.
