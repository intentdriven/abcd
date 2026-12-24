---
schema_version: 1
id: "iss-2612240236295077"
slug: "a-session-from-abcd-start-can-lose-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/session_start.go"
remedy: "Give the prompt hook's entry a `timeout` of 120 seconds in both lists, from the constant the hook itself uses. Leave the other events as they are. Accept a drive's settings file written before the change as abcd's own, or the first drive after the update says it replaced a file abcd did not write. Correct the sentence on time limits in spc-2611251757236507: this hook downloads nothing. First see two tests fail: `TestSessionHooksWireEveryManifestEventToTheSameVerb` also compares this limit with `hooks/hooks.json`, and a second test asks the same of a drive's settings."
---

A session from `abcd start` can lose the prompt hook's output after 30 seconds, not 120. The hook that runs at each prompt adds abcd's rules, the memory notes, the status and the away block. It also redacts waiting transcripts, and may start new parts of that work until 110 seconds after its start. The plugin's hook file therefore gives it 120 seconds. The settings that `abcd start` hands to the host give this hook no limit (`SessionHook` and `Settings` in `internal/core/runner/session_start.go`), and the host's default for this event is 30 seconds. A longer run is stopped and its output discarded, so that prompt reaches the agent without all of this. The away block comes again at the next prompt. The rules and the memory notes were already marked as sent, so they stay away until the next reset or refresh. Finished parts of a transcript are kept. It takes a very long transcript (about 37 MiB on an idle computer, calculated) or a busy computer; no run over 30 seconds has been measured since the store's listing was repaired. The stages of `abcd drain --drive` have the same gap (`wallHooks` in `internal/core/runner/wall.go`), and a stage has only one prompt. Since v0.18.0, for a drive since v0.16.2. Found by reading; the 30 seconds come from the host's own page on hooks and were not tried.

Added 24 December 2026: keep a stored copy of each released settings form and accept them all: `wallSettingsHooksOnly` renders from `wallHooks`, so changing an entry also changes the older form it accepts.
