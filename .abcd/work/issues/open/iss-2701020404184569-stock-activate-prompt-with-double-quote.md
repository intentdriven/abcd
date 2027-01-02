---
schema_version: 1
id: "iss-2701020404184569"
slug: "stock-activate-prompt-with-double-quote"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/sourced_stock.go"
remedy: "Accept a double quote inside a single-quoted value only where the template writes the value outside double quotes; test first a stock script with such a prompt, and one with it placed inside double quotes that stays unrecognised."
---

A line that sources a stock virtualenv activate script is not recognised where the prompt of the environment holds a double quote. virtualenv writes such a prompt as a single-quoted word, but the pattern for a filled-in value in internal/core/guard/sourced_stock.go allows no double quote anywhere, so the file does not match its template. Relative writes later on that line stay refused, and the person has to give absolute paths or make the environment again with another prompt. Read in the code, not run.
