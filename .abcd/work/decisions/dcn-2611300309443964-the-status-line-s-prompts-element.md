---
id: dcn-2611300309443964
slug: the-status-line-s-prompts-element
date: 2026-11-30
---
2026-11-30 — The status line's prompts element (iss-2611300053442453) is on by default, in every view, and absent while no prompt is recorded as waiting or refused. Grounds: a host approval prompt an agent waits on is exactly what the person must see, and at zero the element costs the row nothing, so the approved rows of spc-2611281205023617 are unchanged; it shows under auto too, because decision 39 declined waiting for answers abcd may decide itself, and abcd cannot answer the host's own prompt. Reverse: set prompts false in statusline.json, or visible false for it in a config.json.
