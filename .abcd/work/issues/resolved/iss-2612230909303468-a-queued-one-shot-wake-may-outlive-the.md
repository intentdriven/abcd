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
remedy: "Let no stop end the mark. Once a stop lists the wakes without such a wake, end it with the first submitted prompt that nothing else accounts for, and open no window on that prompt."
resolution: "No stop ends the mark. Once a stop lists the wakes of the session without such a wake, the first prompt that is not empty, not one of the host's own and not a known wake ends it and opens no window, since it may be the queued wake (dcn-2612231018377961). A stop whose payload carries no wakes field changes nothing, and a new wake of that kind sets the mark again. The accepted cost is that the first prompt of the person after a stop has listed the wakes without it opens no window, and so does any before that stop."
impact: fix
---

While the person is away, the mark that keeps every prompt from opening the conversation window clears at the first stop whose list no longer holds the wake it covers. A one-shot wake the host has already queued while another turn runs may be off that list and still be submitted afterwards, as other text (a slash command expands) that no kept key matches, so the unattended session reads as attended for 15 minutes. Found in review, not seen in use. It is unconfirmed whether the host still lists a queued one-shot wake: a captured stop payload from such a turn would settle it.
