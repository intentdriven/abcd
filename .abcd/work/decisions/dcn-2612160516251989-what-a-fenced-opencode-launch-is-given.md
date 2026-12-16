---
id: dcn-2612160516251989
slug: what-a-fenced-opencode-launch-is-given
date: 2026-12-16
door: two-way
risk: low
reverse: "Record a decision that replaces this one, and change the sandbox spec's steps that cite it."
files: [".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"]
on_auto: true
---
2026-12-16 — What a fenced opencode launch is given for its model (itd-2610161621364075), which makes dcn-2612160445115549 exact and adds to it. (1) A provider's block on the machine says whether it needs a key. Where it names one, the launch gets that one key, or, where the key is not there, the sign-in the person put into that provider's own folder. Where it names none, as a model server on this computer does, the launch needs neither, gets neither, and the readiness check finds nothing missing. (2) An opencode runner with no model route is refused before its launch, naming the setting (`runner.opencode.model`). Today opencode then takes its own default from the person's configuration. In the fence that configuration is not read, so abcd can name neither the provider nor its host nor its key. (3) The person's opencode configuration folder is not on the read list, because it can hold a key written out for every provider. abcd writes a fresh configuration folder for each launch, which the launch may not change, with one file made from the machine's block: the route's provider and address, its model, the pin where there is one, the key by the name of a variable and never its value, and no other provider enabled. Seen with opencode 1.18.31 and made-up values: from such a folder alone it lists that one provider and model, while a sealed file laid over the person's folder, as a pinned run does today, still shows every provider in it. Cost: the person's own opencode agents, plugins, servers and permission rules do not apply in a fenced launch; the fence bounds what it does. An organisation's managed configuration is a rule and not a preference, so its file stays readable where a machine has one. Unfenced launches are unchanged (dcn-2612100943315087).
