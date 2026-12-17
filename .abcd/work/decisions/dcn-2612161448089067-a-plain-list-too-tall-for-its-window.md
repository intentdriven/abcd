---
id: dcn-2612161448089067
slug: a-plain-list-too-tall-for-its-window
date: 2026-12-16
door: two-way
risk: low
reverse: "Return every row from listState.draw and let the terminal cut what does not fit"
files: ["internal/surface/cli/ask/list.go"]
on_auto: true
---
2026-12-16 — A plain list too tall for its window shows the rows round the cursor and says how many more lie above and below, and the lines above the list are not counted against it, so a long tree scrolls off the top before any answer is hidden. In a narrow window a note stands under its label and the key line breaks between keys. Grounds: the approved screens give no drawing for either case; the numbered list windows the same way; and a line the terminal wraps by itself breaks the redraw.
