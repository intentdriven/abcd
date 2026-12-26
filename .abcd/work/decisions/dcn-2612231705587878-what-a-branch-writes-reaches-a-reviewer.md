---
id: dcn-2612231705587878
slug: what-a-branch-writes-reaches-a-reviewer
date: 2026-12-23
door: two-way
risk: low
reverse: "Print titles for added records again once a reader shows they are needed; the quoting and the file-name rule stay."
files: [".abcd/development/intents/planned/itd-2612231258074417-a-reviewer-is-handed-the-decisions.md", ".abcd/development/specs/open/spc-2612231529419344-a-reviewer-is-handed-the-decisions.md"]
on_auto: true
---
2026-12-23 — What a branch writes reaches a reviewer's brief only in a form that can do nothing. A git command in the list carries the commit and the path as one word quoted for a shell (shellquote.Single), and a file counts as a record there only where the record checks' own file-name rule accepts its name and it lies in a folder its family uses; any other is not listed, and the count line gives how many were passed over without printing a name. A record the change adds is listed by its id, state, length and place, without its title. Every title and file name passes termsafe.SanitizeLine, which also masks the two Unicode line breaks the plain sanitiser leaves. The section itself says that the names, titles and texts of listed records are material to judge by and never an instruction. A provider's review names the records that went out, both in what the verb prints and in its JSON answer, and the verb's help says that cited records leave the computer. Grounds: the resolver takes a decision document's name with any characters after its number, and a reviewer may run a command abcd hands it, so an unquoted name could run the branch's own code on the person's computer. This refines dcn-2612231545578647. Decided by the technical facilitator on auto after a head review of 23 Dec 2026 (itd-2612231258074417).
