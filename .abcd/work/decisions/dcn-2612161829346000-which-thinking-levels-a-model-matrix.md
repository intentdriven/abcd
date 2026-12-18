---
id: dcn-2612161829346000
slug: which-thinking-levels-a-model-matrix
date: 2026-12-16
door: two-way
risk: low
reverse: "Change or remove the route's row in internal/core/runner/thinking.go; a route with no row is refused a level and runs as it does by itself."
files: ["internal/core/runner/thinking.go"]
on_auto: true
---
2026-12-16 — Which thinking levels a model-matrix cell may be set to, and how each reaches its model (step 22 of spc-2612160118357936). (1) One table, internal/core/runner/thinking.go, holds a row for each route and model family: the levels, the page of primary documentation they rest on, and what is passed. A route or a model with no row takes no level and is refused one, an alias of a Claude model included, since what an alias means changes. (2) The claude harness is given its own effort setting. opencode is given a variant abcd writes into the file sealed for the run, under a name of abcd's own, and is told to run that variant. opencode has variants of its own, but 1.18.31 runs one it does not know at the model's default and says nothing, so a name of its own proves nothing; one written beside the run's other settings is there whenever the file is read, and it is held to the same check as the rest of a keyed block. (3) OpenRouter is offered low to max and no off: which efforts a model has is told only over the network, which a plan never uses, some models refuse to be turned off, and an effort a model lacks runs at its nearest. (4) A local model is offered off and on, by what its pinned server reads; gpt-oss on Ollama takes low, medium and high. Ollama before 0.17.7 refuses a request to turn a switch on, so a pin naming an older one is offered off alone. mlx_lm.server's page does not list the member the switch travels in; the row rests on that release's source. (5) No harness says which level it ran at, so a record says the level was asked for and not verified. The grounds are each page and the source of the versions installed, read on 2026-12-16; no row was watched on a live model.
