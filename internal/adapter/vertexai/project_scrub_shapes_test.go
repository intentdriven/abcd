package vertexai

import (
	"strings"
	"testing"
)

// Every shape in which a project number or id can turn up in a provider error
// is withheld. The numbers and ids are invented.
func TestEveryProjectNumberAndIDShapeIsWithheld(t *testing.T) {
	for name, text := range map[string]string{
		"plain word then id":      "project id is other-id-77 and it is disabled",
		"plain word then number":  "The project number is 424242424242 for this call",
		"bracketed number":        "project (number: 424242424242) has no access",
		"not found or deleted":    "Project not found or deleted: 424242424242",
		"cannot be used":          "project cannot be used: 424242424242",
		"service agent":           "caller service-424242424242@gcp-sa-aiplatform.iam.gserviceaccount.com lacks the role",
		"compute agent":           "caller 424242424242-compute@developer.gserviceaccount.com lacks the role",
		"service account address": "reviewer@other-id-77.iam.gserviceaccount.com lacks the role",
		"appspot address":         "other-id-77@appspot.gserviceaccount.com lacks the role",
		"legacy console path":     "see https://console.example.com/project/other-id-77/overview",
		"unquoted number":         "details projectNumber: 424242424242 end",
		"unquoted id":             "details projectId=other-id-77 end",
		"env form":                "GOOGLE_CLOUD_PROJECT=other-id-77 is set",
		"env form number":         "GOOGLE_CLOUD_PROJECT=424242424242",
		"quota project":           "quota_project=other-id-77 refused",
		"quota project id":        "quota_project_id: other-id-77 refused",
		"user project query":      "https://example.com/v1/x?key=k&userProject=other-id-77",
		"escaped keyed number":    `body \"projectNumber\":\"424242424242\" end`,
		"escaped keyed id":        `body \"consumerProject\":\"other-id-77\" end`,
		"container info":          `{"container_info":"424242424242"}`,
		"project ids":             `{"projectIds":["other-id-77","other-id-88"]}`,
		"quota project member":    `{"quotaProject":"other-id-77"}`,
		"consumer project member": `{"consumerProject":"424242424242"}`,
		"consumer member":         `{"consumer":"projects/424242424242"}`,
	} {
		got := withoutProject(text, "")
		for _, named := range []string{"424242424242", "other-id-77", "other-id-88"} {
			if strings.Contains(got, named) {
				t.Errorf("%s: %q still names %q: %q", name, text, named, got)
			}
		}
	}
}

// Real-looking Google error bodies, shown whole through the client.
func TestRealLookingGoogleErrorBodiesNameNoProject(t *testing.T) {
	for name, body := range map[string]string{
		"service disabled": `{"error":{"code":403,"message":"Vertex AI API has not been used in project 424242424242 before or it is disabled.","status":"PERMISSION_DENIED","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"SERVICE_DISABLED","domain":"googleapis.com","metadata":{"consumer":"projects/424242424242","containerInfo":"424242424242","service":"aiplatform.googleapis.com"}}]}}`,
		"agent denied":     `{"error":{"code":403,"message":"Permission denied: service-424242424242@gcp-sa-aiplatform.iam.gserviceaccount.com cannot act for reviewer@other-id-77.iam.gserviceaccount.com","status":"PERMISSION_DENIED"}}`,
		"quota":            `{"error":{"code":429,"message":"Quota exceeded for project id is other-id-77; GOOGLE_CLOUD_PROJECT=other-id-77","details":[{"metadata":{"quota_project":"other-id-77","projectIds":["other-id-77"]}}]}}`,
		"billing":          `{"error":{"code":403,"message":"Project not found or deleted: 424242424242"}}`,
	} {
		f := newFake(t, serveStatus(403, body))
		_, err := call(t, f.base(), ask("gemini-2.5-flash"), nil)
		if err == nil {
			t.Errorf("%s: no error", name)
			continue
		}
		for _, named := range []string{"424242424242", "other-id-77"} {
			if strings.Contains(err.Error(), named) {
				t.Errorf("%s: the error names %q: %v", name, named, err)
			}
		}
	}
}

// A possessive and the ordinary words after project stay readable.
func TestAPossessiveAndOrdinaryProjectWordsAreKept(t *testing.T) {
	for _, s := range []string{
		"the project's billing account is closed",
		"the project's quota is spent",
		"the project cannot call this model",
		"the project does not exist",
		"the project needs billing enabled",
		"project settings are wrong",
	} {
		if got := withoutProject(s, ""); got != s {
			t.Errorf("%q became %q", s, got)
		}
	}
}
