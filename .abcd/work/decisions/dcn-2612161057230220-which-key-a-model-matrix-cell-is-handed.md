---
id: dcn-2612161057230220
slug: which-key-a-model-matrix-cell-is-handed
date: 2026-12-16
door: two-way
risk: low
reverse: "Record a decision that replaces this one, and change cellkey.go and the lab pages that cite it."
files: ["internal/core/runner/cellkey.go"]
on_auto: true
---
2026-12-16 — Which key a model-matrix cell is handed, and where that key may go (step 3 of spc-2612160118357936). (1) A key goes only to its block's address. For opencode, abcd writes the block's base URL and the key's variable, never its value, into the file made for the run, asks opencode under that file, without the key, which address it will use, and hands the key over only where the two are the same. Where they differ, or opencode gives no address, the cell is not started. The claude harness calls Anthropic's own address, so there the block must sit at it. (2) Where the credential store holds no key for the route, the cell is given the parent environment's own value of the one variable that key would arrive in, under the same address rule, and nothing else of that environment. ANTHROPIC_API_KEY, OPENAI_API_KEY and OPENROUTER_API_KEY are their vendors' keys, so the parent's value of one is handed to no other vendor's address. A server on this computer whose block names no key is given none. (3) A claude cell left with no key is refused, naming the command that stores one, since the harness in print mode has no other sign-in; an opencode cell is started, since it may have one of its own. (4) Each of these refusals is the run's error and never the cell's score, and is asked of every builder a launch picks, and of every judge of a run launched whole, before a copy is claimed, so none spends a copy. Cost: opencode is started once more for each keyed cell and once more for each of its copies, only to be asked, and a person whose shell holds one vendor's key under a block at another address has to store that block's own.
