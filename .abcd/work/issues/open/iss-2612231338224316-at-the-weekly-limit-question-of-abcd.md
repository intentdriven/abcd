---
schema_version: 1
id: "iss-2612231338224316"
slug: "at-the-weekly-limit-question-of-abcd"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_limit.go"
remedy: "Both parts in `terminalAskLimit`. First, move the amounts out of the row labels into the grey text beside them, which the search does not read: 'Keep the limit it has' with '$20.00 a week'. The shipped default's row goes with step 1 of itd-2612232132490271 (dcn-2612241345359580). Second, say in the typed line 'an amount with its dollar sign, such as $2 (2 alone takes row 2)', and the same in `commands/ahoy.md`. Build it with iss-2612230851360889, which makes Back really go back: after that change alone, a person who types `2` for two dollars in a new setup would have the new provider taken back and the paid check made again. Test: with $20.00 set, `$2` then ENTER gives the typed answer `$2`."
---

At the weekly limit question of `abcd ahoy connect`, an amount can be read as a choice of a row. In the arrow-key list with $20.00 set, typing `$2` picks 'Keep $20.00 a week', and a bare `2` takes row 2: the shipped default, which the person has since withdrawn (dcn-2612241345359580), or 'No limit yet', either of which removes the set figure. With no limit set, row 2 is Back, which writes no limit. Typed text first searches the row labels (`question.Matches`), which hold amounts, and `Picker.enter` reads digits as a row number, so `terminalAskLimit` (`ahoy_connect_limit.go`) gets a row, not an amount. The numbered list reads `$2` correctly, but a bare `2` is a row there too. No wrong figure is written, the limit in force is shown, and no route enforces a limit yet. Not older than the commits of 7 to 20 December 2026; first released in v0.19.2. Read in the code; no test was run.

Added 23 December 2026: the same search takes typed text that is a part of a row's name. In the arrow-key list a value of one's own that is part of an offered row cannot be entered: at the name step of the setup, `vert` then ENTER gives `vertex`.
