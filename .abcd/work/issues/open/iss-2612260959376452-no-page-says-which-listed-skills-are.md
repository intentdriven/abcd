---
schema_version: 1
id: "iss-2612260959376452"
slug: "no-page-says-which-listed-skills-are"
severity: "nitpick"
category: "documentation"
source: "agent-finding"
found_during: "lab-261223084641-79688cb, a study of outside skills on 23 December"
origin: researcher-authored
production_mode: hand-written
found_at: "docs"
remedy: "Say in the user documentation, naming no host, that every entry of abcd's in a host's list of skills begins abcd:, that abcd has no skill of its own, and that nothing in abcd installs one from outside."
---

The user documentation does not say how to tell which entries in a host's list of skills belong to abcd. A host may show a plugin's commands in that list, next to skills from anywhere else. Every entry of abcd's begins with abcd:, abcd has no skill of its own (.abcd/development/brief/05-internals/08-skills.md) and nothing in it installs one from outside, but no page under docs/ puts this to the reader.

From lab-261223084641-79688cb, a study of outside skills on 23 December: nothing failed, and this would prevent more.
