---
id: dcn-2612231312202971
slug: the-message-hook-userpromptsubmit-no
date: 2026-12-23
reverse: "Restore the salvage call in hooks/user-prompt-submit.sh with --unseen and a --deadline under its 120 seconds, and put UserPromptSubmit back in the salvage lists of the hook tests and the brief."
files: ["hooks/user-prompt-submit.sh"]
on_auto: true
---
2026-12-23 — The message hook (UserPromptSubmit) no longer starts the plugin binary's download. This changes one thing in dcn-2609290000000009 and dcn-2609290000000010, which both rest on rulings of the product thinker: which hook starts a download. What the product thinker ruled there about how long each hook may take and what its line says stays untouched: every timeout in hooks/hooks.json and every statusMessage is as it was. Ground: a try at a message has at most 120 seconds, is cut on a slow connection with nothing kept, and uses up the ten-minute pause before the one hook that has the time, so it breaks the aim of those rulings, that a slow first download finishes in the ten-minute hooks (iss-2612231250144846). A try before a command that runs out of time on a slow line leaves a mark in the plugin folder, and no command tries again before the next session start; two sessions on one plugin folder share that mark, so a session that starts clears it and the other may try once more, which is accepted. The product thinker is told.
