---
schema_version: 1
id: "iss-2612231632078411"
slug: "an-agent-whose-line-only-holds-functions"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/match.go"
remedy: "Keep the choice and take two steps. (a) Name the table in the refusal, and say that if it is data, write the file with the editor tool or set the bracket apart from the name. (b) Count a table only where a name can start: not after a letter, digit, underscore or dot, though every form of backslash escape and a numbered parameter still count as a start; add `dis_aliases`, `dis_galiases` and `dis_saliases` to `zshNameTables`, caught today only by their endings. Test first: `jq '.functions[0]' f.json`, `jq '.aliases[]' f.json` and `echo 'malfunctions[1]'` pass; every row of `TestFunctionNamesTheGuardCannotPlaceAreHeld` stays held, as do `dis_aliases[g]=x; g` and `${(k)functions[g]}`; one row each for a hex escape, an octal escape and a numbered parameter stays held; the refusal names the table."
---

An agent whose line only holds `functions[` or `aliases[` as data, such as `jq '.functions[0]' serverless.json` or an edit of a Go map of that name, is refused by the guard as holding a function it cannot read. The message says to write the function another way and never names the text it met. `namesTableText` (internal/core/guard/match.go) searches the whole command for the names of zsh's tables followed by `[`. The breadth is chosen: commands/guard.md holds such a name anywhere on the line, in a quote too. The choice does not cover a longer name that only ends the same (`malfunctions[`), a field path after a dot, or the message. Since v0.18.0. In one account's record, seven everyday calls since 26 November were refused: five edits of Go code and two searches for a longer name. Shown with `abcd guard check`.

Added 24 December 2026, from a comparison of all the open records with each other: iss-2612232027343666 changes `namesTableText` too: it wants zsh's test `(( $+functions[name] ))` allowed. Step (b) here does not allow it, because a plus sign may stand before a name. Build both in one change, or keep that test as the only exception if this is built second, and name it in `commands/guard.md`. Test: the zsh test is allowed; a line that also names a table elsewhere stays refused, like every held row.
