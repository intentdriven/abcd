---
schema_version: 1
id: "iss-2612230008405057"
slug: "the-search-in-the-drive-s-log-view-loses"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_board.go"
remedy: "In takeKeysLocked (drain_drive_board.go), hand every printable key to the prompt while the log view is searching, and keep the paste rule for RET, ESC and the stop keys. Then either switch bracketed paste on and pass the text to the prompt, or strike that sentence from the spec and from the reader's comment. Test by sending the five letters of error 10 ms apart into an open search."
---

The search in the drive's log view loses letters when a person types quickly. The board ignores keys that arrive within 50 ms of the one before, to protect against a paste, and the search prompt was put behind the same rule. Typing error can leave ero, and the search then finds nothing. Of a pasted search term only the letters j and k arrive, although spc-2611251808081374 says a search prompt takes a paste's text.
