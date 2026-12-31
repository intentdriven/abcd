---
schema_version: 1
id: "iss-2612311104020806"
slug: "a-person-could-not-have-codex-give-a"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "the v0.19.4 release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/codex_place.go"
remedy: "add abcd land review codex and a codex route for a build's code and security reviews, each sending the change to the person's own signed-in Codex"
resolution: "steps 1a, 1b and 2 of spc-2612300146386688: abcd's own Codex profile with its probe, abcd land review codex, and a build giving a review to Codex"
impact: additive
---

A person could not have Codex give a review. In v0.19.3 nothing in abcd started Codex: abcd land review took a connected provider only, and a build had no Codex reviewer.
From v0.19.4 the Codex CLI a person installed can review a branch on their own ChatGPT sign-in with abcd land review codex (--role code or security), and can give one or both of a build's reviews when roles.ruthless-reviewer.runner or roles.security-reviewer.runner is set to codex; it takes one reviewer's place in each role routed to it. Switching it on is the person's own act. In ~/.abcd.noindex/config.json they set runner.codex (profile, model written as openai/<model>, repositories), and for a build they also list codex in oracle.bundled_context_providers. Codex needs a profile and sign-in of its own: in a source checkout of abcd they run scripts/probe-codex.sh, which makes the profile, sign it in once with CODEX_HOME=~/.abcd.noindex/codex/profiles/<profile> codex login, then run the script again.
Limits today. It runs on macOS on the person's own computer, never in CI or a hosted session. Only a Codex version for which the installed abcd carries a passing probe log is started, and this release carries the one for 0.180.0; the log for another version has to be reviewed, committed and built in. A repository is reviewed only where every address git would fetch from or push to is in runner.codex.repositories, and one with no remote cannot be. Codex is sent the change and not the repository. abcd drain --drive, a model trial and an automatic planning run ask Codex nothing. Where each role runs one reviewer, a build refuses to start with Codex on one role and a connected model on the other. No provider block may be named codex.
The intent itd-2612090324132384 stays planned and its spec spc-2612300146386688 stays open for step 3, private repositories admitted on the forge's word, and step 4, which includes the update check.
