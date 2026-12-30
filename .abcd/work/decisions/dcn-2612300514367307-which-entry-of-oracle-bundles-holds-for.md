---
id: dcn-2612300514367307
slug: which-entry-of-oracle-bundles-holds-for
date: 2026-12-30
door: two-way
risk: low
reverse: "change how the reader of oracle.bundles picks the entry and the section of 05-internals/03-configuration.md that states the rule, with their tests"
files: ["internal/core/oracle", ".abcd/development/brief/05-internals/03-configuration.md"]
rule_texts: none
on_auto: true
---
2026-12-30 — Which entry of oracle.bundles holds for a project is told by the project's own first commit: the one the first-parent line of the default branch's commit under the reviewed range ends at. Where the file names that commit, its entry holds, whatever other history has been merged into the project. Where it names only another first commit of that history, the connected review waits with nothing sent, and the reason asks for an entry under the project's own first commit, named in full. Where it names none of them, the project is one the file does not list. Grounds: a list and a cap are written for one project. A history merged in from another project brings that project's first commit with it, and the entry under it was written for the other one. The default branch's commit is read as stored, so neither the checkout nor the change under review chooses the entry, and waiting is the answer that sends nothing while a person has not said what this project takes. This departs from point 6 of the draft itd-2609301918174237, which names a project by the commit gitutil.RootCommit returns: in a history with another merged into it, that can be another commit than the one the first-parent line ends at.
