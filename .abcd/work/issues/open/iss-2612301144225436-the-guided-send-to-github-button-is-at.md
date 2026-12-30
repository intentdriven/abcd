---
schema_version: 1
id: "iss-2612301144225436"
slug: "the-guided-send-to-github-button-is-at"
severity: "major"
related_intents: [itd-2612301143198696]
category: "ux"
source: "user-observation"
found_during: "first use of a live session on v0.19.3, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/web/session.js"
remedy: "keep a Send to GitHub button with its words in the Guided top bar, shown to team members at every scroll position and window width, with a test"
deferred_after: v0.19.3
deferral_reason: "The product thinker asked for the first use of a live session to be recorded with nothing built yet; where the button goes belongs with itd-2612301143198696, still a draft. Until then, as far as seen in a local render: the button is there and is reached by scrolling to the foot of the Guided page, and the Shared design has one in its toolbar."
---

The default page design puts its only Send to GitHub button at the foot of the page. In Guided the button sits in the Finished box, the last row of the workspace, below the Documents list, the brief and the side panels, and the top bar has none (internal/surface/session/web/session.js, build). In a local render with invented content, 20 documents and a window 1440 by 900, the button started about 2,250 px down a page 2,400 px high. The Shared design has a send button in its toolbar, drawn as an icon that shows its words on hover or keyboard focus. Guided was made the default on 16 October 2026 (itd-2610091016262335, Decisions) and its guided cards were confirmed as what gets built on 4 December (dcn-2612041633544737), so a fix changes that look.

## Deferral 2026-12-30

Deferred past v0.19.3: The product thinker asked for the first use of a live session to be recorded with nothing built yet; where the button goes belongs with itd-2612301143198696, still a draft. Until then, as far as seen in a local render: the button is there and is reached by scrolling to the foot of the Guided page, and the Shared design has one in its toolbar.
