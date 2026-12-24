package vertexai

import (
	"strings"
	"testing"
)

// A word after project and a copula or naming verb is withheld whatever its
// shape; so are the further address shapes, a project given as a JSON object
// and a domain-scoped id.
func TestRoundTwoProjectShapesAreWithheld(t *testing.T) {
	const (
		joined = "acme-reviews"
		digit1 = "acme-prod1"
		region = "us-central1"
		bare   = "gemini-prod"
		scoped = "example.com:other-id-77"
	)
	hash := "abcdef0123456789abcdef"
	for name, text := range map[string]string{
		"is then letters one joiner": "project is " + joined + " and it is off",
		"is then letters digit":      "project is " + digit1 + " and it is off",
		"is then region shape":       "project is " + region + " and it is off",
		"is then gemini word":        "project is " + bare + " and it is off",
		"was then bare letters":      "project was " + fakeWord + " before",
		"are then id":                "projects are " + fakeID + " and more",
		"called then joined":         "the project called " + joined + " is off",
		"named then region":          "the project named " + region + " is off",
		"scoped after colon":         "Project not found: " + scoped,
		"scoped after word":          "project " + scoped + " is off",
		"object id":                  `{"project": {"id": "` + fakeID + `"}}`,
		"object number":              `{"project": {"number": "` + fakeNumber + `", "name": "x"}}`,
		"object projectId":           `{"project":{"projectId":"` + fakeWord + `"}}`,
		"object escaped":             `{\"project\": {\"id\": \"` + fakeID + `\"}}`,
		"oauth no hash":              "client " + fakeNumber + ".apps.googleusercontent.com refused",
		"oauth hash":                 "client " + fakeNumber + "-" + hash + ".apps.googleusercontent.com refused",
		"twice encoded agent":        "caller service-" + fakeNumber + "%2540gcp-sa-aiplatform.iam.gserviceaccount.com lacks the role",
		"twice encoded iam":          "reviewer%2540" + fakeID + ".iam.gserviceaccount.com lacks the role",
		"twice encoded number":       fakeNumber + "%2540cloudservices.gserviceaccount.com lacks the role",
		"twice encoded appspot":      fakeWord + "%2540appspot.gserviceaccount.com lacks the role",
		"cloud sql agent":            "p" + fakeNumber + "-" + hash + "@gcp-sa-cloud-sql.iam.gserviceaccount.com lacks the role",
		"workload identity":          fakeWord + ".svc.id.goog[" + fakeID + "/" + hash + "] lacks the role",
		"scoped appspot":             fakeWord + ".example.com@appspot.gserviceaccount.com lacks the role",
	} {
		got := withoutProject(text, "")
		for _, named := range []string{fakeNumber, fakeID, fakeWord, joined, digit1, region, bare, "other-id-77", hash} {
			if strings.Contains(got, named) {
				t.Errorf("%s: %q still names %q: %q", name, text, named, got)
			}
		}
	}
}

// A Google service host keeps its name, and the window's edge never leaves the
// tail of a number it cut.
func TestAServiceHostStaysAndANumberCutAtTheEdgeGoes(t *testing.T) {
	got := withoutProject("the project has service 'aiplatform.googleapis.com' disabled", "")
	if !strings.Contains(got, "aiplatform.googleapis.com") {
		t.Errorf("the service host was withheld: %q", got)
	}
	for _, s := range []string{
		"the project is enabled and ready",
		"the project has quota in us-central1 and is enabled",
	} {
		if got := withoutProject(s, ""); got != s {
			t.Errorf("%q became %q", s, got)
		}
	}
	text := "project" + strings.Repeat(" a", 56) + " " + fakeNumber + " end"
	got = withoutProject(text, "")
	if strings.Contains(got, "9012") || strings.Contains(got, "5678") {
		t.Errorf("a number cut at the window's edge leaves digits: %q", got)
	}
}
