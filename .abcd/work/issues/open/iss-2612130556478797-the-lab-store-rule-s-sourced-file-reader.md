---
schema_version: 1
id: "iss-2612130556478797"
slug: "the-lab-store-rule-s-sourced-file-reader"
severity: "minor"
category: "security"
source: "impl-review"
found_during: "routeflag-1210 reviews"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/sourced.go"
remedy: "Add TMPDIR and the other path-steering names a later command reads to dotenvForbidden; share the dotenv value shape with the venv-name path; read the first word that is not -- as a printf format in a file zsh can read; step past backslash-newline pairs before modifiedParam's test; treat a format holding \\u or \\U as reading numbers; and add a fixture for the braceless function body."
---

The lab store rule's sourced-file reader still misses five spellings in a sourced file that steer a later cd or assign a name it forbids: a .env that sets TMPDIR, which a later temporary-directory cd follows, while the same TMPDIR set on the line is refused; a modifier chain on the venv-name path, which skips the modifier reading the dotenv value shape applies; a printf format that begins with -, skipped as an option; a backslash-newline between a parameter and its modifier, which hides the modifier; and a \u or \U escape that zsh reads as % in a printf format. Each is a crafted line inside the mistake-filter bound of dcn-2612112208148018. No test holds a function defined with no braces, which the reader refuses. Found by the routeflag-1210 security reviews of rounds 27 to 29.
