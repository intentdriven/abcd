---
id: dcn-2612231306250979
slug: a-submitted-prompt-is-read-as-the-host-s
date: 2026-12-23
door: two-way
risk: low
reverse: "Restore the list of openings in unaccountedPrompt in place of hostPrompt, stop reading the source field in NotePrompt, and rewrite the sentences on it in commands/mode.md and 26-mode.md."
files: ["internal/core/autonomy/conversation.go"]
on_auto: true
---
2026-12-23 — A submitted prompt is read as the host's own by its form, not from a list of the host's openings. After leading white space it is the host's when it opens with a tag (a less-than sign and a name) other than command-message, command-name, command-args, pasted_content, bash-input, terminal, browser, browser_instruction or a name beginning ide_; or with a bracketed heading on the first line, at most 80 characters inside, that says NOT USER INPUT, holds two or more words in capitals and no small letter, or begins Artifact comment, Cross-session, Sent to Claude from or Verified human message relayed, or that one of the host's tags follows on its line after blanks only (wake, relay, system-reminder, system-note, task-notification, cross-session-message, agent-message, teammate-message, channel); or with one of a few listed sentences, a plugin's message among them with its name first. A prompt whose hook payload has loop_wakeup or schedule_wakeup in its source field is a scheduled firing whatever its text: it opens no window and does not end the wakes' mark; an absent or unknown value proves nothing. Why: each version of the host adds openings, so a list of names cannot be finished; and the error to avoid is reading the host's text as the person's, which tells an unattended session that someone is there, while the other error costs the person one window (dcn-2612231018377961 weighs the two the same way). In twenty days of this project's session records the person's prompts opened with a tag or bracket only as command-message (74), pasted_content (27), an image placeholder (6) and [abcd] (1). Cost: a prompt the person begins with a tag of their own, such as HTML to be looked at, or with a heading or sentence of these forms, opens no window; their next prompt does.
