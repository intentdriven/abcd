---
schema_version: 1
id: "iss-2611300053442453"
slug: "the-status-line-does-not-show-an"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "review of the resolution of iss-2611290852012305"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/statusline.go"
remedy: "Add a status-line element that counts the waiting and refused prompts the hooks record for the checkout (autonomy.Store's prompt record, as bare abcd mode reads it), shown only when the count is above zero, with a switch in statusline.json like the other elements; fold it into spc-2611281205023617's table of keys rather than a separate path."
resolution: "The status line counts the approval prompts the hooks recorded for the repository in the last 24 hours, waiting and refused, as its prompts element, absent at zero and switchable in statusline.json; spc-2611281205023617's table of parts names it."
impact: additive
resolved_by:
  commit: "cfdc7ac64"
---

The status line does not show an approval prompt that is waiting or was refused. The hooks record each such prompt where bare abcd mode lists them (iss-2611290852012305, fixed), and that issue's remedy asked for the status line to show them too, but internal/surface/cli/statusline.go reads nothing from the prompt record, and neither the planned status-line intent itd-2611031342000215 nor its spec spc-2611281205023617 names it, so a person looking at the status line still sees nothing while an agent waits on the host's prompt.
