---
schema_version: 1
id: "iss-2612240125266682"
slug: "the-site-workflow-that-abcd-site-setup"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/site/setupsrc/site.yml.tmpl"
remedy: "When `release` or `auto-release` started the run, look for a full release first. If there is none, print a notice and end green, skipping the other steps and jobs. If the forge does not answer, stay red. Let the relay job leave pre-releases alone, and keep the error for a run that a person starts. Let the setup say that the site appears with the first release. Test with a stand-in for `gh`: no release ends green after a push and red after a start by hand; a failed call is red in both."
---

The site workflow that `abcd site setup` writes fails on every push until the project has its first release. It starts whenever `release` or `auto-release` finishes, and the `auto-release` that `abcd launch scaffold` writes ends well on every push to the default branch, also when there is nothing to release. The site workflow then looks for the latest release. A new project has none, so the lookup fails and the run is red (`internal/core/site/setupsrc/site.yml.tmpl`, line 152). A project site that is switched off goes red too, because the lookup comes before the switch. A pre-release published by hand gives one more red run. The setup says only that the site deploys on the next published release, so the person looks for a fault in their site and finds none. Nothing is lost, and the first release ends it. Read in the templates; not tried on a new repository. Present since v0.11.1.
