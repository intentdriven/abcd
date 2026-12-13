---
schema_version: 1
id: "iss-2612131253574326"
slug: "a-build-of-abcd-made-from-the-source"
severity: "nitpick"
category: "ux"
source: "user-observation"
found_during: "the follow-up release session, 13 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/core.go"
remedy: "When core.Version is dev, open the bare abcd board with the mansion art and the greeting (good morning, afternoon or evening, the account name, the day and time), drawn from the palette and grid in this record; it takes the place of the banner the bare invocation already draws (internal/surface/cli/cli.go, about lines 436-440, adr-49) under the same condition, an interactive terminal with no --json, and is drawn only where the banner's own colour ladder resolves 24-bit colour and the locale is UTF-8; anywhere else, the root's --no-color flag, NO_COLOR, TERM=dumb or unset, or a 256- or 16-colour terminal among them, the ordinary banner draws as it does now, and a pipe gets neither. A release-stamped build never draws it; every build stamped dev does, scripts/abcd.sh, the dogfood build and make build without VERSION alike, which is wanted, since none of them is the release. A test holds each case."
---

A build of abcd made from the source tree (scripts/abcd.sh, version dev) looks the same on launch as the published release, so a person running both cannot tell at a glance which one answered. The product thinker asked for a hidden screen that only the development build shows: the pixel-art mansion at night that a generative AI tool made for them, with the time-of-day greeting under it. The published binary never shows it. The development build is told apart by the version stamp the release build sets through its link flags (internal/core.Version stays dev without it). The art is given below as a palette and a letter grid, two pixel rows to one text row through the upper-half block.

## The art

Each letter is one pixel, coloured by the palette (24-bit RGB). Pixel rows are drawn in pairs: one text row per pair, the upper pixel as the foreground of the upper-half block (U+2580) and the lower as its background; where both pixels match, a space on that background. Each text row starts with two spaces and ends with a reset.

Palette:

```text
K 27;19;64  night sky
P 44;31;99  sky
Q 69;48;143  low sky
L 90;71;176  moon glow
M 255;246;200  moon
m 221;208;154  crater
s 255;255;255  star
S 169;156;240  faint star
R 255;240;160  meteor
r 255;122;61  meteor tail
e 168;64;42  tail end
H 36;26;51  house
h 61;47;85  roof
Y 255;212;71  lit window
O 255;143;58  warm window
G 46;107;52  grass
g 88;166;76  grass highlight
D 31;74;38  dark grass
p 138;109;75  path
F 18;13;28  fence and door
T 22;15;34  tree
B 15;10;24  bat
```

Grid (30 pixel rows of 60 pixels):

```text
KKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKKK
KKKKKKKKKKKKKKKKKKKKsKKKKKKKKKKKKKKKKKKKKKKKKKKLKLKLKKKSKKKK
KKKsKKKKKKKKeKKKKKKKKKKKKKKKKKKKKKKKsKKKKKKKKKLKLMLKLKKKKKKK
KKKKKKKKKKKKKerKKKKKKKKKKKKKKKHKKKKKKKKKKKKKKLKMMMMMKLKKKKKK
KKKKKKKKKKKKKKKrrKKKKKKKKSKKKKhKKKKKKKKKKKKKLKMMMMMMMKLKKKKK
KKKKKKKKKKKKKKKKKRKKKKKKKKKKKhhhKKKKKKKKKKKKKLMmMMMMMLKKKKKK
KKKKKKKKKSKKKKKKKKKKKKKKKKKKhhhhhKKKKKKKKKKKLMMMMMMMMMLKKKKK
KKKKKKKKKKKKKKKKKKKKKKKKKKKKHHHHHKKKKKKKKKKKKLMMMMMmMLKKKKKK
PKPKPKPKPKPKPKPKPKPKPKPHHKPKHHHHHKPKHHPKPKPKLKMMMMmMMKLKPKPK
PPPPPPPPPPPPPPPPsPPPPPPHHPPPHHYHHPPPHHPPPSPPPLPMMMMMPLPPPPPP
PPPPPPPPPPPTPPPPPPPPPPPHHPPPHHYHHPPPHHPPPPPPPPLPLMLPLPPPPPPP
PPTPTSPPTPPTTTPPPPPPPPhhhhhhHHHHHhhhhhhPPPBPBPPLPLPLPPPPPPPP
PPPTTPPPTPPTPPPPPPPPhhhhhhhhHHHHHhhhhhhhhPPBPPPPPPPPPPPPPsPP
PPPPTPPTPPTPPPPPPPPhhhhhhhhhHHHHHhhhhhhhhhPPPPPPPPPPBPBPPPPP
PPPPPTPTTTPPPPPPPPPPHHHHHHHHHHHHHHHHHHHHHPPPPPPPPPPPPBPPPPPP
PQPQPQTTTQPQPQPQPQPQHHYYHHHHHHHHHHHOOHYYHQPQPQPQPQPQPQPQPQPQ
QQQQQQQTTQQQQQQQQQQQHHYYHHHHHHHHHHHOOHYYHQQQQQQQQQQQQQQQQQQQ
QQQQTTQTTQQQQQQQQQQQHHHHHHHhhhhhhhHHHHHHHQQQQQQQQQQQQQQQQQQQ
QQQQQQTTTQQQQQQQQQQQHHHHHHHHHHYHHHHHHHHHHQQQQQQQQQQQQQQQQQQQ
QQQQQQQTTQQQQQQQQQQQHHOOHYYHHFFFHHHYYHhhHQQQQQQQQQQQQQQQQQQQ
QQQQQQQTTQQQQQQQQQQQHHOOHYYHHFFFHHHYYHhhHQQQQQQQQQQQQQQQQQQQ
QQQQQQQTTQQQQQQQQQQQHHHHHHHHHFFFHHHHHHHHHQQQQQQQQQQQQQQQQQQQ
QQQQQQQTTQQQQQQQQQQQHHHHHHHHHFFFHHHHHHHHHQQQQQQQQQQQQQQQQQQQ
QQQQQQQTTQQQQQgggggggGGGGGGGGpppGGGGGGGGgggggggQQQQQQQQQQQQQ
QQQQQQTTTTggggGGGGGGGGGGGGGGGpppGGGGGGGGGGGGGGGgggggQQQQQQQQ
FQQFQgFggFGGFGGFGGFGGFGDFDGFpppppFGDFDGFGGFGGFGGFGGFggFgQFQQ
FFFFFFFFFFFFFFFFFFFFFFFFFFFFpppppFFFFFFFFFFFFFFFFFFFFFFFFFFF
FgGFGGFGGFGDFDGFGDFDGFGDFDGFpppppFGDFDGFGDFDGFGDFDGFGGFGGFGg
GGGGGDDDDDDDDDDDDDDDDDDDDDDpppppppDDDDDDDDDDDDDDDDDDDDDDGGGG
GGDDDDDDDDDDDDDDDDDDDDDDDDpppppppppDDDDDDDDDDDDDDDDDDDDDDDDG
```

Greeting, one blank line below the art: two spaces, then in bold 255;212;71 the greeting (good morning before 12:00, good afternoon before 18:00, good evening after) followed by a comma and the account name, then in 169;156;240 a middle dot between two spaces each side and the date as weekday, day, month, a middle dot and the time (for example Sun 13 Dec · 11:52).

## Open points

- The reading taken here is that the screen opens with the bare board on a development build. The other reading, a hidden verb that only a development build registers, is the builder's to weigh against it.
