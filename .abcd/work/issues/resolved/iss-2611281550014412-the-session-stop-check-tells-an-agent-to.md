---
schema_version: 1
id: "iss-2611281550014412"
slug: "the-session-stop-check-tells-an-agent-to"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "away run 2026-11-28: the stop check asked for owner_refs the verbs cannot write"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/checklist.go"
remedy: "Add a repeatable --owner-ref <ref> to checklist add and checklist set (set replacing or appending the list, with --clear-owner-refs to empty it), validated by the existing owner_refs rule (record id, pr:<number> or branch:<name>), and name the flag in the stop check's sentence."
refines: [iss-2611040554222004]
resolution: "checklist add and set take a repeatable --owner-ref, set also --clear-owner-refs and no longer requires --state, each ref checked by the schema's owner_refs rule through the same checked write; the stop check's behind note names --owner-ref"
impact: additive
---

The session-stop check tells an agent to name each branch it owns in a checklist item's owner_refs with abcd checklist add or abcd checklist set, but neither verb takes an owner ref: add takes only --next-look, --promise and --waits-on, and set only --state. The only way to obey the check is to edit checklist.json by hand, outside the verb's validation and its event log.
