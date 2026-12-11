---
id: dcn-2612112010010458
slug: the-ahoy-connect-pseudo-terminal-tests
date: 2026-12-11
door: two-way
risk: low
reverse: "Remove EnterReadyHook and restore the sleeps in ahoy_connect_pty_test.go."
on_auto: true
---
2026-12-11 — The ahoy connect pseudo-terminal tests wait for a ready marker instead of sleeping past the ENTER debounce: term.EnterReadyHook, set only in the test binary's child, is called EnterDebounce after a gate on the real clock opens, and the child writes an OSC title sequence that draws nothing. Grounds: fix round note G; a fixed 500 ms sleep is slow and still racy on a loaded machine.
