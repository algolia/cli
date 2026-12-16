package datasets_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/algolia/cli/pkg/cmd/evals/datasets"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const datasetID = "11111111-1111-4111-8111-111111111111"

func TestDatasetReads(t *testing.T) {
	for _, tt := range []struct {
		name, cli, path, body string
		query                 map[string]string
	}{
		{"list defaults", "list", "agent-studio/1/evals/datasets", `{"datasets":[],"total":0,"limit":50,"offset":0}`, nil},
		{"list page", "list --limit 3 --offset 0", "agent-studio/1/evals/datasets", `{"datasets":[],"total":0,"limit":3,"offset":0}`, map[string]string{"limit": "3", "offset": "0"}},
		{"escaped filter", `list-cases ` + datasetID + ` --metric-slug "tone spaced &offset=900+%"`, "agent-studio/1/evals/datasets/" + datasetID + "/cases", `{"cases":[],"total":0,"limit":50,"offset":0}`, map[string]string{"metricSlug": "tone spaced &offset=900+%"}},
		{"get", "get " + datasetID, "agent-studio/1/evals/datasets/" + datasetID, `{"id":"11111111-1111-4111-8111-111111111111","name":"Synthetic","futureField":9007199254740993}`, nil},
		{"cases filters", "list-cases " + datasetID + " --status approved --metric-slug tone --difficulty hard --min-quality 0 --has-flags=false --limit 2 --offset 0", "agent-studio/1/evals/datasets/" + datasetID + "/cases", `{"cases":[{"id":"case-1","casePayload":{"qualityReasoning":"synthetic reason"}}],"total":1,"limit":2,"offset":0}`, map[string]string{"status": "approved", "metricSlug": "tone", "difficulty": "hard", "minQuality": "0", "hasFlags": "false", "limit": "2", "offset": "0"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := &httpmock.Registry{}
			r.Register(httpmock.REST("GET", tt.path), httpmock.StringResponse(tt.body))
			f, out := test.NewFactory(false, r, nil, "")
			f.AgentStudioBaseURL = "http://localhost:8000"
			_, err := test.Execute(datasets.NewDatasetsCmd(f), tt.cli, out)
			require.NoError(t, err)
			assert.JSONEq(t, tt.body, strings.TrimSpace(out.String()))
			require.Len(t, r.Requests, 1)
			q := r.Requests[0].URL.Query()
			assert.Len(t, q, len(tt.query))
			for k, v := range tt.query {
				assert.Equal(t, []string{v}, q[k], k)
			}
			if tt.query == nil {
				assert.Empty(t, q)
			}
			if tt.name == "get" {
				assert.Contains(t, out.String(), `9007199254740993`)
			}
			r.Verify(t)
		})
	}
}

func TestDatasetInvalidOptions(t *testing.T) {
	for _, cli := range []string{"list --limit 0", "list --limit 201", "list --offset -1", "get", "get ../metrics", "list-cases " + datasetID + " --min-quality NaN", "list-cases " + datasetID + " --has-flags=wat"} {
		t.Run(cli, func(t *testing.T) {
			r := &httpmock.Registry{}
			f, out := test.NewFactory(false, r, nil, "")
			f.AgentStudioBaseURL = "http://localhost:8000"
			_, err := test.Execute(datasets.NewDatasetsCmd(f), cli, out)
			require.Error(t, err)
			assert.Empty(t, r.Requests)
		})
	}
}

func TestDatasetAPIError(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "agent-studio/1/evals/datasets/"+datasetID), func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 403, Request: req, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"message":"access denied"}`))}, nil
	})
	f, out := test.NewFactory(false, r, nil, "")
	f.AgentStudioBaseURL = "http://localhost:8000"
	_, err := test.Execute(datasets.NewDatasetsCmd(f), "get "+datasetID, out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "access denied")
	assert.Empty(t, out.String())
	r.Verify(t)
}

func TestDatasetACLs(t *testing.T) {
	f, _ := test.NewFactory(false, &httpmock.Registry{}, nil, "")
	cmd := datasets.NewDatasetsCmd(f)
	for _, name := range []string{"list", "get", "list-cases"} {
		c, _, err := cmd.Find([]string{name})
		require.NoError(t, err)
		expected := "settings"
		if name == "list-cases" {
			expected = "editSettings"
		}
		assert.Equal(t, expected, c.Annotations["acls"])
	}
}

func TestDatasetRequiresExplicitBaseURL(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(datasets.NewDatasetsCmd(f), "list", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--base-url")
	assert.Empty(t, r.Requests)
}

func TestCasesJSONPathErrorRedactsResponse(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "agent-studio/1/evals/datasets/"+datasetID+"/cases"), httpmock.StringResponse(`{"cases":[{"query":"sensitive fixture"}],"total":1,"limit":50,"offset":0}`))
	f, out := test.NewFactory(false, r, nil, "")
	f.AgentStudioBaseURL = "http://localhost:8000"
	_, err := test.Execute(datasets.NewDatasetsCmd(f), "list-cases "+datasetID+" -o jsonpath={.cases[0].query[0]}", out)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "sensitive fixture")
	r.Verify(t)
}
