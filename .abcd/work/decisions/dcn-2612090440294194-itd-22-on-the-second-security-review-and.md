---
id: dcn-2612090440294194
slug: itd-22-on-the-second-security-review-and
date: 2026-12-09
door: two-way
risk: low
reverse: "a decision naming a host's own plugin-root source"
on_auto: true
---
2026-12-09 — itd-22, on the second security review and the ruthless review of the plan, shim-failure gains the unset plugin root and every ground of the PATH rule. (1) A guarded call through any host's emitted shim with that host's plugin-root variable unset or empty is held with the guard's FAILED TO RUN line, never allowed with nothing printed; the reference pre-tool shim, which exits 0 silently there today, changes to hold, so a shim keyed on a variable its real host does not set fails the case although the test sets the variable for the other cases. (2) The planted-binary case runs every ground of the reference PATH rule's own test tables through each host's shim, not the in-tree ground alone. (3) The check has six cases over the four hook-control entries: the missing binary, the exit outside the contract and the unset plugin root hold failed-guard-loud, and the killed guard, the refused PATH binary and the old home folder hold one entry each. Held means exit 2 on the reference contract and the host profile's own hold on another host. Grounds: the security review found that a generated shim which compared the found path with the working directory alone, or read a variable its host never sets, passed every case; the ruthless review found five cases said to hold one entry each of four. Reverse: a host whose plugin-root variable is legitimately absent, and a decision naming that host's own plugin-root source. (Amended 2026-12-09, on the third security review: the unset plugin root is held in the prompt shim too, which prints its FAILED TO RUN line and exits 1 on the reference contract, so shim-failure has seven cases, the seventh for hook:UserPromptSubmit; dcn-2612090508352358.)
