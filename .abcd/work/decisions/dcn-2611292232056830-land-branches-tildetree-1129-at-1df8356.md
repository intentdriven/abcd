---
id: dcn-2611292232056830
slug: land-branches-tildetree-1129-at-1df8356
date: 2026-11-29
---
2026-11-29 — Land branches tildetree-1129 (at 1df8356, PR #1888) and captures-1129t (at e49db1d, PR #1890) as they stood, though seven of their commits carry a Refs or Resolves line in a paragraph of its own above Assisted-by rather than beside it. Grounds: every gate passed on those heads, since check-attribution reads Assisted-by from the last paragraph and lint-issues reads Refs and Resolves line by line, and the captures-1129t issue moved to resolved/ in the same diff, which is what RS001 and the changelog read; a preflight receipt is keyed on the commit, so rewording would have cost another preflight of three to five hours of waiting on a loaded machine. The only loss is that git's trailer parser, and abcd land's announcement with it, does not see those lines. Reverse: no reversal is needed for landed history; later commits keep the two trailers adjacent in the last paragraph.
