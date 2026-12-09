---
id: dcn-2612090508352358
slug: itd-22-on-the-third-security-review-of
date: 2026-12-09
door: two-way
risk: low
reverse: "a decision naming a host's own loud prompt-hook failure"
on_auto: true
---
2026-12-09 — itd-22, on the third security review of the plan, the unset plugin root is held in the prompt shim too. UserPromptSubmit is a control, so a host's prompt shim run with its plugin-root variable unset or empty fails loudly instead of injecting nothing in silence: it prints a FAILED TO RUN line saying the rules loader did not run and exits as that host's prompt hook fails loudly. On the reference contract that is exit 1 with the line on stderr, the host's non-blocking error, the status the shim already gives when its binary is missing; never exit 0, under which nothing is injected and nothing said, and never exit 2, which on this event blocks the person's prompt rather than holding a tool call. The reference prompt shim, which exits 0 silently there today, changes in step 5 beside the pre-tool shim, and shim-failure gains a seventh case, the prompt shim with the variable unset and set empty, for the hook:UserPromptSubmit entry. The pre-tool shim's own change stays in step 5 with its test, not in step 3, whose seam changes no behaviour; the ruthless review's second note asks for nothing more. Grounds: the review found the unset root closed for the guard's shim alone, so a generated prompt shim keyed on a variable its real host never sets would leave the secret, private-name and question rules uninjected on that host with every required check passing. Reverse: a host whose prompt hook has no loud non-blocking status, and a decision naming what its profile does there instead.
