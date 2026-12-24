---
schema_version: 1
id: "iss-2612240932331256"
slug: "abcd-ahoy-remote-apply-ends-direct"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/remote_baseline.go"
remedy: "Change words only; leave the rule. In the finding's note, the question and `commands/ahoy.md` say: from then on every change to the default branch needs a pull request, yours too. To leave this rule out, add `code_owner_review` to `github.keep` in `.abcd/config.json`; required checks still stop a push whose commit has not passed them. Test, failing first: while the review is not required, the audit, its `--json` and the question hold the sentence; with the setting kept, none does."
---

`abcd ahoy remote apply` ends direct pushes to the default branch and does not say so. Its ruleset `abcd: code-owner review` is a GitHub pull-request rule with no bypass. Every change must then come by pull request, the owner's and an administrator's too, also where no CODEOWNERS file exists. The question says only `code_owner_review: not required -> required`, and `commands/ahoy.md` only `a code owner's review`. A person who works alone and pushes to `main` says yes and finds the next push refused. They can still land by pull request. The rule's approval count is 0, and where abcd looked, pull requests whose author was the only code owner merged without a review (itd-2610290746077716). GitHub's pages do not describe that case. Without a CODEOWNERS file, which abcd does not write, no review is asked. Nothing is lost. Read in the code and in GitHub's documentation; not tried.
