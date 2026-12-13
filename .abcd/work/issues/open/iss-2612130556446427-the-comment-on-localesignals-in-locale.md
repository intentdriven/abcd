---
schema_version: 1
id: "iss-2612130556446427"
slug: "the-comment-on-localesignals-in-locale"
severity: "nitpick"
category: "documentation"
source: "impl-review"
found_during: "guardnul-1209 reviews at 159a720"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/locale.go"
remedy: "Reword both to say the check is a filter for a mistake, not for a line built to pass it, without likening it to a script's text."
---

The comment on localeSignals in locale.go and the locale paragraph of commands/guard.md say a name reached through an expansion is not followed, as a script's text is not, but the guard does read the text of a sourced file, so the comparison misleads. Found by the guardnul-1209 full-head review at 159a720.
