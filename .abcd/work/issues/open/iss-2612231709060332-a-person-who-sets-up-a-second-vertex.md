---
schema_version: 1
id: "iss-2612231709060332"
slug: "a-person-who-sets-up-a-second-vertex"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_wizard.go"
remedy: "Set the default name only while it is free; where it is taken, leave the name step open so that it is asked. Offer `vertex-2` there, and refuse a configured name, saying that it is already set up and to give this one another, then ask again. A name taken in silence must not become `vertex-2` in silence: a person repeating `--api vertex` to change something would get a second account. Where the configuration cannot be read, leave the refusal to `CheckConnect`. Test, seen failing first, with `vertex` configured: `--api vertex` asks the name and offers `vertex-2`; typing `vertex` asks again. With nothing configured the name is still not asked."
---

A person who sets up a second Vertex account with `abcd ahoy connect` answers the project, the location and where the key lives, and is then refused, exit 2, because the name is taken. The name step offers `vertex` although a provider of that name is configured, and with `--api vertex` alone it fills that name in without asking. `defaultName` does not look at the configuration, and `checkAnswer` checks only the form of a name. The refusal, in `loadForConnect`, ends the run and advises editing or removing the working block, not choosing another name. Nothing is written. `abcd ahoy connect vertex` on the configured block, which offers its weekly limit, is not affected. A second Vertex account is ordinary use, since separate names are what keep two accounts apart. Read in the code; no test was run.
