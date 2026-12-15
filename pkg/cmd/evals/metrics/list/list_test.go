package list_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/algolia/cli/pkg/cmd/evals/metrics/list"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMetricsListExperimental(t *testing.T) {
	const body = `{"metrics":[{"slug":"tone","customNumber":9007199254740993}]}`
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "agent-studio/1/evals/metrics"), httpmock.StringResponse(body))
	f, out := test.NewFactory(false, r, nil, "")
	f.AgentStudioBaseURL = "http://localhost:8000"
	cmd := list.NewListCmd(f)
	assert.Equal(t, "settings", cmd.Annotations["acls"])
	_, err := test.Execute(cmd, "", out)
	require.NoError(t, err)
	assert.JSONEq(t, body, strings.TrimSpace(out.String()))
	assert.Contains(t, out.String(), `9007199254740993`)
	r.Verify(t)
}

func TestMetricsListRequiresExplicitDestination(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	_, err := test.Execute(list.NewListCmd(f), "", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--base-url")
	assert.Empty(t, r.Requests)
}

func TestMetricsListRejectsAPIError(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "agent-studio/1/evals/metrics"), func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 403, Request: req, Header: http.Header{"Content-Type": []string{"application/json"}, "Correlation-Id": []string{"trace-1"}}, Body: io.NopCloser(strings.NewReader(`{"message":"access denied synthetic-secret"}`))}, nil
	})
	f, out := test.NewFactory(false, r, nil, "")
	f.AgentStudioBaseURL = "http://localhost:8000"
	f.Config.Profile().APIKey = "synthetic-secret"
	_, err := test.Execute(list.NewListCmd(f), "", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "access denied")
	assert.Contains(t, err.Error(), "trace-1")
	assert.NotContains(t, err.Error(), "synthetic-secret")
	assert.Empty(t, strings.TrimSpace(out.String()))
	r.Verify(t)
}

func TestMetricsListRejectsMalformedResponse(t *testing.T) {
	for _, body := range []string{`{"metrics":`, `{"metrics":[]} garbage`, `[]`} {
		t.Run(body, func(t *testing.T) {
			r := &httpmock.Registry{}
			r.Register(httpmock.REST("GET", "agent-studio/1/evals/metrics"), httpmock.StringResponse(body))
			f, out := test.NewFactory(false, r, nil, "")
			f.AgentStudioBaseURL = "http://localhost:8000"
			_, err := test.Execute(list.NewListCmd(f), "", out)
			require.Error(t, err)
			assert.Empty(t, strings.TrimSpace(out.String()))
			r.Verify(t)
		})
	}
}

func TestMetricsListJSONPathErrorRedactsResponse(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "agent-studio/1/evals/metrics"), httpmock.StringResponse(`{"metrics":[{"slug":"sensitive-content"}]}`))
	f, out := test.NewFactory(false, r, nil, "")
	f.AgentStudioBaseURL = "http://localhost:8000"
	_, err := test.Execute(list.NewListCmd(f), "-o jsonpath={.metrics[0].slug[0]}", out)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "sensitive-content")
	r.Verify(t)
}
