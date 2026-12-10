---
id: dcn-2612090323568891
slug: itd-22-the-parity-check-s-front-door-is
date: 2026-12-09
door: two-way
risk: low
reverse: "a decision giving the parity check its own verb and page"
on_auto: true
---
2026-12-09 — itd-22: the parity check's front door is a target of the existing lint verb, abcd lint parity, which writes nothing, prints the per-host report and exits on the lint verb's 0, 1 and 2, and bare abcd lint runs it with the other targets; the gate that holds every change is an audit test in the precheck's audit set, calling the same core function, so CI and the precheck fail on the same finding the target prints. No new top-level verb is added. Grounds: lint is already the one read-only conformance check with targets and the Conftest exit codes a CI reads; a new verb would add a page, a help row and a surface snapshot entry for a read the lint verb already frames; the wired-or-it-isn't-done boundary is met because the CLI and the lint page both reach it. Reverse: a write the parity work needs (a saved report, a generated host bundle), and a decision giving it its own verb with its own page.
