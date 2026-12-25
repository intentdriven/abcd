---
schema_version: 1
id: "iss-2612232322581255"
slug: "abcd-capture-and-abcd-intent-write-every"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/termsafe/encode_hidden_runes.go"
remedy: "At the point where a record is written, keep U+200C and U+200D between two letters of one same script that uses them, and U+200D between two emoji, skipping U+FE0F and skin tones. Encode them everywhere else, and all other hidden characters as today. RFC 5892, appendix A, is a start but too narrow: it refuses some Persian and Bengali spellings. Every check that reads the text still finds a word with a joiner inside it. Test: Persian, Hindi, Bengali and a family emoji come back unchanged; `ab`, U+200C, `cd` stays encoded."
---

`abcd capture` and `abcd intent` write every invisible character of a text as a percent code (`EncodeHiddenRunes` in `internal/termsafe/encode_hidden_runes.go`). Two of these characters are ordinary spelling. U+200C stands inside many Persian words and is used in Indian scripts. U+200D is used there too, and it joins the parts of emoji such as a family or the rainbow flag. So the Persian word for `I want` is stored with `%E2%80%8C` in its middle, in the body of an issue and in the heading and text of an intent, and `abcd <id>` and the pages of a project site show it so. A search for the word as people write it finds none of these records. abcd says nothing about the change, and no command turns it back. Nothing is lost, since the code can be decoded. Seen with Persian, Hindi and emoji. Since v0.11.1.

Added 24 December 2026: Put the rule in one function over the whole text in `termsafe`, used by `EncodeHiddenRunes` and `Sanitize` alike. Otherwise `abcd <id>` and every list show a question mark inside the word, worse than today's percent code, and the release digest refuses a line that holds it. Leave `IsHidden`, which judges one character. Test the text answer too.
