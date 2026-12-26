---
schema_version: 1
id: "iss-2611241109321287"
slug: "abcd-s-asking-rules-route-a-question-by"
severity: "major"
category: "ux"
source: "user-observation"
found_during: "surge planning interview, 24 November"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/question"
remedy: "Have abcd's question check, in the hook and in `abcd guard question`, read facilitator.mode as the default branch holds it. On auto, refuse a tab for the technical facilitator unless one line of its text names an act reserved to the person, the person's own wish to be asked, or a critical matter and its harm, and tell the asker to decide and record the question otherwise. In any mode, refuse a question to the product thinker that uses code names or technical words, counting gate, queue and advisory only in their two-word forms."
resolution: "On auto the question check now refuses a tab headed for the technical facilitator (a Tech header, or a number header while the mode names them) that names no reserved act, wish to be asked or harm, and says to decide and record it. A tab headed Setup, Product or anything else is not judged by that rule, so the header still decides what it sees. In every mode the check refuses code names and the technical words in a question to the product thinker."
impact: additive
resolved_by:
  commit: "a6d13dabc7"
---

abcd's asking rules chose whom to ask from a question's header chip and took no account of the repository's facilitator mode. A session on auto could therefore put a technical question to the person, and nothing kept technical words from the product thinker. On 24 November 2026 three questions, about a dependency bump, the removal of a worktree and the text of an advisory, reached the person in a repository set to auto, against dcn-2611241109230165.

This record was raised from minor to major on 25 December 2026, at the same time as iss-2611251828588773. The ground was that a repository set to auto still passed the person technical questions, and steps that a session was able to take by itself. What is built here answers that ground only in part: the check judges what reaches the question tool, so a question written as prose, the case the other record describes, goes by it unseen.

A plain summary for the facilitator while the mode is not auto was once part of this record. It is now iss-2612251805140988 (dcn-2612251805223933).
