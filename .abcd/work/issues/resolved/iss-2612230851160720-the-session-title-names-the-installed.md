---
schema_version: 1
id: "iss-2612230851160720"
slug: "the-session-title-names-the-installed"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/copies/copies.go"
remedy: "Keep Answering as it is: NoticeOf and StartLine use it to mean the plugin the host loaded, and unmarking the root would drop the restart note. Record separately which build is running, and have TitleSuffix alone prefer the running dogfood or source build. Test: with a plugin root set and the dogfood build running, the title says dev with the commit, and a root that is behind is still called this session's plugin."
resolution: "The session title names the running binary when it is a build from source or the dogfood build: the inventory keeps that build apart from the copy answering, which the start line and notices still read as the plugin the host loaded, so a hook handed a plugin root titles the session dev with the build's commit. The title knows a dogfood build by its own place in the store and reads no dogfood list, so it names that build's commit whether or not it is still the recorded tip and whatever folder the prompt is in."
impact: fix
resolved_by:
  commit: "91bfb4935c"
---

The session title names the installed plugin's release when the dogfood build or the source build is what actually answered the hook. In copies.go those builds count as answering only when no plugin root is set, and the prompt hook always sets one. The plugin root is then marked as answering whatever binary runs, so the title never shows dev and the short commit. The existing title test leaves the root empty, so it does not cover the hook. This was found by reading; no test was run. The dogfood case needs the person's opt in. An abcd on PATH that runs in the root's place is not named either, but no document promises that and the hook already says so on stderr. Related: itd-2611251834407931 asks for the dev title.
