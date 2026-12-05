package site

// The github-pages workflow stages the Pages artifact in a job of its own
// before the deploy job reads it (iss-2612040724562686). deploy-pages lists
// the run's artifacts about 0.3 s after an upload in its own job finalizes,
// and the forge's list lagged that long often enough that a quarter of a
// day's deploys found no `github-pages` artifact. Nothing here reaches a
// network: the rendered workflow, and abcd's own committed copy of it, are
// read as YAML.

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/intentdriven/abcd/internal/adapter/hosting"
	"github.com/intentdriven/abcd/internal/adapter/hosting/githubpages"
)

type workflowStep struct {
	ID              string            `yaml:"id"`
	If              string            `yaml:"if"`
	Uses            string            `yaml:"uses"`
	Run             string            `yaml:"run"`
	ContinueOnError bool              `yaml:"continue-on-error"`
	With            map[string]string `yaml:"with"`
}

type workflowJob struct {
	Needs          any               `yaml:"needs"`
	TimeoutMinutes int               `yaml:"timeout-minutes"`
	If             string            `yaml:"if"`
	Environment    string            `yaml:"environment"`
	Permissions    map[string]string `yaml:"permissions"`
	Steps          []workflowStep    `yaml:"steps"`
}

// needs is a job's needs as a list, whether written as one name or a list.
func (j workflowJob) needs() []string {
	switch v := j.Needs.(type) {
	case string:
		return []string{v}
	case []any:
		var out []string
		for _, n := range v {
			s, _ := n.(string)
			out = append(out, s)
		}
		return out
	}
	return nil
}

// stepsUsing are the steps of j that run the action named.
func (j workflowJob) stepsUsing(action string) []workflowStep {
	var out []workflowStep
	for _, s := range j.Steps {
		if strings.HasPrefix(s.Uses, action+"@") {
			out = append(out, s)
		}
	}
	return out
}

func checkPagesStaging(t *testing.T, name string, wf []byte) {
	t.Helper()
	var doc struct {
		Jobs map[string]workflowJob `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(wf, &doc); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	stage, ok := doc.Jobs["stage"]
	if !ok {
		t.Fatalf("%s has no stage job: the Pages artifact is uploaded in the deploy job, milliseconds before deploy-pages lists it", name)
	}
	deploy := doc.Jobs["deploy"]

	if got := stage.needs(); !slices.Equal(got, []string{"render"}) {
		t.Errorf("%s: the stage job needs %v, want [render]", name, got)
	}
	if stage.If == "" || stage.If != deploy.If {
		t.Errorf("%s: the stage job's gate %q is not the deploy job's %q", name, stage.If, deploy.If)
	}
	if stage.Environment != "" || len(stage.Permissions) != 1 || stage.Permissions["contents"] != "read" {
		t.Errorf("%s: the stage job holds environment %q and permissions %v, want none and contents: read alone", name, stage.Environment, stage.Permissions)
	}
	for _, action := range []string{"actions/download-artifact", "actions/upload-pages-artifact"} {
		if len(stage.stepsUsing(action)) != 1 {
			t.Errorf("%s: the stage job does not run %s once", name, action)
		}
	}
	if len(stage.stepsUsing("actions/deploy-pages")) != 0 {
		t.Errorf("%s: the stage job deploys", name)
	}

	if got := deploy.needs(); !slices.Contains(got, "stage") || !slices.Contains(got, "render") {
		t.Errorf("%s: the deploy job needs %v; it must wait for the stage job, and read the render job's switch", name, got)
	}
	if deploy.Environment != githubpages.Environment || deploy.Permissions["pages"] != "write" || deploy.Permissions["id-token"] != "write" {
		t.Errorf("%s: the deploy job lost its environment or its Pages rights: %q %v", name, deploy.Environment, deploy.Permissions)
	}
	for _, action := range []string{"actions/download-artifact", "actions/upload-pages-artifact"} {
		if len(deploy.stepsUsing(action)) != 0 {
			t.Errorf("%s: the deploy job still runs %s", name, action)
		}
	}

	// One retry for a deployment Pages refuses for the moment, and a last
	// step that fails the job when neither attempt succeeded.
	tries := deploy.stepsUsing("actions/deploy-pages")
	if len(tries) != 2 {
		t.Fatalf("%s: the deploy job runs deploy-pages %d times, want a first attempt and one retry", name, len(tries))
	}
	first, retry := tries[0], tries[1]
	if first.ID != "deployment" || first.If != "" || !first.ContinueOnError {
		t.Errorf("%s: the first attempt is %+v, want id deployment, unconditional, carrying on past a failure", name, first)
	}
	if retry.ID == "" || retry.If != "steps.deployment.outcome == 'failure'" || !retry.ContinueOnError {
		t.Errorf("%s: the retry is %+v, want an id, run only when the first attempt failed, carrying on past a failure", name, retry)
	}
	// deploy-pages waits up to ten minutes by default, so the job's timeout
	// holds two whole attempts and the wait between them.
	if deploy.TimeoutMinutes < 25 {
		t.Errorf("%s: the deploy job times out after %d minutes, which cuts the retry short; want at least 25", name, deploy.TimeoutMinutes)
	}
	last := deploy.Steps[len(deploy.Steps)-1]
	wantIf := "steps.deployment.outcome == 'failure' && steps." + retry.ID + ".outcome != 'success'"
	if last.If != wantIf || !strings.Contains(last.Run, "exit 1") {
		t.Errorf("%s: the last deploy step is %+v, want one that fails the job when both attempts failed (if: %s)", name, last, wantIf)
	}
}

func TestThePagesArtifactIsStagedInAJobBeforeTheDeploy(t *testing.T) {
	wf, err := renderSiteWorkflow("main", githubpages.Adapter{}, hosting.Site{Name: "widgets", Repo: "acme/widgets"}, true)
	if err != nil {
		t.Fatal(err)
	}
	checkPagesStaging(t, "the rendered github-pages workflow", wf)

	committed, err := os.ReadFile(filepath.Join(repoRoot(), filepath.FromSlash(ProjectWorkflowRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	checkPagesStaging(t, ProjectWorkflowRelPath, committed)
}
