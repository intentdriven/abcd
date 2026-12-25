---
schema_version: 1
id: "iss-2612201444191976"
slug: "while-the-person-is-away-the-stop-check"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "away run, 20 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_stop.go"
remedy: "Add a read-only listing of the owed set as the stop check reads it for the asking session (same scope: this session and checkout, never a peer session's work), for example abcd mode --owed with --json; each item gives its kind, branch, pull request and reason, and names only the kind of excuse that would release it (a whole run in the branch's own worktree, a full gate, a hand-back), never the evidence behind one; it writes nothing, so the stop's wake count, first-seen clock and set fingerprint are untouched; its text and JSON pass through the same cleaning the stop uses; and the refusal names the command when it asks the session to take another item. The reader and reasons live in internal/core/autonomy (owedread.go, judge.go)."
resolution: "The refusal names the other owed items itself, those that can move apart from those that wait on a running preflight, and hands on an item that can move first. No listing verb was added (dcn-2612232035323323): the check already holds the list when it refuses, and the reading needs the forge and up to fourteen seconds, so it belongs in neither a bare mode nor the checklist."
impact: fix
resolved_by:
  commit: "142c3f1aaf78763ef0f7cdeebad8152077cda83e"
---

While the person is away the stop check counts the work it holds owed (19 items on 20 Dec) but names only the first, and no verb lists the rest: neither abcd mode --json nor any other command prints the owed set. When the first item cannot move until a running preflight ends, the check tells the session to take another item, yet the session cannot see which items there are, so it repeats a one-line answer at every refused stop.
