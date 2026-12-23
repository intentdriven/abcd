---
schema_version: 1
id: "iss-2612230914109568"
slug: "redacting-a-transcript-allocates-far"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/adapter/scanner/percent.go"
remedy: "Return at once from percentDecodeBounded when the line has no percent sign, and from jsonUnescapeOnce when the text has no backslash. Make the copies of a line once and share them between the sweeps: in backstopSpans (residual.go), take all the texts to look for at once, so that the loop over the lines is outside and the loop over the texts inside, and call it so from callerHomeSpans and from the sweep for the login name. Each text keeps its own test for a match and its own replacement. Keep a position only where an escape was decoded, since most long lines have few. Keep both alternating chains: only they read a percent sign that JSON has escaped, and only they reach a fourth JSON layer. The findings must stay the same. Test: the tests for JSON escapes, percent escapes and home spellings pass unchanged, and a test bounds the bytes allocated for one long line without an escape and for one with eight."
---

Redacting a transcript allocates far more memory than it needs. 1.5 MB of text allocates about 1.9 GB, and a single line of 8 MB about 10 GB, with a peak of 0.9 GB. Most of it, 85 to 89 per cent, comes from lineViews in internal/adapter/scanner/percent.go, which makes decoded copies of each line and keeps an eight-byte position for every byte of every copy. percentDecodeBounded does so even for a line with no percent sign, and jsonEscapeLayers tries one more layer after the last backslash is gone. One redaction makes the same copies about eight times on macOS: in both scans, for each of two spellings of the home folder in each of the two home sweeps, and twice in the sweep for the login name, under /Users/ and under /home/. It costs time whenever a transcript is saved, at a prompt or at the end of a session. The figures were measured on made-up text on 23 December 2026; the number of calls was read in the code. This is not what makes the prompt hook take 10 GB and more, which is iss-2612230106465882.
