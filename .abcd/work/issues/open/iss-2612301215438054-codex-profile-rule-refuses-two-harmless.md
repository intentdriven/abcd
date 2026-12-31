---
schema_version: 1
id: "iss-2612301215438054"
slug: "codex-profile-rule-refuses-two-harmless"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the Codex profile guard for itd-2612090324132384"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/codexprofile.go"
remedy: "Read such a program name as cd or pushd only where the text it holds spells one, take the whole word of a redirection target from the tokenizer so nothing is guessed past a substitution, and word each refusal as what the line may reach."
---

The Codex profile rule refuses harmless lines in two rare cases, and its message then speaks of a line reaching a profile, or perhaps reaching one, although it does not. First, a program name that holds text of its own and ends in a variable, such as one built for each platform, counts as a spelled cd after a change of folder, so several of them on one line pass the folder limit; the comment above foldersAfter, that commands of unknown name do not each add folders, is not true of such a name. Second, a redirection target cut at an unquoted substitution directly under the abcd home folder, or under the current folder after a cd to a folder the line does not fix, is read as one that may go on into the profiles.
