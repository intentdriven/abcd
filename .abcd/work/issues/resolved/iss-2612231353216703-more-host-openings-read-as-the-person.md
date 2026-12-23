---
schema_version: 1
id: "iss-2612231353216703"
slug: "more-host-openings-read-as-the-person"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "the last review round of bundle-pinheld-1223"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/conversation.go"
remedy: "In internal/core/autonomy/conversation.go, add the observer's, the digest's and the page data block's openings to hostSentences and Subagent hand-back to hostHeadings, and list the page's heading with its bracket as a sentence, since it holds 154 characters and openingHeading reads at most 80; one row each in TestNotePrompt. The rule is dcn-2612231306250979, and the texts were read in the host's own binary."
resolution: "Five more openings are read as the host's own prompts: an observer's report or other events that start a new turn, an activity digest, a sub-agent's hand-back, an artifact page's quoted content and a page data block. They stand in the list of sentences. The page's heading is there with its opening bracket because it is longer than the heading rule reads, and the hand-back is listed beside it in the same way, not in hostHeadings as first proposed. Each has a row in TestNotePrompt."
impact: fix
---

Five more openings of the host's own prompts are read as the person's while the away mode is on, so such a prompt would open the 15-minute conversation window. They are in the text of the installed host (2.1.357); none has been seen to reach the prompt hook, and none opens a prompt in this computer's 333 session records. They are: a report from an observer that starts a new turn (Your previous turn had ended. An observer's report; the host has a second text with the same first sentence, for events of any kind), an activity digest (A new activity digest is in the result of the), a sub-agent's hand-back ([Subagent hand-back]), a page's quoted content ([Sent by the page in artifact), and a page data block (=== BEGIN PAGE DATA). The window grants no authority; it decides where questions go and how a stop is judged, and the session is told that the prompt reads as the person's.
