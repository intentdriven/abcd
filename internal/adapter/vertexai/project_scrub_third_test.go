package vertexai

import (
	"strings"
	"testing"
)

// A failed body with no message is shown as the document it is, and the values
// Google keys to the project in it (containerInfo, project, projectNumber,
// projectId) are withheld, wherever they sit and whatever type they are.
func TestAKeyedProjectValueInAFailedBodyIsWithheld(t *testing.T) {
	for name, body := range map[string]string{
		"array":        `[{"error":{"code":403,"details":[{"metadata":{"containerInfo":"424242424242"}}]}}]`,
		"no message":   `{"error":{"code":403,"details":[{"metadata":{"containerInfo":"424242424242","service":"aiplatform"}}]}}`,
		"project keys": `{"error":{"code":403,"details":[{"project":"other-id-77","projectNumber":"424242424242","projectId":"other-id-77"}]}}`,
		"bare number":  `{"error":{"code":403,"details":[{"projectNumber":424242424242}]}}`,
	} {
		f := newFake(t, serveStatus(403, body))
		_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
		if err == nil {
			t.Errorf("%s: no error", name)
			continue
		}
		for _, leak := range []string{"424242424242", "other-id-77"} {
			if strings.Contains(err.Error(), leak) {
				t.Errorf("%s: the error names %q: %v", name, leak, err)
			}
		}
	}
}

// The model, the id and the finish reason Vertex reports reach the return's
// header, --json and a denylist refusal, so the project is withheld from them
// as it is from an error.
func TestTheReportedModelAndIDNameNoProject(t *testing.T) {
	body := strings.NewReplacer(
		"gemini-2.5-flash-001", "gemini-2.5-flash projects/424242424242",
		`"r-1"`, `"project 424242424242"`,
	).Replace(answer("fine", "STOP"))
	f := newFake(t, serveSSE(sse(body)))
	res, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	for name, got := range map[string]string{"model": res.ModelReported, "id": res.GenerationID, "finish": res.FinishReason} {
		if strings.Contains(got, "424242424242") {
			t.Errorf("the reported %s names the project: %q", name, got)
		}
	}
}

// Text that merely says the word project keeps its words.
func TestOrdinaryProjectWordsAreKept(t *testing.T) {
	for _, s := range []string{"the project is disabled", "the project and location are wrong", "project settings"} {
		if got := withoutProject(s, ""); got != s {
			t.Errorf("%q became %q", s, got)
		}
	}
}
