---
id: dcn-2612231314242085
slug: a-disembark-pack-over-an-earlier
date: 2026-12-23
door: two-way
risk: low
reverse: "Remove the refusal in internal/core/lifeboat and the --replace flag, so a pack replaces an earlier lifeboat at once again, and say so in commands/disembark.md and the brief."
files: ["internal/core/lifeboat/pack.go", "commands/disembark.md"]
on_auto: true
---
2026-12-23 — A disembark pack over an earlier lifeboat that holds anything packing does not write is refused before anything is written, at exit 2, naming each file or folder it would lose and the two ways on: pack to another folder, or pass --replace, after which the report names what was removed. Later output is the set the manifest leaves out, less the provenance file, and a file or folder of the person's own counts too. A lifeboat of the same repository whose files still match its manifest holds nothing else; one whose files do not, or one packed from another repository (a different source root commit), is judged file by file against the new pack, and every file that pack would not write back with the same bytes counts as something to lose. A pack that finds nothing at the destination and a folder an earlier pack moved aside beside it is refused too, saying how to put it back; --replace packs anew and leaves that folder, and every pack that writes names it. The report lists as removed only what was deleted. The .DS_Store file a macOS file manager leaves is nobody's work and never makes a pack ask. Grounds: what the later steps write comes from an agent's or a person's work and packing cannot make it again, and the brief already said a second run asks first. Cost: a person who ran a later step, changed a file in the lifeboat, or packs another repository over it, types one flag to pack again, and a lifeboat with changed files can list copies an earlier pack made as well. Rejected: a confirmation prompt, which a run with no terminal cannot answer; and a list of packed files in the provenance file, which would change the lifeboat format and pass the size limit that file is read under.
