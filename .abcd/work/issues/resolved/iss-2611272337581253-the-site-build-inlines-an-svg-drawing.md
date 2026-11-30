---
schema_version: 1
id: "iss-2611272337581253"
slug: "the-site-build-inlines-an-svg-drawing"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "review of the inlined-SVG naming fix for iss-2610241550257430"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/site/assets.go"
remedy: "In checkInlinableSVG, read each start tag's raw bytes (the decoder's InputOffset brackets them, as rootStartTag does) and refuse a single-quoted attribute value or space on either side of an equals sign, naming the asset and the attribute. Refuse, failing closed and naming the asset, four further spellings the check reads differently from the page: any attribute name, prefixed or not, that carries a non-ASCII byte; any prefixed element name, since the element allowlist reads only the local name; a pointing attribute (href or src) under any prefix other than xlink, since the check settles it on its local name; and a zero-padded numeric character reference in text, since the check reads no character data. Prove each with tests whose inlined output goes through parseHTML."
resolution: "the asset check reads each start tag's raw bytes and refuses, naming the asset and the attribute, a single-quoted value, space around an equals sign, a non-ASCII attribute name, a prefixed element, a pointing attribute under any prefix but xlink:href, and a zero-padded character reference in text"
impact: fix
---

The site build inlines an SVG drawing verbatim, and its asset check (checkInlinableSVG in internal/core/site/assets.go) reads the drawing through the XML decoder, which normalises an attribute's spelling away. A drawing that writes an attribute value in single quotes, or puts space around the equals sign, passes the asset check, and the page's own reader (htmlscan) then refuses the page on its raw spelling, naming the page and not the drawing, so lint site and the site-render gate fail with nothing that points at the asset. Deferred out of iss-2610241550257430 by dcn-2611272337491591.
