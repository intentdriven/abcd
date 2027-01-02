---
schema_version: 1
id: "iss-2701020403149212"
slug: "product-view-omits-owed-retrospective"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/board/board.go"
remedy: "Draw the owed line in the text and markdown forms of the product view, as the facilitator: line already is; test first that both forms hold it when a retrospective is owed."
---

The product view of the board never shows an owed retrospective in its text or markdown form. product() in internal/core/board/board.go draws what is being built, what is next and the counts, and reads no rows; the owed line is one of those rows, which only the facilitator view draws. The plugin command /abcd:abcd asks for abcd --format markdown and so gets the product view: somebody whose only way to the board is a host session gets no reminder at all. The terminal summary does warn in both views. commands/launch.md, commands/reflect.md and .abcd/development/brief/04-surfaces/09-reflect.md all say the board names these releases in either view. No work is lost; the retrospective stays unwritten. Read in the code, not run.
