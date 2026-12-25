---
schema_version: 1
id: "iss-2612240148539218"
slug: "with-a-broken-rules-file-the-end-of-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the joined landing after v0.19.2, 24 December"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "Read the away mark before the prompt hook's exit for rules that do not load, and give the line that the mode has ended there too, taking the mark away as the ordinary way does; and leave the mark when the block itself goes out there. Two tests with a rules file that does not parse: an ended mode and a session that was given the block before, and a session that got its only block on that way out."
---

While the repository's rules file does not load, a session that was given the away rules is not told that the away mode has ended. The prompt hook takes its short way out before it reads the mark that says the session is still owed that line, so the line comes only at the first prompt after the file loads again. The same way out sends the block without leaving a mark: a session that got the block only there, in a mode that ended before the file loaded again, is never told. Both pages on the mode promise it at the next prompt. The session keeps to the away rules meanwhile, which is the careful side, and is never told of an end that did not happen.
