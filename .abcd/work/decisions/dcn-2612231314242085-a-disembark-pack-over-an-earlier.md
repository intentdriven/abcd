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
2026-12-23 — A disembark pack over an earlier lifeboat that holds anything packing does not write is refused before anything is written, at exit 2, naming each file or folder it would lose and the two ways on: pack to another folder, or pass --replace, after which the report names what was removed. Later output is the set the manifest leaves out, less the provenance file, and a file or folder of the person's own counts too. A lifeboat whose files still match its manifest holds nothing else; one whose files do not is judged file by file against the new pack. The .DS_Store file a macOS file manager leaves is nobody's work and never makes a pack ask. Grounds: what the later steps write comes from an agent's or a person's work and packing cannot make it again, and the brief already said a second run asks first. Cost: a person who ran a later step, or changed a file in the lifeboat, types one flag to pack again, and a lifeboat with changed files can list copies an earlier pack made as well. Rejected: a confirmation prompt, which a run with no terminal cannot answer; and a list of packed files in the provenance file, which would change the lifeboat format and pass the size limit that file is read under.
