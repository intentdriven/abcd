---
schema_version: 1
id: "iss-2612240125271527"
slug: "a-guest-s-name-such-as-closes-12-can"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/web/session.js"
remedy: "In the commit message alone (`composeTrailers`), write every ASCII sign in a guest's name other than `.`, `,`, `'`, `-`, `(`, `)` and `&` as a space, and put a space after `GH-` where a digit follows. The name then stays plain words, and the page still shows it as given. Test: `closes #12`, `fixes owner/name#12`, `closes GH-12` and `fix https://github.com/a/b/issues/1` leave no reference and no link; `Zoë O'Brien-Smith` and a name in another script stay as they are."
---

A guest's name such as `closes #12` can close an issue when a live session's changes are merged. A guest of a live brief session picks a name of up to forty characters. When a team member applies the guest's suggestion and sends the session as a pull request, the commit message carries the line `Suggested-by: <name> (guest)`. `trailerText` in `internal/surface/session/web/session.js` (line 2696) removes line breaks and angle brackets and writes `@` as `(at)`, but it leaves `#`. GitHub closes an issue when a commit with a closing word and the issue's number reaches the default branch. So a guest called `closes #12` closes issue 12 once the changes are merged. In the pull request's own text the name stands in a code span and does nothing. The harm is small: the name is shown beside the suggestion, and a closed issue can be opened again. Read in the code and in GitHub's documentation, not tried. Present since v0.16.0.
