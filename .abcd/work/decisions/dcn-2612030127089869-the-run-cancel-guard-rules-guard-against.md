---
id: dcn-2612030127089869
slug: the-run-cancel-guard-rules-guard-against
date: 2026-12-03
---
2026-12-03 — The run-cancel guard rules guard against an agent cancelling a healthy run by mistake, and three known limits are left as they are. (a) A lone GraphQL query field with no method, sent to a path whose end the line does not fix, is not read as a cancel; it could later be narrowed to paths that can still be the GraphQL endpoint. (b) A -X... word that is really the value of a value flag inside a short-flag cluster stands the field rule down; only a deliberate spelling does this. (c) A POST to repos/$REPO/<route>/$VAR (a commit status, say) is refused; it passes with the owner and repository written out or as {owner}/{repo}. Grounds: (a) and (b) need a deliberate spelling, and the guard judges an honest agent's mistakes; (c) refuses rather than lets through, and nothing in the repository issues such a call. Reverse: narrow (a) to GraphQL-capable paths, parse cluster values for (b), and exempt fixed routes other than actions for (c).
