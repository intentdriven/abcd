package vertexai

import (
	"errors"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
)

// A refusal's message can carry the caller's Google project, as an id or a
// number; it reaches a terminal through the caller's refusal, so neither is
// quoted, and the block's own project segment is not either.
func TestAFailedStatusNamesNoProjectInGooglesOwnSentences(t *testing.T) {
	for name, msg := range map[string]string{
		"service disabled": "Vertex AI API has not been used in project 424242424242 before or it is disabled. Enable it by visiting " +
			"https://console.developers.google.com/apis/api/aiplatform.googleapis.com/overview?project=424242424242 then retry.",
		"billing": "This API method requires billing to be enabled. Please enable billing on project #424242424242 by visiting " +
			"https://console.developers.google.com/billing/enable?project=424242424242 then retry.",
		"project id": `Consumer invalid (project_id: "other-project-9", project: 424242424242).`,
	} {
		f := newFake(t, serveStatus(403, `{"error":{"code":403,"message":"`+msg+`","status":"PERMISSION_DENIED"}}`))
		_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
		if err == nil {
			t.Fatalf("%s: a 403 was not an error", name)
		}
		for _, leak := range []string{"424242424242", "other-project-9"} {
			if strings.Contains(err.Error(), leak) {
				t.Errorf("%s: the error names %q: %v", name, leak, err)
			}
		}
	}
}

func TestAFailedStatusNamesNoProject(t *testing.T) {
	body := `{"error":{"code":403,"message":"Permission denied on resource projects/424242424242/locations/global/publishers/google/models/x ` +
		`(project_number:424242424242, project my-proj, projects/other-id/x)","status":"PERMISSION_DENIED"}}`
	f := newFake(t, serveStatus(403, body))
	_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err == nil {
		t.Fatal("a 403 was not an error")
	}
	for _, leak := range []string{"424242424242", "my-proj", "other-id"} {
		if strings.Contains(err.Error(), leak) {
			t.Errorf("the error names %q: %v", leak, err)
		}
	}
	if !strings.Contains(err.Error(), "projects/<redacted>") || !strings.Contains(err.Error(), "project_number:<redacted>") {
		t.Errorf("the error does not show what was withheld: %v", err)
	}
	var st *modelapi.StatusError
	if !errors.As(err, &st) || st.Code != 403 || !st.KeyRefused || strings.Contains(st.Said, "424242424242") || strings.Contains(st.Said, "my-proj") {
		t.Errorf("the status carried %+v", st)
	}
}
