---
schema_version: 1
id: "iss-2612230018135501"
slug: "the-guard-refuses-some-ordinary-lines"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/sourced.go"
remedy: "In writesBefore (guard/sourced.go), join a plain relative word to the folder the walk recorded for that command, and count it only if the result is the file or a folder above it, as written or by its real path. Where the walk does not fix that folder, or holds more than one, keep today's reading. Go on reading an option's value and a short option with its value attached as namesFile does. Leave a dot, a .. path, a glob, a tilde and a variable as they are, so pip install -e . stays refused. Use that command's own folder, not the source's, or (cd a && ./gen proj); source a/proj/env.sh; touch stamp would pass. Give labMatrixSwapReason its own advice: spell the target as a full path, since a cd after this does not help. That also corrects the message in iss-2612230014485537. Do not advise running the source on its own, because its variables are gone by the next call. Rows go in TestASourceAfterACdOrACommandIsRead."
---

The guard refuses some ordinary lines that load a project's settings, and then gives advice that does not work. If a command before the source holds a word that is also the name of any folder on the way to the file, the guard takes it for one that may rewrite the file. So in a project folder called myapp, ruff check myapp, then source .venv/bin/activate, then pytest > t.log is refused, and so is the line when it opens with mkdir -p bin, although mkdir -p build passes. The page promises a refusal only where the earlier word can name the file or a folder above it, and these do not. The message offers two ways out. A full path works. The other, a cd to a full path before the write, is refused again with the same message, as dcn-2612120733378479 already says. No recorded call on this account met it, but nearly all of those come from this Go repository. It is in v0.19.0 and v0.19.1.
