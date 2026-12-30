# ABCD Liquid Glass

The abcd icon set. Two files of it are in use:
[`docs/assets/img/logo.png`](../../../docs/assets/img/logo.png), the logo the
forge and the website show, and
[`docs/assets/img/logo-dark.png`](../../../docs/assets/img/logo-dark.png), which
they show in dark mode. No abcd surface uses an app icon, so the rest of the set
is kept here as development material and not under `docs/`, which the released
plugin archive carries.

| Asset | Contents |
| --- | --- |
| [logo.png](../../../docs/assets/img/logo.png) (in `docs/assets/img/`) | 350 × 350 rendering with tighter margins for the forge README and the website header |
| [ABCD.icon](ABCD.icon/) | Editable macOS icon with a glass lettering layer and a pale background |
| [ABCD.icns](ABCD.icns) | Compiled Mac icon with ten renditions from 16 to 1024 pixels |
| [abcd-mac.png](abcd-mac.png) | 1024 × 1024 macOS rendering with the standard transparent margins |
| [abcd.svg](abcd.svg) | Scalable foreground lettering with the colour transitions, without the glass effects or tile |
| [logo-dark.png](../../../docs/assets/img/logo-dark.png) (in `docs/assets/img/`) | 350 × 350 dark rendering, its tile the same size and margin as the light logo's |
| [ABCD-Dark.icon](ABCD-Dark.icon/) | Editable dark icon with a glass lettering layer and a deep blue-grey background |
| [abcd-dark.svg](abcd-dark.svg) | Scalable foreground lettering in the brighter dark-mode colours, on a square canvas, without the glass effects or tile |

## Geometry

The bowls of **b** and **d** share a centreline radius of 75 units and a stroke width of 50 units. Each circular opening has a radius of 50 units. Common tangents connect the red, amber and green curves. The blue **a** has a rounded shoulder and a smaller, teardrop-shaped opening.

## Artwork and rendering

The [original logo](https://github.com/intentdriven/abcd/blob/5af8569c93e918b55210bc5ce5b04ae06489af42/docs/assets/img/logo.png) supplies the letter sequence, palette and ribbon motif. The built-in image generator supplies the material study. The production lettering uses SVG arcs. Apple’s icon compiler renders the glass effect from the Icon Composer document.

The dark lettering keeps the geometry above and brightens the four colours for a dark background. `logo-dark.png` is scaled from a 1024 × 1024 rendering of `ABCD-Dark.icon` that has no margin of its own: converted from Display P3 to sRGB, then given the transparent margin around the tile that `logo.png` has. That rendering is not kept here.

<details>
<summary>Material study prompt</summary>

Use case: precision logo edit. Transform the supplied original logo into a beautifully refined macOS Liquid Glass app icon. One square production icon in a straight-on orthographic front view, absolutely no tilt, no perspective. Use the original logo as a strict drawing template. The only lettering is exactly "abcd" in lowercase, with the same merged flowing letterforms, aligned baseline, consistent weight, and equal-height b and d ascenders as the reference. It must read as abcd and never abod. Preserve the uninterrupted S-shaped ribbon that rises from the bottom of the red b into the top of the gold c, loops below, and rises smoothly again into the top of the green d. Each of b and d has a perfectly round, equal-sized, perfectly smooth counter with clean open space. Preserve the open mouth at upper right of c. Keep the original chunky rounded double-storey blue a and set it snug against the b. Every curve should be as smooth and precise as a mathematically drawn circle, no corners or kinks. Keep the characteristic transitions at the two overlaps of the letters. 
Material: modern macOS Liquid Glass, polished optical glass with refined luminous highlights that follow the outer curves and gently refracted inner edges. The four coloured letters are the hero, neatly fused as one sculpted translucent coloured-glass layer floating just above a softly frosted pale icy-white clear glass base. Blue #2B5FAE a, vivid red #C63E3B b, warm golden yellow #E39A2E c, emerald green #3E9A45 d. Rich saturated faces clearly visible. Elegant, thin white rim light on the upper-left edges, delicate chromatic refraction around the lower curves, subtle ambient contact shadows and soft tinted caustics just beneath the strokes. Spacious quiet clear glass behind the word. The base is a single luminous frosted transparent glass macOS rounded-square tile with perfectly smooth continuous corners, a hairline reflective polished chamfer, gently shaded edges and a clean pearl centre. No second inset tile or border. The wordmark occupies 86 percent of the tile width and is optically centred. Leave a very small, even, TRANSPARENT outer margin on all four sides. Complete icon visible, no cropping. Transparent outside the rounded-square tile only. No backdrop, no scenery, no landscape, no extraneous symbols, no glints or starbursts, no other text, no tilted view, no gummy balloon letters, no thick outline, no texture, no noise.

</details>
