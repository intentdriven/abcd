---
schema_version: 1
id: "iss-2612261013135316"
slug: "empty-history-does-not-say-whether"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "running the history commands on an empty store, 26 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/barestate.go"
remedy: "Where the count is zero, have both commands say that sessions are kept only while the plugin hooks run in the host, and whether a session start has been noted for this repository store; a CLI test runs both on an empty store, with and without such a note."
---

With nothing stored, neither `abcd history` nor `abcd history list` tells the reader whether sessions of this checkout will be kept. Run against an empty home, the first shows its title, a count of 0 transcripts stored and the line that records are redacted, one per session or agent; the second prints one line saying no transcripts are stored for this repo. A checkout where nothing can ever be recorded reads the same as one where recording works and no session has ended yet.

What decides it, as read in the code: the plugin SessionEnd and SubagentStop hooks (hooks/hooks.json) stage a transcript, so those hooks have to run in the host session and find an abcd binary. Their handlers (hook_session_end.go and hook_subagent.go in internal/surface/cli) do not ask whether abcd is installed in the repository and read no setting that switches recording off. A later SessionStart files what SessionEnd left and redacts it; a session that ran outside any repository with a commit has its raw copy deleted instead. ~/.abcd.noindex/local-transcript-roots chooses only where the store sits. Neither command says any of this, nor whether a hook has ever run here, although SessionStart notes each session it sees in the store of its repository (history.NoteSessionRepo).
