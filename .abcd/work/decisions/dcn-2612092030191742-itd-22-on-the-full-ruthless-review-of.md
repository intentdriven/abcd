---
id: dcn-2612092030191742
slug: itd-22-on-the-full-ruthless-review-of
date: 2026-12-09
door: two-way
risk: low
on_auto: true
---
2026-12-09 — itd-22, on the full ruthless review of the plan at c9e40ad, hook dogfood-binary reads no ABCD_HOST: it reads no payload and gives no answer a host decodes, so neither step 3's refusal of an undeclared host nor step 7's refusal of a missing one applies to it, and it keeps exit 0 and an empty stdout whenever it names no build, as the shims and the 31 command pages that run it bare rely on. The shims still set the variable on it, as on every binary invocation, and it is ignored there. Grounds: built the other way, step 7 would make the pages' bare call exit 1 with nothing printed, so in a checkout listed for the reviewed branch's build every verb an agent runs from a page would fall back to the installed release with nothing said, and the command's answer depends on no host. Reverse: a decision that the command reads a host, with every page that runs it changed in the same change to set the variable.
