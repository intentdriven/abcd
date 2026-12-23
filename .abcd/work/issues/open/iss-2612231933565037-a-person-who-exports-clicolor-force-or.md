---
schema_version: 1
id: "iss-2612231933565037"
slug: "a-person-who-exports-clicolor-force-or"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/primitives.go"
remedy: "Build one small environment for the forge client in one place, used by both runners, that turns forced colour and forced terminal output off (`CLICOLOR_FORCE=0`, `GH_FORCE_TTY` empty) and asks for no colour. Keep it out of `gitutil.ScrubbedEnv`, which the person's own git hooks also get. When an answer does not parse and holds an escape character, say it is coloured and name the two variables. Test, seen failing first: a stand-in client that colours its JSON when either variable forces it; with each set, the answer must still parse."
---

A person who exports `CLICOLOR_FORCE` or `GH_FORCE_TTY` cannot land with `abcd land` or the implement loop: the forge client colours its JSON even into a pipe, and abcd cannot parse it. Both runners, in `primitives.go` and `github.go`, pass the two on. The landing says to check the forge client (`gh --version`), whose version is fine; some other readers only say the answer does not parse or that no forge answered. In the loop it shows at the landing, after the build and reviews are paid. First releases: v0.12.0 (loop), v0.15.0 (`abcd land`). Tried: the client alone, version 2.102.0, offline, `gh auth status --json hosts`, coloured with either. That abcd's own reads colour too is from memory of the client. No test was run.
