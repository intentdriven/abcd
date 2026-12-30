---
id: dcn-2612300942357177
slug: a-session-title-that-abcd-sets-opens
date: 2026-12-30
door: two-way
risk: low
reverse: "Drop the repository argument from sessionname.Titled and restore the text that shows a title as the name and the version."
files: ["internal/core/sessionname/title.go", "internal/surface/cli/hook_session_name.go"]
rule_texts: none
on_auto: true
---
2026-12-30 — A session title that abcd sets opens with the name of the repository, which is the folder of its main checkout: myproject: Alice, then the version. This sets aside one part of decision 7 of itd-2610111707085098, that no repository prefix is needed. Its ground, that a name is unique on the machine, holds for addressing a session and does not help a person find which terminal window belongs to which repository. The rest of decision 7 stands: names are unique across the machine and the register keeps the bare name. The folder name is cut to 24 characters of ASCII letters, digits, dot, underscore and hyphen. A title that names a repository keeps it. A title counts as abcd's on the shape dcn-2612250949558409 gives, now with or without a repository in front, and a repository is read off only a title that ends in a version, so a title with no version names none. The host reaches a session by its whole listed name, so the bare persona name is no longer the start of it.
