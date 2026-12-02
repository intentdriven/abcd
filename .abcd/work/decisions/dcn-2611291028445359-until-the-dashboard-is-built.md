---
id: dcn-2611291028445359
slug: until-the-dashboard-is-built
date: 2026-11-29
---
2026-11-29 — Until the dashboard is built (spc-2610040741034208, P9), bare abcd mode is where the recorded approval prompts show: below the badge's state and the away line, the prompts of the last 24 hours, newest first, one plain line each naming the session, what it wanted, since when, and whether abcd refused it and the agent went on or it was left waiting; --json carries them under prompts, absent when there are none. Grounds: bare abcd mode is the read of what waits on the person now, its first line stays the state so a reader of that line is unchanged, and a day covers a night away without listing the week the file keeps. abcd mode queue and abcd mode back are left as they are: the queue holds steps a session chose to keep for the person's return, and a refusal is no such step. To reverse: change promptsShownFor in internal/surface/cli/mode_prompts.go, or move the listing to listQueue or the back verb in internal/surface/cli/mode_away.go.
