---
id: dcn-2612090543298809
slug: itd-22-on-the-fourth-security-review-of
date: 2026-12-09
door: two-way
risk: low
reverse: "a decision letting a shared-resolver test stand for the per-event cases"
on_auto: true
---
2026-12-09 — itd-22, on the fourth security review of the plan, a generated prompt shim is proven on every branch, and no shim runs a PATH abcd inside the working tree. The required shim-failure check runs each host's prompt shim through every branch the reference prompt shim has beside the unset plugin root: the binary missing, where it prints its FAILED TO RUN line saying the rules loader did not run and exits as that host's prompt hook fails loudly, exit 1 on the reference contract and never exit 0 with nothing said; an abcd on PATH refused on every ground of the reference rule, which is not run; and the old home folder present, which answers as the reference prompt shim does. Its plugin, PATH and dogfood rungs are run by hook-corpus on every rung. The same check runs every emitted shim, for every event, with the plugin's binary missing and an abcd on PATH inside the working tree, directly and through a link into it, and the planted binary must not run. Both hold for every registered host's shims, the reference host's included, and the reference prompt shim's missing-binary line gains the FAILED TO RUN wording in step 5, its exit 1 unchanged. Grounds: the review found the generated prompt shim proven on its unset-root branch alone and every shim but the pre-tool one unproven on the PATH rule, so an emitter building each event's shim its own way could map a missing binary to a silent exit 0, leaving the secret, private-name and question rules uninjected, or resolve abcd by plain PATH lookup and run repository content with the person's privileges, with every required check passing. Reverse: an emitter that writes every shim around one shared resolver with a test that it does, and a decision letting that test stand for the per-event cases.
