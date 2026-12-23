---
id: dcn-2612230812482298
slug: on-2026-12-23-the-person-ruled-for-every
date: 2026-12-23
door: two-way
risk: low
reverse: "Set review.reviewers in .abcd/config.json back to research and default, remove the MODELS domain from .abcd/rules.json, and record a decision naming the other defaults; the person changes their own configuration file by their own hand."
files: [".abcd/config.json", ".abcd/rules.json"]
on_auto: true
---
2026-12-23 — On 2026-12-23 the person ruled, for every session and as a standing default, for abcd itself and for every repository abcd manages: builders run on the equivalent of Sonnet 5.6 at high effort; the code reviewer (ruthless-reviewer) runs on Opus 5.6 at high effort; security reviews and plan reviews run on Opus 5.6 at xhigh effort. In the four model classes of abcd, Sonnet is default and Opus is top. The ruling replaces dcn-2612131637299397 on reviews always running on the two strongest classes, and the build and review models of dcn-2612181440277656. The rest of dcn-2612181440277656 stands, so a Gemini review counts towards the two a landing needs. A review is still made one class above the build. The cost: each of the two code review roles runs one reviewer instead of two, so the roles no longer bring two different models to one change. This change sets the half of this repository only: review.reviewers in .abcd/config.json names top as the class of the code and security reviewers, and the MODELS domain of .abcd/rules.json is the rule sessions read. The bundled default of abcd, and an effort for each review role, need a code change that follows on a branch of its own: models.effort is set per class today, so two roles on one class cannot differ. The class map, the effort of each class and the model of the builder are set in the own configuration file of the person. abcd has no setting for the effort of a builder: a builder that a drive starts keeps the effort of its harness, so high effort for a builder holds only where a session names it in the agent call.
