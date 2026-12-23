---
schema_version: 1
id: "iss-2612230909303468"
slug: "a-queued-one-shot-wake-may-outlive-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the long-wake fix for iss-2612230531552747"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/conversation.go"
remedy: "Keep the mark through the first stop that no longer lists such a wake, and clear it only at a later such stop that is a turn's first, one with stop_hook_active false."
resolution: "The mark now stands through the first stop that lists a set of wakes without such a wake and clears at a later one, and only at a turn's first stop: a stop in a turn the hook already continued never clears it, since a queued wake cannot have been submitted between a blocked stop and the next one of the same turn. A stop whose payload carries no wakes field changes nothing, and a new wake of that kind starts the count again. The accepted cost is that a prompt of the person just after such a wake is deleted opens no window. One case stays open and is accepted (dcn-2612231018377961): another queued prompt, a background report say, runs ahead of the queued wake, the first stop of that turn clears the mark, and the wake then reads as the person typing, once."
impact: fix
---

While the person is away, the mark that keeps every prompt from opening the conversation window clears at the first stop whose list no longer holds the wake it covers. A one-shot wake the host has already queued while another turn runs may be off that list and still be submitted afterwards, as other text (a slash command expands) that no kept key matches, so the unattended session reads as attended for 15 minutes. Found in review, not seen in use. It is unconfirmed whether the host still lists a queued one-shot wake: a captured stop payload from such a turn would settle it.
