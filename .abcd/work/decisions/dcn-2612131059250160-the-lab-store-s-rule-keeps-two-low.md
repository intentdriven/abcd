---
id: dcn-2612131059250160
slug: the-lab-store-s-rule-keeps-two-low
date: 2026-12-13
door: two-way
risk: low
reverse: "Count the shell for an unfixed string or a path-named shell in plainStringShell, with tests"
files: ["internal/core/guard/sourced.go"]
on_auto: true
---
2026-12-13 — The lab store's rule keeps two low review notes on its plain-shell test as they are. First, a double-quoted bash -c string the line does not fix (bash -c "...$X...") still lets the shell go uncounted: an ambient variable already reaches bash -c "$CMD" on every build, and requiring a fixed string would refuse everyday lines such as bash -c "echo in $PWD; ...". Second, a file in the checkout named bash (./bash -c) is read as the shell: it is an arbitrary program, like ./w.sh followed by a source, which every build allows. A PS4 set with -x and a .zshenv reached through HOME warn rather than block, as at v0.18.3.
