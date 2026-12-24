---
schema_version: 1
id: "iss-2612230853087371"
slug: "abcd-ahoy-install-or-uninstall-can"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/marker.go"
remedy: "Match a delimiter only as a whole line (trailing blanks and CR allowed) that mdrecord.Mask reads as live, and pair each END with the nearest preceding BEGIN. removeGitignoreBlocks already matches whole lines: there, when a second BEGIN comes before an END, treat the first as an orphan and keep the lines after it, with no Markdown mask. Test: a quoted BEGIN above a real block, with rules between, survives install and uninstall; lines after an orphan .gitignore BEGIN survive."
---

abcd ahoy install or uninstall can delete the person's own text in AGENTS.md or CLAUDE.md when their prose quotes the opening marker of abcd's block. markerBlockRe in marker.go matches from any BEGIN delimiter to the next END delimiter, even mid-sentence or inside a code span. A quoted BEGIN above the real block therefore pairs with the real END, and everything between is replaced or removed. The likelier case is a sentence quoting both delimiters. Below the real block, install removes only the short span between them; above it, install writes the whole block into the middle of the sentence and removes the real one. Little text is lost in either of these. No backup is written and the change is not shown first; uncommitted text is lost. removeGitignoreBlocks in gitignore.go has a weaker form of the fault: an orphan BEGIN before a later block, left by a hand edit or a merge, drops the lines between. A test on copies showed the marker case; the .gitignore case was only read. It is unlikely, since it needs a literal delimiter in the person's text.
