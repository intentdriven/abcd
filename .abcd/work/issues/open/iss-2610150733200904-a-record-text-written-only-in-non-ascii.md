---
schema_version: 1
id: "iss-2610150733200904"
slug: "a-record-text-written-only-in-non-ascii"
severity: "minor"
category: "ux"
source: "review-followup"
found_during: "itd-2609151138388536 build review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/recordid"
remedy: "Word the refusal as 'nothing in the text can form a file name (ASCII letters or digits)' across the families that share the slug cutter, or transliterate before cutting; pick after a state-of-the-art check of slug transliteration."
---

A record text written only in non-ASCII letters, such as a decision in Cyrillic, is refused as having no letters or digits, which is false for that text; the slug cutter keeps ASCII only, and the message describes the slug's emptiness as the text's.

Added 23 December 2026: graded minor, since the refusal is also a stop. A sentence written only in Cyrillic, Greek or Korean letters is refused by `abcd capture`, `abcd intent` and `abcd decide`, and so is one in Japanese. The words differ: `slug normalises to empty: ""`, `has no slug-able characters`, `has no letters or digits to name its file by`. A Japanese sentence without a space is refused as a lone word. `capture` takes the text with `--slug <latin-word>`, but no refusal says so, and `intent` and `decide` have no such flag. What helps there is one Latin letter or digit anywhere in the text; no message says that either. Seen with four languages. Nothing is written or lost. For the repair: where nothing in the text can form a file name, name the file with a fixed word after the id, which is unique already, and refuse nothing. Until then let each refusal say what to do: `--slug` for `capture`, a Latin word or a digit in the text for the other two. Test: a sentence in Cyrillic and one in Japanese with a space are filed by all three commands, and their text is unchanged.

A second place, the same day: the same cut to ASCII letters names the items of `abcd checklist`. Two items with Russian titles get the ids `item` and `item-2`. Bare `abcd checklist`, `--list` and `--state` show ids only, by decision dcn-2612071607259284, whose reason is that an id is made from the title. For these items it is not, so the list does not say which is which. `abcd checklist show <id>` and `abcd checklist render` print the titles. Seen. For the repair: where no word of the title went into the id, print the title under it in the list, cut to the row. Test: two items with Russian titles can be told apart in `abcd checklist --list`.
