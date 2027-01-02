---
schema_version: 1
id: "iss-2612301119066587"
slug: "the-readme-parts-that-abcd-ahoy-install"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "abcd ahoy install in a managed repository, 2026-12-30"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/readme_marker.go"
remedy: "Before a README part is offered or written, find an equivalent the README already has and leave that part out, saying so; never insert inside an HTML block; removal restores the file byte for byte"
resolution: "Setup now leaves out each part the owner's own text already covers and names it in the report. A new part is placed after any HTML block it would have fallen inside, and brings a single blank line that removal takes away again, so the page returns to exactly its earlier bytes."
impact: fix
---

The README parts that abcd ahoy install writes damage a README that already has its own.

Reproduced on v0.19.3 in throwaway repositories; the code is the same on main. The starting README had a centred HTML header: a div holding the h1, the tagline, and release, build and managed-with-abcd badges written as HTML a and img links.

1. Badges appear twice. Neither the offer nor the write looks for an equivalent that is already there: deriving a part (internal/core/ahoy/readme_derive.go) reads the project and not the badges in README.md, and placement (placeReadmePart in readme_marker.go) looks only for abcd's own marks. The release and build badges were written beside the existing ones, and so was the managed-with-abcd badge when chosen.

2. The parts go inside the header. An absent part is placed after the first level-one heading, so with all six chosen every one, the licence line, the links and the table of contents included, landed inside the centred div between the h1 and the tagline. Placing a part after an HTML h1, and writing it inline where it continues an HTML block, is deliberate today (iss-2610311544004033), so keeping parts out of the header changes that.

3. Removal does not restore the file. --readme-parts none removes the parts and leaves one blank line that was not there, between the h1 and the tagline: composeMarkerRemoval puts a blank-line separator back whenever text stands on both sides of a part written in its block form.

The main record of the setup questions is iss-2612301109114904.
