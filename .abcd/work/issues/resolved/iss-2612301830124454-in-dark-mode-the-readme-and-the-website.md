---
schema_version: 1
id: "iss-2612301830124454"
slug: "in-dark-mode-the-readme-and-the-website"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "dark logo adoption"
origin: researcher-authored
production_mode: hand-written
found_at: "docs/assets/img/logo-dark.png"
remedy: "add docs/assets/img/logo-dark.png with the light tile's size and margin, offer it through a picture element in the README, and have the site header do the same where the file exists"
resolution: "docs/assets/img/logo-dark.png is added; the README and the site header offer it where the system asks for a dark page, and a repository without the file builds the same header as before"
impact: additive
---

In dark mode the README and the website header show the light logo tile, a bright square on a dark page; abcd has a dark version of the mark that neither offers
