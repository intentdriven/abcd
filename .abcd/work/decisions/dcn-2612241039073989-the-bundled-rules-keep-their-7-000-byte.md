---
id: dcn-2612241039073989
slug: the-bundled-rules-keep-their-7-000-byte
date: 2026-12-24
door: two-way
risk: low
reverse: "Raise the budget beside its constant in internal/core/rules/inject.go, with grounds from the host's cap and the memory floor."
files: ["internal/core/rules/inject.go"]
on_auto: true
---
2026-12-24 — The bundled rules keep their 7,000-byte budget and their first rules are shortened, which settles the choice iss-2612091915563299 leaves open; itd-2612241024469494 step 3 carries it out, holding the first rules of all bundled domains, with their headings, to 6,300 bytes together. Grounds: the budget is what the host's 10,000-character cap on a hook's output leaves after its margin and the room kept for memory, so raising it takes that room from memory; when every domain matches, only first rules are sent, and LEAVING at 1,224 bytes, LOAD at 1,009 and SCRATCH at 904 are the largest, while shortening a long domain's later rules frees nothing and could make the domain small enough to be sent whole, which adds text. No ban or duty leaves a first rule. Decided by the technical facilitator on auto.
