---
schema_version: 1
id: "iss-2612040724562686"
slug: "the-project-site-workflow-uploads-the"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "site deploy investigation, 4 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/project-site.yml"
remedy: "Move upload-pages-artifact into its own job that the deploy job needs, so the artifact is listed before deploy-pages looks for it."
---

The project-site workflow uploads the Pages artifact and deploys it in the same job, and deploy-pages lists the run's artifacts about 0.3 s after the upload finalizes; the forge's list can lag, so 5 of the last 20 runs on main failed with no github-pages artifact found (runs between 14:22 on 3 Dec and 02:49 on 4 Dec), leaving the site a release behind until someone re-runs the job.
